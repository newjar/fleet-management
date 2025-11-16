package main

import (
	//mqtt "github.com/eclipse/paho.mqtt.golang"

	"fleet-management/mock/internal/mqtt"
	"fmt"
	"log/slog"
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
	app := fiber.New()

	var (
		PORT int
		MQTT_URL,
		MQTT_CLIENT_ID,
		MQTT_TOPIC string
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
	if k, ok := os.LookupEnv("MQTT_URL"); ok {
		MQTT_URL = k
	} else {
		MQTT_URL = "tcp://localhost:1883"
	}
	if k, ok := os.LookupEnv("MQTT_CLIENT_ID"); ok {
		MQTT_CLIENT_ID = k
	} else {
		MQTT_CLIENT_ID = "fleet_management_publisher"
	}
	if k, ok := os.LookupEnv("MQTT_TOPIC"); ok {
		MQTT_TOPIC = k
	} else {
		MQTT_TOPIC = "/fleet/vehicle/"
	}

	var mqttSvc mqtt.MQTTService
	if svc, err := mqtt.NewMQTTService(
		buildLogger(),
		MQTT_URL,
		MQTT_CLIENT_ID,
		MQTT_TOPIC,
	); err != nil {
		slog.Error(`caught error while initializing mqtt service`, `error`, err)
		os.Exit(1)
	} else {
		mqttSvc = svc
	}

	defer mqttSvc.Stop()

	if err := app.Listen(fmt.Sprintf(":%d", PORT)); err != nil {
		slog.Error("failed to run the app", "error", err)
		os.Exit(1)
	}
}
