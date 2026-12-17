// Package db manages the Postgres connection pool and schema migrations.
package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a pool connected to cfg.DatabaseURL, pings once and
// returns the ready *pgxpool.Pool. It returns errors for non-database
// config problems only; a dead database is a fatal error the caller
// should handle.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.ParseConfig: %w", err)
	}
	poolCfg.MaxConns = 20
	poolCfg.MinConns = 2
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.NewWithConfig: %w", err)
	}
	// Ping once to fail fast if DB is unreachable.
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}
	log.Printf("database connected (pool max=%d)", poolCfg.MaxConns)
	return pool, nil
}

// RunMigrations reads the SQL files in order and executes them against
// the pool. This is simplistic: in production you would use a proper
// migration tool with version tracking.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, filePaths ...string) error {
	for _, p := range filePaths {
		content, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", p, err)
		}
		execCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_, err = pool.Exec(execCtx, string(content))
		cancel()
		if err != nil {
			return fmt.Errorf("execute migration %s: %w", p, err)
		}
		log.Printf("migration applied: %s", p)
	}
	return nil
}
