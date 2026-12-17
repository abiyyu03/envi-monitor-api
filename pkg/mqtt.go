package pkg

import (
	"fmt"
	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/pkg/logger"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const resubscribeTimeout = 10 * time.Second

type subscription struct {
	qos     byte
	handler mqtt.MessageHandler
}

// MQTT wraps the paho client and remembers its subscriptions. The session is
// clean, so the broker drops subscriptions when the connection is lost; they
// are subscribed again on every reconnect.
type MQTT struct {
	mqtt.Client
	Config config.MQTTConfig

	mu   sync.Mutex
	subs map[string]subscription
}

func NewMQTT(cfg config.MQTTConfig) (*MQTT, error) {
	broker := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	m := &MQTT{
		Config: cfg,
		subs:   make(map[string]subscription),
	}

	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(cfg.ClientID).
		SetUsername(cfg.Username).
		SetPassword(cfg.Password).
		SetCleanSession(true).
		SetConnectTimeout(30 * time.Second).
		SetAutoReconnect(true).
		SetOnConnectHandler(func(_ mqtt.Client) {
			logger.Info("mqtt connected", "broker", broker)
			m.resubscribe()
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			logger.Warn("mqtt connection lost", "broker", broker, "error", err)
		})

	m.Client = mqtt.NewClient(opts)
	if token := m.Client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to mqtt broker: %w", token.Error())
	}

	return m, nil
}

// Subscribe subscribes to topic now and again after every reconnect.
// It replaces the embedded client's Subscribe.
func (m *MQTT) Subscribe(topic string, qos byte, handler mqtt.MessageHandler) error {
	m.mu.Lock()
	m.subs[topic] = subscription{qos: qos, handler: handler}
	m.mu.Unlock()

	token := m.Client.Subscribe(topic, qos, handler)
	token.Wait()
	return token.Error()
}

func (m *MQTT) resubscribe() {
	m.mu.Lock()
	subs := make(map[string]subscription, len(m.subs))
	for topic, sub := range m.subs {
		subs[topic] = sub
	}
	m.mu.Unlock()

	for topic, sub := range subs {
		token := m.Client.Subscribe(topic, sub.qos, sub.handler)
		if !token.WaitTimeout(resubscribeTimeout) {
			logger.Error("mqtt resubscribe timed out", "topic", topic)
			continue
		}
		if err := token.Error(); err != nil {
			logger.Error("mqtt resubscribe failed", "topic", topic, "error", err)
			continue
		}
		logger.Info("mqtt resubscribed", "topic", topic)
	}
}
