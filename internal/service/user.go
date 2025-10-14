package service

import (
	"ToDo/internal/models"
	"ToDo/internal/repository"
	"ToDo/pkg/utils"
)

type UserService interface {
	AddUser(email, username, password string) (string, string, int, error)
	Login(email, password string) (string, string, int, error)
	GetUser(id int) (models.User, error)
}
type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) AddUser(email, username, password string) (string, string, int, error) {
	id, err := s.repo.AddUser(email, username, password)
	if err != nil {
		return "", "", 0, err
	}
	accessToken, _ := utils.GenereteTokenAccess(id)
	refreshToken, _ := utils.GenereteTokenRefresh(id)
	err = s.repo.UpdateRefreshToken(id, refreshToken)
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, id, nil
}

func (s *userService) Login(email, password string) (string, string, int, error) {
	id, err := s.repo.Login(email, password)
	if err != nil {
		return "", "", 0, err
	}
	accessToken, _ := utils.GenereteTokenAccess(id)
	refreshToken, _ := utils.GenereteTokenRefresh(id)
	err = s.repo.UpdateRefreshToken(id, refreshToken)

	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, id, nil
}

func (s *userService) GetUser(id int) (models.User, error) {
	user, err := s.repo.GetUser(id)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}
