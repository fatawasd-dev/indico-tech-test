package model

import "time"

type SubscriptionRecord struct {
	Code                  string
	ActivationToken       string
	SubscriptionRequestID string
	UserID                string
	Msisdn                string
	Provider              string
	Plan                  string
	Status                string
	ExternalReferenceID   string
	ActivatedAt           string
	TokenExpiresAt        string
	CreatedAt             time.Time
}

type SubscribeRequest struct {
	UserID   string `json:"userId"   binding:"required"`
	Msisdn   string `json:"msisdn"   binding:"required"`
	Provider string `json:"provider" binding:"required"`
	Plan     string `json:"plan"     binding:"required"`
}

type SubscribeResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Provider string `json:"provider"`
	Plan    string `json:"plan"`
	Status  string `json:"status"`
}

type ActivateRequest struct {
	Code string `json:"code" binding:"required"`
}

type ActivateResponse struct {
	Provider            string `json:"provider"`
	UserID              string `json:"userId"`
	ActivationStatus    string `json:"activationStatus"`
	SubscriptionStatus  string `json:"subscriptionStatus"`
	Plan                string `json:"plan"`
	ExternalReferenceID string `json:"externalReferenceId"`
	ActivatedAt         string `json:"activatedAt"`
	Message             string `json:"message"`
}

type StatusResponse struct {
	Code                  string `json:"code"`
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	UserID                string `json:"userId"`
	Msisdn                string `json:"msisdn"`
	Provider              string `json:"provider"`
	Plan                  string `json:"plan"`
	SubscriptionStatus    string `json:"subscriptionStatus"`
	ActivatedAt           string `json:"activatedAt"`
	TokenExpiresAt        string `json:"tokenExpiresAt"`
	ExternalReferenceID   string `json:"externalReferenceId"`
	Message               string `json:"message"`
}

type ProviderInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Active      bool   `json:"active"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
