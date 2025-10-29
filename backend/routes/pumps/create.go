package pumps

import (
	"net/http"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreatePump godoc
// @Summary Create a new pump
// @Description Create a new pump with the provided data
// @Tags pumps
// @Accept json
// @Produce json
// @Param pump body models.Pump true "Pump data"
// @Success 201 {object} map[string]interface{} "Pump created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /pumps [post]
// @Security ApiKeyAuth
func createPump(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var pump models.Pump
	if err := c.ShouldBindJSON(&pump); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&pump).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create pump", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Pump created successfully!",
		"pump":    pump,
	})
}
