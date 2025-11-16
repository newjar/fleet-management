package main

import (
	"context"
	"fleet-management/services/data-ingestion/internal/publisher"
	"fleet-management/services/data-ingestion/internal/subscription"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

func buildLogger() *zerolog.Logger {
	logger := new(zerolog.Logger)
	zerolog.TimeFieldFormat = time.RFC3339
	*logger = zerolog.New(os.Stdout).
		With().
		Timestamp().
		Logger().
		Level(zerolog.InfoLevel)
	return logger
}

func main() {
	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		PORT int
		MQTT_URL,
		MQTT_CLIENT_ID,
		MQTT_TOPIC string
		AMQP_URL               string
		AMQP_RAW_DATA_EXCHANGE string
	)

	if k, ok := os.LookupEnv("PORT"); ok {
		if v, err := strconv.Atoi(k); err == nil {
			PORT = v
		} else {
			PORT = 8082
		}
	} else {
		PORT = 8082
	}
	if k, ok := os.LookupEnv("MQTT_URL"); ok {
		MQTT_URL = k
	} else {
		MQTT_URL = "tcp://localhost:1883"
	}
	if k, ok := os.LookupEnv("MQTT_CLIENT_ID"); ok {
		MQTT_CLIENT_ID = k
	} else {
		MQTT_CLIENT_ID = "fleet_management_subscriber"
	}
	if k, ok := os.LookupEnv("MQTT_TOPIC"); ok {
		MQTT_TOPIC = k
	} else {
		MQTT_TOPIC = "/fleet/vehicle//+/location"
	}
	if k, ok := os.LookupEnv("AMQP_URL"); ok {
		AMQP_URL = k
	} else {
		AMQP_URL = "amqp://admin:password@localhost:5672/"
	}
	if k, ok := os.LookupEnv("AMQP_RAW_DATA_EXCHANGE"); ok {
		AMQP_RAW_DATA_EXCHANGE = k
	} else {
		AMQP_RAW_DATA_EXCHANGE = "location.raw"
	}

	app := fiber.New()

	msgChan := make(chan []byte, 2048)

	logger := buildLogger()

	var subcSvc subscription.SubscriptionService
	if svc, err := subscription.NewSubscriptionService(
		logger,
		MQTT_URL,
		MQTT_CLIENT_ID,
		MQTT_TOPIC,
		msgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing subscription service")
		cancel()
		os.Exit(1)
	} else {
		subcSvc = svc
	}

	defer subcSvc.Stop()

	var pubsSvc publisher.PublisherService
	if svc, err := publisher.NewPublisherService(
		appCtx,
		logger,
		AMQP_URL,
		AMQP_RAW_DATA_EXCHANGE,
		msgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing publisher service")
		cancel()
		subcSvc.Stop()
		os.Exit(1)
	} else {
		pubsSvc = svc
	}
	defer pubsSvc.Stop()

	if err := app.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		logger.Error().Err(err).Msg("failed to run the app")
		cancel()
		subcSvc.Stop()
		pubsSvc.Stop()
		os.Exit(1)
	}
}
