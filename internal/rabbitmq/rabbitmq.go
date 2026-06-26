package rabbitmq

import (
	"context"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQ wraps the connection and channel to RabbitMQ
type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

// Connect dials RabbitMQ and opens a channel
func Connect(uri string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a RabbitMQ channel: %w", err)
	}

	log.Println("Connected to RabbitMQ successfully")
	return &RabbitMQ{Conn: conn, Channel: ch}, nil
}

// SetupExchangeAndQueue declares the exchange, queue, and binds them
func (r *RabbitMQ) SetupExchangeAndQueue(exchange, exchangeType, queue, routingKey string) error {
	err := r.Channel.ExchangeDeclare(
		exchange,     // name
		exchangeType, // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	_, err = r.Channel.QueueDeclare(
		queue, // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	err = r.Channel.QueueBind(
		queue,      // queue name
		routingKey, // routing key
		exchange,   // exchange
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue to exchange: %w", err)
	}

	log.Printf("RabbitMQ topology initialized: Exchange: %s, Queue: %s, Routing Key: %s", exchange, queue, routingKey)
	return nil
}

// Publish publishes a message payload to an exchange with a routing key
func (r *RabbitMQ) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	err := r.Channel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish message to RabbitMQ: %w", err)
	}
	return nil
}

// Consume starts consuming messages from the specified queue
func (r *RabbitMQ) Consume(queue string) (<-chan amqp.Delivery, error) {
	msgs, err := r.Channel.Consume(
		queue,
		"",    // consumer tag
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start consuming from queue %s: %w", queue, err)
	}
	return msgs, nil
}

// Close gracefully closes the channel and connection
func (r *RabbitMQ) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Conn != nil {
		r.Conn.Close()
	}
	log.Println("RabbitMQ connection closed")
}
