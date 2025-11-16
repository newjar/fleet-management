package main

import (
	"context"
	"fleet-management/services/notification/internal/subscription"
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
		PORT             int
		AMQP_URL         string
		AMQP_ALERT_QUEUE string
	)

	if k, ok := os.LookupEnv("PORT"); ok {
		if v, err := strconv.Atoi(k); err == nil {
			PORT = v
		} else {
			PORT = 8085
		}
	} else {
		PORT = 8085
	}
	if k, ok := os.LookupEnv("AMQP_URL"); ok {
		AMQP_URL = k
	} else {
		AMQP_URL = "amqp://admin:password@localhost:5672/"
	}
	if k, ok := os.LookupEnv("AMQP_ALERT_QUEUE"); ok {
		AMQP_ALERT_QUEUE = k
	} else {
		AMQP_ALERT_QUEUE = "geofence_alerts"
	}

	app := fiber.New()

	logger := buildLogger()

	var readerSvc subscription.SubscriptionService
	if svc, err := subscription.NewSubscriptionService(
		appCtx,
		logger,
		AMQP_URL,
		AMQP_ALERT_QUEUE,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing reader service")
		cancel()
		os.Exit(1)
	} else {
		readerSvc = svc
	}
	defer readerSvc.Stop()

	if err := app.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		logger.Error().Err(err).Msg("failed to run the app")
		cancel()
		readerSvc.Stop()
		os.Exit(1)
	}
}
