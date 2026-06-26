package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/makinulimann/transjakarta-fleet/internal/config"
	"github.com/makinulimann/transjakarta-fleet/internal/models"
	"github.com/makinulimann/transjakarta-fleet/internal/rabbitmq"
)

func main() {
	log.Println("Starting Geofence Alert RabbitMQ Worker...")

	// Load configuration
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Connect to RabbitMQ broker
	rmq, err := rabbitmq.Connect(cfg.RabbitMQUri)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ broker: %v", err)
	}
	defer rmq.Close()

	// Ensure exchange and queue topologies are initialized
	err = rmq.SetupExchangeAndQueue(cfg.RabbitMQExchange, "topic", cfg.RabbitMQQueue, cfg.RabbitMQRoutingKey)
	if err != nil {
		log.Fatalf("Failed to setup exchange and queue topologies: %v", err)
	}

	// Consume alerts from geofence_alerts queue
	msgs, err := rmq.Consume(cfg.RabbitMQQueue)
	if err != nil {
		log.Fatalf("Failed to begin consuming from queue '%s': %v", cfg.RabbitMQQueue, err)
	}

	log.Printf("Worker is listening on queue '%s' for geofence alerts...", cfg.RabbitMQQueue)

	// Process queue messages
	for {
		select {
		case <-ctx.Done():
			log.Println("Worker received shutdown signal. Stopping...")
			return
		case msg, ok := <-msgs:
			if !ok {
				log.Println("RabbitMQ delivery channel closed. Exiting...")
				return
			}

			var event models.GeofenceEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("Failed to unmarshal geofence alert: %v | raw: %s", err, string(msg.Body))
				continue
			}

			log.Printf("[ALERT] Vehicle: %s | Event: %s | Location: (%.6f, %.6f) | Timestamp: %d",
				event.VehicleID,
				event.Event,
				event.Location.Latitude,
				event.Location.Longitude,
				event.Timestamp,
			)
		}
	}
}
