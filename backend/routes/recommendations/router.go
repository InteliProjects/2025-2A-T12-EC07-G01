package recommendations

import "github.com/gin-gonic/gin"

func CreateRouter(router *gin.RouterGroup) {
	recommendationRouter := router.Group("/recommendations")
	{
		recommendationRouter.GET("", readRecommendations)
	}
}