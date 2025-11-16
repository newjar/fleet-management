package main

import (
	"errors"
	"fleet-management/services/api/service"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"

	customerrors "fleet-management/services/api/errors"
)

func configureRouter(service service.Service, logger *zerolog.Logger) *fiber.App {
	router := fiber.New(fiber.Config{
		JSONEncoder: sonic.Marshal,
	})

	router.Get("/vehicles/:vehicle_id/location", GetLastVehicleLocation(service, logger))
	router.Get("/vehicles/:vehicle_id/history", GetLastVehicleHistory(service, logger))

	return router
}

func GetLastVehicleLocation(service service.Service, logger *zerolog.Logger) func(ctx *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		vehicleID := c.Params("vehicle_id")
		if vehicleID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "vehicle_id is required",
			})
		}

		logger.Info().Str("vehicle_id", vehicleID).Msg("getting last vehicle location")

		location, err := service.GetLastVehicleLocation(vehicleID)
		if err != nil && errors.Is(err, customerrors.ErrVehicleLocationNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":      "vehicle location not found",
				"vehicle_id": vehicleID,
			})
		} else if err != nil {
			logger.Error().
				Err(err).
				Str("vehicle_id", vehicleID).
				Msg("failed to get last vehicle location")

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to get last vehicle location",
			})
		}

		return c.Status(fiber.StatusOK).JSON(location)
	}
}

func GetLastVehicleHistory(service service.Service, logger *zerolog.Logger) func(ctx *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		vehicleID := c.Params("vehicle_id")
		if vehicleID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "vehicle_id is required",
			})
		}

		start := c.QueryInt("start")
		if start <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid or missing start timestamp",
			})
		}

		end := c.QueryInt("end")
		if end <= 0 || end < start {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid or missing end timestamp",
			})
		}

		history, err := service.GetVehicleHistory(vehicleID, int64(start), int64(end))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":      "vehicle history not found",
				"vehicle_id": vehicleID,
			})
		}

		return c.JSON(history)
	}
}
