//go:build integration

// Package notifications holds a testcontainer-backed behavioral suite for the
// sqlc/pgx NotificationRepository + NotificationPreferencesRepository.
//
// Both notifications.notifications and notifications.notification_preferences are
// ENABLE + FORCE ROW LEVEL SECURITY (tenant_isolation on tenant_id =
// app.current_tenant()). A superuser testcontainer connection BYPASSES RLS, which
// would mask isolation bugs — so the suite sets the execution role to app_user
// (NOBYPASSRLS) via database.SetExecutionRole; InTenantTx then `SET LOCAL ROLE
// app_user`, so RLS is genuinely enforced. The tables carry no outbound FKs, so
// tenant_id/created_by/recipient_id are arbitrary UUIDs (no parent seeding).
package notifications

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/notifications/domain"
	repos "maagi/internal/modules/notifications/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("notifications integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type notifFixture struct {
	notifRepo domain.NotificationRepository
	prefsRepo domain.NotificationPreferencesRepository
	pool      *pgxpool.Pool
	tenA      shared.ID
	tenB      shared.ID
}

func newNotifFixture(t *testing.T) *notifFixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	return &notifFixture{
		notifRepo: repos.NewNotificationRepository(pool),
		prefsRepo: repos.NewNotificationPreferencesRepository(pool),
		pool:      pool,
		tenA:      shared.NewID(),
		tenB:      shared.NewID(),
	}
}

// ctxFor returns a context carrying the tenant id in the form the repos read for
// their id-only ops (database.ContextWithTenant → TenantFromContext).
func (f *notifFixture) ctxFor(tenant shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenant.String())
}

func newNotification(t *testing.T, tenant, recipient, createdBy shared.ID, status domain.NotificationStatus) *domain.Notification {
	t.Helper()
	n, err := domain.NewNotification(
		domain.NotificationTypeInfo,
		domain.NotificationChannelEmail,
		"Test title", "Test message",
		recipient, tenant, createdBy,
	)
	require.NoError(t, err)
	n.Status = status
	n.Data = domain.NotificationData{ActionURL: "https://example.test/x", ActionText: "Open"}
	return n
}

func TestNotifications_CRUD(t *testing.T) {
	f := newNotifFixture(t)
	ctx := f.ctxFor(f.tenA)
	recipient := shared.NewID()
	creator := shared.NewID()

	t.Run("create + get round-trip (incl jsonb data)", func(t *testing.T) {
		n := newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusPending)
		require.NoError(t, f.notifRepo.Create(ctx, n))

		got, err := f.notifRepo.GetByID(ctx, n.ID)
		require.NoError(t, err)
		assert.Equal(t, n.ID.String(), got.ID.String())
		assert.Equal(t, "Test title", got.Title)
		assert.Equal(t, domain.NotificationChannelEmail, got.Channel)
		assert.Equal(t, domain.NotificationStatusPending, got.Status)
		assert.Equal(t, f.tenA.String(), got.TenantID.String())
		assert.Equal(t, "https://example.test/x", got.Data.ActionURL)
		assert.Equal(t, "Open", got.Data.ActionText)
	})

	t.Run("get missing → domain not-found", func(t *testing.T) {
		_, err := f.notifRepo.GetByID(ctx, shared.NewID())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("update persists mutable fields", func(t *testing.T) {
		n := newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusPending)
		require.NoError(t, f.notifRepo.Create(ctx, n))

		now := time.Now().UTC()
		n.Status = domain.NotificationStatusRead
		n.ReadAt = &now
		n.Attempts = 2
		require.NoError(t, f.notifRepo.Update(ctx, n))

		got, err := f.notifRepo.GetByID(ctx, n.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.NotificationStatusRead, got.Status)
		assert.Equal(t, 2, got.Attempts)
		require.NotNil(t, got.ReadAt)
	})

	t.Run("delete", func(t *testing.T) {
		n := newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusPending)
		require.NoError(t, f.notifRepo.Create(ctx, n))
		require.NoError(t, f.notifRepo.Delete(ctx, n.ID))
		_, err := f.notifRepo.GetByID(ctx, n.ID)
		require.Error(t, err)
	})
}

