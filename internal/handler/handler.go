package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/makinulimann/transjakarta-fleet/internal/models"
	"github.com/makinulimann/transjakarta-fleet/internal/repository"
)

// Handler handles API request routing and processing
type Handler struct {
	db *repository.Database
}

// NewHandler initializes a new Handler instance
func NewHandler(db *repository.Database) *Handler {
	return &Handler{db: db}
}

// SetupRouter registers endpoints and returns the Gin engine
func (h *Handler) SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/health", h.HealthCheck)

	// Endpoints per specification
	r.GET("/vehicles/:vehicle_id/location", h.GetLatestLocation)
	r.GET("/vehicles/:vehicle_id/history", h.GetLocationHistory)

	return r
}

// HealthCheck responds with the system status
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "UP",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// GetLatestLocation returns the latest known location for a vehicle.
//
// GET /vehicles/:vehicle_id/location
//
// Response:
//
//	{
//	  "vehicle_id": "B1234XYZ",
//	  "latitude": -6.2088,
//	  "longitude": 106.8456,
//	  "timestamp": 1715003456
//	}
func (h *Handler) GetLatestLocation(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")
	if vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vehicle_id is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if h.db == nil || h.db.Pool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	loc, err := h.db.GetLatestLocation(ctx, vehicleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found for vehicle: " + vehicleID})
		return
	}

	c.JSON(http.StatusOK, models.LocationResponse{
		VehicleID: loc.VehicleID,
		Latitude:  loc.Latitude,
		Longitude: loc.Longitude,
		Timestamp: loc.Timestamp,
	})
}

// GetLocationHistory returns the location history for a vehicle within a time range.
//
// GET /vehicles/:vehicle_id/history?start=1715000000&end=1715009999
//
// Response: array of LocationResponse objects
func (h *Handler) GetLocationHistory(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")
	if vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vehicle_id is required"})
		return
	}

	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end query parameters are required (unix timestamps)"})
		return
	}

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'start' parameter: must be a unix timestamp"})
		return
	}

	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'end' parameter: must be a unix timestamp"})
		return
	}

	if start > end {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start timestamp cannot be greater than end timestamp"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if h.db == nil || h.db.Pool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
		return
	}

	locations, err := h.db.GetLocationHistory(ctx, vehicleID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve location history: " + err.Error()})
		return
	}

	// Convert to response format
	response := make([]models.LocationResponse, 0, len(locations))
	for _, loc := range locations {
		response = append(response, models.LocationResponse{
			VehicleID: loc.VehicleID,
			Latitude:  loc.Latitude,
			Longitude: loc.Longitude,
			Timestamp: loc.Timestamp,
		})
	}

	c.JSON(http.StatusOK, response)
}
