package provider

import "context"

type SubscribeParams struct {
	UserID string
	Msisdn string
	Plan   string
}

type SubscribeResult struct {
	SubscriptionRequestID string
	ActivationToken       string
	Status                string
}

type ActivateResult struct {
	Provider            string
	UserID              string
	ActivationStatus    string
	SubscriptionStatus  string
	Plan                string
	ExternalReferenceID string
	ActivatedAt         string
	Message             string
}

type StatusResult struct {
	SubscriptionRequestID string
	UserID                string
	Provider              string
	Plan                  string
	SubscriptionStatus    string
	ActivatedAt           string
	TokenExpiresAt        string
	ExternalReferenceID   string
	Message               string
}

type Provider interface {
	Name() string
	Subscribe(ctx context.Context, idempotencyKey string, params SubscribeParams) (SubscribeResult, error)
	Activate(ctx context.Context, activationToken string) (ActivateResult, error)
	GetStatus(ctx context.Context, activationToken string) (StatusResult, error)
}
