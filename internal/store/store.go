package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/config"
	"github.com/satriaardiperdana-2020/go-save-json-postgresql/internal/repository/postgresql"
)

type Store struct {
	*postgresql.Queries
	pool *pgxpool.Pool
}

// NewConnection creates a new database connection pool
func NewConnection(cfg *config.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), cfg.Database.URL)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}

// NewStore creates a new Store with queries
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		Queries: postgresql.New(pool),
		pool:    pool,
	}
}

// Close closes the database connection pool
func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}
