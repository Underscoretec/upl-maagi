//go:build integration

// Package search holds a testcontainer-backed behavioral baseline for the LIVE
// PostgreSQLSearchRepository. It exercises the REAL SQL (currently GORM) against a
// migrated database so the same suite verifies the later pgx rewrite unchanged —
// the repo is constructed through NewPostgreSQLSearchRepository(gormDB, logger),
// i.e. the seam that will swap to pgx.
//
// The search repo scopes tenants via an explicit `WHERE tenant_id = ?` (from
// getCurrentTenantID(ctx), which reads ctx.Value("tenant_id")), NOT via RLS — so
// tenant isolation is genuinely exercised here even though the testbed connects as
// the container superuser (RLS-bypassed). Seeds go in via direct SQL on the same
// superuser handle (the target tables carry no outbound FKs to seed around).
//
// NOT covered (documented skips):
//   - GPS SearchByDistance: uses PostGIS ST_DWithin; the plain postgres:17-alpine
//     testcontainer has no PostGIS extension. Bounding-box geo (plain lat/long
//     BETWEEN) IS covered via SearchWithinBounds.
package search

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	searchdomain "maagi/internal/modules/search/domain"
	repos "maagi/internal/modules/search/infrastructure/repositories"
	testutils "maagi/internal/modules/search/testutils"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("search integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type searchFixture struct {
	repo *repos.PostgreSQLSearchRepository
	db   *sql.DB
	tenA shared.ID
	tenB shared.ID
}

// ctxFor returns a context carrying the tenant id in the form the repo reads
// (ctx.Value("tenant_id") as a string — the HTTP-middleware shape).
func ctxFor(tenant shared.ID) context.Context {
	return context.WithValue(context.Background(), "tenant_id", tenant.String()) //nolint:staticcheck // repo reads this exact plain string key
}

func newSearchFixture(t *testing.T) *searchFixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	// *sql.DB (pgx) over the clone DSN for direct-SQL seeding of FK parents.
	gdb, err := sql.Open("pgx", id.DSN)
	require.NoError(t, err, "open *sql.DB over clone DSN")
	t.Cleanup(func() { _ = gdb.Close() })
	return &searchFixture{
		repo: repos.NewPostgreSQLSearchRepository(pool, &testutils.NoOpLogger{}),
		db:   gdb,
		tenA: shared.NewID(),
		tenB: shared.NewID(),
	}
}

type execResult struct{ Error error }

// dbExec preserves the former gorm `?`-placeholder seed SQL by rebinding `?` to
// the `$N` form the pgx/pq drivers require, so the seed statements stay verbatim.
func dbExec(db *sql.DB, query string, args ...any) execResult {
	_, err := db.Exec(rebind(query), args...)
	return execResult{Error: err}
}

func rebind(q string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}

func money(amount int64) string {
	return fmt.Sprintf(`{"amount": %d, "currency": "XOF"}`, amount)
}

// seedProperty inserts a property row (superuser → bypasses FORCE RLS; the table
// has no outbound FKs so owner_id/created_by are arbitrary).
func (f *searchFixture) seedProperty(t *testing.T, tenant, owner shared.ID, title, ptype, status, city, region, neighborhood string, bedrooms int, lat, lng float64) shared.ID {
	t.Helper()
	pid := shared.NewID()
	require.NoError(t, dbExec(f.db, `
		INSERT INTO property.properties
			(id, tenant_id, title, description, property_type, property_status,
			 city, country, region, neighborhood, latitude, longitude, bedrooms, bathrooms,
			 total_area, current_value, owner_id, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?::property.property_type, ?::property.property_status,
			 ?, 'Senegal', ?, ?, ?, ?, ?, 2,
			 120.0, ?::jsonb, ?, ?, NOW(), NOW())`,
		pid.String(), tenant.String(), title, "desc "+title, ptype, status,
		city, region, neighborhood, lat, lng, bedrooms,
		money(50000000), owner.String(), owner.String(),
	).Error)
	return pid
}

func (f *searchFixture) seedSalesListing(t *testing.T, tenant, property, actor shared.ID, price int64) shared.ID {
	t.Helper()
	lid := shared.NewID()
	require.NoError(t, dbExec(f.db, `
		INSERT INTO property.sales_listings
			(id, tenant_id, property_id, price, commission_rate, is_exclusive, status,
			 listed_by, created_by, listed_at, view_count, inquiry_count)
		VALUES (?, ?, ?, ?::jsonb, 5.0, true, 'active', ?, ?, NOW(), 3, 1)`,
		lid.String(), tenant.String(), property.String(), money(price), actor.String(), actor.String(),
	).Error)
	return lid
}

