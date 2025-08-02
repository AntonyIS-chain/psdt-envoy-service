package ports

import (
	"context"

	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/domain"
)

type AppRepository interface {
	CreateApp(ctx context.Context, app *domain.App) (string, error)
	UpdateApp(ctx context.Context, id string, app *domain.App) error
	GetAppByID(ctx context.Context, id string) (*domain.App, error)
	ListApps(ctx context.Context) ([]*domain.App, error)
	DeleteApp(ctx context.Context, id string) error

	// App ownership
	ListAppsByOwner(ctx context.Context, ownerID string) ([]*domain.App, error)

	// Subscription management
	SubscribeToAPI(ctx context.Context, appID string, apiID string) error
	UnsubscribeFromAPI(ctx context.Context, appID string, apiID string) error
	ListSubscribedAPIs(ctx context.Context, appID string) ([]string, error)
}

type LoggingService interface {
	Info(message string, fields map[string]interface{})
	Error(message string, fields map[string]interface{})
	Debug(message string, fields map[string]interface{})
	Warn(message string, fields map[string]interface{})
}
