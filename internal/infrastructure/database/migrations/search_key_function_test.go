//go:build integration

// Integration test for app.search_key (20261128083204_search_key.sql): runs the
// test cases shared with the Go helper and the frontend against the function
// created by the real migration stack, as the application's runtime role.
package migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	"maagi/internal/shared/searchsql"
)

func TestSearchKeyFunction(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}

	raw, err := os.ReadFile("../../../shared/searchsql/testdata/search_key_cases.json")
	require.NoError(t, err)
	var cases searchsql.Cases
	require.NoError(t, json.Unmarshal(raw, &cases))

	ctx := context.Background()
	container, _ := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	appDB, err := sql.Open("postgres", dsnAs(container, ctx, t, "maagi_app", maagiAppPass, pgDBName))
	require.NoError(t, err)
	t.Cleanup(func() { _ = appDB.Close() })
	conn := openTenantConn(t, appDB, uuid.New())
	defer conn.Close()

	t.Run("Keys", func(t *testing.T) {
		for _, c := range cases.Keys {
			var got string
			require.NoError(t, conn.QueryRowContext(ctx, `SELECT app.search_key($1)`, c.Input).Scan(&got))
			require.Equal(t, c.Key, got, "search_key(%q)", c.Input)
		}
	})

	t.Run("Matches", func(t *testing.T) {
		for _, c := range cases.Matches {
			var got bool
			q := `SELECT ` + searchsql.Contains("$1::text", "$2::text")
			require.NoError(t, conn.QueryRowContext(ctx, q, c.Text, c.Query).Scan(&got))
			require.Equal(t, c.Match, got, "%q contains %q", c.Text, c.Query)
		}
	})

	t.Run("FrenchFullTextOnLegalDocuments", func(t *testing.T) {
		q := `SELECT to_tsvector('french', app.search_key($1)) @@ plainto_tsquery('french', app.search_key($2))`
		for _, c := range []struct{ text, query string }{
			{"Résiliations du contrat", "resiliation"},
			{"Résiliations du contrat", "contrats"},
			{"Préavis de départ", "depart"},
		} {
			var got bool
			require.NoError(t, conn.QueryRowContext(ctx, q, c.text, c.query).Scan(&got))
			require.True(t, got, "%q should match %q", c.text, c.query)
		}
	})
}
