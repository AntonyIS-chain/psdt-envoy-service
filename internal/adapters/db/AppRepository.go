package db

import (
	"context"
	"fmt"

	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/domain"
	"gorm.io/gorm"
)

type AppRepositoryImpl struct {
	db *gorm.DB
}

func NewAppRepository(db *gorm.DB) *AppRepositoryImpl {
	return &AppRepositoryImpl{db: db}
}

// Create a new app
func (r *AppRepositoryImpl) CreateApp(ctx context.Context, app *domain.App) (string, error) {
	if err := r.db.WithContext(ctx).Create(app).Error; err != nil {
		return "", fmt.Errorf("failed to create app: %w", err)
	}
	return app.ID, nil
}

// Update an existing app by ID
func (r *AppRepositoryImpl) UpdateApp(ctx context.Context, id string, app *domain.App) error {
	result := r.db.WithContext(ctx).Model(&domain.App{}).Where("id = ?", id).Updates(app)
	if result.Error != nil {
		return fmt.Errorf("failed to update app: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get an app by ID
func (r *AppRepositoryImpl) GetAppByID(ctx context.Context, id string) (*domain.App, error) {
	var app domain.App
	if err := r.db.WithContext(ctx).First(&app, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch app by ID: %w", err)
	}
	return &app, nil
}

// List all apps
func (r *AppRepositoryImpl) ListApps(ctx context.Context) ([]*domain.App, error) {
	var apps []*domain.App
	if err := r.db.WithContext(ctx).Find(&apps).Error; err != nil {
		return nil, fmt.Errorf("failed to list apps: %w", err)
	}
	return apps, nil
}

// Delete app by ID
func (r *AppRepositoryImpl) DeleteApp(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.App{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete app: %w", err)
	}
	return nil
}

// List apps by owner (developer)
func (r *AppRepositoryImpl) ListAppsByOwner(ctx context.Context, ownerID string) ([]*domain.App, error) {
	fmt.Println("ownerID", ownerID)
	var apps []*domain.App
	if err := r.db.WithContext(ctx).Where("owner_id = ?", ownerID).Find(&apps).Error; err != nil {
		return nil, fmt.Errorf("failed to list apps by owner: %w", err)
	}
	return apps, nil
}

// Subscribe an app to an API
func (r *AppRepositoryImpl) SubscribeToAPI(ctx context.Context, appID string, apiID string) error {
	subscription := domain.AppAPISubscription{
		AppID: appID,
		APIID: apiID,
	}
	if err := r.db.WithContext(ctx).Create(&subscription).Error; err != nil {
		return fmt.Errorf("failed to subscribe to API: %w", err)
	}
	return nil
}

// Unsubscribe an app from an API
func (r *AppRepositoryImpl) UnsubscribeFromAPI(ctx context.Context, appID string, apiID string) error {
	if err := r.db.WithContext(ctx).Where("app_id = ? AND api_id = ?", appID, apiID).
		Delete(&domain.AppAPISubscription{}).Error; err != nil {
		return fmt.Errorf("failed to unsubscribe from API: %w", err)
	}
	return nil
}

// List API IDs an app is subscribed to
func (r *AppRepositoryImpl) ListSubscribedAPIs(ctx context.Context, appID string) ([]string, error) {
	var subscriptions []domain.AppAPISubscription
	if err := r.db.WithContext(ctx).Where("app_id = ?", appID).Find(&subscriptions).Error; err != nil {
		return nil, fmt.Errorf("failed to list subscribed APIs: %w", err)
	}

	apiIDs := make([]string, len(subscriptions))
	for i, sub := range subscriptions {
		apiIDs[i] = sub.APIID
	}
	return apiIDs, nil
}
