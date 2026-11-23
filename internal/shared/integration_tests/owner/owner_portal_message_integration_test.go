//go:build integration

package owner

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// Exercises the portal message CRUD + threading + unread now on sqlc.

func seedUserRow(t *testing.T, f *fixture, tenant shared.ID, email string) shared.ID {
	t.Helper()
	id := shared.NewID()
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `INSERT INTO identity.users (id, tenant_id, email, password_hash)
				VALUES ($1,$2,$3,'x')`, id.String(), tenant.String(), email)
			return e
		}))
	return id
}

func newMessage(t *testing.T, f *fixture, ownerID, sender, recipient shared.ID, text string) *ownerDomain.OwnerMessage {
	t.Helper()
	return &ownerDomain.OwnerMessage{
		Entity:         shared.NewEntity(shared.NewID(), f.tenA, sender),
		OwnerID:        ownerID,
		SenderType:     ownerDomain.MessageParticipantType("owner"),
		SenderID:       sender,
		RecipientType:  ownerDomain.MessageParticipantType("agency"),
		RecipientID:    recipient,
		MessageText:    text,
		DeliveryMethod: ownerDomain.DeliveryMethod("internal"),
		DeliveryStatus: ownerDomain.DeliveryStatus("sent"),
	}
}

func TestPortalMessage_CRUDThreadUnread(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Msg", "Owner", "", "msg@test.local", "")
	sender := seedUserRow(t, f, f.tenA, "sender@test.local")
	recipient := seedUserRow(t, f, f.tenA, "recipient@test.local")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerPortalRepository(f.pool)

	parent := newMessage(t, f, ownerID, sender, recipient, "Parent message")
	require.NoError(t, repo.CreateMessage(ctx, parent))

	reply := newMessage(t, f, ownerID, recipient, sender, "Reply message")
	reply.ParentMessageID = &parent.ID
	require.NoError(t, repo.CreateMessage(ctx, reply))

	// GetByID round-trip.
	got, err := repo.GetMessageByID(ctx, f.tenA, parent.ID)
	require.NoError(t, err)
	assert.Equal(t, "Parent message", got.MessageText)
	assert.Equal(t, ownerDomain.MessageParticipantType("owner"), got.SenderType)

	_, err = repo.GetMessageByID(ctx, f.tenA, shared.NewID())
	require.Error(t, err)

	// List → both messages.
	all, err := repo.GetMessagesByOwner(ctx, f.tenA, ownerID, ownerDomain.MessageFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 2, all.Total)

	// Thread of the parent → the reply.
	thread, err := repo.GetMessageThread(ctx, f.tenA, parent.ID)
	require.NoError(t, err)
	require.Len(t, thread, 1)
	assert.Equal(t, reply.ID, thread[0].ID)

	// Unread count = 2 (none read yet).
	unread, err := repo.GetUnreadMessageCount(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 2, unread)

	// Mark parent read → unread = 1; second mark → not found (already read).
	require.NoError(t, repo.MarkMessageAsRead(ctx, f.tenA, parent.ID))
	require.Error(t, repo.MarkMessageAsRead(ctx, f.tenA, parent.ID))
	unread, err = repo.GetUnreadMessageCount(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, unread)

	// Unread filter → only the reply.
	unreadTrue := true
	unreadList, err := repo.GetMessagesByOwner(ctx, f.tenA, ownerID, ownerDomain.MessageFilters{Unread: &unreadTrue})
	require.NoError(t, err)
	assert.EqualValues(t, 1, unreadList.Total)

	// Update → change text.
	reply.MessageText = "Reply message (edited)"
	require.NoError(t, repo.UpdateMessage(ctx, reply))
	after, err := repo.GetMessageByID(ctx, f.tenA, reply.ID)
	require.NoError(t, err)
	assert.Equal(t, "Reply message (edited)", after.MessageText)

	// Delete → gone; second delete → not found.
	require.NoError(t, repo.DeleteMessage(ctx, f.tenA, reply.ID))
	require.Error(t, repo.DeleteMessage(ctx, f.tenA, reply.ID))
}
