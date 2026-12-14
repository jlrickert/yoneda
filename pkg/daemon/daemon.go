// Package daemon assembles yonedad.
//
// It is one of yoneda's two extension points (the other is pkg/client). A
// downstream build calls Main with its own extensions to produce a yonedad
// that carries extra HTTP routes, commands and admin pages:
//
//	func main() { os.Exit(daemon.Main(version, myExtension{})) }
//
// Everything else in this module lives under internal/ and is not importable.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/spf13/cobra"

	"github.com/jlrickert/yoneda/internal/boot"
	"github.com/jlrickert/yoneda/internal/config"
	"github.com/jlrickert/yoneda/internal/db"
	"github.com/jlrickert/yoneda/internal/migrations"
	"github.com/jlrickert/yoneda/internal/server"
	"github.com/jlrickert/yoneda/internal/ui"
)

// Extension adds behavior to yonedad at build time.
type Extension interface {
	// Name identifies the extension in logs. It must be unique within a build.
	Name() string
	// Routes registers HTTP routes on yonedad's root router. It runs once,
	// after the built-in routes, when `serve` builds its handler.
	Routes(r chi.Router)
	// Commands returns extra subcommands for the yonedad command.
	Commands(rt *toolkit.Runtime) []*cobra.Command
}

// Page is a page an extension adds to the web interface, under /admin. It
// is served at /admin/ext/<the extension's name>, or below that at Path,
// and listed in the administration's navigation under the extension's
// name.
//
// There is no sign-in yet, so anyone who can reach yonedad can open the
// page: it must show nothing private and change nothing.
type Page struct {
	// Path is the page's address below the extension's own: lower-case
	// letters and digits in groups joined by single hyphens. Empty means
	// the extension's address itself.
	Path string
	// Title is the navigation label and the page heading.
	Title string
	// Planned marks a page that is not built yet.
	Planned bool
	// Body returns the page's content, which is placed inside yonedad's
	// shell under the heading. It is trusted markup, built from the
	// components the interface's stylesheet has. An error answers 500 and
	// goes to the log.
	Body func(r *http.Request) (template.HTML, error)
}

// PageProvider is an Extension that adds pages to the web interface. An
// extension's name must then be usable in an address, as a Page's Path is.
type PageProvider interface {
	Pages() []Page
}

// Main runs yonedad with the given extensions and returns the process exit code.
func Main(version string, exts ...Extension) int {
	return boot.Run("yonedad", func(rt *toolkit.Runtime) *cobra.Command {
		return NewRootCmd(rt, version, exts...)
	})
}

// NewRootCmd returns the root yonedad command.
func NewRootCmd(rt *toolkit.Runtime, version string, exts ...Extension) *cobra.Command {
	root := &cobra.Command{
		Use:          "yonedad",
		Short:        "The yoneda daemon: memory for AI agents",
		Version:      version,
		SilenceUsage: true,
	}
	streams := rt.Stream()
	root.SetIn(streams.In)
	root.SetOut(streams.Out)
	root.SetErr(streams.Err)

	root.AddCommand(serveCmd(rt, version, exts), migrateCmd(rt), boot.VersionCmd("yonedad", version))
	for _, ext := range exts {
		root.AddCommand(ext.Commands(rt)...)
	}
	return root
}

func serveCmd(rt *toolkit.Runtime, version string, exts []Extension) *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the HTTP server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(rt)
			if err != nil {
				return err
			}
			if addr != "" {
				cfg.Listen = addr
			}
			if cfg.DatabaseURL.Empty() {
				return fmt.Errorf("set %s (or %s_FILE): yonedad needs a PostgreSQL database", config.EnvDatabaseURL, config.EnvDatabaseURL)
			}
			log := rt.Logger()

			pool, err := db.Open(cmd.Context(), cfg.DatabaseURL.Reveal())
			if err != nil {
				return err
			}
			// Deferred, so it runs after the HTTP server has drained.
			defer pool.Close()

			st, err := migrations.Read(cmd.Context(), pool)
			if err != nil {
				return err
			}
			if st.Pending > 0 {
				return fmt.Errorf("the database schema is out of date (%d pending): run `yonedad migrate up`", st.Pending)
			}

			names := make([]string, 0, len(exts))
			var pages []ui.Page
			for _, ext := range exts {
				names = append(names, ext.Name())
				provider, ok := ext.(PageProvider)
				if !ok {
					continue
				}
				for _, p := range provider.Pages() {
					pages = append(pages, ui.Page{Extension: ext.Name(), Path: p.Path, Title: p.Title, Planned: p.Planned, Body: p.Body})
				}
			}
			// For development: the interface's files from a directory,
			// read again on every request.
			var source fs.FS
			if cfg.DevUIDir != "" {
				source = runtimeFS{rt: rt, root: cfg.DevUIDir}
				log.Warn("serving the web interface's files from a directory, for development", "dir", cfg.DevUIDir)
			}
			// The interface first, then the extensions' own routes.
			pagesMount, err := ui.Mount(ui.Options{
				Source:     source,
				Version:    version,
				Extensions: names,
				Pages:      pages,
				Ready:      pool.Ping,
				Migrations: func(ctx context.Context) (migrations.Status, error) { return migrations.Read(ctx, pool) },
				Gallery:    cfg.DevGallery,
				Logger:     log,
			})
			if err != nil {
				if source != nil {
					return fmt.Errorf("%s=%s does not hold the web interface's files: %w", config.EnvDevUIDir, cfg.DevUIDir, err)
				}
				return err
			}
			mounts := make([]func(chi.Router), 0, len(exts)+1)
			mounts = append(mounts, pagesMount)
			for _, ext := range exts {
				mounts = append(mounts, ext.Routes)
			}

			srv := &http.Server{
				Handler: server.New(server.Options{
					Logger: log,
					Ready:  pool.Ping,
					Mounts: mounts,
				}),
				ReadHeaderTimeout: 10 * time.Second,
			}
			var lc net.ListenConfig
			ln, err := lc.Listen(cmd.Context(), "tcp", cfg.Listen)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", cfg.Listen, err)
			}
			log.Info("yonedad listening", "addr", ln.Addr().String(), "extensions", names)

			errc := make(chan error, 1)
			go func() { errc <- srv.Serve(ln) }()

			select {
			case err := <-errc:
				if errors.Is(err, http.ErrServerClosed) {
					return nil
				}
				return err
			case <-cmd.Context().Done():
				// The command context is already cancelled; drain on a fresh one.
				ctx, cancel := context.WithTimeout(context.WithoutCancel(cmd.Context()), 15*time.Second)
				defer cancel()
				log.Info("shutting down")
				return srv.Shutdown(ctx)
			}
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "", "host:port to listen on (overrides YONEDA_LISTEN, default "+config.DefaultListen+")")
	return cmd
}
