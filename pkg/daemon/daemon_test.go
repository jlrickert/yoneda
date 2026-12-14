package daemon_test

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jlrickert/cli-toolkit/toolkit"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/pkg/daemon"
)

type fakeExt struct{}

func (fakeExt) Name() string { return "fake" }

func (fakeExt) Routes(r chi.Router) {
	r.Get("/fake", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("fake route")) })
}

func (fakeExt) Commands(*toolkit.Runtime) []*cobra.Command {
	return []*cobra.Command{{
		Use: "fake",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "fake command")
			return err
		},
	}}
}

// Pages makes fakeExt a daemon.PageProvider.
func (fakeExt) Pages() []daemon.Page {
	return []daemon.Page{{
		Title: "Fake page",
		Body: func(*http.Request) (template.HTML, error) {
			return `<section class="unit"><div class="unit-body"><p>fake page body</p></div></section>`, nil
		},
	}}
}

// badPageExt is an extension with a page that cannot have an address.
type badPageExt struct{ fakeExt }

func (badPageExt) Pages() []daemon.Page {
	return []daemon.Page{{Path: "Not/An/Address", Title: "Bad", Body: fakeExt{}.Pages()[0].Body}}
}

// badNameExt is an extension with a page and a name that cannot be part of
// an address.
type badNameExt struct{ fakeExt }

func (badNameExt) Name() string { return "Not A Name" }

func newRoot(t *testing.T, exts ...daemon.Extension) (*cobra.Command, *bytes.Buffer) {
	t.Helper()
	rt, err := toolkit.NewTestRuntime(t.TempDir(), "/home/tester", "tester")
	require.NoError(t, err)
	root := daemon.NewRootCmd(rt, "test", exts...)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	return root, &out
}

func TestVersion(t *testing.T) {
	root, out := newRoot(t)
	root.SetArgs([]string{"version"})
	require.NoError(t, root.Execute())
	require.Equal(t, "yonedad test\n", out.String())
}

func TestExtensionCommandIsRegistered(t *testing.T) {
	root, out := newRoot(t, fakeExt{})
	root.SetArgs([]string{"fake"})
	require.NoError(t, root.Execute())
	require.Equal(t, "fake command\n", out.String())
}

// Rule: serve refuses to start without a database, and says which setting
// is missing.
func TestServeNeedsADatabase(t *testing.T) {
	root, _ := newRoot(t)
	root.SetArgs([]string{"serve", "--addr", "127.0.0.1:0"})
	err := root.Execute()
	require.ErrorContains(t, err, "YONEDA_DATABASE_URL")
}

// Rule: migrate refuses to run without a database URL, and says which
// settings it reads.
func TestMigrateNeedsADatabase(t *testing.T) {
	root, _ := newRoot(t)
	root.SetArgs([]string{"migrate", "status"})
	err := root.Execute()
	require.ErrorContains(t, err, "YONEDA_MIGRATE_DATABASE_URL")
	require.ErrorContains(t, err, "YONEDA_DATABASE_URL")
}
