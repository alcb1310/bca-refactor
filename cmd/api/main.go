package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/alcb1310/bca-refactor/internal/database"
	"github.com/alcb1310/bca-refactor/internal/modules/users"
	_ "github.com/joho/godotenv/autoload"
)

var (
	databaseName = os.Getenv("DB_DATABASE")
	password     = os.Getenv("DB_PASSWORD")
	username     = os.Getenv("DB_USERNAME")
	databasePort = os.Getenv("DB_PORT")
	host         = os.Getenv("DB_HOST")
	port         = os.Getenv("PORT")
	secretKey    = os.Getenv("SECRET")
	env          = os.Getenv("APP_ENV")
	timezone     = os.Getenv("TIMEZONE")
)

var intTimezone int

func init() {
	environmentValidation()
	loggerSetup(env)
}

func main() {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", username, password, host, databasePort, databaseName)
	db := database.NewDatabaseService(connStr)

	userRepo := users.NewRepository(db)
	userSvc := users.NewService(userRepo)
	userHandler := users.NewHandler(userSvc)

	mux := http.NewServeMux()

	userHandler.Register(mux)

	s := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	slog.Info("Server running", "port", s.Addr)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Error initializing the server", "error", err)
	}
}
