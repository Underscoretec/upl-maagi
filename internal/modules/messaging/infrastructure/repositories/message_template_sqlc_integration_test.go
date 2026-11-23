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

// GORM-exit sibling move: validates the sqlc message repository (incl. the Create side-effects that
// bump the conversation and increment other participants' unread counts) against real Postgres.
func TestMessageRepository_SQLC_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	sender := sharedDomain.NewID()
	other := sharedDomain.NewID()
	seedMessagingTenant(t, pool, tenantID)
	seedMessagingUser(t, pool, tenantID, sender, "sender")
	seedMessagingUser(t, pool, tenantID, other, "other")

	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")

	convRepo := NewConversationRepository(pool)
	conv := &msgDomain.Conversation{Subject: "chat", Type: msgDomain.ConversationType("direct"), Status: msgDomain.ConversationStatus("active")}
	conv.ID = sharedDomain.NewID()
	conv.TenantID = tenantID
	conv.CreatedBy = sender
	require.NoError(t, convRepo.Create(ctx, conv))
	for _, uid := range []sharedDomain.ID{sender, other} {
		p := &msgDomain.Participant{ConversationID: conv.ID, UserID: uid, ParticipantType: msgDomain.ParticipantType("owner"), Role: msgDomain.ParticipantRole("member")}
		p.ID = sharedDomain.NewID()
		require.NoError(t, convRepo.AddParticipant(ctx, p))
	}

	repo := NewMessageRepository(pool)
	msg := &msgDomain.Message{
		ConversationID: conv.ID,
		SenderID:       &sender,
		SenderType:     msgDomain.SenderType("user"),
		Content:        "hello",
		ContentType:    msgDomain.ContentType("text"),
		Attachments:    msgDomain.Attachments{{ID: "a1", Filename: "f.pdf", URL: "http://x/f.pdf", Size: 10, ContentType: "application/pdf"}},
		Metadata:       sharedDomain.JSONMap{"k": "v"},
	}
	msg.ID = sharedDomain.NewID()
	require.NoError(t, repo.Create(ctx, msg))

	// Create bumped the conversation (message_count=1) and incremented 'other' unread.
	gotConv, err := convRepo.GetByID(ctx, conv.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, gotConv.MessageCount)
	require.NotNil(t, gotConv.LastMessageAt)

	got, err := repo.GetByID(ctx, msg.ID)
	require.NoError(t, err)
	assert.Equal(t, "hello", got.Content)
	require.Len(t, got.Attachments, 1)
	assert.Equal(t, "f.pdf", got.Attachments[0].Filename)
	assert.Equal(t, "v", got.Metadata["k"])

	n, err := repo.CountByConversation(ctx, conv.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)

	msgs, total, err := repo.GetByConversation(ctx, conv.ID, msgDomain.Pagination{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, msgs, 1)

	latest, err := repo.GetLatestMessage(ctx, conv.ID)
	require.NoError(t, err)
	require.NotNil(t, latest)
	assert.Equal(t, msg.ID, latest.ID)

	unread, err := repo.GetUnreadCounts(ctx, other, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, unread[conv.ID])

	require.NoError(t, repo.MarkAsRead(ctx, conv.ID, other, msg.ID))
	unread, err = repo.GetUnreadCounts(ctx, other, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 0, unread[conv.ID], "unread cleared after MarkAsRead")

	got.Content = "edited"
	require.NoError(t, repo.Update(ctx, got))
	re, err := repo.GetByID(ctx, msg.ID)
	require.NoError(t, err)
	assert.Equal(t, "edited", re.Content)

	require.NoError(t, repo.Delete(ctx, msg.ID))
	_, err = repo.GetByID(ctx, msg.ID)
	require.Error(t, err, "soft-deleted message not found")
}

