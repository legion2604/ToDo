package routes

import (
	"ToDo/internal/controller"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(c *gin.Engine, userController *controller.UserController) {

	user := c.Group("/user")
	{
		user.POST("/login", userController.Login)
		user.POST("/", userController.Registration)
		user.DELETE("/", userController.Logout)
		user.GET("/userinfo", userController.GetUser)
	}

}
