package pumps

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	pumpRouter := router.Group("/pumps")
	{
		pumpRouter.POST("", createPump)

		pumpRouter.GET("", readPumps)
		pumpRouter.GET("/:id", readPump)

		pumpRouter.PUT("/:id", updatePump)

		pumpRouter.DELETE("/:id", deletePump)
	}
}
