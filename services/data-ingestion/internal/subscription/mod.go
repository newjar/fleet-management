package subscription

import (
	"encoding/json"
	"fleet-management/services/data-ingestion/internal/model"
	"sync"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/rs/zerolog"
)

const (
	MAX_LAT_JABODETABEK float64 = -5.9
	MIN_LAT_JABODETABEK float64 = -6.5

	MIN_LON_JABODETABEK float64 = 106.5
	MAX_LON_JABODETABEK float64 = 107.1
)

type subscriptionService struct {
	logger *zerolog.Logger
	wg     *sync.WaitGroup

	mqttClient mqtt.Client
	mqttToken  mqtt.Token
	topic      string

	msgChan chan<- []byte
}

type SubscriptionService interface {
	Stop()
}

func NewSubscriptionService(
	logger *zerolog.Logger,
	address, clientId, topic string,
	msgChan chan []byte) (SubscriptionService, error) {

	result := new(subscriptionService)

	options := mqtt.NewClientOptions()
	options.AddBroker(address)
	options.SetClientID(clientId)
	options.SetAutoReconnect(true)

	client := mqtt.NewClient(options)
	var mqttToken mqtt.Token
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	} else {
		mqttToken = token
	}

	*result = subscriptionService{
		logger: logger,
		wg:     new(sync.WaitGroup),

		mqttClient: client,
		mqttToken:  mqttToken,
		topic:      topic,

		msgChan: msgChan,
	}

	result.start()

	return result, nil
}

func (r *subscriptionService) start() {
	maxWorkersNum := 5
	r.wg.Add(maxWorkersNum)

	for i := 0; i < maxWorkersNum; i++ {
		r.logger.Info().Msgf("starting worker num [%d]", i+1)
		go pullMessages(r.mqttClient, r.topic, r.wg, r.onReceive())
	}
}

func pullMessages(
	mqttClient mqtt.Client,
	topic string,
	wg *sync.WaitGroup,
	receiver mqtt.MessageHandler) {
	defer wg.Done()

	mqttClient.Subscribe(topic, 0, receiver).Wait()
}

func (r *subscriptionService) onReceive() mqtt.MessageHandler {
	return func(client mqtt.Client, msg mqtt.Message) {
		msg.Ack()
		data := new(model.VehicleLocation)

		if err := json.Unmarshal(msg.Payload(), data); err != nil {
			r.logger.Warn().Msgf("failed to unmarshal message data [%s]", msg.Payload())
			return
		}

		if ok := simpleValidation(data); !ok {
			r.logger.Warn().Msgf("received invalid message data [%s]", msg.Payload())
			return
		}

		r.logger.Info().Msgf("received valid message data [%s]", msg.Payload())

		r.msgChan <- msg.Payload()
	}
}

func (r *subscriptionService) Stop() {
	r.mqttToken.Wait()
	r.mqttClient.Disconnect(10)
	r.wg.Wait()
}

func simpleValidation(msg *model.VehicleLocation) bool {
	if msg.VehicleID == "" {
		return false
	}

	if msg.Latitude > MAX_LAT_JABODETABEK ||
		msg.Latitude < MIN_LAT_JABODETABEK ||
		msg.Longitude > MAX_LON_JABODETABEK ||
		msg.Longitude < MIN_LON_JABODETABEK {

		return false
	}

	if msg.Timestamp <= 0 {
		return false
	}

	return true
}
