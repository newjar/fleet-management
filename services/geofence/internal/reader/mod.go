package reader

import (
	"context"
	"encoding/json"
	"fleet-management/services/geofence/internal/model"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog"
)

type RabbitMessageHandler func(msg amqp.Delivery)

type readerService struct {
	ctx    context.Context
	logger *zerolog.Logger
	cancel context.CancelFunc
	wg     *sync.WaitGroup

	amqpConn  *amqp.Connection
	amqpCh    *amqp.Channel
	queueName string

	msgChan chan<- []byte

	db *pgxpool.Pool
}

type ReaderService interface {
	Stop() error
}

func NewReaderService(
	appCtx context.Context,
	logger *zerolog.Logger,
	amqpUrl, queueName string,
	dbDsn string,
	msgChan chan []byte,
) (ReaderService, error) {
	ctx, cancel := context.WithCancel(appCtx)

	var amqpConnection *amqp.Connection
	if conn, err := amqp.Dial(amqpUrl); err != nil {
		cancel()
		return nil, err
	} else {
		amqpConnection = conn
	}

	var amqpChannel *amqp.Channel
	if ch, err := amqpConnection.Channel(); err != nil {
		cancel()
		amqpConnection.Close()
		return nil, err
	} else {
		amqpChannel = ch
	}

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

	result := &readerService{
		ctx:    ctx,
		logger: logger,
		cancel: cancel,
		wg:     new(sync.WaitGroup),

		amqpConn:  amqpConnection,
		amqpCh:    amqpChannel,
		queueName: queueName,
		msgChan:   msgChan,

		db: db,
	}

	result.start()

	return result, nil
}

func (rs *readerService) start() {
	maxWorkersNum := 5
	rs.wg.Add(maxWorkersNum)

	for i := 0; i < maxWorkersNum; i++ {
		rs.logger.Info().Msgf("starting worker num [%d]", i+1)
		go rs.pullMessages(fmt.Sprintf("worker-%d", i+1), rs.onReceive())
	}
}

func (rs *readerService) Stop() error {
	rs.cancel()
	rs.wg.Wait()
	rs.amqpCh.Close()
	rs.amqpConn.Close()
	return nil
}

func (rs *readerService) pullMessages(
	tag string,
	receiver RabbitMessageHandler) {
	defer rs.wg.Done()
	msgs, err := rs.amqpCh.ConsumeWithContext(
		rs.ctx,
		rs.queueName,
		tag,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		rs.logger.Error().Err(err).Msgf("failed to start consuming on tag [%s]", tag)
		return
	}

	for msg := range msgs {
		receiver(msg)
	}

	rs.logger.Warn().Msgf("messages channel closed, [%s] will exit", tag)
}

func (rs *readerService) onReceive() RabbitMessageHandler {
	return func(msg amqp.Delivery) {
		if err := msg.Ack(false); err != nil {
			rs.logger.Warn().Err(err).Msg("failed to ack message")
		}

		data := new(model.VehicleLocation)
		if err := json.Unmarshal(msg.Body, data); err != nil {
			rs.logger.Warn().Msgf("failed to unmarshal message data [%s]", string(msg.Body))
			return
		}

		rs.logger.Info().
			Str("vehicle_id", data.VehicleID).
			Float64("lat", data.Latitude).
			Float64("lon", data.Longitude).
			Msg("received raw message")

		var (
			query string
			args  []interface{}
		)

		if data.EwkbHexGeom != nil {
			query = `
					SELECT id, name
					FROM geofences
					WHERE ST_DWithin(
						geom::geography,
						$1::geography,
						50
					)
				`
			args = []interface{}{*data.EwkbHexGeom}
		} else {
			query = `
				SELECT id, name
				FROM geofences
				WHERE ST_DWithin(
					geom::geography,
					ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
					50
				)
			`
			args = []interface{}{data.Longitude, data.Latitude}
		}

		rows, err := rs.db.Query(rs.ctx, query, args...)
		if err != nil {
			rs.logger.Error().
				Err(err).
				Str("vehicle_id", data.VehicleID).
				Msg("error querying geofence")
			return
		}
		defer rows.Close()

		matchFound := false

		for rows.Next() {
			var geofenceID int64
			var geofenceName string

			if err := rows.Scan(&geofenceID, &geofenceName); err != nil {
				rs.logger.Error().Err(err).Msg("failed to scan geofence row")
				continue
			}

			matchFound = true

			rs.logger.Info().
				Str("vehicle_id", data.VehicleID).
				Int64("geofence_id", geofenceID).
				Str("geofence_name", geofenceName).
				Msg("vehicle entered geofence radius")

			event := model.EventVehicleLocation{
				VehicleID: data.VehicleID,
				Event:     "geofence_entry",
				Location: model.Coordinate{
					Longitude: data.Longitude,
					Latitude:  data.Latitude,
				},
				Timestamp: data.Timestamp,
			}

			eventByte, _ := json.Marshal(event)

			rs.msgChan <- eventByte
		}

		if !matchFound {
			rs.logger.Info().
				Str("vehicle_id", data.VehicleID).
				Msg("vehicle not inside any geofence")
		}
	}
}
