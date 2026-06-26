package models

// Telemetry represents vehicle telemetry data sent over MQTT.
// Matches the JSON format from the MQTT topic /fleet/vehicle/{vehicle_id}/location.
type Telemetry struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// VehicleLocation represents a row in the vehicle_locations table
type VehicleLocation struct {
	ID        int64   `json:"id"`
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// LocationResponse is the API response for the latest vehicle location
type LocationResponse struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// GeofenceEventLocation is the nested location object inside a geofence event
type GeofenceEventLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// GeofenceEvent represents an event published to RabbitMQ when a vehicle enters a geofence.
// Format matches the specification:
//
//	{
//	  "vehicle_id": "B1234XYZ",
//	  "event": "geofence_entry",
//	  "location": { "latitude": -6.2088, "longitude": 106.8456 },
//	  "timestamp": 1715003456
//	}
type GeofenceEvent struct {
	VehicleID string                 `json:"vehicle_id"`
	Event     string                 `json:"event"`
	Location  GeofenceEventLocation  `json:"location"`
	Timestamp int64                  `json:"timestamp"`
}
