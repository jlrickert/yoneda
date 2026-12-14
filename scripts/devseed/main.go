// Command devseed fills a development database with made-up data to try
// yoneda against. The compose stack runs it; it is never part of a release.
//
//	devseed [fixture]
//
// The fixture is the one named, or else the one YONEDA_DEV_FIXTURE names, or
// else the one seeded last, kept in DEVSEED_STATE_DIR, or else solo. It
// seeds the database at YONEDA_DATABASE_URL, which must be migrated. What is
// already there is left alone, so seeding twice is safe.
//
// Each fixture is a function in the table below. A memory feature adds its
// made-up data to the fixtures it belongs in as it lands.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlrickert/cli-toolkit/toolkit"

	"github.com/jlrickert/yoneda/internal/config"
	"github.com/jlrickert/yoneda/internal/db"
	"github.com/jlrickert/yoneda/internal/migrations"
)

const (
	envFixture = "YONEDA_DEV_FIXTURE"
	envState   = "DEVSEED_STATE_DIR"
	stateFile  = "fixture"
)

// fixture seeds one kind of development database. It writes what it did
// to out.
type fixture func(ctx context.Context, pool *pgxpool.Pool, out io.Writer) error

// fixtures are the ones `mise run stack:<name>` can start over with.
var fixtures = map[string]fixture{
	// You alone, with an empty memory.
	"solo": func(context.Context, *pgxpool.Pool, io.Writer) error { return nil },
	// You and made-up people sharing skills through groups, roles and
	// policies.
	"team": nothing("team"),
	// Every fixture together.
	"full": nothing("full"),
}

// nothing stands in for a fixture whose data does not exist yet.
func nothing(name string) fixture {
	return func(_ context.Context, _ *pgxpool.Pool, out io.Writer) error {
		_, err := fmt.Fprintf(out, "devseed: the fixture %s has nothing to seed yet\n", name)
		return err
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rt, err := toolkit.NewRuntime()
	if err == nil {
		err = run(ctx, rt, os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "devseed:", err)
		os.Exit(1)
	}
}

// run seeds the fixture args and rt's environment choose.
func run(ctx context.Context, rt *toolkit.Runtime, args []string) error {
	if len(args) > 1 {
		return errors.New("usage: devseed [fixture]")
	}
	name, err := choose(rt, args)
	if err != nil {
		return err
	}

	cfg, err := config.LoadDatabase(rt)
	if err != nil {
		return err
	}
	if cfg.DatabaseURL.Empty() {
		return fmt.Errorf("set %s", config.EnvDatabaseURL)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL.Reveal())
	if err != nil {
		return err
	}
	defer pool.Close()

	st, err := migrations.Read(ctx, pool)
	if err != nil {
		return err
	}
	if st.Pending > 0 {
		return fmt.Errorf("the database has %d pending migrations: run `yonedad migrate up` first", st.Pending)
	}

	out := rt.Stream().Out
	if err := fixtures[name](ctx, pool, out); err != nil {
		return fmt.Errorf("seed %s: %w", name, err)
	}
	if dir := rt.Get(envState); dir != "" {
		if err := rt.WriteFile(filepath.Join(dir, stateFile), []byte(name+"\n"), 0o644); err != nil {
			return fmt.Errorf("remember the fixture: %w", err)
		}
	}
	_, err = fmt.Fprintf(out, "devseed: seeded the fixture %s\n", name)
	return err
}

// choose picks the fixture: the argument, then YONEDA_DEV_FIXTURE, then the
// one seeded last, then solo.
func choose(rt *toolkit.Runtime, args []string) (string, error) {
	name := ""
	switch {
	case len(args) == 1:
		name = args[0]
	case rt.Get(envFixture) != "":
		name = rt.Get(envFixture)
	case rt.Get(envState) != "":
		data, err := rt.ReadFile(filepath.Join(rt.Get(envState), stateFile))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read the fixture seeded last: %w", err)
		}
		name = strings.TrimSpace(string(data))
	}
	if name == "" {
		name = "solo"
	}
	if _, ok := fixtures[name]; !ok {
		names := make([]string, 0, len(fixtures))
		for n := range fixtures {
			names = append(names, n)
		}
		slices.Sort(names)
		return "", fmt.Errorf("there is no fixture %q; the fixtures are %s", name, strings.Join(names, ", "))
	}
	return name, nil
}
