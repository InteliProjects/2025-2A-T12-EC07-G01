package prediction_models

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// DeletePredictionModel godoc
// @Summary Delete a prediction model
// @Description Delete a prediction model by ID
// @Tags prediction_models
// @Accept json
// @Produce json
// @Param id path int true "Prediction Model ID"
// @Success 200 {object} map[string]interface{} "Prediction model deleted successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Prediction model not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /prediction-models/{id} [delete]
// @Security ApiKeyAuth
func deletePredictionModel(c *gin.Context) {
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

	result := db.Delete(&models.PredictionModel{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete prediction model", "details": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Prediction model not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Prediction model deleted successfully"})
}
