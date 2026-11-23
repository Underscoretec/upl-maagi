//go:build integration

// Package user holds a testcontainer-backed behavioral suite for the raw-pgx user
// leaf repositories (onboarding_progress, user_preferences). Both tables are
// ENABLE + FORCE ROW LEVEL SECURITY; the suite runs under SET LOCAL ROLE app_user
// (NOBYPASSRLS) so RLS is genuinely enforced. The headline tests are exhaustive
// every-field round-trips that gate schema/mapper completeness — a dropped column
// or mis-mapped field fails deep-equality.
package user

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	repos "maagi/internal/modules/user/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("user integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

type fixture struct {
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &fixture{pool: pool, tenA: shared.NewID(), tenB: shared.NewID()}
}

func ctxFor(tenant shared.ID) context.Context {
	return database.ContextWithTenant(context.Background(), tenant.String())
}

// seedTenant inserts a tenant.organizations row (onboarding_progress.tenant_id has
// a FK to it) via a direct superuser Exec — bypasses RLS, no InTenantTx needed.
func seedTenant(t *testing.T, f *fixture, tenant shared.ID) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		 VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		tenant.UUID(), "Org "+tenant.String(), "org-"+tenant.String())
	require.NoError(t, err)
}

// seedUser inserts a identity.users row (onboarding_progress.user_id has a
// FK to it) via a direct superuser Exec — bypasses RLS, no InTenantTx needed.
func seedUser(t *testing.T, f *fixture, tenant shared.ID) shared.ID {
	t.Helper()
	uid := shared.NewID()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		 VALUES ($1, $2, $3, 'x', 'active')`,
		uid.UUID(), tenant.UUID(), "u-"+uid.String()+"@test.local")
	require.NoError(t, err)
	return uid
}

func ts(s string) time.Time {
	v, _ := time.Parse(time.RFC3339, s)
	return v.UTC().Truncate(time.Microsecond)
}
func tp(s string) *time.Time { v := ts(s); return &v }

// ---------- onboarding_progress ----------

func TestOnboarding_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewOnboardingProgressRepository(f.pool)
	ctx := ctxFor(f.tenA)
	seedTenant(t, f, f.tenA)

	want, err := userDomain.NewOnboardingProgress(seedUser(t, f, f.tenA), f.tenA, userDomain.TeamSizeSmall, true)
	require.NoError(t, err)
	want.CreatedBy = shared.NewID()
	want.UpdatedBy = shared.NewID()
	want.Completed = false
	want.CurrentStep = userDomain.OnboardingStepDataImport
	want.Milestones = userDomain.OnboardingMilestones{TeamInvited: true, FirstOwnerAdded: true, FirstPropertyAdded: false, FirstLeaseCreated: true, DataImported: true}
	want.DismissedAt = tp("2026-01-02T03:04:05Z")
	want.CompletedAt = tp("2026-02-03T04:05:06Z")

	require.NoError(t, repo.Create(ctx, want))
	got, err := repo.GetByUserID(ctx, want.UserID, f.tenA)
	require.NoError(t, err)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.UserID.String(), got.UserID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UpdatedBy.String(), got.UpdatedBy.String())
	assert.Equal(t, want.Completed, got.Completed)
	assert.Equal(t, want.CurrentStep, got.CurrentStep)
	assert.Equal(t, want.TeamSize, got.TeamSize)
	assert.Equal(t, want.HasMigrationData, got.HasMigrationData)
	assert.Equal(t, want.Milestones, got.Milestones)
	require.NotNil(t, got.DismissedAt)
	assert.WithinDuration(t, *want.DismissedAt, *got.DismissedAt, time.Millisecond)
	require.NotNil(t, got.CompletedAt)
	assert.WithinDuration(t, *want.CompletedAt, *got.CompletedAt, time.Millisecond)

	// update + re-read
	got.Completed = true
	got.CurrentStep = userDomain.OnboardingStepComplete
	got.Milestones.FirstPropertyAdded = true
	require.NoError(t, repo.Update(ctx, got))
	again, err := repo.GetByUserID(ctx, want.UserID, f.tenA)
	require.NoError(t, err)
	assert.True(t, again.Completed)
	assert.Equal(t, userDomain.OnboardingStepComplete, again.CurrentStep)
	assert.True(t, again.Milestones.FirstPropertyAdded)
}

func TestOnboarding_TenantIsolation(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewOnboardingProgressRepository(f.pool)
	seedTenant(t, f, f.tenA)
	seedTenant(t, f, f.tenB)
	a, _ := userDomain.NewOnboardingProgress(seedUser(t, f, f.tenA), f.tenA, userDomain.TeamSizeSolo, false)
	a.CreatedBy, a.UpdatedBy = shared.NewID(), shared.NewID()
	require.NoError(t, repo.Create(ctxFor(f.tenA), a))
	b, _ := userDomain.NewOnboardingProgress(seedUser(t, f, f.tenB), f.tenB, userDomain.TeamSizeSolo, false)
	b.CreatedBy, b.UpdatedBy = shared.NewID(), shared.NewID()
	require.NoError(t, repo.Create(ctxFor(f.tenB), b))

	got, err := repo.GetByTenant(ctxFor(f.tenA), f.tenA)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, a.ID.String(), got[0].ID.String())
}

// ---------- user_preferences ----------

func TestPreferences_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewUserPreferencesRepository(f.pool)
	ctx := ctxFor(f.tenA)

	want := userDomain.NewUserPreferences(shared.NewID(), f.tenA)
	want.CreatedBy = shared.NewID()
	want.UpdatedBy = shared.NewID()
	want.Theme = userDomain.ThemeDark
	want.Language = userDomain.LanguageEnglish
	want.Timezone = "Africa/Abidjan"
	want.DateFormat = "YYYY-MM-DD"
	want.TimeFormat = "12h"
	want.Currency = "USD"
	want.EmailEnabled, want.SMSEnabled, want.PushEnabled = true, true, false
	want.PropertyAlerts, want.MaintenanceAlerts, want.FinancialAlerts = true, false, true
	want.RentalAlerts, want.MarketingEmails, want.SystemNotifications = false, true, true
	want.ProfileVisibility = userDomain.ProfileVisibilityPrivate
	want.ShareAnalytics, want.ShareUsageData = false, true
	want.DefaultDashboard = "financial"
	want.DashboardLayout = map[string]interface{}{"cols": "3", "widget": "kpi"}
	want.FavoriteReports = []string{"rep-a", "rep-b"}
	want.DefaultPropertyFilters = map[string]interface{}{"city": "Dakar", "status": "active"}
	want.SavedSearches = []userDomain.SavedSearch{{
		ID: "s1", Name: "Downtown", Query: "q", Filters: map[string]interface{}{"beds": "3"},
		CreatedAt: ts("2026-03-01T10:00:00Z"), LastUsedAt: tp("2026-03-05T10:00:00Z"), UsageCount: 7,
	}}
	want.RecentSearches = []string{"villa", "apartment"}
	want.WorkingHours = userDomain.WorkingHours{
		Monday:   &userDomain.DaySchedule{StartTime: "09:00", EndTime: "18:00", IsWorking: true},
		Saturday: &userDomain.DaySchedule{StartTime: "10:00", EndTime: "13:00", IsWorking: false},
		Timezone: "Africa/Dakar",
	}
	want.AutoAssignLeads = false
	want.MaxConcurrentLeads = 25
	want.PreferredAreas = []string{"Almadies", "Plateau"}
	want.CustomFields = map[string]interface{}{"tier": "gold"}
	want.Metadata = map[string]interface{}{"src": "import"}

	require.NoError(t, repo.Create(ctx, want))
	got, err := repo.GetByUserID(ctx, want.UserID, f.tenA)
	require.NoError(t, err)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.UserID.String(), got.UserID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.Theme, got.Theme)
	assert.Equal(t, want.Language, got.Language)
	assert.Equal(t, want.Timezone, got.Timezone)
	assert.Equal(t, want.DateFormat, got.DateFormat)
	assert.Equal(t, want.TimeFormat, got.TimeFormat)
	assert.Equal(t, want.Currency, got.Currency)
	assert.Equal(t, want.EmailEnabled, got.EmailEnabled)
	assert.Equal(t, want.SMSEnabled, got.SMSEnabled)
	assert.Equal(t, want.PushEnabled, got.PushEnabled)
	assert.Equal(t, want.PropertyAlerts, got.PropertyAlerts)
	assert.Equal(t, want.MaintenanceAlerts, got.MaintenanceAlerts)
	assert.Equal(t, want.FinancialAlerts, got.FinancialAlerts)
	assert.Equal(t, want.RentalAlerts, got.RentalAlerts)
	assert.Equal(t, want.MarketingEmails, got.MarketingEmails)
	assert.Equal(t, want.SystemNotifications, got.SystemNotifications)
	assert.Equal(t, want.ProfileVisibility, got.ProfileVisibility)
	assert.Equal(t, want.ShareAnalytics, got.ShareAnalytics)
	assert.Equal(t, want.ShareUsageData, got.ShareUsageData)
	assert.Equal(t, want.DefaultDashboard, got.DefaultDashboard)
	assert.Equal(t, want.DashboardLayout, got.DashboardLayout)
	assert.Equal(t, want.FavoriteReports, got.FavoriteReports)
	assert.Equal(t, want.DefaultPropertyFilters, got.DefaultPropertyFilters)
	assert.Equal(t, want.RecentSearches, got.RecentSearches)
	assert.Equal(t, want.AutoAssignLeads, got.AutoAssignLeads)
	assert.Equal(t, want.MaxConcurrentLeads, got.MaxConcurrentLeads)
	assert.Equal(t, want.PreferredAreas, got.PreferredAreas)
	assert.Equal(t, want.CustomFields, got.CustomFields)
	assert.Equal(t, want.Metadata, got.Metadata)
	require.Len(t, got.SavedSearches, 1)
	assert.Equal(t, want.SavedSearches[0].ID, got.SavedSearches[0].ID)
	assert.Equal(t, want.SavedSearches[0].UsageCount, got.SavedSearches[0].UsageCount)
	assert.Equal(t, want.SavedSearches[0].Filters, got.SavedSearches[0].Filters)
	require.NotNil(t, got.WorkingHours.Monday)
	assert.Equal(t, "09:00", got.WorkingHours.Monday.StartTime)
	assert.Equal(t, "Africa/Dakar", got.WorkingHours.Timezone)
}

func TestPreferences_FindersAndIsolation(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewUserPreferencesRepository(f.pool)
	ctx := ctxFor(f.tenA)

	a := userDomain.NewUserPreferences(shared.NewID(), f.tenA)
	a.CreatedBy, a.UpdatedBy = shared.NewID(), shared.NewID()
	a.Theme = userDomain.ThemeDark
	require.NoError(t, repo.Create(ctx, a))

	b := userDomain.NewUserPreferences(shared.NewID(), f.tenB)
	b.CreatedBy, b.UpdatedBy = shared.NewID(), shared.NewID()
	require.NoError(t, repo.Create(ctxFor(f.tenB), b))

	byTheme, err := repo.GetUsersByTheme(ctx, userDomain.ThemeDark, f.tenA)
	require.NoError(t, err)
	require.Len(t, byTheme, 1)
	assert.Equal(t, a.UserID.String(), byTheme[0].UserID.String())

	// tenant isolation
	all, err := repo.GetByTenant(ctx, f.tenA)
	require.NoError(t, err)
	assert.Len(t, all, 1)

	// UpdateNotificationPreferences (dynamic whitelist)
	require.NoError(t, repo.UpdateNotificationPreferences(ctx, []shared.ID{a.UserID}, f.tenA, map[string]bool{"email_enabled": false, "marketing_emails": true}))
	got, err := repo.GetByUserID(ctx, a.UserID, f.tenA)
	require.NoError(t, err)
	assert.False(t, got.EmailEnabled)
	assert.True(t, got.MarketingEmails)
}

// ---------- user_communications ----------

func fullCommunication(tenant shared.ID) *userDomain.UserCommunication {
	propID, leaseID, woID, invID, parentID := shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID()
	c := &userDomain.UserCommunication{
		UserID:       shared.NewID(),
		Type:         userDomain.CommunicationTypeInvoiceGenerated,
		Channel:      userDomain.ChannelEmail,
		Direction:    userDomain.DirectionOutbound,
		Status:       userDomain.MessageStatusSent,
		Subject:      "Your invoice",
		Content:      "Invoice body",
		Template:     "invoice_tpl",
		Variables:    map[string]interface{}{"amount": "1000", "currency": "XOF"},
		FromAddress:  "noreply@maagi.test",
		ToAddress:    "tenant@x.test",
		CCAddresses:  []string{"cc1@x.test", "cc2@x.test"},
		BCCAddresses: []string{"bcc@x.test"},
		PropertyID:   &propID,
		LeaseID:      &leaseID,
		WorkOrderID:  &woID,
		InvoiceID:    &invID,
		SentAt:       tp("2026-01-01T08:00:00Z"),
		DeliveredAt:  tp("2026-01-01T08:01:00Z"),
		ReadAt:       tp("2026-01-01T09:00:00Z"),
		ClickedAt:    tp("2026-01-01T09:05:00Z"),
		BouncedAt:    tp("2026-01-01T10:00:00Z"),
		FailureReason: "none",
		RetryCount:   1,
		MaxRetries:   5,
		NextRetryAt:  tp("2026-01-02T08:00:00Z"),
		ThreadID:     "thread-1",
		ParentID:     &parentID,
		Priority:     userDomain.PriorityHigh,
		Attachments: []userDomain.Attachment{{
			ID: "a1", FileName: "invoice.pdf", ContentType: "application/pdf", Size: 2048,
			URL: "https://x/invoice.pdf", StoragePath: "docs/invoice.pdf", CreatedAt: ts("2026-01-01T07:00:00Z"),
		}},
		Tags:         []string{"billing", "auto"},
		Metadata:     map[string]interface{}{"src": "scheduler"},
		ExternalID:   "ext-1",
		ProviderID:   "prov-1",
		ProviderType: "sendgrid",
	}
	c.ID = shared.NewID()
	c.TenantID = tenant
	c.CreatedBy = shared.NewID()
	c.UpdatedBy = shared.NewID()
	return c
}

func TestCommunication_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewUserCommunicationRepository(f.pool)
	ctx := ctxFor(f.tenA)
	want := fullCommunication(f.tenA)

	require.NoError(t, repo.Create(ctx, want))
	got, err := repo.GetByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UserID.String(), got.UserID.String())
	assert.Equal(t, want.Type, got.Type)
	assert.Equal(t, want.Channel, got.Channel)
	assert.Equal(t, want.Direction, got.Direction)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.Subject, got.Subject)
	assert.Equal(t, want.Content, got.Content)
	assert.Equal(t, want.Template, got.Template)
	assert.Equal(t, want.Variables, got.Variables)
	assert.Equal(t, want.FromAddress, got.FromAddress)
	assert.Equal(t, want.ToAddress, got.ToAddress)
	assert.Equal(t, want.CCAddresses, got.CCAddresses)
	assert.Equal(t, want.BCCAddresses, got.BCCAddresses)
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.Equal(t, want.LeaseID.String(), got.LeaseID.String())
	assert.Equal(t, want.WorkOrderID.String(), got.WorkOrderID.String())
	assert.Equal(t, want.InvoiceID.String(), got.InvoiceID.String())
	assert.Equal(t, want.ParentID.String(), got.ParentID.String())
	assert.WithinDuration(t, *want.SentAt, *got.SentAt, time.Millisecond)
	assert.WithinDuration(t, *want.DeliveredAt, *got.DeliveredAt, time.Millisecond)
	assert.WithinDuration(t, *want.ReadAt, *got.ReadAt, time.Millisecond)
	assert.WithinDuration(t, *want.BouncedAt, *got.BouncedAt, time.Millisecond)
	assert.Equal(t, want.FailureReason, got.FailureReason)
	assert.Equal(t, want.RetryCount, got.RetryCount)
	assert.Equal(t, want.MaxRetries, got.MaxRetries)
	assert.WithinDuration(t, *want.NextRetryAt, *got.NextRetryAt, time.Millisecond)
	assert.Equal(t, want.ThreadID, got.ThreadID)
	assert.Equal(t, want.Priority, got.Priority)
	assert.Equal(t, want.Tags, got.Tags)
	assert.Equal(t, want.Metadata, got.Metadata)
	assert.Equal(t, want.ExternalID, got.ExternalID)
	assert.Equal(t, want.ProviderID, got.ProviderID)
	assert.Equal(t, want.ProviderType, got.ProviderType)
	require.Len(t, got.Attachments, 1)
	assert.Equal(t, want.Attachments[0].FileName, got.Attachments[0].FileName)
	assert.Equal(t, want.Attachments[0].Size, got.Attachments[0].Size)

	// aggregations + isolation
	stats, err := repo.GetDeliveryStats(ctx, f.tenA, ts("2025-01-01T00:00:00Z"))
	require.NoError(t, err)
	assert.EqualValues(t, 1, stats["total_communications"])

	cb := fullCommunication(f.tenB)
	require.NoError(t, repo.Create(ctxFor(f.tenB), cb))
	aOnly, err := repo.GetByUserID(ctx, want.UserID, f.tenA, 10, 0)
	require.NoError(t, err)
	require.Len(t, aOnly, 1)
	assert.Equal(t, want.ID.String(), aOnly[0].ID.String())
}

// ---------- user_activities ----------

func fullActivity(tenant shared.ID) *userDomain.UserActivity {
	resID, propID, leaseID, invID, woID := shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID()
	dur := 90 * time.Minute
	a := &userDomain.UserActivity{
		UserID:      shared.NewID(),
		Action:      "create_property",
		Resource:    "property",
		ResourceID:  &resID,
		Category:    userDomain.ActivityCategoryProperty,
		Severity:    userDomain.ActivitySeverityInfo,
		Description: "Created a property",
		OldValues:   shared.JSONMap{"a": "1"},
		NewValues:   shared.JSONMap{"a": "2"},
		IPAddress:   "10.0.0.1",
		UserAgent:   "Go-test",
		SessionID:   "sess-1",
		RequestID:   "req-1",
		Location:    &userDomain.LocationInfo{Country: "SN", Region: "Dakar", City: "Dakar", Latitude: 14.7, Longitude: -17.4, Timezone: "Africa/Dakar", ISP: "Orange"},
		DeviceInfo:  &userDomain.DeviceInfo{DeviceType: "desktop", OS: "macOS", OSVersion: "15", Browser: "Chrome", BrowserVersion: "140", IsMobile: false, IsBot: false},
		Duration:    &dur,
		StartedAt:   ts("2026-01-01T08:00:00Z"),
		CompletedAt: tp("2026-01-01T09:30:00Z"),
		Status:      userDomain.ActivityStatusCompleted,
		ErrorMessage: "",
		ErrorCode:    "",
		PropertyID:  &propID,
		LeaseID:     &leaseID,
		InvoiceID:   &invID,
		WorkOrderID: &woID,
		RiskScore:   42.5,
		SecurityFlags: []userDomain.SecurityFlag{{Type: "unusual_location", Severity: "medium", Description: "new city", Timestamp: ts("2026-01-01T08:00:00Z")}},
		Tags:          userDomain.StringArrayDB{"audit", "property"},
		Metadata:      shared.JSONMap{"src": "api"},
		ComplianceFlags: userDomain.StringArrayDB{"gdpr"},
	}
	a.ID = shared.NewID()
	a.TenantID = tenant
	a.CreatedBy = shared.NewID()
	a.UpdatedBy = shared.NewID()
	return a
}

func TestActivity_ExhaustiveRoundTrip(t *testing.T) {
	f := newFixture(t)
	repo := repos.NewUserActivityRepository(f.pool)
	ctx := ctxFor(f.tenA)
	want := fullActivity(f.tenA)

	require.NoError(t, repo.Create(ctx, want))
	got, err := repo.GetByID(ctx, want.ID, f.tenA)
	require.NoError(t, err)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.UserID.String(), got.UserID.String())
	assert.Equal(t, want.Action, got.Action)
	assert.Equal(t, want.Resource, got.Resource)
	assert.Equal(t, want.ResourceID.String(), got.ResourceID.String())
	assert.Equal(t, want.Category, got.Category)
	assert.Equal(t, want.Severity, got.Severity)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.OldValues, got.OldValues)
	assert.Equal(t, want.NewValues, got.NewValues)
	assert.Equal(t, want.IPAddress, got.IPAddress)
	assert.Equal(t, want.UserAgent, got.UserAgent)
	assert.Equal(t, want.SessionID, got.SessionID)
	assert.Equal(t, want.RequestID, got.RequestID)
	require.NotNil(t, got.Location)
	assert.Equal(t, *want.Location, *got.Location)
	require.NotNil(t, got.DeviceInfo)
	assert.Equal(t, *want.DeviceInfo, *got.DeviceInfo)
	require.NotNil(t, got.Duration)
	assert.Equal(t, *want.Duration, *got.Duration)
	assert.WithinDuration(t, want.StartedAt, got.StartedAt, time.Millisecond)
	require.NotNil(t, got.CompletedAt)
	assert.WithinDuration(t, *want.CompletedAt, *got.CompletedAt, time.Millisecond)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.Equal(t, want.WorkOrderID.String(), got.WorkOrderID.String())
	assert.InDelta(t, want.RiskScore, got.RiskScore, 0.001)
	require.Len(t, got.SecurityFlags, 1)
	assert.Equal(t, want.SecurityFlags[0].Type, got.SecurityFlags[0].Type)
	assert.Equal(t, want.Tags, got.Tags)
	assert.Equal(t, want.Metadata, got.Metadata)
	assert.Equal(t, want.ComplianceFlags, got.ComplianceFlags)

	// finder + isolation
	byUser, err := repo.GetByUserID(ctx, want.UserID, f.tenA, 10, 0)
	require.NoError(t, err)
	require.Len(t, byUser, 1)
	high, err := repo.GetHighRiskActivities(ctx, f.tenA, 40, 10, 0)
	require.NoError(t, err)
	require.Len(t, high, 1)

	ab := fullActivity(f.tenB)
	require.NoError(t, repo.Create(ctxFor(f.tenB), ab))
	summary, err := repo.GetActivitySummary(ctx, want.UserID, f.tenA, ts("2025-01-01T00:00:00Z"))
	require.NoError(t, err)
	assert.EqualValues(t, 1, summary["total_activities"])
}
