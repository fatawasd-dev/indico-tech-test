package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/model"
	"github.com/indico/ott-integration-service/internal/service"
)

// Status godoc
//
//	@Summary		Get subscription status
//	@Description	Returns the current subscription status for the given activation code. Falls back to locally cached state if the provider API is unavailable.
//	@Tags			subscription
//	@Produce		json
//	@Param			code	query		string	true	"6-character activation code"	example(A3X9KL)
//	@Success		200		{object}	model.StatusResponse
//	@Failure		400		{object}	model.ErrorResponse	"Missing code parameter"
//	@Failure		404		{object}	model.ErrorResponse	"Activation code not found"
//	@Router			/subscription-status [get]
func Status(svc service.OTTServicer) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid_request", Message: "query parameter 'code' is required"})
			return
		}

		resp, err := svc.GetStatus(c.Request.Context(), code)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrNotFound):
				c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "not_found", Message: err.Error()})
			default:
				c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: "internal_error", Message: err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
