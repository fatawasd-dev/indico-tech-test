package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/model"
	"github.com/indico/ott-integration-service/internal/service"
)

// Activate godoc
//
//	@Summary		Activate a subscription
//	@Description	Activates a pending subscription using the 6-character code from the activation link. Calls the provider's activate API and updates local state.
//	@Tags			subscription
//	@Accept			json
//	@Produce		json
//	@Param			request	body		model.ActivateRequest	true	"Activate request"
//	@Success		200		{object}	model.ActivateResponse
//	@Failure		400		{object}	model.ErrorResponse	"Invalid request"
//	@Failure		404		{object}	model.ErrorResponse	"Activation code not found"
//	@Failure		409		{object}	model.ErrorResponse	"Subscription already activated"
//	@Failure		502		{object}	model.ErrorResponse	"Provider API error"
//	@Router			/activate [post]
func Activate(svc service.OTTServicer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.ActivateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid_request", Message: err.Error()})
			return
		}

		resp, err := svc.Activate(c.Request.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrNotFound):
				c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "not_found", Message: err.Error()})
			case errors.Is(err, service.ErrAlreadyActivated):
				c.JSON(http.StatusConflict, model.ErrorResponse{Error: "already_activated", Message: err.Error()})
			case errors.Is(err, service.ErrProviderError):
				c.JSON(http.StatusBadGateway, model.ErrorResponse{Error: "provider_error", Message: err.Error()})
			default:
				c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal_error", Message: err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
