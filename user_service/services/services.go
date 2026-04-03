package services

import (
	"context"
	"errors"

	"user-service/dto"
	"user-service/models"
	"user-service/repository"

	"github.com/google/uuid"
)

type Service struct {
	repo repository.DBRepository
}

func NewService(repo repository.DBRepository) *Service {
	return &Service{repo: repo}
}

// CreateNewUser handles user creation
func (s *Service) CreateNewUser(ctx context.Context, req *dto.CreateUserDTO) (uuid.UUID, error) {
	// Check if user already exists
	existingUser, err := s.repo.FindUserByUsername(ctx, req.Username)
	if err != nil {
		return uuid.UUID{}, err
	}

	if existingUser != nil {
		return uuid.UUID{}, errors.New("user already exists")
	}

	// Map DTO → Model
	user := models.User{
		Username: req.Username,
		Password: req.Password,
	}

	// Create user
	userID, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return uuid.UUID{}, err
	}

	return userID, nil
}

// GetAllUsers returns all users
func (s *Service) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return s.repo.FindAllUsers(ctx)
}
