package mqtt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"feeder-backend/internal/config"

	paho "github.com/eclipse/paho.mqtt.golang"
)

func NewClient(cfg config.MQTTConfig) (paho.Client, error) {
	scheme := "tcp"
	if cfg.Port == "8883" {
		scheme = "ssl"
	}

	broker := fmt.Sprintf("%s://%s:%s", scheme, cfg.Host, cfg.Port)
	clientID := uniqueClientID(cfg.ClientID)

	opts := paho.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetConnectTimeout(5 * time.Second)

	if cfg.User != "" {
		opts.SetUsername(cfg.User)
		opts.SetPassword(cfg.Password)
	}
	opts.SetAutoReconnect(true)
	opts.SetConnectionLostHandler(func(c paho.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	})
	opts.SetOnConnectHandler(func(c paho.Client) {
		log.Println("MQTT connected")
	})

	client := paho.NewClient(opts)
	token := client.Connect()

	if !token.WaitTimeout(10 * time.Second) {
		return nil, errors.New("time out MQTT broker " + broker)
	}

	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("connecting to MQTT broker %s: %w", broker, err)
	}

	log.Printf("connection to MQTT broker %s as %s", broker, clientID)

	return client, nil
}

func uniqueClientID(base string) string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown"
	}

	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return fmt.Sprintf("%s-%s-%d", base, host, time.Now().UnixNano())
	}

	return fmt.Sprintf("%s-%s-%s", base, host, hex.EncodeToString(suffix))
}
