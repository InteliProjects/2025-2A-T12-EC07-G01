package users

import "github.com/gin-gonic/gin"

func CreatePublicRouter(router *gin.RouterGroup) {
	userRouter := router.Group("/users")
	{
		userRouter.POST("", createUser)
	}
}

func CreateProtectedRouter(router *gin.RouterGroup) {
	userRouter := router.Group("/users")
	{
		userRouter.GET("", readUsers)
		userRouter.GET("/:id", readUser)
		userRouter.PUT("/:id", updateUser)
		userRouter.PUT("/me/last-login", updateLastLogin)
		userRouter.DELETE("/:id", deleteUser)
	}
}

