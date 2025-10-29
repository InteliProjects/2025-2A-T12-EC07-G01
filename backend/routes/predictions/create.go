package predictions

import (
	"net/http"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreatePrediction godoc
// @Summary Create a new prediction
// @Description Create a new prediction with the provided data
// @Tags predictions
// @Accept json
// @Produce json
// @Param prediction body models.Prediction true "Prediction data"
// @Success 201 {object} map[string]interface{} "Prediction created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /predictions [post]
// @Security ApiKeyAuth
func createPrediction(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var prediction models.Prediction
	if err := c.ShouldBindJSON(&prediction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&prediction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create prediction", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Prediction created successfully!",
		"prediction": prediction,
	})
}
