package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"user-service/internal/admin"
	"user-service/internal/auth"
	"user-service/internal/config"
	"user-service/internal/handler"
	"user-service/internal/postgres"
	"user-service/internal/user"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(err)
	}

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	notify, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	db, err := postgres.NewPostgresPool(ctx, cfg.DbUrl)
	if err != nil {
		log.Println(err)
	}
	defer db.Close()

	jwtAuth := auth.NewJwtAuth(cfg.JwtSecret, cfg.JwtAccessTtl, cfg.JwtRefreshTtl)

	userR := postgres.NewUserRepo(db)
	userS := user.NewUserService(userR, jwtAuth)

	adminR := postgres.NewAdminRepo(db)
	adminS := admin.NewAdminService(adminR)

	server := &http.Server{
		Addr:    ":8081",
		Handler: handler.GetRoutes(userS, adminS, jwtAuth),
	}

	go func() {
		log.Println("Starting")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-notify.Done()
	cancel()
	log.Println("Shutdown signal")

	stopCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()

	if err := server.Shutdown(stopCtx); err != nil {
		log.Fatal(err)
	}

	log.Println("Stopped")
}
