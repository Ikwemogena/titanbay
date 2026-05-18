package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Ikwemogena/titanbay/internal/api"
	"github.com/Ikwemogena/titanbay/internal/db"
	pgrepo "github.com/Ikwemogena/titanbay/internal/repository/postgres"
)

type Config struct {
	Addr     string
	Database string
}

func LoadConfig() Config {
	addr := getenv("APP_ADDR", ":8080")
	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/titanbay?sslmode=disable")
	return Config{Addr: addr, Database: dsn}
}

func Run(ctx context.Context) error {
	cfg := LoadConfig()

	dbConn, err := sql.Open("pgx", cfg.Database)
	if err != nil {
		return err
	}
	defer dbConn.Close()

	dbConn.SetMaxOpenConns(10)
	dbConn.SetMaxIdleConns(5)
	dbConn.SetConnMaxLifetime(30 * time.Minute)

	if err := dbConn.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	if err := db.EnsureSchemaFromFile(ctx, dbConn, "db/schema.sql"); err != nil {
		return err
	}
	if err := db.EnsureSQLFromFile(ctx, dbConn, "db/seed.sql"); err != nil {
		return err
	}

	repo := pgrepo.New(dbConn)
	svc := api.NewService(repo)
	handler := api.NewHandler(svc)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
