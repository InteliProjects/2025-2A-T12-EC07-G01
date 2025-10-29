package alerts

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// UpdateAlert godoc
// @Summary Update an alert
// @Description Update an alert by ID with the provided data
// @Tags alerts
// @Accept json
// @Produce json
// @Param id path int true "Alert ID"
// @Param alert body models.Alert true "Updated alert data"
// @Success 200 {object} map[string]interface{} "Alert updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID or request body"
// @Failure 404 {object} map[string]interface{} "Alert not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /alerts/{id} [put]
// @Security ApiKeyAuth
func updateAlert(c *gin.Context) {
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

	var updateData models.Alert
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&alert).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update alert", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert updated successfully!",
		"alert":   alert,
	})
}
