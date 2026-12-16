// Point d'entrée de l'API Atelier Zéro.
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

	"github.com/beezzy-coach/atelier-zero/api/internal/config"
	"github.com/beezzy-coach/atelier-zero/api/internal/db"
	"github.com/beezzy-coach/atelier-zero/api/internal/httpapi"
	"github.com/beezzy-coach/atelier-zero/api/internal/seed"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))
	if err := run(); err != nil {
		slog.Error("arrêt de l'API", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings := config.Load()

	factory, err := config.LoadFactory(settings.FactoryDir)
	if err != nil {
		return err
	}

	pool, err := db.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	if err := seed.Run(ctx, pool, factory, settings.SeedDays); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + settings.Port,
		Handler:           (&httpapi.Server{DB: pool}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	slog.Info("API démarrée", "port", settings.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
