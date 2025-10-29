package dashboard

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	dashboardRouter := router.Group("/dashboard")
	{
		dashboardRouter.GET("", readDashboard)
	}
}