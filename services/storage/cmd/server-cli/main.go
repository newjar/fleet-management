package main

import (
	"context"
	"fleet-management/services/storage/internal/model"
	"fleet-management/services/storage/internal/reader"
	"fleet-management/services/storage/internal/writer"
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
		DB_DSN,
		DB_VEHICLE_LOCATIONS_TABLE string
		AMQP_URL,
		AMQP_STORAGE_QUEUE string
	)

	if k, ok := os.LookupEnv("PORT"); ok {
		if v, err := strconv.Atoi(k); err == nil {
			PORT = v
		} else {
			PORT = 8083
		}
	} else {
		PORT = 8083
	}
	if k, ok := os.LookupEnv("DB_DSN"); ok {
		DB_DSN = k
	} else {
		DB_DSN = "postgres://admin:password@localhost:5432/fleet_management"
	}
	if k, ok := os.LookupEnv("DB_VEHICLE_LOCATIONS_TABLE"); ok {
		DB_VEHICLE_LOCATIONS_TABLE = k
	} else {
		DB_VEHICLE_LOCATIONS_TABLE = "vehicle_locations"
	}
	if k, ok := os.LookupEnv("AMQP_URL"); ok {
		AMQP_URL = k
	} else {
		AMQP_URL = "amqp://admin:password@localhost:5672/vehicle_locations"
	}
	if k, ok := os.LookupEnv("AMQP_STORAGE_QUEUE"); ok {
		AMQP_STORAGE_QUEUE = k
	} else {
		AMQP_STORAGE_QUEUE = "q.storage"
	}

	app := fiber.New()

	buffMsgChan := make(chan *model.VehicleLocation, 4096)

	logger := buildLogger()

	var writerSvc writer.WriterService
	if svc, err := writer.NewWriteraService(
		appCtx,
		logger,
		DB_DSN,
		DB_VEHICLE_LOCATIONS_TABLE,
		buffMsgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing writer service")
		cancel()
		os.Exit(1)
	} else {
		writerSvc = svc
	}
	defer writerSvc.Stop()

	var readerSvc reader.ReaderService
	if svc, err := reader.NewReaderService(
		appCtx,
		logger,
		AMQP_URL,
		AMQP_STORAGE_QUEUE,
		buffMsgChan,
	); err != nil {
		logger.Error().Err(err).Msg("caught error while initializing reader service")
		cancel()
		writerSvc.Stop()
		os.Exit(1)
	} else {
		readerSvc = svc
	}
	defer readerSvc.Stop()

	if err := app.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		logger.Error().Err(err).Msg("failed to run the app")
		os.Exit(1)
	}
}
