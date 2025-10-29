package alerts

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// GetAlert godoc
// @Summary Get alert by ID
// @Description Get details of an alert by its ID
// @Tags alerts
// @Accept json
// @Produce json
// @Param id path int true "Alert ID"
// @Success 200 {object} models.Alert
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Alert not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /alerts/{id} [get]
// @Security ApiKeyAuth
func readAlert(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var alert models.Alert
	if err := db.First(&alert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert not found"})
		return
	}

	c.JSON(http.StatusOK, alert)
}

// GetAlerts godoc
// @Summary Get all alerts
// @Description Get a list of all alerts
// @Tags alerts
// @Accept json
// @Produce json
// @Success 200 {array} models.Alert
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /alerts [get]
// @Security ApiKeyAuth
func readAlerts(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var alerts []models.Alert
	if err := db.Find(&alerts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alerts", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alerts)
}
