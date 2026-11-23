//go:build integration

package maintenance

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/maintenance/domain"
	repos "maagi/internal/modules/maintenance/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type mrFixture struct {
	repo domain.MaintenanceRequestRepository
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newMRFixture(t *testing.T) *mrFixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &mrFixture{
		repo: repos.NewMaintenanceRequestRepository(pool),
		pool: pool,
		tenA: shared.NewID(),
		tenB: shared.NewID(),
	}
}

func bp(b bool) *bool { return &b }

func fullMR(tenant, createdBy shared.ID) *domain.MaintenanceRequest {
	// UnitID left nil: unit_id has a FK to property.units (ON DELETE SET NULL);
	// the other *ID fields (ApprovedBy/AssignedTo/WorkOrderID/…) have no FK and
	// exercise the nullable-uuid round-trip.
	approvedBy := shared.NewID()
	assignedTo := shared.NewID()
	assignedBy := shared.NewID()
	workOrderID := shared.NewID()
	parentID := shared.NewID()
	origWO := shared.NewID()
	claimReviewedBy := shared.NewID()

	m := &domain.MaintenanceRequest{
		PropertyID:         shared.NewID(),
		RequestorID:        shared.NewID(),
		RequestorType:      domain.RequestorTypeTenant,
		LocationType:       domain.LocationTypeUnit,
		CostAllocation:     domain.CostAllocation("owner"),
		Title:              "Broken heater",
		Description:        "No hot water",
		Category:           domain.MaintenanceCategoryPlumbing,
		Priority:           domain.MaintenancePriorityHigh,
		Status:             domain.MaintenanceRequestStatusInProgress,
		PreviousStatus:     domain.MaintenanceRequestStatusAssigned,
		Location:           "Unit 4C bathroom",
		AccessInstructions: "Ring bell twice",
		ContactInfo: domain.RequestorContactInfo{
			Name: "Fatou Sow", Email: "fatou@x.test", Phone: "+221770000010",
			AlternatePhone: "+221770000011", PreferredContact: domain.ContactMethodPhone,
			AvailableFrom: "09:00", AvailableTo: "17:00",
		},
		RequestedAt:       ts("2025-01-10T08:00:00Z"),
		PreferredDate:     tp("2025-01-12T00:00:00Z"),
		PreferredTimeSlot: &domain.TimeSlot{StartTime: "10:00", EndTime: "12:00"},
		UrgentBy:          tp("2025-01-15T00:00:00Z"),
		InitialAssessment: &domain.InitialAssessment{
			AssessedBy: shared.NewID(), AssessedAt: ts("2025-01-11T09:00:00Z"),
			Severity: domain.SeverityHigh, UrgencyLevel: domain.UrgencyLevelHigh,
			EstimatedDuration: 3.5, RequiredSkills: []string{"plumbing", "welding"},
			SafetyConsiderations: "Gas line nearby", Notes: "Needs a specialist",
		},
		EstimatedCost:    &shared.Money{Amount: 75000, Currency: "XOF"},
		ApprovalRequired: true,
		ApprovedBy:       &approvedBy,
		ApprovedAt:       tp("2025-01-11T10:00:00Z"),
		RejectionReason:  "",
		AssignedTo:       &assignedTo,
		AssignedAt:       tp("2025-01-11T11:00:00Z"),
		AssignedBy:       &assignedBy,
		WorkOrderID:      &workOrderID,
		WorkOrderCreatedAt: tp("2025-01-11T12:00:00Z"),
		CompletedAt:      tp("2025-01-13T15:00:00Z"),
		CompletionNotes:  "Replaced heating element",
		ActualCost:       &shared.Money{Amount: 72000, Currency: "XOF"},
		SatisfactionRating: ip(5),
		CustomerFeedback:   "Great job",
		FeedbackDate:       tp("2025-01-14T00:00:00Z"),
		BeforeImages:       []string{"https://x/b1.jpg", "https://x/b2.jpg"},
		AfterImages:        []string{"https://x/a1.jpg"},
		DocumentURLs:       []string{"https://x/d1.pdf"},
		CommunicationLog: domain.CommunicationLog{{
			Timestamp: ts("2025-01-10T09:00:00Z"), Type: domain.CommunicationType("inbound"),
			From: "tenant", To: "agency", Method: domain.ContactMethodEmail,
			Subject: "Update", Message: "When will this be fixed?", IsInternal: false,
		}},
		IsRecurring: true,
		RecurrencePattern: &domain.RecurrencePattern{
			Frequency: domain.RecurrenceFrequency("monthly"), Interval: 1,
			DayOfWeek: ip(2), DayOfMonth: ip(10), MonthOfYear: ip(3),
			EndDate: tp("2026-01-10T00:00:00Z"), MaxOccurrences: ip(6),
		},
		ParentRequestID:     &parentID,
		IsWarrantyClaim:     true,
		OriginalWorkOrderID: &origWO,
		WarrantyDetails: &domain.WarrantyDetails{
			OriginalWorkDate: ts("2024-06-01T00:00:00Z"), WarrantyPeriod: 365,
			WarrantyExpiry: ts("2025-06-01T00:00:00Z"), ContractorID: shared.NewID(),
			WarrantyType: "parts", ClaimReason: "Part failed early", IsValidClaim: bp(true),
			ClaimReviewedBy: &claimReviewedBy, ClaimReviewedAt: tp("2025-01-12T00:00:00Z"),
			ClaimNotes: "Approved under warranty",
		},
	}
	m.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), tenant, createdBy)
	m.UpdatedBy = createdBy
	return m
}

