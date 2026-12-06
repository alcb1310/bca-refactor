package users

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	list(ctx context.Context) ([]User, error)
	byID(ctx context.Context, id uuid.UUID) (User, error)
	create(ctx context.Context, payload UserCreate) (User, error)
	update(ctx context.Context, id uuid.UUID, payload User) (User, error)
	delete(ctx context.Context, id uuid.UUID) error
	changePassword(ctx context.Context, id uuid.UUID, payload string) error
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}
