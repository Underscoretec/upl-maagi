//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	msgDomain "maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// GORM-exit phase 2: validates the sqlc/pgx announcement repository against real Postgres with RLS
// (messaging.announcements is FORCE RLS). Covers CRUD + jsonb round-trips, the acknowledgment
// lifecycle with count increment, target-audience filtering in GetForUser, and — crucially — the
// cross-tenant scheduler reads via the SECURITY DEFINER functions under RunInSystemTx (a naive
// tenant-scoped read would see 0 rows across tenants).
func TestAnnouncementRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool")
	defer pool.Close()

	tenantA := sharedDomain.NewID()
	tenantB := sharedDomain.NewID()
	author := sharedDomain.NewID()
	renter := sharedDomain.NewID()
	seedMessagingTenant(t, pool, tenantA)
	seedMessagingTenant(t, pool, tenantB)
	seedMessagingUser(t, pool, tenantA, author, "author")
	seedMessagingUser(t, pool, tenantA, renter, "renter")

	repo := NewAnnouncementRepository(pool)
	ctxA := sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tenantA.String()), "agency_admin")

	// --- Create + GetByID (jsonb round-trip) --------------------------------------------------
	ann := &msgDomain.Announcement{
		Title:          "Welcome",
		Content:        "Hello all",
		Priority:       msgDomain.AnnouncementPriority("normal"),
		Status:         msgDomain.AnnouncementStatusPublished,
		TargetAudience: msgDomain.TargetAudience{Type: msgDomain.TargetAudienceAll},
		Metadata:       sharedDomain.JSONMap{"campaign": "q4"},
	}
	now := time.Now().UTC().Truncate(time.Second)
	pub := now.Add(-time.Hour)
	ann.PublishedAt = &pub
	ann.ID = sharedDomain.NewID()
	ann.TenantID = tenantA
	ann.CreatedBy = author
	require.NoError(t, repo.Create(ctxA, ann))

	got, err := repo.GetByID(ctxA, ann.ID, tenantA)
	require.NoError(t, err)
	assert.Equal(t, "Welcome", got.Title)
	assert.Equal(t, msgDomain.TargetAudienceAll, got.TargetAudience.Type)
	assert.Equal(t, "q4", got.Metadata["campaign"])
	assert.Equal(t, []msgDomain.DeliveryChannel{"in_app"}, []msgDomain.DeliveryChannel(got.DeliveryChannels), "delivery_channels defaulted")

	// --- GetForUser targeting -----------------------------------------------------------------
	renterRole := "renter"
	forUser, total, err := repo.GetForUser(ctxA, renter, tenantA, msgDomain.AnnouncementFilters{
		UserID: &renter, UserRole: &renterRole, Page: 1, Limit: 10,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total, "'all' audience is visible to the renter")
	require.Len(t, forUser, 1)

	// A custom-audience announcement targeting ONLY the renter's id.
	custom := &msgDomain.Announcement{
		Title: "VIP", Content: "just you", Priority: msgDomain.AnnouncementPriority("important"),
		Status:         msgDomain.AnnouncementStatusPublished,
		TargetAudience: msgDomain.TargetAudience{Type: msgDomain.TargetAudienceCustom, UserIDs: []string{renter.String()}},
	}
	custom.PublishedAt = &pub
	custom.ID = sharedDomain.NewID()
	custom.TenantID = tenantA
	custom.CreatedBy = author
	require.NoError(t, repo.Create(ctxA, custom))

	_, total, err = repo.GetForUser(ctxA, renter, tenantA, msgDomain.AnnouncementFilters{UserID: &renter, UserRole: &renterRole, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "custom audience containing the renter is now also visible")

	other := sharedDomain.NewID()
	_, total, err = repo.GetForUser(ctxA, other, tenantA, msgDomain.AnnouncementFilters{UserID: &other, UserRole: &renterRole, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total, "a different user does NOT see the custom-targeted announcement")

	// --- Acknowledgment lifecycle -------------------------------------------------------------
	ack := &msgDomain.Acknowledgment{AnnouncementID: ann.ID, UserID: renter, Channel: msgDomain.DeliveryChannel("in_app")}
	ack.ID = sharedDomain.NewID()
	require.NoError(t, repo.AddAcknowledgment(ctxA, ack))
	has, err := repo.HasUserAcknowledged(ctxA, ann.ID, renter)
	require.NoError(t, err)
	assert.True(t, has)
	reAnn, err := repo.GetByID(ctxA, ann.ID, tenantA)
	require.NoError(t, err)
	assert.Equal(t, 1, reAnn.AcknowledgmentCount, "AddAcknowledgment incremented the count")
	acks, err := repo.GetAcknowledgments(ctxA, ann.ID)
	require.NoError(t, err)
	assert.Len(t, acks, 1)

	// --- List status filter -------------------------------------------------------------------
	publishedStatus := msgDomain.AnnouncementStatusPublished
	_, total, err = repo.List(ctxA, tenantA, msgDomain.AnnouncementFilters{Status: &publishedStatus, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "two published, non-expired announcements")

	// --- Cross-tenant scheduler reads (SECDEF under RunInSystemTx) -----------------------------
	// A scheduled announcement in EACH tenant, due in the past.
	past := now.Add(-time.Minute)
	for _, tt := range []struct {
		tenant sharedDomain.ID
		who    sharedDomain.ID
	}{{tenantA, author}, {tenantB, author}} {
		if tt.tenant == tenantB {
			seedMessagingUser(t, pool, tenantB, author, "author-b")
		}
		sched := &msgDomain.Announcement{
			Title: "Scheduled", Content: "soon", Priority: msgDomain.AnnouncementPriority("normal"),
			Status: msgDomain.AnnouncementStatusScheduled, TargetAudience: msgDomain.TargetAudience{Type: msgDomain.TargetAudienceAll},
			ScheduledAt: &past,
		}
		sched.ID = sharedDomain.NewID()
		sched.TenantID = tt.tenant
		sched.CreatedBy = tt.who
		ctxT := sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tt.tenant.String()), "agency_admin")
		require.NoError(t, repo.Create(ctxT, sched))
	}

	// Background path: NO tenant in context — SECDEF read must return BOTH tenants' scheduled rows.
	due, err := repo.GetScheduledForPublishing(context.Background())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(due), 2, "cross-tenant SECDEF read returns scheduled rows from both tenants")
	seenTenants := map[string]bool{}
	for _, d := range due {
		seenTenants[d.TenantID.String()] = true
	}
	assert.True(t, seenTenants[tenantA.String()] && seenTenants[tenantB.String()], "both tenants represented")

	// Publish each via the per-tenant Update path (no tenant in ctx → uses ann.TenantID + app_user).
	for i := range due {
		due[i].Status = msgDomain.AnnouncementStatusPublished
		due[i].PublishedAt = &now
		require.NoError(t, repo.Update(context.Background(), &due[i]))
	}
	due2, err := repo.GetScheduledForPublishing(context.Background())
	require.NoError(t, err)
	assert.Empty(t, due2, "all scheduled announcements were published")

	// --- Update + soft Delete -----------------------------------------------------------------
	got.Title = "Welcome v2"
	require.NoError(t, repo.Update(ctxA, got))
	re, err := repo.GetByID(ctxA, ann.ID, tenantA)
	require.NoError(t, err)
	assert.Equal(t, "Welcome v2", re.Title)

	require.NoError(t, repo.Delete(ctxA, ann.ID, tenantA))
	_, err = repo.GetByID(ctxA, ann.ID, tenantA)
	require.Error(t, err, "soft-deleted announcement not found")
}
