package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/indico/ott-integration-service/internal/model"
	"github.com/indico/ott-integration-service/internal/provider"
	"github.com/indico/ott-integration-service/internal/store"
)

var (
	ErrProviderNotFound = errors.New("provider not supported")
	ErrNotFound         = errors.New("activation code not found")
	ErrAlreadyActivated = errors.New("subscription already activated")
	ErrProviderError    = errors.New("provider error")
)

const codeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const codeLength = 6

// OTTServicer is the interface consumed by handlers, enabling test injection.
type OTTServicer interface {
	Subscribe(ctx context.Context, req model.SubscribeRequest) (model.SubscribeResponse, error)
	Activate(ctx context.Context, req model.ActivateRequest) (model.ActivateResponse, error)
	GetStatus(ctx context.Context, code string) (model.StatusResponse, error)
	ListProviders() []model.ProviderInfo
}

type OTTService struct {
	registry    *provider.Registry
	store       *store.Store
	frontendURL string
}

func New(registry *provider.Registry, store *store.Store, frontendURL string) *OTTService {
	return &OTTService{registry: registry, store: store, frontendURL: frontendURL}
}

func (s *OTTService) Subscribe(ctx context.Context, req model.SubscribeRequest) (model.SubscribeResponse, error) {
	providerName := strings.ToLower(req.Provider)
	p, err := s.registry.Get(providerName)
	if err != nil {
		return model.SubscribeResponse{}, ErrProviderNotFound
	}

	idempotencyKey := uuid.NewString()
	result, err := p.Subscribe(ctx, idempotencyKey, provider.SubscribeParams{
		UserID: req.UserID,
		Msisdn: req.Msisdn,
		Plan:   req.Plan,
	})
	if err != nil {
		return model.SubscribeResponse{}, fmt.Errorf("%w: %v", ErrProviderError, err)
	}

	code, err := s.generateUniqueCode()
	if err != nil {
		return model.SubscribeResponse{}, fmt.Errorf("generate code: %w", err)
	}

	s.store.Upsert(&model.SubscriptionRecord{
		Code:                  code,
		ActivationToken:       result.ActivationToken,
		SubscriptionRequestID: result.SubscriptionRequestID,
		UserID:                req.UserID,
		Msisdn:                req.Msisdn,
		Provider:              providerName,
		Plan:                  req.Plan,
		Status:                result.Status,
		CreatedAt:             time.Now(),
	})

	activationLink := fmt.Sprintf("%s/activation/%s", s.frontendURL, code)
	return model.SubscribeResponse{
		Code:     code,
		Message:  fmt.Sprintf("Aktifkan Layanan Netplay Premium kamu dengan klik %s utk nikmati semua content di Netplay. CS: <CS_Number/Email>", activationLink),
		Provider: providerName,
		Plan:     req.Plan,
		Status:   result.Status,
	}, nil
}

func (s *OTTService) Activate(ctx context.Context, req model.ActivateRequest) (model.ActivateResponse, error) {
	record, ok := s.store.Get(req.Code)
	if !ok {
		return model.ActivateResponse{}, ErrNotFound
	}
	if record.Status == "active" {
		return model.ActivateResponse{}, ErrAlreadyActivated
	}

	p, err := s.registry.Get(record.Provider)
	if err != nil {
		return model.ActivateResponse{}, fmt.Errorf("provider lookup: %w", err)
	}

	result, err := p.Activate(ctx, record.ActivationToken)
	if err != nil {
		return model.ActivateResponse{}, fmt.Errorf("%w: %v", ErrProviderError, err)
	}

	_ = s.store.Update(req.Code, func(r *model.SubscriptionRecord) {
		r.Status = result.SubscriptionStatus
		r.ExternalReferenceID = result.ExternalReferenceID
		r.ActivatedAt = result.ActivatedAt
	})

	return model.ActivateResponse{
		Provider:            result.Provider,
		UserID:              result.UserID,
		ActivationStatus:    result.ActivationStatus,
		SubscriptionStatus:  result.SubscriptionStatus,
		Plan:                result.Plan,
		ExternalReferenceID: result.ExternalReferenceID,
		ActivatedAt:         result.ActivatedAt,
		Message:             result.Message,
	}, nil
}

func (s *OTTService) GetStatus(ctx context.Context, code string) (model.StatusResponse, error) {
	record, ok := s.store.Get(code)
	if !ok {
		return model.StatusResponse{}, ErrNotFound
	}

	p, err := s.registry.Get(record.Provider)
	if err != nil {
		return model.StatusResponse{}, fmt.Errorf("provider lookup: %w", err)
	}

	result, err := p.GetStatus(ctx, record.ActivationToken)
	if err != nil {
		// Fall back to local state on provider error rather than failing entirely.
		return model.StatusResponse{
			Code:                  code,
			SubscriptionRequestID: record.SubscriptionRequestID,
			UserID:                record.UserID,
			Msisdn:                record.Msisdn,
			Provider:              record.Provider,
			Plan:                  record.Plan,
			SubscriptionStatus:    record.Status,
			ActivatedAt:           record.ActivatedAt,
			ExternalReferenceID:   record.ExternalReferenceID,
			Message:               "status retrieved from local cache (provider unavailable)",
		}, nil
	}

	// Update local cache from provider response.
	_ = s.store.Update(code, func(r *model.SubscriptionRecord) {
		r.Status = result.SubscriptionStatus
		r.TokenExpiresAt = result.TokenExpiresAt
		if result.ExternalReferenceID != "" {
			r.ExternalReferenceID = result.ExternalReferenceID
		}
		if result.ActivatedAt != "" {
			r.ActivatedAt = result.ActivatedAt
		}
	})

	return model.StatusResponse{
		Code:                  code,
		SubscriptionRequestID: result.SubscriptionRequestID,
		UserID:                result.UserID,
		Msisdn:                record.Msisdn,
		Provider:              result.Provider,
		Plan:                  result.Plan,
		SubscriptionStatus:    result.SubscriptionStatus,
		ActivatedAt:           result.ActivatedAt,
		TokenExpiresAt:        result.TokenExpiresAt,
		ExternalReferenceID:   result.ExternalReferenceID,
		Message:               result.Message,
	}, nil
}

func (s *OTTService) ListProviders() []model.ProviderInfo {
	providers := s.registry.List()
	out := make([]model.ProviderInfo, 0, len(providers))
	for _, p := range providers {
		out = append(out, model.ProviderInfo{
			Name:        p.Name(),
			DisplayName: strings.ToUpper(p.Name()),
			Active:      true,
		})
	}
	return out
}

func (s *OTTService) generateUniqueCode() (string, error) {
	for range 10 {
		code, err := generateCode()
		if err != nil {
			return "", err
		}
		if !s.store.Exists(code) {
			return code, nil
		}
	}
	return "", fmt.Errorf("failed to generate unique activation code after 10 attempts")
}

func generateCode() (string, error) {
	b := make([]byte, codeLength)
	alphabetLen := big.NewInt(int64(len(codeAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		b[i] = codeAlphabet[n.Int64()]
	}
	return string(b), nil
}
