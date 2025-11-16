package reader

import (
	"context"
	"encoding/json"
	"fleet-management/services/storage/internal/model"
	"fmt"
	"sync"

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

	msgChan chan<- *model.VehicleLocation
}

type ReaderService interface {
	Stop() error
}

func NewReaderService(
	appCtx context.Context,
	logger *zerolog.Logger,
	amqpUrl, queueName string,
	msgChan chan *model.VehicleLocation,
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

	result := &readerService{
		ctx:    ctx,
		logger: logger,
		cancel: cancel,
		wg:     new(sync.WaitGroup),

		amqpConn:  amqpConnection,
		amqpCh:    amqpChannel,
		queueName: queueName,
		msgChan:   msgChan,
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

		rs.logger.Info().Msgf("received valid message data [%s] from queue [%s]", string(msg.Body), rs.queueName)

		rs.msgChan <- data
	}
}
