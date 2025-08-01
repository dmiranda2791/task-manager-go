package handlers

import (
	"net/http"
	"time"
	
	"github.com/labstack/echo/v4"
	"task-manager-go/utils"
)

// HealthHandler handles health check requests
func HealthHandler(c echo.Context) error {
	response := utils.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return c.JSON(http.StatusOK, response)
}