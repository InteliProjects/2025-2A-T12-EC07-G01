package alerts

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	alertRouter := router.Group("/alerts")
	{
		alertRouter.POST("", createAlert)

		alertRouter.GET("", readAlerts)
		alertRouter.GET("/:id", readAlert)

		alertRouter.PUT("/:id", updateAlert)

		alertRouter.DELETE("/:id", deleteAlert)
	}
}
