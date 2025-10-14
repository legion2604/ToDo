package utils

import (
	"ToDo/pkg/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenereteTokenAccess(userId int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 12).Unix(),
	})
	return token.SignedString([]byte(config.GetEnv("JWT_SECRET_ACCESS")))
}

func GenereteTokenRefresh(userId int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 360).Unix(), // 15 days
	})
	return token.SignedString([]byte(config.GetEnv("JWT_SECRET_REFRESH")))
}
