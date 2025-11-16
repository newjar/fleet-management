package subscription

import (
	"context"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog"
)

type RabbitMessageHandler func(msg amqp.Delivery)

type subscriptionService struct {
	ctx    context.Context
	logger *zerolog.Logger
	cancel context.CancelFunc
	wg     *sync.WaitGroup

	amqpConn  *amqp.Connection
	amqpCh    *amqp.Channel
	queueName string
}

type SubscriptionService interface {
	Stop() error
}

func NewSubscriptionService(
	appCtx context.Context,
	logger *zerolog.Logger,
	amqpUrl, queueName string,
) (SubscriptionService, error) {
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

	result := &subscriptionService{
		ctx:    ctx,
		logger: logger,
		cancel: cancel,
		wg:     new(sync.WaitGroup),

		amqpConn:  amqpConnection,
		amqpCh:    amqpChannel,
		queueName: queueName,
	}

	result.start()

	return result, nil
}

func (rs *subscriptionService) start() {
	maxWorkersNum := 5
	rs.wg.Add(maxWorkersNum)

	for i := 0; i < maxWorkersNum; i++ {
		rs.logger.Info().Msgf("starting worker num [%d]", i+1)
		go rs.pullMessages(fmt.Sprintf("worker-%d", i+1), rs.onReceive())
	}
}

func (rs *subscriptionService) Stop() error {
	rs.cancel()
	rs.wg.Wait()
	rs.amqpCh.Close()
	rs.amqpConn.Close()
	return nil
}

func (rs *subscriptionService) pullMessages(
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

func (rs *subscriptionService) onReceive() RabbitMessageHandler {
	return func(msg amqp.Delivery) {
		if err := msg.Ack(false); err != nil {
			rs.logger.Warn().Err(err).Msg("failed to ack message")
		}

		rs.logger.Info().
			Str("vehicle_data", string(msg.Body)).
			Msg("getting event geofence_entry")
	}
}
