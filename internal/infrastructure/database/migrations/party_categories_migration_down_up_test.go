//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The shared party categories migration: Up renames the old renter codes, widens renter_type, guards the
// renter and owner codes and asks names by category; Down folds the new categories back.
func TestPartyCategoriesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220115722), int64(20261220114224)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, generated)

	tenant := uuid.NewString()
	renter := func(renterType, company string) (string, error) {
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO rental.renters (id, tenant_id, renter_type, first_name, last_name, company_name, email, phone, created_by)
			VALUES ($1::uuid, $2::uuid, $3, 'Awa', 'Koné', NULLIF($4, ''), $1::text || '@x.test', '+2250700000000', $2::uuid)`, id, tenant, renterType, company)
		return id, err
	}
	owner := func(ownerType, first, last, company string) (string, error) {
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, email, created_by)
			VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), $1::text || '@x.test', $2::uuid)`, id, tenant, ownerType, first, last, company)
		return id, err
	}
	renterType := func(id string) string {
		var v string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT renter_type FROM rental.renters WHERE id = $1`, id).Scan(&v))
		return v
	}

	// Before: the old renter codes are stored as they were.
	require.NoError(t, migrator.DownTo(previous))
	association, err := renter("association", "Association des Jeunes")
	require.NoError(t, err)
	government, err := renter("government", "Ministère")
	require.NoError(t, err)
	_, err = owner("individual_enterprise", "Awa", "Koné", "")
	require.Error(t, err, "the previous owner CHECK refuses the new category")

	require.NoError(t, migrator.Up())
	assert.Equal(t, "nonprofit", renterType(association))
	assert.Equal(t, "public_body", renterType(government))

	sole, err := renter("individual_enterprise", "")
	require.NoError(t, err, "individual_enterprise fits the widened column")
	_, err = renter("association", "Old code")
	assert.Error(t, err, "old renter codes are no longer written")
	_, err = renter("joint_tenancy", "Indivision")
	assert.Error(t, err, "a renter is never an indivision")

	soleOwner, err := owner("individual_enterprise", "Awa", "Koné", "")
	require.NoError(t, err, "a sole proprietor is named like a person, no company name needed")
	_, err = owner("nonprofit", "", "", "")
	assert.Error(t, err, "an organisation needs its company name")
	ngo, err := owner("nonprofit", "", "", "ONG Espoir")
	require.NoError(t, err)
	_, err = owner("joint_tenancy", "", "", "Indivision Kouassi")
	assert.NoError(t, err, "kept owner categories stay valid")

	require.NoError(t, migrator.DownTo(previous), "down")
	assert.Equal(t, "association", renterType(association))
	assert.Equal(t, "government", renterType(government))
	assert.Equal(t, "individual", renterType(sole))
	var soleType, ngoType string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT owner_type FROM owner.owners WHERE id = $1`, soleOwner).Scan(&soleType))
	require.NoError(t, db.QueryRowContext(ctx, `SELECT owner_type FROM owner.owners WHERE id = $1`, ngo).Scan(&ngoType))
	assert.Equal(t, "individual", soleType)
	assert.Equal(t, "company", ngoType)

	require.NoError(t, migrator.Up(), "up again")
	assert.Equal(t, "nonprofit", renterType(association))
}
