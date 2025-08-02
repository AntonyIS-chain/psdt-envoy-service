package controllers

import (
	"net/http"

	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type AppController struct {
	service ports.AppRepository
}

func NewAppController(service ports.AppRepository) *AppController {
	return &AppController{service: service}
}

// GET /apps/:id
func (ac *AppController) GetAppByID(ctx *gin.Context) {
	id := ctx.Param("id")
	app, err := ac.service.GetAppByID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, app)
}

// GET /apps
func (ac *AppController) ListApps(ctx *gin.Context) {
	apps, err := ac.service.ListApps(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, apps)
}

// POST /apps
func (ac *AppController) CreateApp(ctx *gin.Context) {
	var app domain.App
	if err := ctx.ShouldBindJSON(&app); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := ac.service.CreateApp(ctx, &app)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}

// PUT /apps/:id
func (ac *AppController) UpdateApp(ctx *gin.Context) {
	id := ctx.Param("id")
	var updates domain.App
	if err := ctx.ShouldBindJSON(&updates); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ac.service.UpdateApp(ctx, id, &updates); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.Status(http.StatusOK)
}

// DELETE /apps/:id
func (ac *AppController) DeleteApp(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := ac.service.DeleteApp(ctx, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.Status(http.StatusNoContent)
}

// GET /apps/owner/:ownerID
func (ac *AppController) ListAppsByOwner(ctx *gin.Context) {
	ownerID := ctx.Param("owner_id")
	apps, err := ac.service.ListAppsByOwner(ctx, ownerID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, apps)
}

// POST /apps/:appID/subscribe/:apiID
func (ac *AppController) SubscribeToAPI(ctx *gin.Context) {
	appID := ctx.Param("id")
	apiID := ctx.Param("api_id")

	if err := ac.service.SubscribeToAPI(ctx, appID, apiID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.Status(http.StatusOK)
}

// DELETE /apps/:appID/unsubscribe/:apiID
func (ac *AppController) UnsubscribeFromAPI(ctx *gin.Context) {
	appID := ctx.Param("id")
	apiID := ctx.Param("api_id")
	if err := ac.service.UnsubscribeFromAPI(ctx, appID, apiID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.Status(http.StatusOK)
}

// GET /apps/:appID/subscriptions
func (ac *AppController) ListSubscribedAPIs(ctx *gin.Context) {
	appID := ctx.Param("id")
	apis, err := ac.service.ListSubscribedAPIs(ctx, appID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, apis)
}