func (f *searchFixture) seedRentalListing(t *testing.T, tenant, property, actor shared.ID, rent int64) shared.ID {
	t.Helper()
	lid := shared.NewID()
	require.NoError(t, dbExec(f.db, `
		INSERT INTO property.rental_listings
			(id, tenant_id, property_id, monthly_rent, security_deposit, min_lease_term,
			 max_lease_term, pets_allowed, smoking_allowed, status, listed_by, created_by,
			 listed_at, view_count, inquiry_count)
		VALUES (?, ?, ?, ?::jsonb, ?::jsonb, 12, 24, true, false, 'active', ?, ?, NOW(), 2, 0)`,
		lid.String(), tenant.String(), property.String(), money(rent), money(rent*2), actor.String(), actor.String(),
	).Error)
	return lid
}

// seedUser inserts a user (FK parent for listings' listed_by/created_by; users
// has no FK to organizations so tenant_id is arbitrary).
func (f *searchFixture) seedUser(t *testing.T, tenant shared.ID) shared.ID {
	t.Helper()
	uid := shared.NewID()
	require.NoError(t, dbExec(f.db, `
		INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		VALUES (?, ?, ?, 'x', 'active')`,
		uid.String(), tenant.String(), "actor-"+uid.String()+"@test.local",
	).Error)
	return uid
}

func (f *searchFixture) seedOwner(t *testing.T, tenant shared.ID, first, last, email string) shared.ID {
	t.Helper()
	oid := shared.NewID()
	// tax_management_preference is set explicitly to 'agency': the column DEFAULT
	// ('agency_managed') violates owners_tax_management_preference_check (only
	// owner/agency/exempt allowed) — a real schema drift, so a default insert fails.
	require.NoError(t, dbExec(f.db, `
		INSERT INTO owner.owners
			(id, tenant_id, owner_type, first_name, last_name, email, phone, status,
			 tax_management_preference, created_by, created_at, updated_at)
		VALUES (?, ?, 'individual', ?, ?, ?, '+221770000000', 'active', 'agency', ?, NOW(), NOW())`,
		oid.String(), tenant.String(), first, last, email, tenant.String(),
	).Error)
	return oid
}

