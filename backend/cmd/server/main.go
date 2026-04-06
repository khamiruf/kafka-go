package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"kafka-go/internal/handler"
	"kafka-go/internal/middleware"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", handler.Home)
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/hello", handler.Hello)
	mux.HandleFunc("POST /api/echo", handler.Echo)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	wrapped := middleware.CORS(middleware.Logging(logger, mux))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      wrapped,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	logger.Info("server starting", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
