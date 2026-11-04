package services

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"euromillones/internal/models"
	"euromillones/internal/repositories"
)

const SessionDuration = 24 * time.Hour

type AuthService struct {
	repo *repositories.AuthRepository
}

func NewAuthService(repo *repositories.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Login(email string, password string) (models.User, string, time.Time, error) {
	user, err := s.repo.Authenticate(email, password)
	if err != nil {
		return models.User{}, "", time.Time{}, err
	}
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return models.User{}, "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(bytes)
	expiresAt := time.Now().Add(SessionDuration)
	if err := s.repo.CreateSession(token, user.ID, expiresAt); err != nil {
		return models.User{}, "", time.Time{}, err
	}
	return user, token, expiresAt, nil
}

func (s *AuthService) CurrentUser(token string) (models.User, error) {
	if token == "" {
		return models.User{}, repositories.ErrInvalidCredentials
	}
	return s.repo.UserBySession(token)
}

func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}
	return s.repo.DeleteSession(token)
}