func TestMaintenanceRequest_ExhaustiveRoundTrip(t *testing.T) {
	f := newMRFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	want := fullMR(f.tenA, shared.NewID())

	require.NoError(t, f.repo.Create(ctx, want))
	got, err := f.repo.GetByID(ctx, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	// identity + scalars
	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.Nil(t, got.UnitID)
	assert.Equal(t, want.RequestorID.String(), got.RequestorID.String())
	assert.Equal(t, want.RequestorType, got.RequestorType)
	assert.Equal(t, want.LocationType, got.LocationType)
	assert.Equal(t, want.CostAllocation, got.CostAllocation)
	assert.Equal(t, want.Title, got.Title)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.Category, got.Category)
	assert.Equal(t, want.Priority, got.Priority)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.PreviousStatus, got.PreviousStatus)
	assert.Equal(t, want.Location, got.Location)
	assert.Equal(t, want.AccessInstructions, got.AccessInstructions)
	assert.Equal(t, want.CompletionNotes, got.CompletionNotes)
	assert.Equal(t, want.CustomerFeedback, got.CustomerFeedback)
	assert.Equal(t, want.ApprovalRequired, got.ApprovalRequired)
	assert.Equal(t, want.IsRecurring, got.IsRecurring)
	assert.Equal(t, want.IsWarrantyClaim, got.IsWarrantyClaim)
	require.NotNil(t, got.SatisfactionRating)
	assert.Equal(t, *want.SatisfactionRating, *got.SatisfactionRating)
	assert.Equal(t, want.ApprovedBy.String(), got.ApprovedBy.String())
	assert.Equal(t, want.AssignedTo.String(), got.AssignedTo.String())
	assert.Equal(t, want.WorkOrderID.String(), got.WorkOrderID.String())
	assert.Equal(t, want.ParentRequestID.String(), got.ParentRequestID.String())
	assert.Equal(t, want.OriginalWorkOrderID.String(), got.OriginalWorkOrderID.String())

	// ContactInfo (value VO)
	assert.Equal(t, want.ContactInfo, got.ContactInfo)

	// timestamps
	assert.True(t, want.RequestedAt.Equal(got.RequestedAt), "requested_at")
	assertTimeEq(t, want.PreferredDate, got.PreferredDate, "preferred_date")
	assertTimeEq(t, want.UrgentBy, got.UrgentBy, "urgent_by")
	assertTimeEq(t, want.CompletedAt, got.CompletedAt, "completed_at")

	// Money jsonb
	require.NotNil(t, got.EstimatedCost)
	assert.Equal(t, want.EstimatedCost.Amount, got.EstimatedCost.Amount)
	require.NotNil(t, got.ActualCost)
	assert.Equal(t, want.ActualCost.Amount, got.ActualCost.Amount)

	// slices / comm log
	assert.Equal(t, want.BeforeImages, got.BeforeImages)
	assert.Equal(t, want.AfterImages, got.AfterImages)
	assert.Equal(t, want.DocumentURLs, got.DocumentURLs)
	require.Len(t, got.CommunicationLog, 1)
	assert.Equal(t, want.CommunicationLog[0].Message, got.CommunicationLog[0].Message)
	assert.Equal(t, want.CommunicationLog[0].Type, got.CommunicationLog[0].Type)

	// PreferredTimeSlot
	require.NotNil(t, got.PreferredTimeSlot)
	assert.Equal(t, *want.PreferredTimeSlot, *got.PreferredTimeSlot)

	// InitialAssessment
	require.NotNil(t, got.InitialAssessment)
	assert.Equal(t, want.InitialAssessment.Severity, got.InitialAssessment.Severity)
	assert.Equal(t, want.InitialAssessment.UrgencyLevel, got.InitialAssessment.UrgencyLevel)
	assert.InDelta(t, want.InitialAssessment.EstimatedDuration, got.InitialAssessment.EstimatedDuration, 0.001)
	assert.Equal(t, want.InitialAssessment.RequiredSkills, got.InitialAssessment.RequiredSkills)
	assert.Equal(t, want.InitialAssessment.SafetyConsiderations, got.InitialAssessment.SafetyConsiderations)
	assert.Equal(t, want.InitialAssessment.AssessedBy.String(), got.InitialAssessment.AssessedBy.String())
	assert.True(t, want.InitialAssessment.AssessedAt.Equal(got.InitialAssessment.AssessedAt))

	// RecurrencePattern
	require.NotNil(t, got.RecurrencePattern)
	assert.Equal(t, want.RecurrencePattern.Frequency, got.RecurrencePattern.Frequency)
	assert.Equal(t, want.RecurrencePattern.Interval, got.RecurrencePattern.Interval)
	assert.Equal(t, *want.RecurrencePattern.DayOfWeek, *got.RecurrencePattern.DayOfWeek)
	assert.Equal(t, *want.RecurrencePattern.MaxOccurrences, *got.RecurrencePattern.MaxOccurrences)

	// WarrantyDetails
	require.NotNil(t, got.WarrantyDetails)
	assert.Equal(t, want.WarrantyDetails.WarrantyType, got.WarrantyDetails.WarrantyType)
	assert.Equal(t, want.WarrantyDetails.WarrantyPeriod, got.WarrantyDetails.WarrantyPeriod)
	assert.Equal(t, want.WarrantyDetails.ContractorID.String(), got.WarrantyDetails.ContractorID.String())
	assert.Equal(t, want.WarrantyDetails.ClaimReason, got.WarrantyDetails.ClaimReason)
	require.NotNil(t, got.WarrantyDetails.IsValidClaim)
	assert.Equal(t, *want.WarrantyDetails.IsValidClaim, *got.WarrantyDetails.IsValidClaim)
	require.NotNil(t, got.WarrantyDetails.ClaimReviewedBy)
	assert.Equal(t, want.WarrantyDetails.ClaimReviewedBy.String(), got.WarrantyDetails.ClaimReviewedBy.String())
	assert.True(t, want.WarrantyDetails.OriginalWorkDate.Equal(got.WarrantyDetails.OriginalWorkDate))
}

