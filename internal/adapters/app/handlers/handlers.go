package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/AntonyIS-chain/psdt-envoy-service/config"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/app/controllers"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/ports"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitGinRoutes(
	appSvc ports.AppRepository,
	config *config.Config,
) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// --- CORS ---
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// --- Controllers ---
	appController := controllers.NewAppController(appSvc)

	// --- Root Routes ---
	router.GET("/v1/api/apps/home", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Welcome to PSDT Envoy Service",
		})
	})

	router.GET("/v1/api/apps/health-check", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Health Check OK",
		})
	})

	// --- App Routes ---
	appRoutes := router.Group("/v1/api/apps")
	{
		appRoutes.POST("/", appController.CreateApp)
		appRoutes.GET("/", appController.ListApps)
		appRoutes.GET("/:id", appController.GetAppByID)
		appRoutes.PUT("/:id", appController.UpdateApp)
		appRoutes.DELETE("/:id", appController.DeleteApp)

		// App Ownership
		appRoutes.GET("/owner/:owner_id", appController.ListAppsByOwner)

		// Subscription Management
		appRoutes.POST("/:id/subscribe/:api_id", appController.SubscribeToAPI)
		appRoutes.POST("/:id/unsubscribe/:api_id", appController.UnsubscribeFromAPI)
		appRoutes.GET("/:id/subscriptions", appController.ListSubscribedAPIs)
	}

	// --- Start Server ---
	log.Println("🚀 PSDT Envoy Service starting on port", config.SERVER_PORT)
	router.Run(fmt.Sprintf(":%s", config.SERVER_PORT))
}
