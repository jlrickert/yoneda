package main

import (
	"path/filepath"
	"testing"

	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/stretchr/testify/require"
)

const stateDir = "/state"

// newRuntime returns a runtime with an empty environment and a state
// directory that remembers nothing yet.
func newRuntime(t *testing.T) *toolkit.Runtime {
	t.Helper()
	rt, err := toolkit.NewTestRuntime(t.TempDir(), "/home/tester", "tester")
	require.NoError(t, err)
	require.NoError(t, rt.Mkdir(stateDir, 0o755, true))
	require.NoError(t, rt.Set(envState, stateDir))
	return rt
}

func remember(t *testing.T, rt *toolkit.Runtime, name string) {
	t.Helper()
	require.NoError(t, rt.WriteFile(filepath.Join(stateDir, stateFile), []byte(name+"\n"), 0o644))
}

// Rule: the fixture is the argument, then YONEDA_DEV_FIXTURE, then the one
// seeded last, then solo.
func TestChooseOrder(t *testing.T) {
	t.Run("solo when nothing says otherwise", func(t *testing.T) {
		name, err := choose(newRuntime(t), nil)
		require.NoError(t, err)
		require.Equal(t, "solo", name)
	})
	t.Run("the one seeded last", func(t *testing.T) {
		rt := newRuntime(t)
		remember(t, rt, "team")
		name, err := choose(rt, nil)
		require.NoError(t, err)
		require.Equal(t, "team", name)
	})
	t.Run("the environment beats the one seeded last", func(t *testing.T) {
		rt := newRuntime(t)
		remember(t, rt, "team")
		require.NoError(t, rt.Set(envFixture, "full"))
		name, err := choose(rt, nil)
		require.NoError(t, err)
		require.Equal(t, "full", name)
	})
	t.Run("the argument beats both", func(t *testing.T) {
		rt := newRuntime(t)
		remember(t, rt, "team")
		require.NoError(t, rt.Set(envFixture, "full"))
		name, err := choose(rt, []string{"solo"})
		require.NoError(t, err)
		require.Equal(t, "solo", name)
	})
}

// Rule: a fixture that does not exist is refused, wherever its name came
// from, and the error lists the ones that do.
func TestChooseRefusesAnUnknownFixture(t *testing.T) {
	const want = "the fixtures are full, solo, team"

	_, err := choose(newRuntime(t), []string{"nope"})
	require.ErrorContains(t, err, `"nope"`)
	require.ErrorContains(t, err, want)

	rt := newRuntime(t)
	require.NoError(t, rt.Set(envFixture, "nope"))
	_, err = choose(rt, nil)
	require.ErrorContains(t, err, want)

	rt = newRuntime(t)
	remember(t, rt, "nope")
	_, err = choose(rt, nil)
	require.ErrorContains(t, err, want)
}

func TestRunNeedsADatabase(t *testing.T) {
	err := run(t.Context(), newRuntime(t), nil)
	require.ErrorContains(t, err, "YONEDA_DATABASE_URL")
}

func TestRunTakesOneFixture(t *testing.T) {
	err := run(t.Context(), newRuntime(t), []string{"solo", "team"})
	require.ErrorContains(t, err, "usage")
}
