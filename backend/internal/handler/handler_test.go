package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/handler"
	"github.com/indico/ott-integration-service/internal/model"
	"github.com/indico/ott-integration-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockService implements service.OTTServicer for testing.
type mockService struct {
	subscribeFn     func(ctx context.Context, req model.SubscribeRequest) (model.SubscribeResponse, error)
	activateFn      func(ctx context.Context, req model.ActivateRequest) (model.ActivateResponse, error)
	getStatusFn     func(ctx context.Context, code string) (model.StatusResponse, error)
	listProvidersFn func() []model.ProviderInfo
}

func (m *mockService) Subscribe(ctx context.Context, req model.SubscribeRequest) (model.SubscribeResponse, error) {
	return m.subscribeFn(ctx, req)
}
func (m *mockService) Activate(ctx context.Context, req model.ActivateRequest) (model.ActivateResponse, error) {
	return m.activateFn(ctx, req)
}
func (m *mockService) GetStatus(ctx context.Context, code string) (model.StatusResponse, error) {
	return m.getStatusFn(ctx, code)
}
func (m *mockService) ListProviders() []model.ProviderInfo {
	return m.listProvidersFn()
}

func setupRouter(svc service.OTTServicer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/subscribe", handler.Subscribe(svc))
	r.POST("/api/activate", handler.Activate(svc))
	r.GET("/api/subscription-status", handler.Status(svc))
	r.GET("/api/providers", handler.Providers(svc))
	return r
}

func TestSubscribeHandler_Success(t *testing.T) {
	svc := &mockService{
		subscribeFn: func(_ context.Context, req model.SubscribeRequest) (model.SubscribeResponse, error) {
			return model.SubscribeResponse{
				Code:     "ABC123",
				Message:  "Aktifkan Layanan Netplay Premium kamu dengan klik  http://localhost:5173/activation/ABC123 utk nikmati semua content di Netplay. CS: <CS_Number/Email>",
				Provider: "netplay",
				Plan:     req.Plan,
				Status:   "pending_activation",
			}, nil
		},
	}

	body, _ := json.Marshal(map[string]string{
		"userId": "u1", "msisdn": "628", "provider": "netplay", "plan": "PREMIUM_30D",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp model.SubscribeResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "ABC123", resp.Code)
	assert.Contains(t, resp.Message, "/activation/ABC123")
}

func TestSubscribeHandler_MissingFields(t *testing.T) {
	svc := &mockService{}
	body, _ := json.Marshal(map[string]string{"userId": "u1"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSubscribeHandler_UnknownProvider(t *testing.T) {
	svc := &mockService{
		subscribeFn: func(_ context.Context, _ model.SubscribeRequest) (model.SubscribeResponse, error) {
			return model.SubscribeResponse{}, service.ErrProviderNotFound
		},
	}
	body, _ := json.Marshal(map[string]string{
		"userId": "u1", "msisdn": "628", "provider": "unknown", "plan": "P",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestActivateHandler_Success(t *testing.T) {
	svc := &mockService{
		activateFn: func(_ context.Context, _ model.ActivateRequest) (model.ActivateResponse, error) {
			return model.ActivateResponse{
				ActivationStatus:   "success",
				SubscriptionStatus: "active",
			}, nil
		},
	}
	body, _ := json.Marshal(map[string]string{"code": "ABC123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/activate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestActivateHandler_NotFound(t *testing.T) {
	svc := &mockService{
		activateFn: func(_ context.Context, _ model.ActivateRequest) (model.ActivateResponse, error) {
			return model.ActivateResponse{}, service.ErrNotFound
		},
	}
	body, _ := json.Marshal(map[string]string{"code": "XXXXXX"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/activate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestActivateHandler_AlreadyActivated(t *testing.T) {
	svc := &mockService{
		activateFn: func(_ context.Context, _ model.ActivateRequest) (model.ActivateResponse, error) {
			return model.ActivateResponse{}, service.ErrAlreadyActivated
		},
	}
	body, _ := json.Marshal(map[string]string{"code": "ABC123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/activate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestStatusHandler_MissingCode(t *testing.T) {
	svc := &mockService{}
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/subscription-status", nil)

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProvidersHandler(t *testing.T) {
	svc := &mockService{
		listProvidersFn: func() []model.ProviderInfo {
			return []model.ProviderInfo{{Name: "netplay", DisplayName: "NETPLAY", Active: true}}
		},
	}
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/providers", nil)

	setupRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var providers []model.ProviderInfo
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &providers))
	assert.Len(t, providers, 1)
	assert.Equal(t, "netplay", providers[0].Name)
}
