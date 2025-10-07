package main

import (
	"ToDo/internal/controller"
	"ToDo/internal/controller/middleware"
	"ToDo/pkg/connectDB"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
		return
	}
	connectDB.InitDB()
	c := gin.Default()
	fmt.Println("ENV file read: ", os.Getenv("JWT_SECRET"))
	c.POST("/register", controller.Registration)
	c.GET("/login", controller.Login)
	auth := c.Group("/api", middleware.JWTAuthMiddleware())
	{
		auth.GET("/getNote/userId", controller.GetNoteToUSerId)
		auth.POST("/addNote", controller.AddNote)
		auth.GET("/getNote/note/:id", controller.GetNoteToId)
		auth.POST("/deleteNote/:id", controller.DeleteNote)
		auth.POST("/logout", controller.Logout)
	}
	c.Run(":8080")
}