// GORM-exit sibling move: validates the sqlc template repository incl. the dynamic List filters
// (category / is_active / search / tags via jsonb_exists_any) and the system-template delete guard.
func TestTemplateRepository_SQLC_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "pgx pool")
	defer pool.Close()

	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	seedMessagingTenant(t, pool, tenantID)
	seedMessagingUser(t, pool, tenantID, userID, "author")

	ctx := sharedb.ContextWithUserRole(
		sharedb.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	repo := NewTemplateRepository(pool)

	tpl := &msgDomain.Template{
		Name:        "Welcome Email",
		Slug:        "welcome-email",
		Category:    msgDomain.TemplateCategory("welcome"),
		Description: "Greets new renters",
		Subject:     "Welcome!",
		Content:     "Hello {{name}}",
		ContentType: msgDomain.TemplateContentType("text"),
		Variables:   msgDomain.TemplateVariables{{Name: "name", Description: "Renter name", Required: true}},
		IsActive:    true,
		Tags:        msgDomain.Tags{"onboarding", "email"},
		Metadata:    sharedDomain.JSONMap{"owner": "ops"},
	}
	tpl.ID = sharedDomain.NewID()
	tpl.TenantID = tenantID
	tpl.CreatedBy = userID
	require.NoError(t, repo.Create(ctx, tpl))

	got, err := repo.GetByID(ctx, tpl.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, got.Variables, 1)
	assert.Equal(t, "name", got.Variables[0].Name)
	assert.ElementsMatch(t, []string{"onboarding", "email"}, []string(got.Tags))
	assert.Equal(t, "ops", got.Metadata["owner"])

	bySlug, err := repo.GetBySlug(ctx, "welcome-email", tenantID)
	require.NoError(t, err)
	assert.Equal(t, tpl.ID, bySlug.ID)

	// --- List filters -------------------------------------------------------------------------
	_, total, err := repo.List(ctx, tenantID, msgDomain.TemplateFilters{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)

	welcome := msgDomain.TemplateCategory("welcome")
	_, total, err = repo.List(ctx, tenantID, msgDomain.TemplateFilters{Category: &welcome, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	lease := msgDomain.TemplateCategory("lease")
	_, total, err = repo.List(ctx, tenantID, msgDomain.TemplateFilters{Category: &lease, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)

	search := "welcome"
	_, total, err = repo.List(ctx, tenantID, msgDomain.TemplateFilters{Search: &search, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)

	_, total, err = repo.List(ctx, tenantID, msgDomain.TemplateFilters{Tags: []string{"onboarding"}, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total, "jsonb_exists_any matches the 'onboarding' tag")
	_, total, err = repo.List(ctx, tenantID, msgDomain.TemplateFilters{Tags: []string{"nope"}, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)

	// --- SlugExists / usage / category / active -----------------------------------------------
	exists, err := repo.SlugExists(ctx, "welcome-email", tenantID, nil)
	require.NoError(t, err)
	assert.True(t, exists)
	exists, err = repo.SlugExists(ctx, "welcome-email", tenantID, &tpl.ID)
	require.NoError(t, err)
	assert.False(t, exists, "excluding the owning id → not a conflict")

	require.NoError(t, repo.IncrementUsage(ctx, tpl.ID))
	got, err = repo.GetByID(ctx, tpl.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, got.UsageCount)

	byCat, err := repo.GetByCategory(ctx, tenantID, msgDomain.TemplateCategory("welcome"))
	require.NoError(t, err)
	assert.Len(t, byCat, 1)
	active, err := repo.GetActive(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, active, 1)

	// --- Update + delete (non-system ok) ------------------------------------------------------
	got.Name = "Welcome v2"
	require.NoError(t, repo.Update(ctx, got))
	re, err := repo.GetByID(ctx, tpl.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "Welcome v2", re.Name)

	require.NoError(t, repo.Delete(ctx, tpl.ID, tenantID))
	_, err = repo.GetByID(ctx, tpl.ID, tenantID)
	require.Error(t, err, "soft-deleted template not found")

	// --- System template cannot be deleted ----------------------------------------------------
	sys := &msgDomain.Template{
		Name: "System", Slug: "system-tpl", Category: msgDomain.TemplateCategory("general"),
		Content: "x", ContentType: msgDomain.TemplateContentType("text"), IsActive: true, IsSystem: true,
	}
	sys.ID = sharedDomain.NewID()
	sys.TenantID = tenantID
	sys.CreatedBy = userID
	require.NoError(t, repo.Create(ctx, sys))
	assert.Error(t, repo.Delete(ctx, sys.ID, tenantID), "system template delete is guarded")
}
