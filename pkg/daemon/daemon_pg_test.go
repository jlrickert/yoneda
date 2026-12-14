package daemon_test

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/testutil"
	"github.com/jlrickert/yoneda/pkg/daemon"
)

// run executes yonedad with args against the database at url and returns
// what it printed.
func run(t *testing.T, ctx context.Context, url string, args ...string) (string, error) {
	t.Helper()
	return runWith(t, ctx, url, fakeExt{}, args...)
}

// runWith is run for a yonedad built with ext.
func runWith(t *testing.T, ctx context.Context, url string, ext daemon.Extension, args ...string) (string, error) {
	t.Helper()
	rt, err := toolkit.NewTestRuntime(t.TempDir(), "/home/tester", "tester")
	require.NoError(t, err)
	return runIn(t, ctx, rt, url, ext, args...)
}

// runIn is runWith in a runtime the test has prepared.
func runIn(t *testing.T, ctx context.Context, rt *toolkit.Runtime, url string, ext daemon.Extension, args ...string) (string, error) {
	t.Helper()
	require.NoError(t, rt.Set("YONEDA_DATABASE_URL", url))
	root := daemon.NewRootCmd(rt, "test", ext)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	return out.String(), err
}

// Rule: serve refuses a database whose schema is behind, and names the
// command that brings it up to date.
func TestServeRefusesPendingMigrations(t *testing.T) {
	url := testutil.NewDB(t)
	_, err := run(t, t.Context(), url, "serve", "--addr", "127.0.0.1:0")
	require.ErrorContains(t, err, "yonedad migrate up")
}

// Rule: migrate up applies every migration, and running it again changes
// nothing.
func TestMigrateUpThenStatus(t *testing.T) {
	url := testutil.NewDB(t)

	out, err := run(t, t.Context(), url, "migrate", "status")
	require.NoError(t, err)
	require.Contains(t, out, "version 0,")

	out, err = run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)
	require.Contains(t, out, " 0 pending")

	out, err = run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)
	require.Contains(t, out, " 0 pending")
}

// Rule: serve refuses to start with an extension's page it cannot give an
// address.
func TestServeRefusesAnExtensionPageWithoutAnAddress(t *testing.T) {
	url := testutil.NewDB(t)
	_, err := run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)
	_, err = runWith(t, t.Context(), url, badPageExt{}, "serve", "--addr", "127.0.0.1:0")
	require.ErrorContains(t, err, "Not/An/Address")
}

// Rule: serve refuses to start with pages from an extension whose name
// cannot be part of an address.
func TestServeRefusesPagesFromAnExtensionWithoutAnAddress(t *testing.T) {
	url := testutil.NewDB(t)
	_, err := run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)
	_, err = runWith(t, t.Context(), url, badNameExt{}, "serve", "--addr", "127.0.0.1:0")
	require.ErrorContains(t, err, "Not A Name")
}

// Rule: on a migrated database serve is ready, serves the web interface
// with the extensions' pages in it, carries the extensions' routes, and
// drains when its context ends.
func TestServeMountsExtensionRoutesAndDrains(t *testing.T) {
	url := testutil.NewDB(t)
	_, err := run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)

	// Reserve a free loopback port, then release it for serve to bind.
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := run(t, ctx, url, "serve", "--addr", addr)
		done <- err
	}()

	get := func(path string) (int, string) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+addr+path, nil)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, ""
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}

	require.Eventually(t, func() bool {
		code, _ := get("/readyz")
		return code == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)

	code, body := get("/fake")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "fake route", body)

	// The interface, with the status of this server and the extension's
	// page in the administration's navigation.
	code, body = get("/admin")
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, body, "<code>test</code>")
	require.Contains(t, body, `<span class="state ok">ready</span>`)
	require.Contains(t, body, `<a href="/admin/ext/fake">Fake page</a>`)

	code, body = get("/admin/ext/fake")
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, body, "<h1>Fake page</h1>")
	require.Contains(t, body, "fake page body")

	// The gallery is off unless the server is told to show it.
	code, _ = get("/admin/components")
	require.Equal(t, http.StatusNotFound, code)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not shut down after its context was cancelled")
	}
}

// Rule: with YONEDA_DEV_UI_DIR set, serve reads the web interface's files
// from that directory on every request, so a file changed while it runs is
// served changed. A directory that does not hold them stops serve, and the
// error names the setting.
func TestServeReadsTheInterfaceFromADirectoryInDevelopment(t *testing.T) {
	url := testutil.NewDB(t)
	_, err := run(t, t.Context(), url, "migrate", "up")
	require.NoError(t, err)

	rt, err := toolkit.NewTestRuntime(t.TempDir(), "/home/tester", "tester")
	require.NoError(t, err)
	require.NoError(t, rt.Mkdir("empty", 0o755, true))
	require.NoError(t, rt.Set("YONEDA_DEV_UI_DIR", "empty"))
	_, err = runIn(t, t.Context(), rt, url, fakeExt{}, "serve", "--addr", "127.0.0.1:0")
	require.ErrorContains(t, err, "YONEDA_DEV_UI_DIR=empty")

	// The interface's own files, copied to where the runtime reads.
	files := os.DirFS("../../internal/ui")
	require.NoError(t, fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}
		if d.IsDir() {
			if path != "templates" && !strings.HasPrefix(path, "static") {
				return fs.SkipDir
			}
			return rt.Mkdir("ui/"+path, 0o755, true)
		}
		if !strings.Contains(path, "/") {
			return nil // the package's Go files
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		return rt.WriteFile("ui/"+path, data, 0o644)
	}))
	require.NoError(t, rt.Set("YONEDA_DEV_UI_DIR", "ui"))

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := runIn(t, ctx, rt, url, fakeExt{}, "serve", "--addr", addr)
		done <- err
	}()
	get := func(path string) (int, string) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+addr+path, nil)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, ""
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	require.Eventually(t, func() bool {
		code, _ := get("/readyz")
		return code == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)

	code, body := get("/workspace/skills")
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, body, "What this page will hold")

	require.NoError(t, rt.WriteFile("ui/templates/planned.html", []byte(`{{define "content"}}<p>Edited while serving.</p>{{end}}`), 0o644))
	require.NoError(t, rt.WriteFile("ui/static/app.css", []byte("body { margin: 0; }"), 0o644))
	_, body = get("/workspace/skills")
	require.Contains(t, body, "<p>Edited while serving.</p>")
	code, body = get("/static/app.css")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "body { margin: 0; }", body)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not shut down after its context was cancelled")
	}
}
