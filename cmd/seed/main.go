// Seed runner for artsgoz-backend Phase 1 mock data.
//
// Usage:
//
//	go run ./cmd/seed
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/platform/config"
	"github.com/artsgoz/artsgoz-backend/internal/platform/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := run(); err != nil {
		log.Printf("seed failed: %v", err)
		os.Exit(1)
	}
	log.Print("seed complete")
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	startupCtx, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()

	database, err := postgres.New(startupCtx, postgres.Config{
		Host: cfg.DBHost, Port: cfg.DBPort, User: cfg.DBUser,
		Password: cfg.DBPassword, Database: cfg.DBName, SSLMode: cfg.DBSSLMode,
	})
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	seedFiles := []string{
		filepath.Join("seeds", "cms_roles.sql"),
		filepath.Join("seeds", "phase1_m0_m3_mock_data.sql"),
		filepath.Join("seeds", "phase1_real_curricula.sql"),
		filepath.Join("seeds", "phase1_m5_internships_mock_data.sql"),
		filepath.Join("seeds", "phase1_m6_m7_mock_data.sql"),
		filepath.Join("seeds", "phase1_5_cms_mock_data.sql"),
	}

	seedCtx, cancelSeed := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelSeed()

	seedDB := database.DB.Session(&gorm.Session{
		Logger: logger.Default.LogMode(logger.Error),
	})

	for _, file := range seedFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("read seed %s: %w", file, err)
		}
		if err := seedDB.WithContext(seedCtx).Transaction(func(tx *gorm.DB) error {
			return tx.Exec(string(raw)).Error
		}); err != nil {
			return fmt.Errorf("execute seed %s: %w", file, err)
		}
		log.Printf("applied seed: %s", file)
	}

	return nil
}
