package sensor

import (
	"context"
	"encoding/json"

	mqttEntity "go-projects/envi-monitor/internal/adapter/inbound/mqtt/entity"
	"go-projects/envi-monitor/pkg/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const sensorDataTopic = "sensor/data"

func (s *Subscriber) SubSensorData() {
	err := s.client.Subscribe(sensorDataTopic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		var payload mqttEntity.SensorPayload
		if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
			logger.Warn("invalid sensor payload", "topic", msg.Topic(), "error", err)
			return
		}

		ctx := context.Background()
		if err := s.service.Sensor.StoreSensorData(ctx, payload.ToServiceEntity()); err != nil {
			logger.Error("failed to store sensor data", "topic", msg.Topic(), "error", err)
		}
	})
	if err != nil {
		logger.Fatal("failed to subscribe", "topic", sensorDataTopic, "error", err)
	}
	logger.Info("subscribed", "topic", sensorDataTopic)
}
