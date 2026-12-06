package users

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	ListUsers(ctx context.Context) ([]User, error)
	UserByID(ctx context.Context, id uuid.UUID) (User, error)
	CreateUser(ctx context.Context, payload UserCreate) (User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, payload User) (User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	ChangePassword(ctx context.Context, id uuid.UUID, payload string) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) list(ctx context.Context) ([]User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *Service) byID(ctx context.Context, id uuid.UUID) (User, error) {
	return s.repo.UserByID(ctx, id)
}
