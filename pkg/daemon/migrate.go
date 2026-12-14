package daemon

import (
	"context"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/spf13/cobra"

	"github.com/jlrickert/yoneda/internal/config"
	"github.com/jlrickert/yoneda/internal/db"
	"github.com/jlrickert/yoneda/internal/migrations"
)

// migrateCmd applies and inspects database migrations. It connects with the
// migration URL, which is meant for a role that owns the schema, and falls
// back to the runtime URL.
func migrateCmd(rt *toolkit.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Apply or inspect database migrations",
	}

	// run opens the pool and hands it to fn.
	run := func(fn func(ctx context.Context, pool *pgxpool.Pool, out io.Writer) error) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, _ []string) error {
			// Only the database settings: a mistake in a setting `serve`
			// uses must not keep the schema from being migrated.
			cfg, err := config.LoadDatabase(rt)
			if err != nil {
				return err
			}
			if cfg.MigrateDatabaseURL.Empty() {
				return fmt.Errorf("set %s or %s (or their _FILE forms) to run migrations", config.EnvMigrateDatabaseURL, config.EnvDatabaseURL)
			}
			pool, err := db.Open(cmd.Context(), cfg.MigrateDatabaseURL.Reveal())
			if err != nil {
				return err
			}
			defer pool.Close()
			return fn(cmd.Context(), pool, cmd.OutOrStdout())
		}
	}

	status := func(ctx context.Context, pool *pgxpool.Pool, out io.Writer) error {
		st, err := migrations.Read(ctx, pool)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "version %d, %d pending\n", st.Version, st.Pending)
		return err
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "up",
			Short: "Apply all pending migrations",
			Args:  cobra.NoArgs,
			RunE: run(func(ctx context.Context, pool *pgxpool.Pool, out io.Writer) error {
				if err := migrations.Up(ctx, pool); err != nil {
					return err
				}
				return status(ctx, pool, out)
			}),
		},
		&cobra.Command{
			Use:   "status",
			Short: "Show the applied version and how many migrations are pending",
			Args:  cobra.NoArgs,
			RunE:  run(status),
		},
	)
	return cmd
}
