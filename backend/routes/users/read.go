package users

import (
	"net/http"
	"strconv"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// ReadUser godoc
// @Summary Get a user by ID
// @Description Get a specific user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.User "User found"
// @Failure 400 {object} map[string]interface{} "Invalid ID"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /users/{id} [get]
// @Security ApiKeyAuth
func readUser(c *gin.Context) {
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

	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// ReadUsers godoc
// @Summary Get all users
// @Description Get a list of all users
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} models.User "List of users"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /users [get]
// @Security ApiKeyAuth
func readUsers(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var users []models.User
	if err := db.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}
