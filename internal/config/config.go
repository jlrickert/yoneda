// Package config loads yonedad's configuration from the environment.
//
// Every setting is a YONEDA_* environment variable. Secrets are read from
// *_FILE paths first, and both forms are removed from the process
// environment after they are read.
package config

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/jlrickert/cli-toolkit/toolkit"
)

// DefaultListen is the address yonedad binds when none is configured. It is
// loopback: yonedad speaks plain HTTP and expects a reverse proxy to
// terminate TLS.
const DefaultListen = "127.0.0.1:8090"

// Names of the settings. Each database URL also has a _FILE form.
const (
	EnvListen             = "YONEDA_LISTEN"
	EnvDatabaseURL        = "YONEDA_DATABASE_URL"
	EnvMigrateDatabaseURL = "YONEDA_MIGRATE_DATABASE_URL"
	// EnvDevGallery serves the web interface's component gallery when it
	// is "1". It is for people developing the interface.
	EnvDevGallery = "YONEDA_DEV_GALLERY"
	// EnvDevUIDir names a directory to read the web interface's templates
	// and static files from on every request, in place of the ones
	// embedded in the binary. It is for people developing the interface.
	EnvDevUIDir = "YONEDA_DEV_UI_DIR"
)

// Config is yonedad's runtime configuration.
type Config struct {
	// Listen is the host:port the HTTP server binds.
	Listen string
	// DevGallery serves the web interface's component gallery.
	DevGallery bool
	// DevUIDir is the directory the web interface's files are read from
	// on every request. Empty means the embedded files.
	DevUIDir string
	Database
}

// Load reads the configuration from rt's environment.
func Load(rt *toolkit.Runtime) (*Config, error) {
	database, err := LoadDatabase(rt)
	if err != nil {
		return nil, err
	}
	return &Config{
		Listen:     getDefault(rt, EnvListen, DefaultListen),
		DevGallery: strings.TrimSpace(rt.Get(EnvDevGallery)) == "1",
		DevUIDir:   strings.TrimSpace(rt.Get(EnvDevUIDir)),
		Database:   database,
	}, nil
}

// Database is the part of the configuration that says where the database
// is. A command that only works on the database loads this and nothing
// else, so a mistake in a setting it does not use cannot stop it.
type Database struct {
	// DatabaseURL is the connection yonedad serves from. MigrateDatabaseURL
	// is the one `migrate` uses, meant for a role that owns the schema; it
	// falls back to DatabaseURL. Either is empty when unset.
	DatabaseURL, MigrateDatabaseURL Secret
}

// LoadDatabase reads the database settings from rt's environment and
// removes them from it.
func LoadDatabase(rt *toolkit.Runtime) (Database, error) {
	dbURL, err := loadSecret(rt, EnvDatabaseURL)
	if err != nil {
		return Database{}, err
	}
	migrateURL, err := loadSecret(rt, EnvMigrateDatabaseURL)
	if err != nil {
		return Database{}, err
	}
	if migrateURL.Empty() {
		migrateURL = dbURL
	}
	return Database{DatabaseURL: dbURL, MigrateDatabaseURL: migrateURL}, nil
}

func getDefault(rt *toolkit.Runtime, key, def string) string {
	if v := rt.Get(key); v != "" {
		return v
	}
	return def
}

// loadSecret reads the secret called name. The file named by name_FILE wins;
// setting both forms is an error, so a stale value cannot hide behind a new
// one. Both variables are unset afterwards.
func loadSecret(rt *toolkit.Runtime, name string) (Secret, error) {
	fileKey := name + "_FILE"
	path, plain := rt.Get(fileKey), rt.Get(name)
	defer func() {
		rt.Unset(name)
		rt.Unset(fileKey)
	}()

	switch {
	case path != "" && plain != "":
		return Secret{}, fmt.Errorf("config: set %s or %s, not both", name, fileKey)
	case path != "":
		data, err := rt.ReadFile(path)
		if err != nil {
			return Secret{}, fmt.Errorf("config: read %s: %w", fileKey, err)
		}
		v := strings.TrimSpace(string(data))
		if v == "" {
			return Secret{}, fmt.Errorf("config: the file named by %s is empty", fileKey)
		}
		return Secret{v: v}, nil
	default:
		return Secret{v: plain}, nil
	}
}

// Secret is a configuration value that must not be printed. Formatting,
// logging, or marshalling it yields a fixed placeholder; Reveal returns the
// value.
type Secret struct{ v string }

// Reveal returns the secret value. Pass it only to the thing that needs it.
func (s Secret) Reveal() string { return s.v }

// Empty reports whether no value was configured.
func (s Secret) Empty() bool { return s.v == "" }

func (Secret) String() string               { return "redacted" }
func (Secret) GoString() string             { return "config.Secret(redacted)" }
func (Secret) LogValue() slog.Value         { return slog.StringValue("redacted") }
func (Secret) MarshalText() ([]byte, error) { return []byte("redacted"), nil }
