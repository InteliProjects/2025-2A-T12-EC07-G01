package predictions

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	predictionRouter := router.Group("/predictions")
	{
		predictionRouter.POST("", createPrediction)

		predictionRouter.GET("", readPredictions)
		predictionRouter.GET("/:id", readPrediction)

		predictionRouter.PUT("/:id", updatePrediction)

		predictionRouter.DELETE("/:id", deletePrediction)
	}
}
