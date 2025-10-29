package prediction_models

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// UpdatePredictionModel godoc
// @Summary Update a prediction model
// @Description Update a prediction model by ID with the provided data
// @Tags prediction_models
// @Accept json
// @Produce json
// @Param id path int true "Prediction Model ID"
// @Param prediction_model body models.PredictionModel true "Updated prediction model data"
// @Success 200 {object} map[string]interface{} "Prediction model updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID or request body"
// @Failure 404 {object} map[string]interface{} "Prediction model not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /prediction-models/{id} [put]
// @Security ApiKeyAuth
func updatePredictionModel(c *gin.Context) {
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

	var predictionModel models.PredictionModel
	if err := db.First(&predictionModel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Prediction model not found"})
		return
	}

	var updateData models.PredictionModel
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&predictionModel).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update prediction model", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Prediction model updated successfully!",
		"prediction_model": predictionModel,
	})
}
