//go:build integration

package integration_tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	"maagi/internal/shared/integration_tests"
)

// The startup repair fills agencies' missing localization from their country,
// replaces the old Dakar default outside Senegal, leaves deliberate values
// alone, and gets through the agencies' row security as the app's role.
func TestRepairLocalizationFromCountry(t *testing.T) {
	ctx := context.Background()
	tdb, err := integration_tests.SetupTestDatabase(ctx)
	require.NoError(t, err)
	defer tdb.Container.Terminate(ctx) //nolint:errcheck

	agencies := map[string]struct{ country, localization string }{
		"empty-ci":   {"CI", `{}`},
		"dakar-ci":   {"CI", `{"primary_language":"en","currency":"XOF","timezone":"Africa/Dakar"}`},
		"dakar-sn":   {"SN", `{"primary_language":"fr","currency":"XOF","timezone":"Africa/Dakar"}`},
		"set-us":     {"US", `{"primary_language":"en","currency":"USD","timezone":"Africa/Dakar"}`},
		"partial-cm": {"CM", `{"primary_language":"en"}`},
	}
	ids := map[string]uuid.UUID{}
	for slug, a := range agencies {
		id := uuid.New()
		ids[slug] = id
		_, err := tdb.SQL.ExecContext(ctx,
			`INSERT INTO tenant.organizations (id, tenant_id, name, slug, country, localization) VALUES ($1, $1, $2, $2, $3, $4::jsonb)`,
			id, slug, a.country, a.localization)
		require.NoError(t, err)
	}

	// The app's role, not the superuser the test database hands out.
	app, err := sql.Open("postgres", withRole(tdb.DSN, "app_user"))
	require.NoError(t, err)
	defer app.Close()

	n, err := tenantInfra.RepairLocalizationFromCountry(ctx, app)
	require.NoError(t, err)
	assert.EqualValues(t, 3, n, "empty-ci, dakar-ci and partial-cm change")

	loc := func(slug string) map[string]any {
		var raw []byte
		require.NoError(t, tdb.SQL.QueryRowContext(ctx, `SELECT localization FROM tenant.organizations WHERE id = $1`, ids[slug]).Scan(&raw))
		var m map[string]any
		require.NoError(t, json.Unmarshal(raw, &m))
		return m
	}
	assert.Equal(t, map[string]any{"primary_language": "fr", "currency": "XOF", "timezone": "Africa/Abidjan"}, loc("empty-ci"))
	assert.Equal(t, map[string]any{"primary_language": "en", "currency": "XOF", "timezone": "Africa/Abidjan"}, loc("dakar-ci"),
		"the old Dakar default is replaced, the chosen language kept")
	assert.Equal(t, "Africa/Dakar", loc("dakar-sn")["timezone"])
	assert.Equal(t, "Africa/Dakar", loc("set-us")["timezone"], "no single US time zone to replace it with")
	assert.Equal(t, map[string]any{"primary_language": "en", "currency": "XAF", "timezone": "Africa/Douala"}, loc("partial-cm"))

	again, err := tenantInfra.RepairLocalizationFromCountry(ctx, app)
	require.NoError(t, err)
	assert.Zero(t, again, "idempotent")
}

// withRole connects as role (a key=value DSN, as the testbed hands out).
func withRole(dsn, role string) string {
	return dsn + " options='-c role=" + role + "'"
}
