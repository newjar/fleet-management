package service

import (
	"context"
	"fleet-management/services/api/internal"
	"fleet-management/services/api/internal/model"
	"io"

	"github.com/rs/zerolog"
)

type Service interface {
	io.Closer
	GetLastVehicleLocation(vehicleId string) (*model.VehicleLocation, error)
	GetVehicleHistory(vehicleId string, start, end int64) ([]*model.VehicleLocation, error)
}

type service struct {
	logger *zerolog.Logger
	cancel context.CancelFunc

	vehicle internal.VehicleService
}

func NewService(appCtx context.Context,
	logger *zerolog.Logger,
	dbDsn string) (Service, error) {
	ctx, cancel := context.WithCancel(appCtx)
	var vehicle internal.VehicleService
	if v, err := internal.NewVehicleService(
		ctx,
		logger,
		dbDsn,
	); err != nil {
		cancel()
		return nil, err
	} else {
		vehicle = v
	}

	result := &service{
		logger:  logger,
		cancel:  cancel,
		vehicle: vehicle,
	}
	return result, nil
}

func (s *service) Close() error {
	s.cancel()
	s.vehicle.Close()
	return nil
}

func (s *service) GetLastVehicleLocation(vehicleId string) (*model.VehicleLocation, error) {
	return s.vehicle.Get(vehicleId)
}

func (s *service) GetVehicleHistory(vehicleId string, start, end int64) ([]*model.VehicleLocation, error) {
	return s.vehicle.GetHistory(vehicleId, start, end)
}
