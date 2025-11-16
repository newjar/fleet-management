package mqtt

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/rs/zerolog"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/ewkbhex"
)

type mqttService struct {
	logger *zerolog.Logger

	mqttClient mqtt.Client
	mqttToken  mqtt.Token
	topic      string

	mockedData []VehicleLocation
}

type VehicleLocation struct {
	VehicleID   string  `json:"vehicle_id"`
	Longitude   float64 `json:"longitude"`
	Latitude    float64 `json:"latitude"`
	Timestamp   int64   `json:"timestamp"`
	EwkbHexGeom *string `json:"ewkb_hex_geom"`
}

type MQTTService interface {
	PublishMessage(msg *VehicleLocation)
	Stop()
}

func NewMQTTService(
	logger *zerolog.Logger,
	address, clientId, topic string) (MQTTService, error) {

	result := new(mqttService)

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

	var mockedData []VehicleLocation
	if v, err := os.ReadFile("./vehicle_coordinates.json"); err != nil {
		return nil, err
	} else {
		if err := json.Unmarshal(v, &mockedData); err != nil {
			return nil, err
		}
	}

	*result = mqttService{
		logger: logger,

		mqttClient: client,
		mqttToken:  mqttToken,
		topic:      topic,

		mockedData: mockedData,
	}

	go result.run()

	return result, nil
}
func (m *mqttService) run() {
	for _, v := range m.mockedData {
		message := new(VehicleLocation)

		message.VehicleID = v.VehicleID
		message.Longitude = v.Longitude
		message.Latitude = v.Latitude
		message.Timestamp = time.Now().Unix()

		geom := geom.NewPoint(geom.XY).
			MustSetCoords([]float64{message.Longitude, message.Latitude}).
			SetSRID(4326)

		if b, err := ewkbhex.Encode(geom, ewkbhex.NDR); err != nil {
			m.logger.Error().Err(err).
				Float64("lon", message.Longitude).
				Float64("lat", message.Latitude).
				Msg("error while create ewkbhex geom")
		} else {
			ewkbhexGeom := new(string)
			*ewkbhexGeom = b
			message.EwkbHexGeom = ewkbhexGeom
		}

		m.PublishMessage(message)

		time.Sleep(2 * time.Second)
	}
}

func (m *mqttService) PublishMessage(message *VehicleLocation) {
	msgByte, _ := json.Marshal(message)
	topic := fmt.Sprintf("%s/%s/location", m.topic, message.VehicleID)
	if token := m.mqttClient.Publish(topic, 0, false, msgByte); token.Wait() && token.Error() != nil {
		m.logger.Error().Err(token.Error()).Msg("caught error while publish message")
		return
	}
	m.logger.Info().Msgf("message published successfully into topic [%s]", topic)
}

func (m *mqttService) Stop() {
	m.mqttToken.Wait()
	m.mqttClient.Disconnect(10)
}
