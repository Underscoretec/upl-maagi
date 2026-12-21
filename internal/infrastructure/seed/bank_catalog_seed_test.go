//go:build integration

package seed

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bankCatalogDDL mirrors financial.bank_catalog (unique country + short_name).
const bankCatalogDDL = `
CREATE SCHEMA IF NOT EXISTS financial;
CREATE TABLE financial.bank_catalog (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    country    varchar(2) NOT NULL,
    short_name varchar(50) NOT NULL,
    full_name  varchar(200) NOT NULL,
    swift_code varchar(11),
    active     boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT bank_catalog_country_short_name_key UNIQUE (country, short_name)
);`

func TestSeedBankCatalog_RealFile(t *testing.T) {
	ctx := context.Background()
	db := newPGContainer(t)
	_, err := db.ExecContext(ctx, bankCatalogDDL)
	require.NoError(t, err)
	s := NewReferenceSeeder(db, filepath.Join(repoRoot(t), "configs", "reference"))

	n, err := s.seedBankCatalog(ctx)
	require.NoError(t, err)
	assert.Equal(t, 18, n, "an empty catalog gets the Côte d'Ivoire banks")
	assert.Equal(t, 18, count(t, db, "SELECT count(*) FROM financial.bank_catalog WHERE country='CI' AND active"))

	// A platform admin deactivates a bank and corrects a name: a later seed keeps both.
	_, err = db.ExecContext(ctx, `UPDATE financial.bank_catalog SET active=false, full_name='Edited' WHERE short_name='SCB'`)
	require.NoError(t, err)
	n, err = s.seedBankCatalog(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, n, "seed-once: nothing re-inserted")
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM financial.bank_catalog WHERE short_name='SCB' AND NOT active AND full_name='Edited'"))
	assert.Equal(t, 18, count(t, db, "SELECT count(*) FROM financial.bank_catalog"))
}
