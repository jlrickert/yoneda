package migrations

import (
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/testutil"
)

// Rule: every migration can be undone, and applied again after it is.
func TestEveryMigrationRollsBackAndForward(t *testing.T) {
	pool := testutil.NewPool(t)
	ctx := t.Context()

	require.NoError(t, Up(ctx, pool))
	require.NoError(t, withProvider(pool, func(p *goose.Provider) error {
		_, err := p.DownTo(ctx, 0)
		return err
	}))
	st, err := Read(ctx, pool)
	require.NoError(t, err)
	require.Zero(t, st.Version, "every migration was undone")

	require.NoError(t, Up(ctx, pool))
	st, err = Read(ctx, pool)
	require.NoError(t, err)
	require.Zero(t, st.Pending)
}
