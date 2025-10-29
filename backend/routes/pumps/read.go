package pumps

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// GetPump godoc
// @Summary Get pump by ID
// @Description Get details of a pump by its ID
// @Tags pumps
// @Accept json
// @Produce json
// @Param id path int true "Pump ID"
// @Success 200 {object} models.Pump
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "Pump not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /pumps/{id} [get]
// @Security ApiKeyAuth
func readPump(c *gin.Context) {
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

	var pump models.Pump
	if err := db.First(&pump, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pump not found"})
		return
	}

	c.JSON(http.StatusOK, pump)
}

// GetPumps godoc
// @Summary Get all pumps
// @Description Get a list of all pumps
// @Tags pumps
// @Accept json
// @Produce json
// @Success 200 {array} models.Pump
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /pumps [get]
// @Security ApiKeyAuth
func readPumps(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var pumps []models.Pump
	if err := db.Find(&pumps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pumps", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pumps)
}
