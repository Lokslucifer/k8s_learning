package repository

import (
	"context"
	"sync"
	"user-service/models"

	"github.com/google/uuid"
)

type InMemoryDB struct {
	table []models.User
	mu    sync.RWMutex
}

func NewInMemoryDB() DBRepository {
	return &InMemoryDB{
		table: make([]models.User, 0),
	}
}

func (db *InMemoryDB) CreateUser(ctx context.Context, user models.User) (uuid.UUID, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	id := uuid.New() // simpler & preferred
	user.ID = id     // exported field (must be capitalized in struct)

	db.table = append(db.table, user)
	return id, nil
}

func (db *InMemoryDB) FindUserByUsername(ctx context.Context, username string) (*models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	for _, user := range db.table {
		if user.Username == username {
			cpy := user
			return &cpy, nil // safe copy
		}
	}
	return nil, nil
}

// FindAllUsers implements DBRepository.
func (db *InMemoryDB) FindAllUsers(ctx context.Context) ([]models.User, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// return a copy to avoid external mutation
	users := make([]models.User, len(db.table))
	copy(users, db.table)

	return users, nil
}
