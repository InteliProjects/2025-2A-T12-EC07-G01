package prediction_models

import (
	"net/http"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreatePredictionModel godoc
// @Summary Create a new prediction model
// @Description Create a new prediction model with the provided data
// @Tags prediction_models
// @Accept json
// @Produce json
// @Param prediction_model body models.PredictionModel true "Prediction model data"
// @Success 201 {object} map[string]interface{} "Prediction model created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /prediction-models [post]
// @Security ApiKeyAuth
func createPredictionModel(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var predictionModel models.PredictionModel
	if err := c.ShouldBindJSON(&predictionModel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&predictionModel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create prediction model", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":          "Prediction model created successfully!",
		"prediction_model": predictionModel,
	})
}