func TestNotifications_QueriesAndIsolation(t *testing.T) {
	f := newNotifFixture(t)
	ctxA := f.ctxFor(f.tenA)
	ctxB := f.ctxFor(f.tenB)
	recipient := shared.NewID()
	creator := shared.NewID()

	// tenant A: 2 pending (unread) + 1 read, all for `recipient`.
	for i := 0; i < 2; i++ {
		require.NoError(t, f.notifRepo.Create(ctxA, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusPending)))
	}
	require.NoError(t, f.notifRepo.Create(ctxA, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusRead)))
	// tenant B: 1 pending for the SAME recipient id — must never leak into A.
	require.NoError(t, f.notifRepo.Create(ctxB, newNotification(t, f.tenB, recipient, creator, domain.NotificationStatusPending)))

	t.Run("GetByRecipient returns only tenant A's rows", func(t *testing.T) {
		got, total, err := f.notifRepo.GetByRecipient(ctxA, recipient, f.tenA, 10, 0)
		require.NoError(t, err)
		assert.EqualValues(t, 3, total, "3 tenant-A rows, none from tenant B")
		assert.Len(t, got, 3)
	})

	t.Run("pagination", func(t *testing.T) {
		page1, total, err := f.notifRepo.GetByRecipient(ctxA, recipient, f.tenA, 2, 0)
		require.NoError(t, err)
		assert.EqualValues(t, 3, total)
		assert.Len(t, page1, 2)
		page2, _, err := f.notifRepo.GetByRecipient(ctxA, recipient, f.tenA, 2, 2)
		require.NoError(t, err)
		assert.Len(t, page2, 1)
	})

	t.Run("unread count + list (pending/delivered only)", func(t *testing.T) {
		count, err := f.notifRepo.GetUnreadCount(ctxA, recipient, f.tenA)
		require.NoError(t, err)
		assert.EqualValues(t, 2, count)

		unread, total, err := f.notifRepo.GetUnreadByRecipient(ctxA, recipient, f.tenA, 10, 0)
		require.NoError(t, err)
		assert.EqualValues(t, 2, total)
		assert.Len(t, unread, 2)
	})

	t.Run("tenant B sees only its own row", func(t *testing.T) {
		_, total, err := f.notifRepo.GetByRecipient(ctxB, recipient, f.tenB, 10, 0)
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
	})
}

func TestNotifications_Stats(t *testing.T) {
	f := newNotifFixture(t)
	ctx := f.ctxFor(f.tenA)
	recipient := shared.NewID()
	creator := shared.NewID()

	require.NoError(t, f.notifRepo.Create(ctx, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusPending)))
	require.NoError(t, f.notifRepo.Create(ctx, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusDelivered)))
	require.NoError(t, f.notifRepo.Create(ctx, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusRead)))
	require.NoError(t, f.notifRepo.Create(ctx, newNotification(t, f.tenA, recipient, creator, domain.NotificationStatusFailed)))

	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	stats, err := f.notifRepo.GetNotificationStats(ctx, f.tenA, from, to)
	require.NoError(t, err)
	assert.EqualValues(t, 4, stats.TotalSent)
	assert.EqualValues(t, 2, stats.TotalDelivered, "delivered + read")
	assert.EqualValues(t, 1, stats.TotalRead)
	assert.EqualValues(t, 1, stats.TotalFailed)
	assert.EqualValues(t, 4, stats.ByStatus[domain.NotificationStatusPending]+
		stats.ByStatus[domain.NotificationStatusDelivered]+
		stats.ByStatus[domain.NotificationStatusRead]+
		stats.ByStatus[domain.NotificationStatusFailed])
	require.Len(t, stats.TopRecipients, 1)
	assert.EqualValues(t, 4, stats.TopRecipients[0].TotalReceived)
}

func TestNotifications_Preferences(t *testing.T) {
	f := newNotifFixture(t)
	ctx := f.ctxFor(f.tenA)
	user := shared.NewID()

	t.Run("GetOrCreateDefault creates then returns", func(t *testing.T) {
		prefs, err := f.prefsRepo.GetOrCreateDefault(ctx, user, f.tenA)
		require.NoError(t, err)
		assert.True(t, prefs.EmailEnabled)
		assert.False(t, prefs.SMSEnabled)
		assert.Equal(t, "UTC", prefs.Timezone)
		assert.Equal(t, user.String(), prefs.UserID.String())

		// second call returns the persisted row (no duplicate)
		again, err := f.prefsRepo.GetByUser(ctx, user, f.tenA)
		require.NoError(t, err)
		assert.Equal(t, prefs.ID.String(), again.ID.String())
	})

	t.Run("update channel + type preferences", func(t *testing.T) {
		require.NoError(t, f.prefsRepo.UpdateChannelPreferences(ctx, user, f.tenA, map[string]bool{"sms": true, "email": false}))
		require.NoError(t, f.prefsRepo.UpdateTypePreferences(ctx, user, f.tenA, map[string]bool{"system_alerts": false}))

		got, err := f.prefsRepo.GetByUser(ctx, user, f.tenA)
		require.NoError(t, err)
		assert.True(t, got.SMSEnabled)
		assert.False(t, got.EmailEnabled)
		assert.False(t, got.SystemAlerts)
		assert.True(t, got.PushEnabled, "untouched flag preserved")
	})

	t.Run("full update + delete", func(t *testing.T) {
		got, err := f.prefsRepo.GetByUser(ctx, user, f.tenA)
		require.NoError(t, err)
		got.WeeklyDigest = true
		got.Timezone = "Africa/Dakar"
		require.NoError(t, f.prefsRepo.Update(ctx, got))

		reread, err := f.prefsRepo.GetByUser(ctx, user, f.tenA)
		require.NoError(t, err)
		assert.True(t, reread.WeeklyDigest)
		assert.Equal(t, "Africa/Dakar", reread.Timezone)

		require.NoError(t, f.prefsRepo.Delete(ctx, user, f.tenA))
		_, err = f.prefsRepo.GetByUser(ctx, user, f.tenA)
		require.Error(t, err)
	})
}
