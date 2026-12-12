package main

import (
	"context"
	"fmt"
	"http-opt/internal/api"
	"http-opt/internal/services"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to start", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("load env: %w", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s",
		os.Getenv("OPT_DATABASE_USER"),
		os.Getenv("OPT_DATABASE_PASSWORD"),
		os.Getenv("OPT_DATABASE_HOST"),
		os.Getenv("OPT_DATABASE_PORT"),
		os.Getenv("OPT_DATABASE_NAME"),
	))
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}

	app := api.Api{
		Router:       chi.NewMux(),
		ContaService: services.NewContaService(pool),
	}
	app.BindRoutes()

	addr := ":8080"
	slog.Info("starting server", "addr", addr)
	return http.ListenAndServe(addr, app.Router)
}
