package routes

import (
	"backend/middleware"
	"backend/routes/alerts"
	"backend/routes/dashboard"
	"backend/routes/prediction_models"
	"backend/routes/predictions"
	"backend/routes/pumps"
	"backend/routes/recommendations"
	"backend/routes/users"

	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(dbMiddleware gin.HandlerFunc, jwksClient *jwks.Client) *gin.Engine {
	router := gin.New()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.Use(gin.Logger(), gin.Recovery(), dbMiddleware)

	publicRoutes := router.Group("/")
	{
		publicRoutes.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "healthy"})
		})
		
		publicRoutes.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
		
		users.CreatePublicRouter(publicRoutes)
	}

	privateRoutes := router.Group("/")
	privateRoutes.Use(middleware.ProtectedRoute(jwksClient))
	{
		alerts.CreateRouter(privateRoutes)
		dashboard.CreateRouter(privateRoutes)
		prediction_models.CreateRouter(privateRoutes)
		predictions.CreateRouter(privateRoutes)
		pumps.CreateRouter(privateRoutes)
		recommendations.CreateRouter(privateRoutes)
		users.CreateProtectedRouter(privateRoutes)
	}

	return router
}
