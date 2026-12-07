package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

const (
	port = "8080"

	dbMaxOpenConns    = 25
	dbMaxIdleConns    = 25
	dbConnMaxLifetime = 5 * time.Minute
	dbConnMaxIdleTime = 5 * time.Minute

	shutdownTimeout = 9 * time.Second
)

func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}

func main() {
	dotenvErr := godotenv.Load()

	logLevel, err := resolveLogLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		fatal("invalid LOG_LEVEL", "error", err)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})))

	if dotenvErr != nil {
		slog.Warn("no .env file found; using environment and defaults")
	}
	//If you don't want to use defaults, please make a .env like the .env.example file
	//
	//These defaults are only so that the repo can be cloned and immediately run
	//This would not be used in real deployment, only added for ease of use
	//so that potential employers can easily run the repo and test

	envPlatform := os.Getenv("PLATFORM")
	if envPlatform == "" {
		envPlatform = "dev"
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		if envPlatform == "docker" {
			fatal("DB_URL must be set when PLATFORM=docker")
		}
		// Intentionally hardcoded so local development works after cloning.
		// #nosec G101 -- development fallback
		dbUrl = "postgres://postgres:12345@localhost:5432/ironlog?sslmode=disable"
	}

	secretKey, err := resolveJWTSecret(os.Getenv("JWT_SECRET"), envPlatform)
	if err != nil {
		fatal("invalid JWT configuration", "error", err)
	}

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		fatal("failed to open database", "error", err)
	}
	if err := db.Ping(); err != nil {
		fatal("cannot reach database", "error", err)
	}

	db.SetMaxOpenConns(dbMaxOpenConns)
	db.SetMaxIdleConns(dbMaxIdleConns)
	db.SetConnMaxLifetime(dbConnMaxLifetime)
	db.SetConnMaxIdleTime(dbConnMaxIdleTime)

	data := database.New(db)

	if deleted, err := data.DeleteExpiredRefreshTokens(context.Background()); err != nil {
		slog.Error("failed to delete expired refresh tokens", "error", err)
	} else if deleted > 0 {
		// #nosec G706 -- deleted is an int64 RowsAffected count, not user input
		slog.Info("deleted expired refresh tokens", "count", deleted)
	}

	adminIDs, err := resolveAdminUserIDs(os.Getenv("ADMIN_USER_IDS"))
	if err != nil {
		fatal("invalid ADMIN_USER_IDS", "error", err)
	}
	trustProxy, err := resolveTrustProxy(os.Getenv("TRUST_PROXY"))
	if err != nil {
		fatal("invalid TRUST_PROXY", "error", err)
	}

	apiCfg := apiConfig{
		db:           data,
		dbConn:       db,
		platform:     envPlatform,
		jwtSecret:    secretKey,
		adminUserIDs: adminIDs,
		trustProxy:   trustProxy,
		rateLimiter:  newAuthRateLimiter(),
	}
	srv := http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(&apiCfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	exitCode := 0
	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			exitCode = 1
		}
	case <-ctx.Done():
		slog.Info("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		err := srv.Shutdown(shutdownCtx)
		cancel()
		if err != nil {
			slog.Error("graceful shutdown failed", "error", err)
			_ = srv.Close()
			exitCode = 1
		}
	}

	if err := db.Close(); err != nil {
		slog.Error("failed to close database", "error", err)
		exitCode = 1
	}

	slog.Info("server stopped")
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
