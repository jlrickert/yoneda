package config_test

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/config"
)

const (
	testURL  = "postgres://app:app-password@db.example.internal:5432/yoneda"     //nolint:gosec // example value, not a credential
	ownerURL = "postgres://owner:owner-password@db.example.internal:5432/yoneda" //nolint:gosec // example value, not a credential
)

func newRuntime(t *testing.T) *toolkit.Runtime {
	t.Helper()
	rt, err := toolkit.NewTestRuntime(t.TempDir(), "/home/tester", "tester")
	require.NoError(t, err)
	return rt
}

func TestLoadDefaultsAndOverride(t *testing.T) {
	rt := newRuntime(t)

	cfg, err := config.Load(rt)
	require.NoError(t, err)
	require.Equal(t, config.DefaultListen, cfg.Listen)
	require.True(t, cfg.DatabaseURL.Empty())

	require.NoError(t, rt.Set(config.EnvListen, "127.0.0.1:9999"))
	cfg, err = config.Load(rt)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:9999", cfg.Listen)
}

// Rule: a database URL is removed from the environment once it is read.
func TestDatabaseURLFromEnvIsUnset(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL, testURL))

	cfg, err := config.Load(rt)
	require.NoError(t, err)
	require.Equal(t, testURL, cfg.DatabaseURL.Reveal())
	require.Empty(t, rt.Get(config.EnvDatabaseURL))
}

// Rule: migrate connects with its own URL when one is set, and otherwise
// with the one yonedad serves from.
func TestMigrateURLFallsBackToDatabaseURL(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL, testURL))
	db, err := config.LoadDatabase(rt)
	require.NoError(t, err)
	require.Equal(t, testURL, db.MigrateDatabaseURL.Reveal())

	require.NoError(t, rt.Set(config.EnvDatabaseURL, testURL))
	require.NoError(t, rt.Set(config.EnvMigrateDatabaseURL, ownerURL))
	db, err = config.LoadDatabase(rt)
	require.NoError(t, err)
	require.Equal(t, testURL, db.DatabaseURL.Reveal())
	require.Equal(t, ownerURL, db.MigrateDatabaseURL.Reveal())
}

// Rule: the _FILE form is read, trimmed, and removed from the environment.
func TestDatabaseURLFromFile(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.WriteFile("db-url", []byte(testURL+"\n"), 0o600))
	require.NoError(t, rt.Set(config.EnvDatabaseURL+"_FILE", "db-url"))

	cfg, err := config.Load(rt)
	require.NoError(t, err)
	require.Equal(t, testURL, cfg.DatabaseURL.Reveal())
	require.Empty(t, rt.Get(config.EnvDatabaseURL+"_FILE"))
}

// Rule: setting both forms is refused, and the refusal does not quote the
// secret.
func TestDatabaseURLBothFormsIsAnError(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.WriteFile("db-url", []byte(testURL), 0o600))
	require.NoError(t, rt.Set(config.EnvDatabaseURL+"_FILE", "db-url"))
	require.NoError(t, rt.Set(config.EnvDatabaseURL, testURL))

	_, err := config.Load(rt)
	require.ErrorContains(t, err, "not both")
	require.NotContains(t, err.Error(), "app-password")
}

// Rule: a _FILE that is missing or empty is an error naming the variable.
func TestDatabaseURLFileErrors(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL+"_FILE", "missing"))
	_, err := config.Load(rt)
	require.ErrorContains(t, err, config.EnvDatabaseURL+"_FILE")

	require.NoError(t, rt.WriteFile("empty", []byte("\n"), 0o600))
	require.NoError(t, rt.Set(config.EnvDatabaseURL+"_FILE", "empty"))
	_, err = config.Load(rt)
	require.ErrorContains(t, err, "empty")
}

// Rule: a secret never prints its value, however it is formatted or logged.
func TestSecretNeverPrints(t *testing.T) {
	rt := newRuntime(t)
	require.NoError(t, rt.Set(config.EnvDatabaseURL, testURL))
	cfg, err := config.Load(rt)
	require.NoError(t, err)

	var logged strings.Builder
	slog.New(slog.NewTextHandler(&logged, nil)).Info("config", "db", cfg.DatabaseURL, "cfg", cfg)
	for _, out := range []string{
		fmt.Sprint(cfg.DatabaseURL),
		fmt.Sprintf("%v %+v %#v", cfg, cfg, cfg),
		logged.String(),
	} {
		require.NotContains(t, out, "app-password")
	}
}

// Rule: the component gallery is for development: it is on only when
// YONEDA_DEV_GALLERY is exactly 1.
func TestDevGalleryIsOffUnlessSetToOne(t *testing.T) {
	for value, want := range map[string]bool{"": false, "0": false, "true": false, "yes": false, "1": true, " 1 ": true} {
		rt := newRuntime(t)
		require.NoError(t, rt.Set(config.EnvDevGallery, value))
		cfg, err := config.Load(rt)
		require.NoError(t, err)
		require.Equal(t, want, cfg.DevGallery, "YONEDA_DEV_GALLERY=%q", value)
	}
}

// Rule: the directory the web interface's files are read from in
// development comes from YONEDA_DEV_UI_DIR, and is unset by default.
func TestDevUIDirIsReadAndTrimmed(t *testing.T) {
	rt := newRuntime(t)
	cfg, err := config.Load(rt)
	require.NoError(t, err)
	require.Empty(t, cfg.DevUIDir)

	require.NoError(t, rt.Set(config.EnvDevUIDir, " internal/ui "))
	cfg, err = config.Load(rt)
	require.NoError(t, err)
	require.Equal(t, "internal/ui", cfg.DevUIDir)
}
