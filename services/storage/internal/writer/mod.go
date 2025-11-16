package writer

import (
	"context"
	"fleet-management/services/storage/internal/model"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type writerService struct {
	ctx    context.Context
	cancel context.CancelFunc
	logger *zerolog.Logger

	wg *sync.WaitGroup

	db                    *pgxpool.Pool
	vehicleLocationsQuery *preparedQuery

	msgChan <-chan *model.VehicleLocation
}

type WriterService interface {
	Stop() error
}

func NewWriteraService(
	appCtx context.Context,
	logger *zerolog.Logger,
	dbDsn string,
	vehicleLocationsTableName string,
	msgChan chan *model.VehicleLocation,
) (WriterService, error) {
	ctx, cancel := context.WithCancel(appCtx)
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

	q := fmt.Sprintf(`
		INSERT INTO %s (
			vehicle_id,
			latitude,
			longitude,
			timestamp
		) VALUES ($1, $2, $3, $4)
	`, vehicleLocationsTableName)

	var vehicleLocationsQuery *preparedQuery
	if pq, err := newPreparedQuery(db, `insertVehicleLocations`, q); err != nil {
		cancel()
		return nil, err
	} else {
		vehicleLocationsQuery = pq
	}

	result := new(writerService)
	result = &writerService{
		ctx:    ctx,
		cancel: cancel,
		logger: logger,
		wg:     new(sync.WaitGroup),

		db:                    db,
		vehicleLocationsQuery: vehicleLocationsQuery,

		msgChan: msgChan,
	}

	result.start()

	return result, nil
}

func (ws *writerService) start() {
	maxWorkersNum := 5
	ws.wg.Add(maxWorkersNum)

	for i := 0; i < maxWorkersNum; i++ {
		ws.logger.Info().Msgf("starting worker num [%d]", i+1)
		go ws.processMessage(fmt.Sprintf("worker-%d", i+1))
	}
}

func (ws *writerService) processMessage(tag string) {
	defer ws.wg.Done()

	for msg := range ws.msgChan {
		if msg == nil {
			return
		}
		ws.logger.Info().Msgf("[%s] processing insert data with vehicle_id [%s] and timestamp [%d] into db", tag, msg.VehicleID, msg.Timestamp)
		if err := ws.insertVehicleLocations(msg); err != nil {
			ws.logger.Error().Err(err).Msgf("[%s] failed insert data with vehicle_id [%s] and timestamp [%d] into db", tag, msg.VehicleID, msg.Timestamp)
		} else {
			ws.logger.Info().Msgf("[%s] successfully insert data with vehicle_id [%s] and timestamp [%d] into db", tag, msg.VehicleID, msg.Timestamp)
		}
	}
}

func (ws *writerService) Stop() error {
	ws.cancel()
	return nil
}

func (ws *writerService) insertVehicleLocations(data *model.VehicleLocation) error {
	ctxProcess, cancel := context.WithTimeout(ws.ctx, 10*time.Second)
	defer cancel()
	return ws.vehicleLocationsQuery.Bind(
		data.VehicleID,
		data.Latitude,
		data.Longitude,
		data.Timestamp,
	).Exec(ctxProcess)
}
