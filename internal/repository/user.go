package repository

import (
	"ToDo/internal/models"
	"database/sql"
)

type UserRepository interface {
	AddUser(email, username, password string) (int, error)
	GetUser(id int) (models.User, error)
	Login(email, password string) (int, error)
	UpdateRefreshToken(id int, refreshToken string) error
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (h *userRepository) AddUser(email, username, password string) (int, error) {
	var id int
	err := h.db.QueryRow(
		"INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id",
		username, email, password,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (h *userRepository) GetUser(id int) (models.User, error) {
	var user models.User
	err := h.db.QueryRow("SELECT id, username, email, password, refresh_token FROM users WHERE id = $1", id).Scan(&user.Id, &user.Username, &user.Email, &user.Password)
	if err != nil {
		return models.User{}, err
	}
	return user, err
}

func (h *userRepository) Login(email, password string) (int, error) {
	var id int
	err := h.db.QueryRow("SELECT id FROM users WHERE email = $1 AND password=$2", email, password).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (h *userRepository) UpdateRefreshToken(id int, refreshToken string) error {
	_, err := h.db.Query("UPDATE users SET refresh_token = $1 WHERE id = $2", refreshToken, id)
	if err != nil {
		return err
	}
	return nil
}
