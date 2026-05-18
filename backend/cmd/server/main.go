// @title			INDICO OTT Integration Service
// @version			1.0
// @description		Backend service for managing OTT provider subscriptions and activations. Handles the subscribe → activation-link → activate flow for NETPLAY and future providers.
// @host			localhost:8080
// @BasePath		/api
package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/indico/ott-integration-service/internal/handler"
	"github.com/indico/ott-integration-service/internal/provider"
	"github.com/indico/ott-integration-service/internal/provider/netplay"
	"github.com/indico/ott-integration-service/internal/service"
	"github.com/indico/ott-integration-service/internal/store"
	"github.com/joho/godotenv"

	_ "github.com/indico/ott-integration-service/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	// Load .env if present; silently ignored if the file doesn't exist.
	_ = godotenv.Load()

	netplayBaseURL := os.Getenv("NETPLAY_BASE_URL")
	if netplayBaseURL == "" {
		log.Fatal("NETPLAY_BASE_URL environment variable is required")
	}
	frontendURL := getEnv("FRONTEND_URL", "http://localhost:5173")
	port := getEnv("PORT", "8080")

	registry := provider.NewRegistry()
	registry.Register(netplay.New(netplayBaseURL))

	st := store.New()
	svc := service.New(registry, st, frontendURL)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{frontendURL},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	{
		api.POST("/subscribe", handler.Subscribe(svc))
		api.POST("/activate", handler.Activate(svc))
		api.GET("/subscription-status", handler.Status(svc))
		api.GET("/providers", handler.Providers(svc))
	}

	log.Printf("server starting on :%s (frontend: %s, docs: http://localhost:%s/swagger/index.html)", port, frontendURL, port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
