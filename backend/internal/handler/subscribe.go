package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/model"
	"github.com/indico/ott-integration-service/internal/service"
)

// Subscribe godoc
//
//	@Summary		Subscribe to an OTT provider
//	@Description	Post-purchase hook called by an external platform. Calls the provider's subscribe API, stores the subscription locally, and returns an SMS-style activation link.
//	@Tags			subscription
//	@Accept			json
//	@Produce		json
//	@Param			request	body		model.SubscribeRequest	true	"Subscribe request"
//	@Success		201		{object}	model.SubscribeResponse
//	@Failure		400		{object}	model.ErrorResponse	"Invalid request or unsupported provider"
//	@Failure		502		{object}	model.ErrorResponse	"Provider API error"
//	@Router			/subscribe [post]
func Subscribe(svc service.OTTServicer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.SubscribeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid_request", Message: err.Error()})
			return
		}

		resp, err := svc.Subscribe(c.Request.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrProviderNotFound):
				c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "unsupported_provider", Message: err.Error()})
			case errors.Is(err, service.ErrProviderError):
				c.JSON(http.StatusBadGateway, model.ErrorResponse{Error: "provider_error", Message: err.Error()})
			default:
				c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal_error", Message: err.Error()})
			}
			return
		}

		c.JSON(http.StatusCreated, resp)
	}
}
