package alerts

import (
	"net/http"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreateAlert godoc
// @Summary Create a new alert
// @Description Create a new alert with the provided data
// @Tags alerts
// @Accept json
// @Produce json
// @Param alert body models.Alert true "Alert data"
// @Success 201 {object} map[string]interface{} "Alert created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /alerts [post]
// @Security ApiKeyAuth
func createAlert(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var alert models.Alert
	if err := c.ShouldBindJSON(&alert); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&alert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create alert", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Alert created successfully!",
		"alert":   alert,
	})
}
