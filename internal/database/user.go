package database

import (
	"context"

	"github.com/alcb1310/bca-refactor/internal/modules/users"
	"github.com/google/uuid"
)

func (db *Service) ListUsers(ctx context.Context) ([]users.User, error) {
	users := []users.User{}
	return users, nil
}

func (db *Service) UserByID(ctx context.Context, id uuid.UUID) (users.User, error) {
	user := users.User{}
	return user, nil
}

func (db *Service) CreateUser(ctx context.Context, payload users.UserCreate) (users.User, error) {
	user := users.User{}
	return user, nil
}

func (db *Service) UpdateUser(ctx context.Context, id uuid.UUID, payload users.User) (users.User, error) {
	user := users.User{}
	return user, nil
}

func (db *Service) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (db *Service) ChangePassword(ctx context.Context, id uuid.UUID, payload string) error {
	return nil
}
