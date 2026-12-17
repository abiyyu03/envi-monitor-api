package sensor

import (
	"context"
	"encoding/json"

	mqttEntity "go-projects/envi-monitor/internal/adapter/inbound/mqtt/entity"
	"go-projects/envi-monitor/pkg/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func (s *Subscriber) SubSensorData() {
	token := s.client.Subscribe("sensor/data", 1, func(_ mqtt.Client, msg mqtt.Message) {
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
	token.Wait()
	if token.Error() != nil {
		logger.Fatal("failed to subscribe", "topic", "sensor/data", "error", token.Error())
	}
	logger.Info("subscribed", "topic", "sensor/data")
}
