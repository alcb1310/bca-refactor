package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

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
	mux := http.NewServeMux()

	s := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	slog.Info("Server running", "port", s.Addr)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("Error initializing the server", "error", err)
	}
}