func TestSearch_Properties(t *testing.T) {
	f := newSearchFixture(t)
	ctx := ctxFor(f.tenA)
	owner := shared.NewID()

	apt := f.seedProperty(t, f.tenA, owner, "qasrch Ocean Apartment", "apartment", "available", "Dakar", "Dakar", "Almadies", 3, 14.72, -17.49)
	house := f.seedProperty(t, f.tenA, owner, "qasrch Hillside House", "house", "available", "Thies", "Thies", "Centre", 5, 14.79, -16.93)
	inactive := f.seedProperty(t, f.tenA, owner, "qasrch Old Flat", "apartment", "inactive", "Dakar", "Dakar", "Plateau", 1, 14.67, -17.43)
	// Tenant B — must never appear in tenant A's results.
	f.seedProperty(t, f.tenB, owner, "qasrch Foreign Villa", "house", "available", "Dakar", "Dakar", "Almadies", 4, 14.70, -17.47)

	ids := func(rs []searchdomain.PropertyResult) map[string]bool {
		m := map[string]bool{}
		for _, r := range rs {
			m[r.ID.String()] = true
		}
		return m
	}

	t.Run("no Options → all tenant rows (inactive included), tenant-isolated", func(t *testing.T) {
		// SearchProperties only applies the != 'inactive' filter when Options is
		// non-nil (with IncludeInactive=false); with a bare query it returns all.
		got, total, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[apt.String()] && m[house.String()] && m[inactive.String()])
		assert.EqualValues(t, 3, total, "all three tenant-A rows, none from tenant B")
	})

	t.Run("Options{IncludeInactive:false} excludes inactive", func(t *testing.T) {
		got, total, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{
			Options: &searchdomain.SearchOptions{IncludeInactive: false},
		})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[apt.String()] && m[house.String()])
		assert.False(t, m[inactive.String()], "inactive excluded when Options set")
		assert.EqualValues(t, 2, total)
	})

	t.Run("filter by property type", func(t *testing.T) {
		got, _, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{
			Property: &searchdomain.PropertyFilters{PropertyTypes: []string{"house"}},
		})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[house.String()])
		assert.False(t, m[apt.String()])
	})

	t.Run("filter by city (location)", func(t *testing.T) {
		got, _, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{
			Location: &searchdomain.LocationSearch{City: "Thies"},
		})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[house.String()])
		assert.False(t, m[apt.String()])
	})

	t.Run("filter by min bedrooms", func(t *testing.T) {
		min := 4
		got, _, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{
			Property: &searchdomain.PropertyFilters{MinBedrooms: &min},
		})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[house.String()])
		assert.False(t, m[apt.String()])
	})

	t.Run("full-text query matches title/city", func(t *testing.T) {
		got, _, err := f.repo.SearchProperties(ctx, searchdomain.SearchQuery{Query: "Hillside"})
		require.NoError(t, err)
		m := ids(got)
		assert.True(t, m[house.String()])
		assert.False(t, m[apt.String()])
	})

	t.Run("tenant isolation: tenant B sees only its own", func(t *testing.T) {
		got, total, err := f.repo.SearchProperties(ctxFor(f.tenB), searchdomain.SearchQuery{})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		for _, r := range got {
			assert.NotEqual(t, apt.String(), r.ID.String())
			assert.NotEqual(t, house.String(), r.ID.String())
		}
	})

	t.Run("Search(All) returns properties", func(t *testing.T) {
		res, err := f.repo.Search(ctx, searchdomain.SearchQuery{SearchTypes: []searchdomain.SearchType{searchdomain.SearchTypeAll}})
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(res.Properties), 2)
	})

	t.Run("SearchWithinBounds (plain lat/long geo, no PostGIS)", func(t *testing.T) {
		// Box around Thies (~14.79, -16.93) — should include the house, exclude Dakar apt.
		res, err := f.repo.SearchWithinBounds(ctx, searchdomain.BoundingBox{
			SouthLat: 14.75, NorthLat: 14.85, WestLng: -17.0, EastLng: -16.8,
		}, searchdomain.SearchQuery{SearchTypes: []searchdomain.SearchType{searchdomain.SearchTypeProperty}})
		require.NoError(t, err)
		m := ids(res.Properties)
		assert.True(t, m[house.String()], "house inside the box")
		assert.False(t, m[apt.String()], "Dakar apt outside the box")
	})
}

func TestSearch_Listings(t *testing.T) {
	f := newSearchFixture(t)
	ctx := ctxFor(f.tenA)
	owner := shared.NewID()
	actor := f.seedUser(t, f.tenA) // listed_by/created_by FK → users
	prop := f.seedProperty(t, f.tenA, owner, "qasrch Listed Property", "apartment", "available", "Dakar", "Dakar", "Almadies", 2, 14.72, -17.49)

	t.Run("sales listing round-trip", func(t *testing.T) {
		sid := f.seedSalesListing(t, f.tenA, prop, actor, 90000000)
		got, total, err := f.repo.SearchSalesListings(ctx, searchdomain.SearchQuery{})
		require.NoError(t, err)
		assert.GreaterOrEqual(t, total, int64(1))
		found := false
		for _, r := range got {
			if r.ListingID.String() == sid.String() {
				found = true
			}
		}
		assert.True(t, found)
	})

	t.Run("sales price filter", func(t *testing.T) {
		max := shared.Money{Amount: 50000000, Currency: "XOF"}
		got, _, err := f.repo.SearchSalesListings(ctx, searchdomain.SearchQuery{
			Financial: &searchdomain.FinancialFilters{MaxSalesPrice: &max},
		})
		require.NoError(t, err)
		assert.Empty(t, got, "the 90M listing is above the 50M max")
	})

	t.Run("rental listing round-trip", func(t *testing.T) {
		rid := f.seedRentalListing(t, f.tenA, prop, actor, 500000)
		got, total, err := f.repo.SearchRentalListings(ctx, searchdomain.SearchQuery{})
		require.NoError(t, err)
		assert.GreaterOrEqual(t, total, int64(1))
		found := false
		for _, r := range got {
			if r.ListingID.String() == rid.String() {
				found = true
			}
		}
		assert.True(t, found)
	})
}

