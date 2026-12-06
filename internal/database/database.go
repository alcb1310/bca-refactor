package database

import (
	"database/sql"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Service struct {
	DB *sql.DB
}

func NewDatabaseService(connStr string) *Service {
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}

	return &Service{
		DB: db,
	}
}
