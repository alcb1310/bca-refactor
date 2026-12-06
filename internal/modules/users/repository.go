package users

import (
	"context"

	"github.com/alcb1310/bca-refactor/internal/database"
	"github.com/google/uuid"
)

type DatabaseRepository struct {
	db database.Service
}

func NewRepository(db database.Service) *DatabaseRepository {
	return &DatabaseRepository{db: db}
}

func (db *DatabaseRepository) list(ctx context.Context) ([]User, error) {
	users := []User{}
	return users, nil
}

func (db *DatabaseRepository) byID(ctx context.Context, id uuid.UUID) (User, error) {
	user := User{}
	return user, nil
}

func (db *DatabaseRepository) create(ctx context.Context, payload UserCreate) (User, error) {
	user := User{}
	return user, nil
}

func (db *DatabaseRepository) update(ctx context.Context, id uuid.UUID, payload string) (User, error) {
	user := User{}
	return user, nil
}

func (db *DatabaseRepository) delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (db *DatabaseRepository) changePassword(ctx context.Context, id uuid.UUID, payload string) error {
	return nil
}
