package predictions

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// UpdatePrediction godoc
// @Summary Update a prediction
// @Description Update a prediction by ID with the provided data
// @Tags predictions
// @Accept json
// @Produce json
// @Param id path int true "Prediction ID"
// @Param prediction body models.Prediction true "Updated prediction data"
// @Success 200 {object} map[string]interface{} "Prediction updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID or request body"
// @Failure 404 {object} map[string]interface{} "Prediction not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /predictions/{id} [put]
// @Security ApiKeyAuth
func updatePrediction(c *gin.Context) {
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

	var updateData models.Prediction
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&prediction).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update prediction", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Prediction updated successfully!",
		"prediction": prediction,
	})
}
