package pumps

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// UpdatePump godoc
// @Summary Update a pump
// @Description Update a pump by ID with the provided data
// @Tags pumps
// @Accept json
// @Produce json
// @Param id path int true "Pump ID"
// @Param pump body models.Pump true "Updated pump data"
// @Success 200 {object} map[string]interface{} "Pump updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID or request body"
// @Failure 404 {object} map[string]interface{} "Pump not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /pumps/{id} [put]
// @Security ApiKeyAuth
func updatePump(c *gin.Context) {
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

	var pump models.Pump
	if err := db.First(&pump, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pump not found"})
		return
	}

	var updateData models.Pump
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&pump).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update pump", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Pump updated successfully!",
		"pump":    pump,
	})
}
