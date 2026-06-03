package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"example/sub-manager/internal/config"
	"example/sub-manager/internal/repository"
	"example/sub-manager/internal/service"
	appHttp "example/sub-manager/internal/transport/http"
	"example/sub-manager/internal/transport/http/handler"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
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
		log.Fatalf("failed to connect to db: %v", err)
	}

	repo := repository.NewSubscriptionRepo(pool)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(svc)

	router := appHttp.NewRouter(h)

	http.ListenAndServe(":8080", router)
}
