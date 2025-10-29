package prediction_models

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	predictionModelRouter := router.Group("/prediction_models")
	{
		predictionModelRouter.POST("/", createPredictionModel)

		predictionModelRouter.GET("/", readPredictionModels)
		predictionModelRouter.GET("/:id", readPredictionModel)

		predictionModelRouter.PUT("/:id", updatePredictionModel)

		predictionModelRouter.DELETE("/:id", deletePredictionModel)
	}
}
