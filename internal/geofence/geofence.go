package geofence

import (
	"math"
)

const earthRadiusMeters = 6371000.0

// CalculateDistance computes the distance between two points in meters using the Haversine formula
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	rLat1 := lat1 * math.Pi / 180.0
	rLat2 := lat2 * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(rLat1)*math.Cos(rLat2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusMeters * c
}

// IsInsideGeofence checks if a point is within the radius (in meters) of a geofence center
func IsInsideGeofence(vLat, vLon, gLat, gLon, radiusMeters float64) bool {
	dist := CalculateDistance(vLat, vLon, gLat, gLon)
	return dist <= radiusMeters
}
