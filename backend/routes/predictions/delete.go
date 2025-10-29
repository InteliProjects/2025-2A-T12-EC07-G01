package predictions

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// DeletePrediction godoc
// @Summary Delete a prediction
// @Description Delete a prediction by ID
// @Tags predictions
// @Accept json
// @Produce json
// @Param id path int true "Prediction ID"
// @Success 200 {object} map[string]interface{} "Prediction deleted successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Prediction not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /predictions/{id} [delete]
// @Security ApiKeyAuth
func deletePrediction(c *gin.Context) {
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

	result := db.Delete(&models.Prediction{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete prediction", "details": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Prediction not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Prediction deleted successfully"})
}
