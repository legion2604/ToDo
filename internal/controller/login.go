package controller

import (
	"ToDo/internal/app/models"
	"ToDo/pkg/connectDB"
	"ToDo/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Registration(c *gin.Context) {
	var req models.RegistrationUser

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var id int

	err := connectDB.DB.QueryRow(
		"INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id",
		req.Username, req.Email, req.Password,
	).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	accessToken, _ := utils.GenereteTokenAccess(id)
	refreshToken, _ := utils.GenereteTokenRefresh(id)

	_, err = connectDB.DB.Query("UPDATE users SET refresh_token = $1 WHERE id = $2", refreshToken, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("access_token", accessToken, int((time.Hour * 12).Seconds()), "/", "", false, true)
	c.SetCookie("refresh_token", refreshToken, int((time.Hour * 360).Seconds()), "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func Login(c *gin.Context) {
	var req models.LoginUser
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var id int

	err := connectDB.DB.QueryRow("SELECT id FROM users WHERE email = $1 AND password=$2", req.Email, req.Password).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	accessToken, _ := utils.GenereteTokenAccess(id)
	refreshToken, _ := utils.GenereteTokenRefresh(id)

	_, err = connectDB.DB.Query("UPDATE users SET refresh_token = $1 WHERE id = $2", refreshToken, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("access_token", accessToken, int((time.Hour * 12).Seconds()), "/", "", false, true)
	c.SetCookie("refresh_token", refreshToken, int((time.Hour * 360).Seconds()), "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"id": id})
}
