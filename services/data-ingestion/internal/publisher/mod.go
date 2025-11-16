package publisher

import (
	"context"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog"
)

type publisherService struct {
	ctx    context.Context
	logger *zerolog.Logger
	wg     *sync.WaitGroup

	amqpConn *amqp.Connection
	amqpCh   *amqp.Channel

	exchangeName string

	msgChan       <-chan []byte
	maxWorkersNum int
}

type PublisherService interface {
	Stop()
}

func NewPublisherService(
	appCtx context.Context,
	logger *zerolog.Logger,
	amqpUrl string,
	exchangeName string,
	msgChan chan []byte) (PublisherService, error) {
	var amqpConnection *amqp.Connection
	if conn, err := amqp.Dial(amqpUrl); err != nil {
		return nil, err
	} else {
		amqpConnection = conn
	}

	var amqpChannel *amqp.Channel
	if ch, err := amqpConnection.Channel(); err != nil {
		amqpConnection.Close()
		return nil, err
	} else {
		amqpChannel = ch
	}

	result := new(publisherService)

	*result = publisherService{
		ctx:    appCtx,
		logger: logger,
		wg:     new(sync.WaitGroup),

		amqpCh:       amqpChannel,
		exchangeName: exchangeName,

		msgChan:       msgChan,
		maxWorkersNum: 5,
	}

	result.start()

	return result, nil
}

func (ps *publisherService) start() {
	ps.wg.Add(ps.maxWorkersNum)
	for i := 0; i < ps.maxWorkersNum; i++ {
		go ps.msgProcessor()
	}
}

func (ps *publisherService) Stop() {
	ps.amqpCh.Close()
	ps.amqpConn.Close()
}

func (ps *publisherService) msgProcessor() {
	defer ps.wg.Done()

	for msg := range ps.msgChan {
		ctxProcess, cancel := context.WithTimeout(ps.ctx, 5*time.Second)

		err := ps.amqpCh.PublishWithContext(
			ctxProcess,
			ps.exchangeName,
			"",
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body:        msg,
			},
		)
		cancel()

		if err != nil {
			ps.logger.Error().Err(err).Msgf("failed to publish message [%s]", string(msg))
			continue
		}

		ps.logger.Info().Msgf("successfully sent message [%s] to exchange [%s]", string(msg), ps.exchangeName)
	}
}
