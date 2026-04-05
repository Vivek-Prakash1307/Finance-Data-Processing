package auth

import (
	"github.com/Vivek-Prakash1307/finance/internal/models"
	"github.com/Vivek-Prakash1307/finance/internal/repository"
	"github.com/Vivek-Prakash1307/finance/internal/utils"
)

type AuthService struct {
	UserRepo    *repository.UserRepository
	SessionRepo *repository.SessionRepository
}

func (s *AuthService) Signup(name, email, password, role string) error {
	hashed, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	user := models.User{
		Name:         name,
		Email:        email,
		Password:	 hashed,
		Role:         role,
	}

	return s.UserRepo.CreateUser(user)
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.UserRepo.GetUserByEmail(email)
	if err != nil {
		return "", err
	}

	if !utils.CheckPassword(password, user.Password) {
		return "", err
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", err
	}

	err = s.SessionRepo.CreateSession(user.ID, token)
	if err != nil {
		return "", err
	}

	return token, nil
}