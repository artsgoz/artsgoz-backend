package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/artsgoz/artsgoz-backend/config"
	"github.com/artsgoz/artsgoz-backend/internal/modules/contact"
	contactrest "github.com/artsgoz/artsgoz-backend/internal/modules/contact/interface/rest"
	"github.com/artsgoz/artsgoz-backend/internal/platform/auth"
	"github.com/artsgoz/artsgoz-backend/internal/platform/httpserver"
	"github.com/artsgoz/artsgoz-backend/internal/platform/postgres"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := config.LoadFromSecretManager(ctx); err != nil {
		log.Fatalf("load secrets: %v", err)
	}

	pool, err := postgres.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	contactMod := contact.New(pool)

	app := httpserver.New()
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")
	contactrest.RegisterRoutes(
		api,
		contactMod.Handler,
		auth.FirebaseAuthMiddleware(),
		auth.RequireAdmin(pool),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Printf("server stopped: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
