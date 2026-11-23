package repositories

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
)

// TestAgencyBucketMappingRoundTrip proves the write-side and read-side mapping
// of LedgerEntry.AgencyBucket are faithful twins: nil ⇔ SQL NULL, empty ⇒ nil,
// and every bucket value round-trips. Pure functions — no database, runs in CI
// without testcontainers. Guards the M2 persistence of agency_bucket.
func TestAgencyBucketMappingRoundTrip(t *testing.T) {
	// nil (non-agency leg) → SQL NULL → nil.
	require.False(t, agencyBucketPtrToPgText(nil).Valid, "nil bucket must map to SQL NULL")
	assert.Nil(t, pgTextToAgencyBucketPtr(pgtype.Text{}), "SQL NULL must map back to nil")

	// A valid-but-empty string (defensive) also reads back as nil.
	assert.Nil(t, pgTextToAgencyBucketPtr(pgtype.Text{String: "", Valid: true}))

	// Every bucket value round-trips write → read unchanged.
	for _, b := range []financialDomain.AgencyBucket{
		financialDomain.AgencyBucketCash,
		financialDomain.AgencyBucketCommission,
		financialDomain.AgencyBucketDepositLiability,
		financialDomain.AgencyBucketOther,
	} {
		bucket := b
		pg := agencyBucketPtrToPgText(&bucket)
		require.True(t, pg.Valid, "bucket %q must map to a non-NULL text", b)
		assert.Equal(t, string(b), pg.String)

		got := pgTextToAgencyBucketPtr(pg)
		require.NotNil(t, got, "non-NULL text must map back to a bucket")
		assert.Equal(t, b, *got)
	}
}
