package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"example/sub-manager/internal/config"
	"example/sub-manager/internal/repository"
	"example/sub-manager/internal/service"
	appHttp "example/sub-manager/internal/transport/http"
	"example/sub-manager/internal/transport/http/handler"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	ctx := context.Background()
	cfg := config.Load()

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	repo := repository.NewSubscriptionRepo(pool)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(svc)

	router := appHttp.NewRouter(h)

	serverAddr := fmt.Sprintf(":%d", cfg.App.Port)
	http.ListenAndServe(serverAddr, router)
}