func TestSearch_Owners(t *testing.T) {
	f := newSearchFixture(t)
	ctx := ctxFor(f.tenA)

	oid := f.seedOwner(t, f.tenA, "Qasrch", "Bakary", "qasrch.bakary@test.local")
	f.seedOwner(t, f.tenB, "Other", "Tenant", "other@test.local")

	t.Run("find owner", func(t *testing.T) {
		got, _, err := f.repo.SearchOwners(ctx, searchdomain.SearchQuery{})
		require.NoError(t, err)
		found := false
		for _, o := range got {
			if o.ID.String() == oid.String() {
				found = true
			}
		}
		assert.True(t, found, "tenant A's owner is returned")
	})

	t.Run("full-text owner search", func(t *testing.T) {
		got, _, err := f.repo.SearchOwners(ctx, searchdomain.SearchQuery{
			Query:   "Bakary",
			Options: &searchdomain.SearchOptions{FullTextSearch: true},
		})
		require.NoError(t, err)
		found := false
		for _, o := range got {
			if o.ID.String() == oid.String() {
				found = true
			}
		}
		assert.True(t, found)
	})
}

// seedRenter inserts a renter: a user row plus a matching rental.renters row
// keyed on the same id (SearchRenters joins rental.renters rp ON rp.id = u.id).
// SearchRenters selects the name/email/phone from users (u.*); rental.renters
// carries the profile fields (monthly_income, credit_score, status, …).
func (f *searchFixture) seedRenter(t *testing.T, tenant shared.ID, first, last, email string) shared.ID {
	t.Helper()
	uid := shared.NewID()
	require.NoError(t, dbExec(f.db, `
		INSERT INTO identity.users
			(id, tenant_id, email, password_hash, status, first_name, last_name, phone)
		VALUES (?, ?, ?, 'x', 'active', ?, ?, '+221770000001')`,
		uid.String(), tenant.String(), email, first, last,
	).Error)
	require.NoError(t, dbExec(f.db, `
		INSERT INTO rental.renters
			(id, tenant_id, first_name, last_name, email, phone,
			 employment_status, credit_check_status, status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, '+221770000001',
			 'employed', 'passed', 'active', ?, NOW(), NOW())`,
		uid.String(), tenant.String(), first, last, email, tenant.String(),
	).Error)
	return uid
}

func TestSearch_Renters(t *testing.T) {
	f := newSearchFixture(t)
	ctx := ctxFor(f.tenA)

	rid := f.seedRenter(t, f.tenA, "Qasrch", "Diallo", "qasrch.diallo@test.local")
	f.seedRenter(t, f.tenB, "Other", "Renter", "other-renter@test.local")

	t.Run("find renter, tenant-isolated", func(t *testing.T) {
		got, total, err := f.repo.SearchRenters(ctx, searchdomain.SearchQuery{})
		require.NoError(t, err)
		found := false
		for _, r := range got {
			if r.ID.String() == rid.String() {
				found = true
			}
		}
		assert.True(t, found, "tenant A's renter is returned")
		assert.EqualValues(t, 1, total, "only tenant-A renter counted, none from tenant B")
	})

	t.Run("full-text renter search", func(t *testing.T) {
		got, _, err := f.repo.SearchRenters(ctx, searchdomain.SearchQuery{
			Query:   "Diallo",
			Options: &searchdomain.SearchOptions{FullTextSearch: true},
		})
		require.NoError(t, err)
		found := false
		for _, r := range got {
			if r.ID.String() == rid.String() {
				found = true
			}
		}
		assert.True(t, found)
	})
}

func TestSearch_Suggestions(t *testing.T) {
	f := newSearchFixture(t)
	ctx := ctxFor(f.tenA)
	owner := shared.NewID()
	f.seedProperty(t, f.tenA, owner, "qasrch Suggestion Apt", "apartment", "available", "Dakar", "Dakar", "Almadies", 2, 14.72, -17.49)

	// Should not error and returns a slice (content is best-effort).
	sugs, err := f.repo.GetSearchSuggestions(ctx, "Dak",
		[]searchdomain.SuggestionType{searchdomain.SuggestionTypeLocation, searchdomain.SuggestionTypePropertyType}, 10)
	require.NoError(t, err)
	assert.NotNil(t, sugs)
}
