package daemon_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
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
	require.NoError(t, rt.Set("YONEDA_DATABASE_URL", url))
	root := daemon.NewRootCmd(rt, "test", ext)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err = root.ExecuteContext(ctx)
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
