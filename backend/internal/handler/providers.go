package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/service"
)

// Providers godoc
//
//	@Summary		List registered providers
//	@Description	Returns all OTT providers currently registered in the service.
//	@Tags			providers
//	@Produce		json
//	@Success		200	{array}	model.ProviderInfo
//	@Router			/providers [get]
func Providers(svc service.OTTServicer) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, svc.ListProviders())
	}
}
