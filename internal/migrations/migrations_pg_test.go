package migrations_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/migrations"
	"github.com/jlrickert/yoneda/internal/testutil"
)

// Rule: reading the status of a database that was never migrated changes
// nothing in it, so yonedad can check with a role that may not write.
func TestReadOnAnUnmigratedDatabaseWritesNothing(t *testing.T) {
	pool := testutil.NewPool(t)
	ctx := t.Context()

	st, err := migrations.Read(ctx, pool)
	require.NoError(t, err)
	require.Zero(t, st.Version)
	require.Positive(t, st.Pending)

	var exists bool
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = $1)", migrations.Schema).Scan(&exists))
	require.False(t, exists, "reading status must not create the schema")
}

// Rule: applying migrations twice is the same as applying them once, and
// leaves nothing pending.
func TestUpIsIdempotent(t *testing.T) {
	pool := testutil.NewPool(t)
	ctx := t.Context()

	require.NoError(t, migrations.Up(ctx, pool))
	require.NoError(t, migrations.Up(ctx, pool))

	st, err := migrations.Read(ctx, pool)
	require.NoError(t, err)
	require.GreaterOrEqual(t, st.Version, int64(1))
	require.Zero(t, st.Pending)
}
