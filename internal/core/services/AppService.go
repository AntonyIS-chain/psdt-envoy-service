package services

import (
	"context"
	"fmt"
	"time"

	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/kafka"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/ports"
	"github.com/google/uuid"
)

type AppService struct {
	repo     ports.AppRepository
	producer *kafka.KafkaProducer
	logger   ports.LoggingService
}

func NewAppService(repo ports.AppRepository, producer *kafka.KafkaProducer, logger ports.LoggingService) *AppService {
	return &AppService{
		repo:     repo,
		producer: producer,
		logger:   logger,
	}
}

func (s *AppService) CreateApp(ctx context.Context, app *domain.App) (string, error) {
	app.ID = uuid.New().String()
	app.CreatedAt = time.Now().UTC()
	app.UpdatedAt = app.CreatedAt

	if app.CreatedBy == "" {
		return "", fmt.Errorf("missing required field: CreatedBy")
	}

	id, err := s.repo.CreateApp(ctx, app)
	if err != nil {
		s.logger.Error("failed to create App", map[string]interface{}{"error": err.Error()})
		return "", fmt.Errorf("create App: %w", err)
	}

	event := map[string]interface{}{
		"event": "AppCreated",
		"data":  app,
	}
	_ = s.producer.Publish(ctx, "psdt-app-events", event)

	s.logger.Info("App created", map[string]interface{}{
		"id":         id,
		"created_by": app.CreatedBy,
	})
	return id, nil
}

func (s *AppService) UpdateApp(ctx context.Context, id string, updates *domain.App) error {
	updates.UpdatedAt = time.Now().UTC()

	if updates.UpdatedBy == "" {
		return fmt.Errorf("missing required field: UpdatedBy")
	}

	err := s.repo.UpdateApp(ctx, id, updates)
	if err != nil {
		s.logger.Error("update App failed", map[string]interface{}{"error": err.Error(), "id": id})
		return fmt.Errorf("update App: %w", err)
	}

	event := map[string]interface{}{
		"event": "AppUpdated",
		"data": map[string]interface{}{
			"id":     id,
			"update": updates,
		},
	}
	_ = s.producer.Publish(ctx, "psdt-app-events", event)

	s.logger.Info("App updated", map[string]interface{}{
		"id":         id,
		"updated_by": updates.UpdatedBy,
	})
	return nil
}

func (s *AppService) GetAppByID(ctx context.Context, id string) (*domain.App, error) {
	app, err := s.repo.GetAppByID(ctx, id)
	if err != nil {
		s.logger.Error("get App failed", map[string]interface{}{"error": err.Error(), "id": id})
		return nil, fmt.Errorf("get App: %w", err)
	}
	return app, nil
}

func (s *AppService) ListApps(ctx context.Context) ([]*domain.App, error) {
	apps, err := s.repo.ListApps(ctx)
	if err != nil {
		s.logger.Error("list Apps failed", map[string]interface{}{"error": err.Error()})
		return nil, fmt.Errorf("list Apps: %w", err)
	}
	return apps, nil
}

func (s *AppService) DeleteApp(ctx context.Context, id string) error {
	err := s.repo.DeleteApp(ctx, id)
	if err != nil {
		s.logger.Error("delete App failed", map[string]interface{}{"error": err.Error(), "id": id})
		return fmt.Errorf("delete App: %w", err)
	}

	event := map[string]interface{}{
		"event": "AppDeleted",
		"data":  map[string]string{"id": id},
	}
	_ = s.producer.Publish(ctx, "psdt-app-events", event)

	s.logger.Info("App deleted", map[string]interface{}{
		"id": id,
	})
	return nil
}

// Ownership
func (s *AppService) ListAppsByOwner(ctx context.Context, ownerID string) ([]*domain.App, error) {
	return s.repo.ListAppsByOwner(ctx, ownerID)
}

// Subscriptions
func (s *AppService) SubscribeToAPI(ctx context.Context, appID, apiID string) error {
	err := s.repo.SubscribeToAPI(ctx, appID, apiID)
	if err != nil {
		s.logger.Error("subscribe to API failed", map[string]interface{}{"error": err.Error()})
		return fmt.Errorf("subscribe to API: %w", err)
	}

	event := map[string]interface{}{
		"event": "SubscribedToAPI",
		"data": map[string]string{
			"app_id": appID,
			"api_id": apiID,
		},
	}
	_ = s.producer.Publish(ctx, "psdt-app-events", event)

	s.logger.Info("App subscribed to API", map[string]interface{}{
		"app_id": appID,
		"api_id": apiID,
	})
	return nil
}

func (s *AppService) UnsubscribeFromAPI(ctx context.Context, appID, apiID string) error {
	err := s.repo.UnsubscribeFromAPI(ctx, appID, apiID)
	if err != nil {
		s.logger.Error("unsubscribe from API failed", map[string]interface{}{"error": err.Error()})
		return fmt.Errorf("unsubscribe from API: %w", err)
	}

	event := map[string]interface{}{
		"event": "UnsubscribedFromAPI",
		"data": map[string]string{
			"app_id": appID,
			"api_id": apiID,
		},
	}
	_ = s.producer.Publish(ctx, "psdt-app-events", event)

	s.logger.Info("App unsubscribed from API", map[string]interface{}{
		"app_id": appID,
		"api_id": apiID,
	})
	return nil
}

func (s *AppService) ListSubscribedAPIs(ctx context.Context, appID string) ([]string, error) {
	return s.repo.ListSubscribedAPIs(ctx, appID)
}
