// Package migrations owns yoneda's versioned database schema. The SQL is
// embedded, so the binary has no runtime filesystem dependency.
//
// Every table lives in the PostgreSQL schema `yoneda`, and so does goose's
// version table.
//
// A migration that is in a release is never edited. Add a new one.
// Migrations no release has yet may be folded into one before the next.
// `mise run lint:migrations` enforces this.
package migrations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed sql/*.sql
var embedded embed.FS

// Schema is the PostgreSQL schema yoneda owns.
const Schema = "yoneda"

// versionTable is goose's record of applied migrations.
const versionTable = Schema + ".goose_db_version"

// Status is the state of the schema in a database.
type Status struct {
	// Version is the newest applied migration, 0 when none is applied.
	Version int64
	// Pending counts migrations that have not been applied.
	Pending int
}

// Up creates the schema if needed and applies every pending migration.
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	// Schema is a constant, not input.
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+Schema); err != nil {
		return fmt.Errorf("migrations: create schema: %w", err)
	}
	return withProvider(pool, func(p *goose.Provider) error {
		if _, err := p.Up(ctx); err != nil {
			return fmt.Errorf("migrations: up: %w", err)
		}
		return nil
	})
}

// Read reports the applied version and the pending count without changing
// the database. A database that was never migrated reports version 0 with
// every migration pending.
//
// It reads the version table directly: goose's own status calls create the
// version table when it is missing, and reading must not write, since the
// role yonedad serves with may not be allowed to.
func Read(ctx context.Context, pool *pgxpool.Pool) (Status, error) {
	var st Status
	var sources []*goose.Source
	if err := withProvider(pool, func(p *goose.Provider) error {
		sources = p.ListSources()
		return nil
	}); err != nil {
		return st, err
	}

	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", versionTable).Scan(&exists); err != nil {
		return st, fmt.Errorf("migrations: look up version table: %w", err)
	}
	applied := map[int64]bool{}
	if exists {
		// versionTable is a constant.
		rows, err := pool.Query(ctx, "SELECT version_id FROM "+versionTable+" WHERE is_applied")
		if err != nil {
			return st, fmt.Errorf("migrations: read version table: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var v int64
			if err := rows.Scan(&v); err != nil {
				return st, fmt.Errorf("migrations: read version table: %w", err)
			}
			applied[v] = true
		}
		if err := rows.Err(); err != nil {
			return st, fmt.Errorf("migrations: read version table: %w", err)
		}
	}
	for _, src := range sources {
		if !applied[src.Version] {
			st.Pending++
		} else if src.Version > st.Version {
			st.Version = src.Version
		}
	}
	return st, nil
}

// withProvider runs fn with a goose provider over the embedded migrations.
func withProvider(pool *pgxpool.Pool, fn func(*goose.Provider) error) error {
	sub, err := fs.Sub(embedded, "sql")
	if err != nil {
		// The directory is embedded at build time; this cannot fail.
		panic(err)
	}
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, db, sub,
		goose.WithTableName(versionTable),
		// Only the embedded SQL files count; Go migrations registered
		// globally by some other package must not leak in.
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	return fn(p)
}
