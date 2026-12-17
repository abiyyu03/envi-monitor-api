package pkg

import (
	"fmt"
	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/pkg/logger"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTT struct {
	mqtt.Client
	Config config.MQTTConfig
}

func InitMQTT(cfg config.MQTTConfig) (mqtt.Client, error) {
	host := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	mqttOpts := mqtt.NewClientOptions().
		AddBroker(host).
		SetClientID(cfg.ClientID).
		SetUsername(cfg.Username).
		SetPassword(cfg.Password).
		SetCleanSession(true).
		SetConnectTimeout(30 * time.Second).
		SetAutoReconnect(true).
		SetOnConnectHandler(func(_ mqtt.Client) {
			logger.Info("mqtt connected", "broker", host)
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			logger.Warn("mqtt connection lost", "broker", host, "error", err)
		})

	client := mqtt.NewClient(mqttOpts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}
	return client, nil
}

func NewMQTT(cfg config.MQTTConfig) (*MQTT, error) {
	client, err := InitMQTT(cfg)
	if err != nil {
		return nil, err
	}

	return &MQTT{
		Client: client,
		Config: cfg,
	}, nil
}
