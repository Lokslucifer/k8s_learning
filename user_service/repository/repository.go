package repository

import (
	"context"
	"user-service/models"
	"github.com/google/uuid"
)

type DBRepository interface {

	//Users
	CreateUser(ctx context.Context, user models.User) (uuid.UUID, error)

	FindAllUsers(ctx context.Context) ([]models.User, error)

	// Retrieves a user by their email
	FindUserByUsername(ctx context.Context, username string) (*models.User, error)

	

	

}

