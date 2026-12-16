package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"book-service/internal/admin"
	"book-service/internal/book"
	"book-service/internal/config"
	"book-service/internal/httphandler"
	"book-service/internal/postgres"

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
		log.Fatal(err)
	}
	defer db.Close()

	bookR := postgres.NewBookRepo(db)
	bookS := book.NewBookService(bookR)

	adminR := postgres.NewAdminRepo(db)
	adminS := admin.NewAdminService(adminR)

	server := &http.Server{
		Addr:    ":8082",
		Handler: httphandler.GetRoutes(bookS, adminS, cfg.JwtSecret),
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
