package internal

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"math/rand"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/nottherealjoe/sieve-extprogram-mqtt/internal/config"
)

var randStrRunes = []rune("abcdefghijklmnopqrstuvwxyz1234567890")

func randString(length uint) string {
	b := make([]rune, length)
	for i := range b {
		b[i] = randStrRunes[rand.Intn(len(randStrRunes))]
	}
	return string(b)
}

func newTLSConfig() (*tls.Config, error) {
	certPool, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		RootCAs: certPool,
	}, nil
}

func MQTTSetup(cfg config.Config) (*mqtt.Client, error) {
	// TODO: Automatically try reconnecting
	var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
		fmt.Printf("Connect lost: %v", err)
		panic(err)
	}

	opts := mqtt.NewClientOptions()
	var broker string
	if cfg.UseSSL {
		broker = fmt.Sprintf("ssl://%s:%d", cfg.Broker, cfg.Port)
		tlsConfig, err := newTLSConfig()
		if err != nil {
			return nil, err
		}
		opts.SetTLSConfig(tlsConfig)
	} else {
		broker = fmt.Sprintf("tcp://%s:%d", cfg.Broker, cfg.Port)
	}
	opts.SetUsername(cfg.Username)
	opts.SetPassword(cfg.Password)
	opts.AddBroker(broker)
	clientIDPrefix := cfg.ClientIDPrefix
	if clientIDPrefix == "" {
		clientIDPrefix = "sieve-extprogram-mqtt-"
	}
	opts.SetClientID(clientIDPrefix + randString(6))
	opts.OnConnectionLost = connectLostHandler

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}
	return &client, nil
}

func MQTTPublish(client mqtt.Client, topic string, message []byte) error {
	token := client.Publish(topic, 0, false, message)
	token.Wait()
	return token.Error()
}
