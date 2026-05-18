package netplay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/indico/ott-integration-service/internal/provider"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return NewWithTimeout(baseURL, 10*time.Second)
}

func NewWithTimeout(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (c *Client) Name() string { return "netplay" }

// --- private request/response types mirroring NETPLAY API exactly ---

type subscribeReq struct {
	UserID   string `json:"userId"`
	Msisdn   string `json:"msisdn"`
	Provider string `json:"provider"`
	Plan     string `json:"plan"`
}

type subscribeResp struct {
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	ActivationToken       string `json:"activationToken"`
	Status                string `json:"status"`
}

type activateReq struct {
	ActivationToken string `json:"activationToken"`
}

type activateResp struct {
	Provider            string `json:"provider"`
	UserID              string `json:"userId"`
	ActivationStatus    string `json:"activationStatus"`
	SubscriptionStatus  string `json:"subscriptionStatus"`
	Plan                string `json:"plan"`
	ExternalReferenceID string `json:"externalReferenceId"`
	ActivatedAt         string `json:"activatedAt"`
	Message             string `json:"message"`
}

type statusResp struct {
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	UserID                string `json:"userId"`
	Provider              string `json:"provider"`
	Plan                  string `json:"plan"`
	SubscriptionStatus    string `json:"subscriptionStatus"`
	ActivatedAt           string `json:"activatedAt"`
	TokenExpiresAt        string `json:"tokenExpiresAt"`
	ExternalReferenceID   string `json:"externalReferenceId"`
	Message               string `json:"message"`
}

func (c *Client) Subscribe(ctx context.Context, idempotencyKey string, params provider.SubscribeParams) (provider.SubscribeResult, error) {
	body := subscribeReq{
		UserID:   params.UserID,
		Msisdn:   params.Msisdn,
		Provider: "NETPLAY",
		Plan:     params.Plan,
	}
	var resp subscribeResp
	if err := c.post(ctx, "/subscribe", map[string]string{"Idempotency-Key": idempotencyKey}, body, &resp); err != nil {
		return provider.SubscribeResult{}, fmt.Errorf("netplay subscribe: %w", err)
	}
	return provider.SubscribeResult{
		SubscriptionRequestID: resp.SubscriptionRequestID,
		ActivationToken:       resp.ActivationToken,
		Status:                resp.Status,
	}, nil
}

func (c *Client) Activate(ctx context.Context, activationToken string) (provider.ActivateResult, error) {
	body := activateReq{ActivationToken: activationToken}
	var resp activateResp
	if err := c.post(ctx, "/activate", nil, body, &resp); err != nil {
		return provider.ActivateResult{}, fmt.Errorf("netplay activate: %w", err)
	}
	return provider.ActivateResult{
		Provider:            resp.Provider,
		UserID:              resp.UserID,
		ActivationStatus:    resp.ActivationStatus,
		SubscriptionStatus:  resp.SubscriptionStatus,
		Plan:                resp.Plan,
		ExternalReferenceID: resp.ExternalReferenceID,
		ActivatedAt:         resp.ActivatedAt,
		Message:             resp.Message,
	}, nil
}

func (c *Client) GetStatus(ctx context.Context, activationToken string) (provider.StatusResult, error) {
	url := c.baseURL + "/subscription-status?activationToken=" + activationToken
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return provider.StatusResult{}, fmt.Errorf("netplay status: build request: %w", err)
	}
	httpResp, err := c.httpClient.Do(req)
	if err != nil {
		return provider.StatusResult{}, fmt.Errorf("netplay status: request: %w", err)
	}
	defer httpResp.Body.Close()
	raw, _ := io.ReadAll(httpResp.Body)
	if httpResp.StatusCode != http.StatusOK {
		return provider.StatusResult{}, fmt.Errorf("netplay status: unexpected status %d: %s", httpResp.StatusCode, raw)
	}
	var resp statusResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return provider.StatusResult{}, fmt.Errorf("netplay status: decode: %w", err)
	}
	return provider.StatusResult{
		SubscriptionRequestID: resp.SubscriptionRequestID,
		UserID:                resp.UserID,
		Provider:              resp.Provider,
		Plan:                  resp.Plan,
		SubscriptionStatus:    resp.SubscriptionStatus,
		ActivatedAt:           resp.ActivatedAt,
		TokenExpiresAt:        resp.TokenExpiresAt,
		ExternalReferenceID:   resp.ExternalReferenceID,
		Message:               resp.Message,
	}, nil
}

func (c *Client) post(ctx context.Context, path string, extraHeaders map[string]string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, raw)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
