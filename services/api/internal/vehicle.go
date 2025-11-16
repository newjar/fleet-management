package internal

import (
	"context"
	"errors"
	customerrors "fleet-management/services/api/errors"
	"fleet-management/services/api/internal/model"
	"io"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type vehicleService struct {
	ctx    context.Context
	cancel context.CancelFunc
	logger *zerolog.Logger

	db *pgxpool.Pool
}

type VehicleService interface {
	io.Closer
	Get(vehicleId string) (*model.VehicleLocation, error)
	GetHistory(vehicleId string, start, end int64) ([]*model.VehicleLocation, error)
}

func NewVehicleService(
	appCtx context.Context,
	logger *zerolog.Logger,
	dbDsn string,
) (VehicleService, error) {
	ctx, cancel := context.WithCancel(appCtx)

	// dsn := fmt.Sprintf(
	// 	"postgres://%s:%s@%s:%d/%s",
	// 	dbUser,
	// 	dbPass,
	// 	dbHost,
	// 	dbPort,
	// 	dbName,
	// )
	var config *pgxpool.Config
	if c, err := pgxpool.ParseConfig(dbDsn); err != nil {
		cancel()
		return nil, err
	} else {
		config = c
		config.MaxConns = 12
		config.MinConns = 5
		config.MaxConnLifetime = time.Hour
		config.MaxConnIdleTime = 30 * time.Minute
		config.HealthCheckPeriod = 30 * time.Second
		config.MaxConnLifetimeJitter = time.Minute
		config.ConnConfig.ConnectTimeout = 5 * time.Second
	}

	var db *pgxpool.Pool
	if pool, err := pgxpool.NewWithConfig(ctx, config); err != nil {
		cancel()
		return nil, err
	} else {
		db = pool
	}

	result := &vehicleService{
		ctx:    ctx,
		cancel: cancel,
		logger: logger,
		db:     db,
	}
	return result, nil
}

func (vs *vehicleService) Close() error {
	vs.cancel()
	vs.db.Close()
	return nil
}

func (vs *vehicleService) Get(vehicleId string) (*model.VehicleLocation, error) {
	var thisCtx context.Context
	var cancel context.CancelFunc

	thisCtx, cancel = context.WithTimeout(vs.ctx, 5*time.Second)
	defer cancel()

	if loc, err := vs.getLastVehicleLocationFromDB(thisCtx, vehicleId); err != nil {
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			vs.logger.Error().Err(err).Msg("unexpected error while getLastVehicleLocationFromDB")
		}
	} else if loc != nil {
		return loc, nil
	}

	vs.logger.Warn().Msgf("empty last location for vehicle [%s]", vehicleId)
	return nil, customerrors.ErrVehicleLocationNotFound
}

func (vs *vehicleService) GetHistory(vehicleId string, start, end int64) ([]*model.VehicleLocation, error) {
	thisCtx, cancel := context.WithTimeout(vs.ctx, 5*time.Second)
	defer cancel()

	history, err := vs.getVehicleHistoryFromDB(thisCtx, vehicleId, start, end)
	if err != nil {
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			vs.logger.Error().Err(err).Msg("unexpected error while GetHistory")
		}
		return nil, err
	}

	if len(history) == 0 {
		return nil, customerrors.ErrVehicleLocationNotFound
	}

	return history, nil
}
