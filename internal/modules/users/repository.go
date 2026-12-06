package users

import "github.com/alcb1310/bca-refactor/internal/database"

type DatabaseRepository struct {
	db database.Service
}

func NewRepository(db database.Service) *DatabaseRepository {
	return &DatabaseRepository{db: db}
}