func TestMaintenanceRequest_NilEmbeddedVOs(t *testing.T) {
	f := newMRFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	m := fullMR(f.tenA, shared.NewID())
	m.PreferredTimeSlot = nil
	m.InitialAssessment = nil
	m.RecurrencePattern = nil
	m.IsRecurring = false
	m.WarrantyDetails = nil
	m.IsWarrantyClaim = false
	require.NoError(t, f.repo.Create(ctx, m))
	got, err := f.repo.GetByID(ctx, m.ID)
	require.NoError(t, err)
	assert.Nil(t, got.PreferredTimeSlot)
	assert.Nil(t, got.InitialAssessment)
	assert.Nil(t, got.RecurrencePattern)
	assert.Nil(t, got.WarrantyDetails)
}

func TestMaintenanceRequest_FindersAndIsolation(t *testing.T) {
	f := newMRFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	m := fullMR(f.tenA, shared.NewID()) // estimated 75000, warranty claim, status in_progress
	require.NoError(t, f.repo.Create(ctx, m))

	t.Run("FindByStatus", func(t *testing.T) {
		got, err := f.repo.FindByStatus(ctx, domain.MaintenanceRequestStatusInProgress, f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, m.ID.String(), got[0].ID.String())
	})
	t.Run("FindWarrantyClaims", func(t *testing.T) {
		got, err := f.repo.FindWarrantyClaims(ctx, f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
	})
	t.Run("Search MinEstimatedCost (jsonb) + text", func(t *testing.T) {
		min := int64(50000)
		txt := "heater"
		got, err := f.repo.Search(ctx, domain.MaintenanceRequestSearchCriteria{
			TenantID: f.tenA, MinEstimatedCost: &min, SearchText: &txt,
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, m.ID.String(), got[0].ID.String())
	})
	t.Run("SearchCount", func(t *testing.T) {
		n, err := f.repo.SearchCount(ctx, domain.MaintenanceRequestSearchCriteria{TenantID: f.tenA})
		require.NoError(t, err)
		assert.EqualValues(t, 1, n)
	})
	t.Run("tenant isolation", func(t *testing.T) {
		mb := fullMR(f.tenB, shared.NewID())
		require.NoError(t, f.repo.Create(database.ContextWithTenant(context.Background(), f.tenB.String()), mb))
		cnt, err := f.repo.Count(ctx, f.tenA)
		require.NoError(t, err)
		assert.EqualValues(t, 1, cnt)
	})
}
