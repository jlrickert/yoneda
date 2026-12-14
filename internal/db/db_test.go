package db_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jlrickert/yoneda/internal/db"
)

// Rule: an error opening the database never quotes its URL, which holds the
// password.
func TestOpenErrorsNeverQuoteTheURL(t *testing.T) {
	for _, url := range []string{
		"postgres://app:app-password@%zz/yoneda",
		// Nothing listens on port 1, so the ping fails.
		"postgres://app:app-password@127.0.0.1:1/yoneda?connect_timeout=1",
	} {
		_, err := db.Open(t.Context(), url)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "app-password")
	}
}
