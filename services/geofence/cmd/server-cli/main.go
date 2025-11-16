package main

import (
	"context"
	"fleet-management/services/geofence/internal/publisher"
	"fleet-management/services/geofence/internal/reader"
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
		AMQP_URL,
		AMQP_GEOFENCE_QUEUE,
		AMQP_ALERT_EXCHANGE string
		DB_DSN string
	)

	if k, ok := os.LookupEnv("PORT"); ok {
		if v, err := strconv.Atoi(k); err == nil {
			PORT = v
		} else {
			PORT = 8084
		}
	} else {
		PORT = 8084
	}
	if k, ok := os.LookupEnv("AMQP_URL"); ok {
		AMQP_URL = k
	} else {
		AMQP_URL = "amqp://admin:password@localhost:5672/"
	}
	if k, ok := os.LookupEnv("AMQP_GEOFENCE_QUEUE"); ok {
		AMQP_GEOFENCE_QUEUE = k
	} else {
		AMQP_GEOFENCE_QUEUE = "q.geofence"
	}
	if k, ok := os.LookupEnv("AMQP_ALERT_EXCHANGE"); ok {
		AMQP_ALERT_EXCHANGE = k
	} else {
		AMQP_ALERT_EXCHANGE = "fleet.events"
	}
	if k, ok := os.LookupEnv("DB_DSN"); ok {
		DB_DSN = k
	} else {
		DB_DSN = "postgres://admin:password@localhost:5432/fleet_management"
	}

	app := fiber.New()

	buffMsgChan := make(chan []byte, 4096)

	logger := buildLogger()

	var readerSvc reader.ReaderService
	if svc, err := reader.NewReaderService(
		appCtx,
		logger,
		AMQP_URL,
		AMQP_GEOFENCE_QUEUE,
		DB_DSN,
		buffMsgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing reader service")
		cancel()
		os.Exit(1)
	} else {
		readerSvc = svc
	}
	defer readerSvc.Stop()

	var pubsSvc publisher.PublisherService
	if svc, err := publisher.NewPublisherService(
		appCtx,
		logger,
		AMQP_URL,
		AMQP_ALERT_EXCHANGE,
		buffMsgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing publisher service")
		cancel()
		readerSvc.Stop()
		os.Exit(1)
	} else {
		pubsSvc = svc
	}
	defer pubsSvc.Stop()

	if err := app.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		logger.Error().Err(err).Msg("failed to run the app")
		cancel()
		readerSvc.Stop()
		pubsSvc.Stop()
		os.Exit(1)
	}
}
