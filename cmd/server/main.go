// Command server starts the monitoring backend: it ingests readings
// pushed by DAQs, stores them in PostGIS, and exposes them for a UI to
// query.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/osechet/monitor/internal/adapters/inbound/daqhttp"
	"github.com/osechet/monitor/internal/adapters/inbound/uihttp"
	"github.com/osechet/monitor/internal/adapters/outbound/postgis"
	"github.com/osechet/monitor/internal/core/services"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(log); err != nil {
		log.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbURL := getEnv("DATABASE_URL", "postgres://monitor:monitor@localhost:5432/monitor")
	addr := getEnv("HTTP_ADDR", ":8080")

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return err
	}

	// Driven adapter: PostGIS repository implementing ports.DAQRepository.
	repo := postgis.New(pool)

	// Core service: implements both the ingestion and query driving ports
	// on top of the repository driven port.
	daqService := services.NewDAQService(repo)

	// Driving adapters: HTTP handlers for DAQs (ingestion) and the UI (query).
	mux := http.NewServeMux()
	daqhttp.NewHandler(daqService, log).Register(mux)
	uihttp.NewHandler(daqService, log).Register(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
