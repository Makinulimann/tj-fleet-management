package mqtt

import (
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Client wraps the Eclipse Paho MQTT client
type Client struct {
	mqtt.Client
}

// NewClient initializes and connects an MQTT client
func NewClient(brokerURI, clientID string) (*Client, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURI)
	opts.SetClientID(clientID)
	opts.SetCleanSession(true)
	opts.SetConnectTimeout(5 * time.Second)
	opts.SetKeepAlive(60 * time.Second)

	opts.OnConnect = func(c mqtt.Client) {
		log.Printf("MQTT client connected to %s as %s", brokerURI, clientID)
	}
	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	return &Client{client}, nil
}

// Subscribe subscribes to a topic with a callback handler
func (c *Client) Subscribe(topic string, qos byte, handler mqtt.MessageHandler) error {
	token := c.Client.Subscribe(topic, qos, handler)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
	}
	log.Printf("Subscribed to MQTT topic: %s", topic)
	return nil
}

// Publish publishes a payload to the specified topic
func (c *Client) Publish(topic string, qos byte, retained bool, payload interface{}) error {
	token := c.Client.Publish(topic, qos, retained, payload)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to publish to topic %s: %w", topic, token.Error())
	}
	return nil
}

// Disconnect gracefully closes the connection to the MQTT broker
func (c *Client) Disconnect(quiesceMs uint) {
	c.Client.Disconnect(quiesceMs)
	log.Println("Disconnected from MQTT broker")
}
