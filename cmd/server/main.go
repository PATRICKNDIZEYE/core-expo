// Expo Hub HTTP server — single-binary entry point.
//
// Boot sequence:
//  1. Parse config (env + .env).
//  2. Open pgx pool with connection health check.
//  3. Load HTML templates from the embedded FS.
//  4. Start the analytics ingestor (buffered goroutine).
//  5. Serve HTTP with a graceful shutdown on SIGINT/SIGTERM.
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

	"github.com/patrickndizeye/expo-hub/internal/analytics"
	"github.com/patrickndizeye/expo-hub/internal/config"
	"github.com/patrickndizeye/expo-hub/internal/db"
	httpapp "github.com/patrickndizeye/expo-hub/internal/http"
	"github.com/patrickndizeye/expo-hub/internal/http/templates"
	"github.com/patrickndizeye/expo-hub/internal/payments"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", slog.Any("err", err))
		os.Exit(2)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("db open", slog.Any("err", err))
		os.Exit(2)
	}
	deps := db.NewDeps(pool)
	defer deps.Close()

	tpl, err := templates.Load()
	if err != nil {
		log.Error("templates", slog.Any("err", err))
		os.Exit(2)
	}

	live := analytics.NewLiveBus()
	ing := analytics.NewIngestor(deps.Analytics, log, live)
	ing.Start(ctx)
	defer ing.Stop()

	// Periodic session GC keeps the sessions table trim without a cron job.
	go sessionGC(ctx, log, deps)

	// XentriPay: reconcile PENDING collections in the background.
	pay := payments.New(cfg.XentriPayBaseURL, cfg.XentriPayKey, log)
	payments.StartPoller(ctx, pay, deps.Payments, deps.DealBoosts, log)

	srv := &httpapp.Server{
		Cfg:  cfg,
		Log:  log,
		DB:   deps,
		Tpl:  tpl,
		Ing:  ing,
		Live: live,
		Pay:  pay,
	}

	read, write, idle := httpapp.ReadTimeouts()
	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       read,
		WriteTimeout:      write,
		IdleTimeout:       idle,
	}

	go func() {
		log.Info("listening", slog.String("addr", cfg.HTTPAddr), slog.String("env", cfg.Env))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http", slog.Any("err", err))
			cancel()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, sc := context.WithTimeout(context.Background(), 10*time.Second)
	defer sc()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", slog.Any("err", err))
	}
}

// sessionGC deletes expired session rows every 15 minutes. Runs in-process to
// avoid the operational cost of a separate cron system for this one small job.
func sessionGC(ctx context.Context, log *slog.Logger, d *db.Deps) {
	t := time.NewTicker(15 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := d.Sessions.PurgeExpired(ctx); err != nil {
				log.Warn("session gc", slog.Any("err", err))
			}
		}
	}
}
