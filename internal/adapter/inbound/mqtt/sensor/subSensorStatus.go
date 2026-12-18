package sensor

import (
	"context"
	"strings"

	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// sensorStatusTopic carries "online" or "offline" as plain text. The device
// sets "offline" as its Last Will, so the broker publishes it as soon as the
// device's connection drops (e.g. power loss), and publishes "online" itself
// after connecting. Both should be retained.
const sensorStatusTopic = "sensor/status"

func (s *Subscriber) SubSensorStatus() {
	err := s.client.Subscribe(sensorStatusTopic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		state := strings.ToLower(strings.TrimSpace(string(msg.Payload())))

		ctx := context.Background()
		req := sensorEntity.UpdateConnectionRequest{State: state}
		if err := s.service.Sensor.UpdateConnection(ctx, req); err != nil {
			logger.Warn("failed to update sensor connection", "topic", msg.Topic(), "payload", state, "error", err)
			return
		}
		logger.Info("sensor connection changed", "state", state, "retained", msg.Retained())
	})
	if err != nil {
		logger.Fatal("failed to subscribe", "topic", sensorStatusTopic, "error", err)
	}
	logger.Info("subscribed", "topic", sensorStatusTopic)
}
