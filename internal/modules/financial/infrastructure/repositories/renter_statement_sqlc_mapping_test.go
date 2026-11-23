package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// TestRenterStatementRowToDomain proves the sqlc-row → domain mapping used by the
// pilot FindByID path (Track C) is faithful: every field the GORM path returned
// is populated, nullable periods are handled, and money/JSONB overrides carry
// through. Pure function — no database, runs in CI without testcontainers.
func TestRenterStatementRowToDomain(t *testing.T) {
	id := uuid.New()
	tenant := uuid.New()
	lease := uuid.New()
	client := uuid.New()
	createdBy := uuid.New()
	updatedBy := uuid.New()

	asOf := time.Date(2026, time.March, 15, 10, 0, 0, 0, time.UTC)
	pStart := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	pEnd := time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC)
	created := time.Date(2026, time.March, 15, 10, 0, 0, 0, time.UTC)
	updated := time.Date(2026, time.March, 16, 11, 0, 0, 0, time.UTC)

	row := financialdb.FinancialRenterStatement{
		ID:              pgUUID(id),
		TenantID:        pgUUID(tenant),
		StatementNumber: "AVIS-A-0001",
		LeaseID:         pgUUID(lease),
		ClientID:        pgUUID(client),
		AsOfDate:        pgtype.Timestamptz{Time: asOf, Valid: true},
		PeriodStart:     pgtype.Timestamptz{Time: pStart, Valid: true},
		PeriodEnd:       pgtype.Timestamptz{Time: pEnd, Valid: true},
		CurrentCharge:   sharedDomain.Money{Amount: 80000, Currency: "XOF"},
		ArrearsTotal:    sharedDomain.Money{Amount: 45000, Currency: "XOF"},
		TotalDue:        sharedDomain.Money{Amount: 125000, Currency: "XOF"},
		OpenInvoices: financialDomain.StatementOpenInvoices{
			{InvoiceNumber: "INV-1", Outstanding: 45000},
		},
		CreatedAt: pgtype.Timestamptz{Time: created, Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: updated, Valid: true},
		CreatedBy: pgUUID(createdBy),
		UpdatedBy: pgUUID(updatedBy),
	}

	got := renterStatementRowToDomain(row)
	require.NotNil(t, got)

	require.Equal(t, id.String(), got.ID.String())
	require.Equal(t, tenant.String(), got.TenantID.String())
	require.Equal(t, "AVIS-A-0001", got.StatementNumber)
	require.Equal(t, lease.String(), got.LeaseID.String())
	require.Equal(t, client.String(), got.ClientID.String())
	require.Equal(t, asOf, got.AsOfDate)

	require.NotNil(t, got.PeriodStart)
	require.Equal(t, pStart, *got.PeriodStart)
	require.NotNil(t, got.PeriodEnd)
	require.Equal(t, pEnd, *got.PeriodEnd)

	require.Equal(t, int64(80000), got.CurrentCharge.Amount)
	require.Equal(t, "XOF", got.CurrentCharge.Currency)
	require.Equal(t, int64(45000), got.ArrearsTotal.Amount)
	require.Equal(t, int64(125000), got.TotalDue.Amount)

	require.Len(t, got.OpenInvoices, 1)
	require.Equal(t, "INV-1", got.OpenInvoices[0].InvoiceNumber)

	require.Equal(t, created, got.CreatedAt)
	require.Equal(t, updated, got.UpdatedAt)
	require.Equal(t, createdBy.String(), got.CreatedBy.String())
	require.Equal(t, updatedBy.String(), got.UpdatedBy.String())
}

// TestRenterStatementRowToDomain_NullPeriods proves nullable period columns map
// to nil pointers (not the zero time), matching GORM's *time.Time behaviour.
func TestRenterStatementRowToDomain_NullPeriods(t *testing.T) {
	row := financialdb.FinancialRenterStatement{
		ID:              pgUUID(uuid.New()),
		TenantID:        pgUUID(uuid.New()),
		StatementNumber: "AVIS-A-0002",
		LeaseID:         pgUUID(uuid.New()),
		ClientID:        pgUUID(uuid.New()),
		AsOfDate:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
		PeriodStart:     pgtype.Timestamptz{Valid: false},
		PeriodEnd:       pgtype.Timestamptz{Valid: false},
		CurrentCharge:   sharedDomain.Money{Amount: 1, Currency: "XOF"},
		ArrearsTotal:    sharedDomain.Money{Amount: 0, Currency: "XOF"},
		TotalDue:        sharedDomain.Money{Amount: 1, Currency: "XOF"},
		CreatedBy:       pgUUID(uuid.New()),
		UpdatedBy:       pgUUID(uuid.New()),
	}

	got := renterStatementRowToDomain(row)
	require.NotNil(t, got)
	require.Nil(t, got.PeriodStart, "null period_start must map to a nil pointer")
	require.Nil(t, got.PeriodEnd, "null period_end must map to a nil pointer")
}

// TestIDPgUUIDRoundTrip proves the arg/result UUID conversions are inverse.
func TestIDPgUUIDRoundTrip(t *testing.T) {
	id := sharedDomain.NewID()
	require.Equal(t, id.String(), pgUUIDToID(idToPgUUID(id)).String())

	// An invalid pg uuid maps to the zero ID (defensive: RLS never returns one,
	// but the mapper must not panic).
	require.True(t, pgUUIDToID(pgtype.UUID{Valid: false}).IsZero())
}

// pgUUID is a local test helper mirroring idToPgUUID for raw uuid.UUID values.
func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}
