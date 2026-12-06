package main

import (
	"log"
	"log/slog"
	"net/http"
)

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
