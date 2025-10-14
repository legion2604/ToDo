package main

import (
	"ToDo/internal/controller"
	"ToDo/internal/middleware"
	"ToDo/internal/repository"
	"ToDo/internal/routes"
	"ToDo/internal/service"
	"ToDo/pkg/config"
	"ToDo/pkg/database"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()                    // загрузка переменных окружения из .env файла
	database.InitDB()                   // инициализация подключения к базе данных
	database.RunMigrations(database.DB) // запуск миграций

	// инициализация Gin

	c := gin.Default()
	c.Use(middleware.CORSMiddleware())

	// Инициализация репозиториев, сервисов и контроллеров
	userRepo := repository.NewUserRepository(database.DB)
	noteRepo := repository.NewNoteRepository(database.DB)

	userService := service.NewUserService(userRepo)
	noteService := service.NewNoteService(noteRepo)

	userController := controller.NewUserController(userService)
	noteController := controller.NewNoteController(noteService)

	// Регистрация маршрутов
	routes.RegisterUserRoutes(c, userController)
	routes.RegisterNoteRoutes(c, noteController)

	// Запуск сервера
	fmt.Println("Server started at :8080")
	c.Run(":8080")
}
