//go:build integration

// The engagement handover against real Postgres, wired as the process wires it:
// the engagement repository, the pgx TxManager and the lease-transfer adapter.
//   - activating with a future start date schedules the engagement;
//   - engagement.find_due_scheduled_engagements (SECURITY DEFINER, no agency
//     set) finds it on its start date;
//   - the daily run closes the active engagement the day before, moves the
//     property's current leases and their renter accounts to the new one (ended
//     leases stay), and activates the new one — all in one transaction.

package modules

import (
	"context"
	"database/sql"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementDomain "maagi/internal/modules/engagement/domain"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
)

func seedHandoverProperty(t *testing.T, db *sql.DB, tenantID, ownerID, propertyID, actor domain.ID) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by)
		VALUES ($1, $2, 'company', 'SCI Handover', 'handover@test.ci', $3)`, ownerID.String(), tenantID.String(), actor.String())
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		VALUES ($1, $2, 'Villa Basse', 'house', 'Grand-Bassam', 'CI', $3, $4)`,
		propertyID.String(), tenantID.String(), ownerID.String(), actor.String())
	require.NoError(t, err)
}

func seedHandoverLease(t *testing.T, db *sql.DB, tenantID, propertyID, engagementID, actor domain.ID, status string) domain.ID {
	t.Helper()
	id := domain.NewID()
	_, err := db.Exec(`INSERT INTO rental.leases
		(id, tenant_id, lease_number, property_id, engagement_id, lease_type, status, start_date, end_date,
		 created_by, monthly_rent, security_deposit)
		VALUES ($1, $2, $3, $4, $5, 'residential', $6, '2026-01-01', '2027-12-31', $7,
		 '{"amount": 750000, "currency": "XOF"}', '{"amount": 1500000, "currency": "XOF"}')`,
		id.String(), tenantID.String(), "LSE-"+id.String()[:8], propertyID.String(), engagementID.String(), status, actor.String())
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO financial.renter_accounts
		(tenant_id, created_by, updated_by, renter_id, lease_id, property_id, owner_id, engagement_id)
		VALUES ($1, $2, $2, $3, $4, $5, $6, $7)`,
		tenantID.String(), actor.String(), domain.NewID().String(), id.String(), propertyID.String(), domain.NewID().String(), engagementID.String())
	require.NoError(t, err)
	return id
}

func engagementOf(t *testing.T, db *sql.DB, table, column string, id domain.ID) string {
	t.Helper()
	var eng string
	require.NoError(t, db.QueryRow(`SELECT engagement_id::text FROM `+table+` WHERE `+column+` = $1`, id.String()).Scan(&eng))
	return eng
}

func TestEngagementHandover_Integration(t *testing.T) {
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)

	repo := engagementRepos.NewEngagementRepository(pool)
	svc := engagementServices.NewEngagementService(repo).
		WithHandover(repo, sharedb.NewPgxTxManager(pool), engagementLeaseTransferAdapter{pool: pool})

	// The engagement in force, with a current and an ended lease.
	current, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
	})
	require.NoError(t, err)
	_, err = svc.ActivateEngagement(ctx, tenantID, current.ID, actor)
	require.NoError(t, err)
	activeLease := seedHandoverLease(t, db, tenantID, propertyID, current.ID, actor, "active")
	endedLease := seedHandoverLease(t, db, tenantID, propertyID, current.ID, actor, "terminated")

	// Its replacement, starting on the 1st of next month: scheduled.
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
	next, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental", StartDate: &start,
	})
	require.NoError(t, err)
	scheduled, err := svc.ActivateEngagement(ctx, tenantID, next.ID, actor)
	require.NoError(t, err)
	assert.Equal(t, "scheduled", scheduled.Status)

	// Not due before its start date.
	n, err := svc.RunDueHandovers(ctx, start.AddDate(0, 0, -1), 100)
	require.NoError(t, err)
	assert.Equal(t, 0, n)

	// On its start date the handover runs.
	n, err = svc.RunDueHandovers(ctx, start, 100)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	gotNext, err := repo.FindByID(ctx, next.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, engagementDomain.EngagementStatusActive, gotNext.Status)
	gotOld, err := repo.FindByID(ctx, current.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, engagementDomain.EngagementStatusClosed, gotOld.Status)
	require.NotNil(t, gotOld.EndDate)
	assert.Equal(t, start.AddDate(0, 0, -1).Format("2006-01-02"), gotOld.EndDate.UTC().Format("2006-01-02"))

	assert.Equal(t, next.ID.String(), engagementOf(t, db, "rental.leases", "id", activeLease), "the current lease moves")
	assert.Equal(t, next.ID.String(), engagementOf(t, db, "financial.renter_accounts", "lease_id", activeLease), "its renter account follows")
	assert.Equal(t, current.ID.String(), engagementOf(t, db, "rental.leases", "id", endedLease), "an ended lease stays")

	// The by-property view lists the property once, the new engagement first.
	groups, totals, err := repo.ListByProperty(ctx, tenantID, nil, 0, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), totals.Properties)
	assert.Equal(t, int64(2), totals.Engagements)
	require.Len(t, groups, 1)
	require.Len(t, groups[0].Engagements, 2)
	assert.Equal(t, next.ID, groups[0].Engagements[0].ID, "the active engagement comes before the history")
	assert.Equal(t, "Villa Basse", groups[0].PropertyTitle)
	assert.Equal(t, 0, groups[0].LeaseOverrides)
	found, _, err := repo.ListByProperty(ctx, tenantID, &engagementDomain.EngagementListFilters{Search: gotNext.Reference}, 0, 20)
	require.NoError(t, err)
	assert.Len(t, found, 1, "found by its ENG reference")

	// Filters apply to the same engagement, and to the property.
	_, none, err := repo.ListByProperty(ctx, tenantID, &engagementDomain.EngagementListFilters{WithoutActiveRental: true}, 0, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(0), none.Properties, "the property has an active rental engagement")
	closedRental := engagementDomain.EngagementStatusClosed
	rental := engagementDomain.EngagementTypeRental
	_, closedOnly, err := repo.ListByProperty(ctx, tenantID, &engagementDomain.EngagementListFilters{EngagementType: &rental, Status: &closedRental}, 0, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), closedOnly.Properties)
	assert.Equal(t, int64(1), closedOnly.Engagements, "only the closed rental engagement matches")

	// An end date can be set and cleared again.
	end := start.AddDate(1, 0, 0)
	_, err = svc.UpdateEngagement(ctx, tenantID, next.ID, actor, engagementServices.UpdateEngagementRequest{EndDate: &end})
	require.NoError(t, err)
	_, expiring, err := repo.ListByProperty(ctx, tenantID, &engagementDomain.EngagementListFilters{ExpiringSoon: true}, 0, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(0), expiring.Engagements, "ending in a year is not expiring soon")
	cleared, err := svc.UpdateEngagement(ctx, tenantID, next.ID, actor, engagementServices.UpdateEngagementRequest{ClearEndDate: true})
	require.NoError(t, err)
	assert.Nil(t, cleared.EndDate)

	// Nothing left to do on a second run.
	n, err = svc.RunDueHandovers(ctx, start, 100)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
}

// Closing an engagement sets its end date: today by default, or the chosen day.
func TestEngagementClose_SetsEndDate_Integration(t *testing.T) {
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)

	repo := engagementRepos.NewEngagementRepository(pool)
	svc := engagementServices.NewEngagementService(repo)

	start := time.Now().UTC().AddDate(0, 0, -30)
	create := func(engType string) domain.ID {
		eng, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
			PropertyID: propertyID, OwnerID: ownerID, EngagementType: engType, StartDate: &start,
		})
		require.NoError(t, err)
		_, err = svc.ActivateEngagement(ctx, tenantID, eng.ID, actor)
		require.NoError(t, err)
		return eng.ID
	}
	day := func(id domain.ID) string {
		got, err := repo.FindByID(ctx, id, tenantID)
		require.NoError(t, err)
		assert.Equal(t, engagementDomain.EngagementStatusClosed, got.Status)
		require.NotNil(t, got.EndDate)
		return got.EndDate.UTC().Format("2006-01-02")
	}

	// Default: today.
	id := create("rental")
	_, err := svc.CloseEngagementOn(ctx, tenantID, id, actor, nil)
	require.NoError(t, err)
	assert.Equal(t, time.Now().UTC().Format("2006-01-02"), day(id))

	// A chosen past day, on or after the start.
	chosen := start.AddDate(0, 0, 10)
	id2 := create("tax")
	_, err = svc.CloseEngagementOn(ctx, tenantID, id2, actor, &chosen)
	require.NoError(t, err)
	assert.Equal(t, chosen.Format("2006-01-02"), day(id2))

	// Refused: before the start, and in the future.
	id3 := create("sales")
	before := start.AddDate(0, 0, -1)
	_, err = svc.CloseEngagementOn(ctx, tenantID, id3, actor, &before)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "end date")
	future := time.Now().UTC().AddDate(0, 0, 2)
	_, err = svc.CloseEngagementOn(ctx, tenantID, id3, actor, &future)
	require.Error(t, err)
}

// Each engagement change leaves its event in the outbox, committed with the change:
// the sales and financial handlers on engagement.* receive them.
func TestEngagementEvents_ReachTheOutbox_Integration(t *testing.T) {
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)

	repo := engagementRepos.NewEngagementRepository(pool)
	svc := engagementServices.NewEngagementService(repo).
		WithHandover(repo, sharedb.NewPgxTxManager(pool), engagementLeaseTransferAdapter{pool: pool}).
		WithOutbox(outbox.NewOutboxStorePgx(pool))

	eng, err := svc.CreateEngagement(ctx, tenantID, actor, engagementServices.CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
	})
	require.NoError(t, err)
	_, err = svc.ActivateEngagement(ctx, tenantID, eng.ID, actor)
	require.NoError(t, err)
	_, err = svc.CloseEngagement(ctx, tenantID, eng.ID, actor)
	require.NoError(t, err)

	rows, err := db.Query(`SELECT event_type FROM messaging.event_outbox
		WHERE aggregate_type = 'engagement' AND aggregate_id = $1 ORDER BY created_at, event_type`, eng.ID.String())
	require.NoError(t, err)
	defer rows.Close()
	var types []string
	for rows.Next() {
		var ty string
		require.NoError(t, rows.Scan(&ty))
		types = append(types, ty)
	}
	assert.ElementsMatch(t, []string{"engagement.created", "engagement.activated", "engagement.closed"}, types)
}
