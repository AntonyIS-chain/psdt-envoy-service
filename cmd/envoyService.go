package cmd

import (
	"log"

	"github.com/AntonyIS-chain/psdt-envoy-service/config"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/app/handlers"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/db"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/kafka"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/adapters/logging"
	"github.com/AntonyIS-chain/psdt-envoy-service/internal/core/services"
)

func RunService() {

	conf, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	logrusLogger := logging.NewLogrusLogger()
	kafkaLogger := logging.NewKafkaLogger("localhost:9092", "logs-topic")

	logger := logging.NewCompositeLogger(logrusLogger, kafkaLogger)

	logger.Info("Service started", map[string]interface{}{
		"mdule": "main",
	})

	producer := kafka.NewKafkaProducer([]string{"localhost:9092"}, "envoy.events")

	// Initialize DB client
	dbClient, err := db.NewDBClient(conf)
	if err != nil {
		log.Fatalf("Failed to initialize DB client: %v", err)
	}

	// Repos
	appRepo := db.NewAppRepository(dbClient.DB)

	// // Services
	appSvc := services.NewAppService(appRepo, producer, logger)

	handlers.InitGinRoutes(appSvc, conf)

}
