package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/makinulimann/transjakarta-fleet/internal/config"
	"github.com/makinulimann/transjakarta-fleet/internal/geofence"
	"github.com/makinulimann/transjakarta-fleet/internal/handler"
	"github.com/makinulimann/transjakarta-fleet/internal/models"
	internalMqtt "github.com/makinulimann/transjakarta-fleet/internal/mqtt"
	"github.com/makinulimann/transjakarta-fleet/internal/rabbitmq"
	"github.com/makinulimann/transjakarta-fleet/internal/repository"
)

func main() {
	log.Println("Starting TransJakarta Fleet Management Server...")

	// 1. Load application config
	cfg := config.Load()

	// 2. Setup graceful shutdown context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 3. Connect to Database
	var db *repository.Database
	var err error
	if cfg.DatabaseURL != "" {
		db, err = repository.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer db.Close()

		// Run migration
		migrationSQL := `
		CREATE TABLE IF NOT EXISTS vehicle_locations (
			id BIGSERIAL PRIMARY KEY,
			vehicle_id VARCHAR(50) NOT NULL,
			latitude DOUBLE PRECISION NOT NULL,
			longitude DOUBLE PRECISION NOT NULL,
			timestamp BIGINT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_vehicle_locations_id_ts ON vehicle_locations(vehicle_id, timestamp DESC);
		`
		if err := db.RunMigration(ctx, migrationSQL); err != nil {
			log.Printf("Warning: Migration failed: %v", err)
		}
	} else {
		log.Fatalf("DATABASE_URL is required. Please set it in your .env file.")
	}

	// 4. Connect to RabbitMQ
	var rmq *rabbitmq.RabbitMQ
	if cfg.RabbitMQUri != "" {
		rmq, err = rabbitmq.Connect(cfg.RabbitMQUri)
		if err != nil {
			log.Fatalf("Failed to connect to RabbitMQ: %v", err)
		} else {
			defer rmq.Close()
			err = rmq.SetupExchangeAndQueue(cfg.RabbitMQExchange, "topic", cfg.RabbitMQQueue, cfg.RabbitMQRoutingKey)
			if err != nil {
				log.Printf("Warning: RabbitMQ topology setup failed: %v", err)
			}
		}
	} else {
		log.Println("Warning: RABBITMQ_URL not configured. Geofence alerts will not be published.")
	}

	// 5. Connect and subscribe to MQTT Broker
	if cfg.MQTTBroker != "" {
		mqttClient, err := internalMqtt.NewClient(cfg.MQTTBroker, cfg.MQTTClientID)
		if err != nil {
			log.Printf("Warning: MQTT connection failed: %v. Vehicle telemetry subscription disabled.", err)
		} else {
			defer mqttClient.Disconnect(250)

			// Setup message handler callback for telemetry
			telemetryCallback := func(client mqtt.Client, msg mqtt.Message) {
				// Extract vehicle_id from topic: /fleet/vehicle/{vehicle_id}/location
				topic := msg.Topic()
				parts := strings.Split(topic, "/")
				// Expected: ["", "fleet", "vehicle", "{vehicle_id}", "location"]
				var topicVehicleID string
				if len(parts) >= 5 {
					topicVehicleID = parts[3]
				}

				var telemetry models.Telemetry
				if err := json.Unmarshal(msg.Payload(), &telemetry); err != nil {
					log.Printf("[MQTT] Error decoding telemetry payload: %v", err)
					return
				}

				// Use vehicle_id from topic if not provided in payload
				if telemetry.VehicleID == "" && topicVehicleID != "" {
					telemetry.VehicleID = topicVehicleID
				}

				// Validate required fields
				if telemetry.VehicleID == "" {
					log.Println("[MQTT] Received telemetry with empty vehicle_id, skipping")
					return
				}
				if telemetry.Latitude < -90 || telemetry.Latitude > 90 {
					log.Printf("[MQTT] Received telemetry with invalid latitude: %.6f, skipping", telemetry.Latitude)
					return
				}
				if telemetry.Longitude < -180 || telemetry.Longitude > 180 {
					log.Printf("[MQTT] Received telemetry with invalid longitude: %.6f, skipping", telemetry.Longitude)
					return
				}
				if telemetry.Timestamp == 0 {
					telemetry.Timestamp = time.Now().Unix()
				}

				log.Printf("[MQTT] Telemetry received - Vehicle: %s, Location: (%.6f, %.6f), Timestamp: %d",
					telemetry.VehicleID, telemetry.Latitude, telemetry.Longitude, telemetry.Timestamp)

				// Check if the vehicle was already inside the geofence in its previous location record
				var wasInside bool
				if db != nil {
					prevCtx, prevCancel := context.WithTimeout(context.Background(), 3*time.Second)
					prevLoc, err := db.GetLatestLocation(prevCtx, telemetry.VehicleID)
					prevCancel()
					if err == nil && prevLoc != nil {
						wasInside = geofence.IsInsideGeofence(prevLoc.Latitude, prevLoc.Longitude,
							cfg.GeofenceLatitude, cfg.GeofenceLongitude, cfg.GeofenceRadius)
					}
				}

				// Save to PostgreSQL
				if db != nil {
					saveCtx, saveCancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer saveCancel()
					if err := db.SaveVehicleLocation(saveCtx, telemetry); err != nil {
						log.Printf("[DB] Failed to save location: %v", err)
					} else {
						log.Printf("[DB] Saved location for vehicle %s", telemetry.VehicleID)
					}
				}

				// Check geofence (50 meter radius from configured center point)
				isInside := geofence.IsInsideGeofence(telemetry.Latitude, telemetry.Longitude,
					cfg.GeofenceLatitude, cfg.GeofenceLongitude, cfg.GeofenceRadius)

				if isInside && !wasInside {
					log.Printf("[GEOFENCE] Alert! Vehicle %s entered geofence zone (%.6f, %.6f) within %.0fm radius",
						telemetry.VehicleID, cfg.GeofenceLatitude, cfg.GeofenceLongitude, cfg.GeofenceRadius)

					// Publish event to RabbitMQ
					if rmq != nil {
						event := models.GeofenceEvent{
							VehicleID: telemetry.VehicleID,
							Event:     "geofence_entry",
							Location: models.GeofenceEventLocation{
								Latitude:  telemetry.Latitude,
								Longitude: telemetry.Longitude,
							},
							Timestamp: telemetry.Timestamp,
						}

						eventData, err := json.Marshal(event)
						if err != nil {
							log.Printf("[RabbitMQ] Failed to marshal geofence event: %v", err)
						} else {
							pubCtx, pubCancel := context.WithTimeout(context.Background(), 2*time.Second)
							defer pubCancel()
							if err := rmq.Publish(pubCtx, cfg.RabbitMQExchange, cfg.RabbitMQRoutingKey, eventData); err != nil {
								log.Printf("[RabbitMQ] Failed to publish geofence event: %v", err)
							} else {
								log.Printf("[RabbitMQ] Published geofence_entry event for vehicle %s to exchange '%s'",
									telemetry.VehicleID, cfg.RabbitMQExchange)
							}
						}
					}
				}
			}

			// Subscribe to MQTT topic: /fleet/vehicle/+/location
			err = mqttClient.Subscribe(cfg.MQTTTopic, 1, telemetryCallback)
			if err != nil {
				log.Printf("Warning: Failed to subscribe to topic %s: %v", cfg.MQTTTopic, err)
			}
		}
	} else {
		log.Println("Warning: MQTT_BROKER not configured. Vehicle telemetry subscription disabled.")
	}

	// 6. Setup Gin Router and HTTP Server
	h := handler.NewHandler(db)
	router := h.SetupRouter()

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	// Run HTTP Server in background
	go func() {
		log.Printf("REST API server is running on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failure: %v", err)
		}
	}()

	// Wait for termination signal
	<-ctx.Done()
	log.Println("Shutting down server gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}

	log.Println("Server terminated cleanly")
}
