// Package db ouvre la connexion PostgreSQL et applique les migrations.
package db

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/beezzy-coach/atelier-zero/api/migrations"
)

// Connect ouvre un pool de connexions, en réessayant le temps que PostgreSQL démarre.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		pool, err := pgxpool.New(ctx, url)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				return pool, nil
			}
			pool.Close()
		}
		lastErr = err
		slog.Info("base de données pas encore prête, nouvel essai", "essai", attempt)
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("connexion à PostgreSQL impossible : %w", lastErr)
}

// Migrate applique tous les fichiers SQL embarqués, dans l'ordre alphabétique.
// Les scripts sont écrits pour pouvoir être rejoués (CREATE ... IF NOT EXISTS).
// TODO: À implémenter par le développeur (ATZ-033) — table schema_migrations pour n'appliquer chaque fichier qu'une fois.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	names, err := fs.Glob(migrations.Files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		sql, err := migrations.Files.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("migration %s : %w", name, err)
		}
		slog.Info("migration appliquée", "fichier", name)
	}
	return nil
}
