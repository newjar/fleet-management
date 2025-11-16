package main

import (
	"context"
	"fleet-management/services/api/service"
	"fmt"
	"os"
	"strconv"
	"time"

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
		PORT   int
		DB_DSN string
	)

	if k, ok := os.LookupEnv("PORT"); ok {
		if v, err := strconv.Atoi(k); err == nil {
			PORT = v
		} else {
			PORT = 8081
		}
	} else {
		PORT = 8081
	}
	if k, ok := os.LookupEnv("DB_DSN"); ok {
		DB_DSN = k
	} else {
		DB_DSN = "postgres://admin:password@localhost:5432/fleet_management"
	}

	logger := buildLogger()

	var svc service.Service
	if s, err := service.NewService(appCtx, logger, DB_DSN); err != nil {
		logger.Error().Err(err).Msg("failed to initializin services")
		cancel()
		os.Exit(1)
	} else {
		svc = s
	}

	defer svc.Close()

	router := configureRouter(svc, logger)
	if err := router.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		logger.Error().Err(err).Msg("failed to run the app")
		cancel()
		svc.Close()
		os.Exit(1)
	}
}
