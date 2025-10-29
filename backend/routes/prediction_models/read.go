package prediction_models

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// ReadPredictionModel godoc
// @Summary Get a prediction model by ID
// @Description Get a specific prediction model by their ID
// @Tags prediction_models
// @Accept json
// @Produce json
// @Param id path int true "Prediction Model ID"
// @Success 200 {object} models.PredictionModel "Prediction model found"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Prediction model not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /prediction-models/{id} [get]
// @Security ApiKeyAuth
func readPredictionModel(c *gin.Context) {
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

	c.JSON(http.StatusOK, predictionModel)
}

// ReadPredictionModels godoc
// @Summary Get all prediction models
// @Description Get a list of all prediction models
// @Tags prediction_models
// @Accept json
// @Produce json
// @Success 200 {array} models.PredictionModel "List of prediction models"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /prediction-models [get]
// @Security ApiKeyAuth
func readPredictionModels(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var predictionModels []models.PredictionModel
	if err := db.Find(&predictionModels).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch prediction models", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, predictionModels)
}
