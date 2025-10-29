package predictions

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// ReadPrediction godoc
// @Summary Get a prediction by ID
// @Description Get a specific prediction by their ID
// @Tags predictions
// @Accept json
// @Produce json
// @Param id path int true "Prediction ID"
// @Success 200 {object} models.Prediction "Prediction found"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Prediction not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /predictions/{id} [get]
// @Security ApiKeyAuth
func readPrediction(c *gin.Context) {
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

	var prediction models.Prediction
	if err := db.First(&prediction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Prediction not found"})
		return
	}

	c.JSON(http.StatusOK, prediction)
}

// ReadPredictions godoc
// @Summary Get all predictions
// @Description Get a list of all predictions
// @Tags predictions
// @Accept json
// @Produce json
// @Success 200 {array} models.Prediction "List of predictions"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /predictions [get]
// @Security ApiKeyAuth
func readPredictions(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var predictions []models.Prediction
	if err := db.Find(&predictions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch predictions", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, predictions)
}
