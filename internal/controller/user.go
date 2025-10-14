package controller

import (
	"ToDo/internal/models"
	"ToDo/internal/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	service *service.UserService
}

func NewUserController(service *service.UserService) *UserController {
	return &UserController{service: service}
}

func (h *UserController) Registration(c *gin.Context) {
	var req models.RegistrationUser

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	accessToken, refreshToken, id, err := h.service.AddUser(req.Username, req.Email, req.Password)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка сервера", "details": err.Error()})
		return
	}

	c.SetCookie("access_token", accessToken, int((time.Hour * 12).Seconds()), "/", "", false, true)
	c.SetCookie("refresh_token", refreshToken, int((time.Hour * 360).Seconds()), "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *UserController) Login(c *gin.Context) {
	var req models.LoginUser
	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": "неправильный формат данных", "details": err.Error()})
		return
	}

	accessToken, refreshToken, id, err := h.service.Login(req.Email, req.Password)

	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("access_token", accessToken, int((time.Hour * 12).Seconds()), "/", "", false, true)
	c.SetCookie("refresh_token", refreshToken, int((time.Hour * 360).Seconds()), "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *UserController) Logout(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "успешный выход"})
}

func (h *UserController) GetUser(c *gin.Context) {
	id := c.GetInt("userId")
	user, err := h.service.GetUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка сервера", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}
