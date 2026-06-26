package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/makinulimann/transjakarta-fleet/internal/config"
	"github.com/makinulimann/transjakarta-fleet/internal/models"
	internalMqtt "github.com/makinulimann/transjakarta-fleet/internal/mqtt"
)

func main() {
	log.Println("Starting Mock GPS Telemetry Publisher...")

	// Load environment configuration
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Connect to MQTT Broker
	mqttClient, err := internalMqtt.NewClient(cfg.MQTTBroker, "tj_fleet_publisher_mock")
	if err != nil {
		log.Fatalf("Failed to connect to MQTT broker: %v", err)
	}
	defer mqttClient.Disconnect(250)

	// Simulate coordinates around the geofence center point (-6.2088, 106.8456)
	// Some points are inside 50m radius, some are outside
	routePoints := []struct {
		latitude  float64
		longitude float64
		label     string
	}{
		{-6.2100, 106.8456, "~130m south (OUTSIDE)"},   // ~130m away
		{-6.2092, 106.8456, "~45m south (INSIDE)"},     // ~45m away -> triggers geofence
		{-6.2088, 106.8456, "exact center (INSIDE)"},   // exact center -> triggers geofence
		{-6.2084, 106.8456, "~45m north (INSIDE)"},     // ~45m away -> triggers geofence
		{-6.2075, 106.8456, "~145m north (OUTSIDE)"},   // ~145m away
	}

	// Publish every 2 seconds per spec
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	index := 0
	vehicleID := "B1234XYZ"

	log.Printf("Publishing mock telemetry for vehicle %s every 2 seconds...", vehicleID)
	log.Printf("Geofence center: (%.4f, %.4f), radius: %.0fm", cfg.GeofenceLatitude, cfg.GeofenceLongitude, cfg.GeofenceRadius)

	for {
		select {
		case <-ctx.Done():
			log.Println("Mock publisher stopped gracefully")
			return
		case <-ticker.C:
			point := routePoints[index]
			index = (index + 1) % len(routePoints)

			now := time.Now().Unix()

			telemetry := models.Telemetry{
				VehicleID: vehicleID,
				Latitude:  point.latitude + (rand.Float64()-0.5)*0.00001, // tiny jitter
				Longitude: point.longitude + (rand.Float64()-0.5)*0.00001,
				Timestamp: now,
			}

			payload, err := json.Marshal(telemetry)
			if err != nil {
				log.Printf("Error encoding telemetry json: %v", err)
				continue
			}

			// Publish to /fleet/vehicle/{vehicle_id}/location
			topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)
			err = mqttClient.Publish(topic, 1, false, payload)
			if err != nil {
				log.Printf("Error publishing telemetry: %v", err)
			} else {
				log.Printf("[Publisher] Topic: %s | Location: (%.6f, %.6f) [%s] | Timestamp: %d",
					topic, telemetry.Latitude, telemetry.Longitude, point.label, telemetry.Timestamp)
			}
		}
	}
}
