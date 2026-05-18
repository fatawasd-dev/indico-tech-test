package netplay_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/indico/ott-integration-service/internal/provider"
	"github.com/indico/ott-integration-service/internal/provider/netplay"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscribe_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/subscribe", r.URL.Path)
		assert.Equal(t, "test-idem-key", r.Header.Get("Idempotency-Key"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{
			"subscriptionRequestId": "SUBREQ-ABC123",
			"activationToken":       "token-uuid-1234",
			"status":                "pending_activation",
		})
	}))
	defer srv.Close()

	client := netplay.New(srv.URL)
	result, err := client.Subscribe(context.Background(), "test-idem-key", provider.SubscribeParams{
		UserID: "user-1",
		Msisdn: "6281234567890",
		Plan:   "PREMIUM_30D",
	})

	require.NoError(t, err)
	assert.Equal(t, "SUBREQ-ABC123", result.SubscriptionRequestID)
	assert.Equal(t, "token-uuid-1234", result.ActivationToken)
	assert.Equal(t, "pending_activation", result.Status)
}

func TestSubscribe_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal server error"}`))
	}))
	defer srv.Close()

	client := netplay.New(srv.URL)
	_, err := client.Subscribe(context.Background(), "key", provider.SubscribeParams{
		UserID: "u1", Msisdn: "628", Plan: "P",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestSubscribe_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	// Build a client with a very short timeout.
	client := netplay.NewWithTimeout(srv.URL, 1*time.Millisecond)
	_, err := client.Subscribe(context.Background(), "key", provider.SubscribeParams{
		UserID: "u1", Msisdn: "628", Plan: "P",
	})

	require.Error(t, err)
}

func TestActivate_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/activate", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"provider":            "NETPLAY",
			"userId":              "user-1",
			"activationStatus":    "success",
			"subscriptionStatus":  "active",
			"plan":                "PREMIUM_30D",
			"externalReferenceId": "EXT-XYZ",
			"activatedAt":         "2026-05-18T10:00:00Z",
			"message":             "Subscription activated successfully",
		})
	}))
	defer srv.Close()

	client := netplay.New(srv.URL)
	result, err := client.Activate(context.Background(), "token-uuid-1234")

	require.NoError(t, err)
	assert.Equal(t, "NETPLAY", result.Provider)
	assert.Equal(t, "success", result.ActivationStatus)
	assert.Equal(t, "active", result.SubscriptionStatus)
	assert.Equal(t, "EXT-XYZ", result.ExternalReferenceID)
	assert.Equal(t, "2026-05-18T10:00:00Z", result.ActivatedAt)
}

func TestGetStatus_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/subscription-status", r.URL.Path)
		assert.Equal(t, "token-abc", r.URL.Query().Get("activationToken"))
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"subscriptionRequestId": "SUBREQ-001",
			"userId":                "user-1",
			"provider":              "NETPLAY",
			"plan":                  "PREMIUM_30D",
			"subscriptionStatus":    "active",
			"activatedAt":           "2026-05-18T10:00:00Z",
			"tokenExpiresAt":        "2026-05-21T10:00:00Z",
			"externalReferenceId":   "EXT-001",
			"message":               "Subscription is active",
		})
	}))
	defer srv.Close()

	client := netplay.New(srv.URL)
	result, err := client.GetStatus(context.Background(), "token-abc")

	require.NoError(t, err)
	assert.Equal(t, "SUBREQ-001", result.SubscriptionRequestID)
	assert.Equal(t, "active", result.SubscriptionStatus)
	assert.Equal(t, "2026-05-21T10:00:00Z", result.TokenExpiresAt)
}

func TestGetStatus_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not valid json`))
	}))
	defer srv.Close()

	client := netplay.New(srv.URL)
	_, err := client.GetStatus(context.Background(), "token-abc")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode")
}
