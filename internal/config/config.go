package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all configuration parameters for the application
type Config struct {
	AppPort            string
	AppEnv             string
	DatabaseURL        string
	MQTTBroker         string
	MQTTClientID       string
	MQTTTopic          string
	RabbitMQUri        string
	RabbitMQQueue      string
	RabbitMQExchange   string
	RabbitMQRoutingKey string
	GeofenceLatitude   float64
	GeofenceLongitude  float64
	GeofenceRadius     float64 // in meters
}

// Load loads the configuration from environment variables and/or a .env file
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found, relying on system environment variables")
	}

	cfg := &Config{
		AppPort:            getEnv("APP_PORT", "8080"),
		AppEnv:             getEnv("APP_ENV", "development"),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		MQTTBroker:         getEnv("MQTT_BROKER", "tcp://localhost:1883"),
		MQTTClientID:       getEnv("MQTT_CLIENT_ID", "tj_fleet_server"),
		MQTTTopic:          getEnv("MQTT_TOPIC", "/fleet/vehicle/+/location"),
		RabbitMQUri:        getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitMQQueue:      getEnv("RABBITMQ_QUEUE", "geofence_alerts"),
		RabbitMQExchange:   getEnv("RABBITMQ_EXCHANGE", "fleet.events"),
		RabbitMQRoutingKey: getEnv("RABBITMQ_ROUTING_KEY", "geofence.entry"),
		GeofenceLatitude:   getEnvFloat("GEOFENCE_LATITUDE", -6.2088),
		GeofenceLongitude:  getEnvFloat("GEOFENCE_LONGITUDE", 106.8456),
		GeofenceRadius:     getEnvFloat("GEOFENCE_RADIUS_METERS", 50.0),
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value, exists := os.LookupEnv(key); exists {
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			log.Printf("Warning: Invalid float value for %s: %s, using default %.4f", key, value, defaultValue)
			return defaultValue
		}
		return f
	}
	return defaultValue
}
