package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func DBContextMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}

func GetDBFromContext(c *gin.Context) (*gorm.DB, gin.H) {
	db, exists := c.Get("db")
	if !exists {
		return nil, gin.H{"error": "Database connection not found in context"}
	}

	return db.(*gorm.DB), nil
}
