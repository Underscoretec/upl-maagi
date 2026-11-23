//go:build integration

package repositories

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	msgDomain "maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// GORM-exit: validates the sqlc/pgx conversation repository against real Postgres with RLS
// (messaging.conversations + conversation_participants are tenant-scoped). Covers CRUD + the
// jsonb metadata round-trip, the participant lifecycle, the dynamic filter/pagination finders,
// and the IncludeUnclaimedSupport branch (support conversation with no active staff participant).
func TestConversationRepository_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool from clone DSN")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	userA := sharedDomain.NewID()
	userB := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	seedMessagingTenant(t, pool, tenantID)
	seedMessagingUser(t, pool, tenantID, userA, "user-a")
	seedMessagingUser(t, pool, tenantID, userB, "user-b")
	seedMessagingProperty(t, pool, tenantID, propertyID, userA)

	repo := NewConversationRepository(pool)
	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	// --- Create + GetByID round-trip (incl. jsonb metadata + property/context) ----------------
	conv := &msgDomain.Conversation{
		Subject:     "Lease question",
		Type:        msgDomain.ConversationType("direct"),
		Status:      msgDomain.ConversationStatus("active"),
		PropertyID:  &propertyID,
		ContextType: strptr("lease"),
		Metadata:    sharedDomain.JSONMap{"source": "portal", "priority": "high"},
	}
	conv.ID = sharedDomain.NewID()
	conv.TenantID = tenantID
	conv.CreatedBy = userA
	require.NoError(t, repo.Create(ctx, conv))

	got, err := repo.GetByID(ctx, conv.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "Lease question", got.Subject)
	assert.Equal(t, msgDomain.ConversationType("direct"), got.Type)
	require.NotNil(t, got.PropertyID)
	assert.Equal(t, propertyID, *got.PropertyID)
	require.NotNil(t, got.ContextType)
	assert.Equal(t, "lease", *got.ContextType)
	assert.Equal(t, "portal", got.Metadata["source"])
	assert.Equal(t, 1, got.Version)

	// --- Participants lifecycle ---------------------------------------------------------------
	part := &msgDomain.Participant{
		ConversationID:  conv.ID,
		UserID:          userA,
		ParticipantType: msgDomain.ParticipantType("owner"),
		Role:            msgDomain.ParticipantRole("member"),
	}
	part.ID = sharedDomain.NewID()
	require.NoError(t, repo.AddParticipant(ctx, part))

	participants, err := repo.GetParticipants(ctx, conv.ID)
	require.NoError(t, err)
	require.Len(t, participants, 1)
	assert.Equal(t, userA, participants[0].UserID)

	p, err := repo.GetParticipant(ctx, conv.ID, userA)
	require.NoError(t, err)
	p.UnreadCount = 5
	p.IsMuted = true
	require.NoError(t, repo.UpdateParticipant(ctx, p))
	reP, err := repo.GetParticipant(ctx, conv.ID, userA)
	require.NoError(t, err)
	assert.Equal(t, 5, reP.UnreadCount)
	assert.True(t, reP.IsMuted)

	// --- GetByUser (participant branch) + filters ---------------------------------------------
	convs, total, err := repo.GetByUser(ctx, userA, tenantID, msgDomain.ConversationFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, convs, 1)

	activeStatus := msgDomain.ConversationStatus("active")
	_, total, err = repo.GetByUser(ctx, userA, tenantID, msgDomain.ConversationFilters{Status: &activeStatus, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	closedStatus := msgDomain.ConversationStatus("closed")
	_, total, err = repo.GetByUser(ctx, userA, tenantID, msgDomain.ConversationFilters{Status: &closedStatus, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total, "no closed conversations")

	// userB is not a participant → sees nothing without unclaimed-support.
	_, total, err = repo.GetByUser(ctx, userB, tenantID, msgDomain.ConversationFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)

	// --- IncludeUnclaimedSupport branch -------------------------------------------------------
	// (a) a support conversation with NO staff participant → claimable by any user.
	unclaimed := &msgDomain.Conversation{Subject: "Help", Type: msgDomain.ConversationType("support"), Status: msgDomain.ConversationStatus("active")}
	unclaimed.ID = sharedDomain.NewID()
	unclaimed.TenantID = tenantID
	unclaimed.CreatedBy = userA
	require.NoError(t, repo.Create(ctx, unclaimed))

	// (b) a support conversation WITH an active staff participant → NOT claimable.
	claimed := &msgDomain.Conversation{Subject: "Help2", Type: msgDomain.ConversationType("support"), Status: msgDomain.ConversationStatus("active")}
	claimed.ID = sharedDomain.NewID()
	claimed.TenantID = tenantID
	claimed.CreatedBy = userA
	require.NoError(t, repo.Create(ctx, claimed))
	staff := &msgDomain.Participant{ConversationID: claimed.ID, UserID: userA, ParticipantType: msgDomain.ParticipantType("staff"), Role: msgDomain.ParticipantRole("member")}
	staff.ID = sharedDomain.NewID()
	require.NoError(t, repo.AddParticipant(ctx, staff))

	claimable, total, err := repo.GetByUser(ctx, userB, tenantID, msgDomain.ConversationFilters{IncludeUnclaimedSupport: true, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total, "only the unclaimed support conversation is visible to userB")
	require.Len(t, claimable, 1)
	assert.Equal(t, unclaimed.ID, claimable[0].ID)

	// --- GetByContext + GetByProperty ---------------------------------------------------------
	byCtx, err := repo.GetByContext(ctx, tenantID, "lease", propertyID)
	require.NoError(t, err)
	assert.Len(t, byCtx, 0, "context_id is unset on the created conversation")

	byProp, total, err := repo.GetByProperty(ctx, tenantID, propertyID, msgDomain.ConversationFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, byProp, 1)
	assert.Equal(t, conv.ID, byProp[0].ID)

	// --- Update + soft Delete -----------------------------------------------------------------
	got.Status = msgDomain.ConversationStatus("archived")
	require.NoError(t, repo.Update(ctx, got))
	reloaded, err := repo.GetByID(ctx, conv.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, msgDomain.ConversationStatus("archived"), reloaded.Status)

	require.NoError(t, repo.Delete(ctx, conv.ID, tenantID))
	_, err = repo.GetByID(ctx, conv.ID, tenantID)
	require.Error(t, err, "soft-deleted conversation is not found")
	assert.Error(t, repo.Delete(ctx, conv.ID, tenantID), "second delete is not-found")

	// RemoveParticipant marks left.
	require.NoError(t, repo.RemoveParticipant(ctx, claimed.ID, userA))
	assert.Error(t, repo.RemoveParticipant(ctx, claimed.ID, userA), "second remove is not-found")
}

func strptr(s string) *string { return &s }

// seedMessagingTenant inserts a tenant.organizations row (conversations.tenant_id FKs to it).
func seedMessagingTenant(t *testing.T, pool *pgxpool.Pool, tenant sharedDomain.ID) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		 VALUES ($1::uuid, $1::uuid, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1::uuid, $1::uuid, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		tenant.String(), "Org "+tenant.String(), "org-"+tenant.String())
	require.NoError(t, err, "seed tenant.organizations")
}

// seedMessagingUser inserts a minimal identity.users row (conversations.created_by +
// conversation_participants.user_id FK to it).
func seedMessagingUser(t *testing.T, pool *pgxpool.Pool, tenant, userID sharedDomain.ID, slug string) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO identity.users (id, tenant_id, email, password_hash)
		 VALUES ($1::uuid, $2::uuid, $3, 'x')
		 ON CONFLICT (id) DO NOTHING`,
		userID.String(), tenant.String(), slug+"-"+userID.String()+"@test.local")
	require.NoError(t, err, "seed identity.users")
}

// seedMessagingProperty inserts a minimal property.properties row (conversations.property_id FKs to it).
func seedMessagingProperty(t *testing.T, pool *pgxpool.Pool, tenant, propertyID, createdBy sharedDomain.ID) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO property.properties
			(id, tenant_id, title, property_type, city, country, owner_id, created_by, created_at, updated_at)
		 VALUES ($1::uuid, $2::uuid, 'Test Property', 'apartment'::property.property_type,
			 'Dakar', 'Senegal', $3::uuid, $4::uuid, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		propertyID.String(), tenant.String(), sharedDomain.NewID().String(), createdBy.String())
	require.NoError(t, err, "seed property.properties")
}
