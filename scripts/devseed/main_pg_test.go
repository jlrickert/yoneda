package main

import (
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/config"
	"github.com/jlrickert/yoneda/internal/migrations"
	"github.com/jlrickert/yoneda/internal/testutil"
)

// Rule: devseed never seeds a database whose schema is behind, and
// remembers no fixture when it refuses.
func TestRunRefusesPendingMigrations(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL, testutil.NewDB(t)))

	err := run(t.Context(), rt, []string{"team"})
	require.ErrorContains(t, err, "yonedad migrate up")

	name, err := choose(rt, nil)
	require.NoError(t, err)
	require.Equal(t, "solo", name)
}

// Rule: devseed remembers the fixture it seeded, so a later run with no
// fixture named seeds that one again.
func TestRunRemembersTheFixture(t *testing.T) {
	url := testutil.NewDB(t)
	pool, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	require.NoError(t, migrations.Up(t.Context(), pool))
	pool.Close()

	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL, url))
	require.NoError(t, run(t.Context(), rt, []string{"team"}))

	data, err := rt.ReadFile(filepath.Join(stateDir, stateFile))
	require.NoError(t, err)
	require.Equal(t, "team\n", string(data))

	// LoadDatabase unsets the URL once it has read it.
	require.NoError(t, rt.Set(config.EnvDatabaseURL, url))
	require.NoError(t, run(t.Context(), rt, nil))
	name, err := choose(rt, nil)
	require.NoError(t, err)
	require.Equal(t, "team", name)
}
