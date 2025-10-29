package pumps

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// DeletePump godoc
// @Summary Delete a pump
// @Description Delete a pump by ID
// @Tags pumps
// @Accept json
// @Produce json
// @Param id path int true "Pump ID"
// @Success 200 {object} map[string]interface{} "Pump deleted successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Pump not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /pumps/{id} [delete]
// @Security ApiKeyAuth
func deletePump(c *gin.Context) {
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

	result := db.Delete(&models.Pump{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete pump", "details": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pump not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pump deleted successfully"})
}
