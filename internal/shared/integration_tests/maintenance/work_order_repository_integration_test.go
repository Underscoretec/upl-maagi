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

type workOrderFixture struct {
	repo domain.WorkOrderRepository
	pool *pgxpool.Pool
	tenA shared.ID
	tenB shared.ID
}

func newWorkOrderFixture(t *testing.T) *workOrderFixture {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })
	return &workOrderFixture{
		repo: repos.NewWorkOrderRepository(pool),
		pool: pool,
		tenA: shared.NewID(),
		tenB: shared.NewID(),
	}
}

func ip(i int) *int { return &i }

func fullWorkOrder(tenant, createdBy shared.ID) *domain.WorkOrder {
	contractorID := shared.NewID()
	approvedBy := shared.NewID()
	assignedBy := shared.NewID()
	parentID := shared.NewID()
	w := &domain.WorkOrder{
		WorkOrderNumber:      "WO-0001",
		MaintenanceRequestID: shared.NewID(),
		PropertyID:           shared.NewID(),
		Title:                "Fix leak",
		Description:          "Kitchen sink leak",
		Category:             domain.MaintenanceCategoryPlumbing,
		Priority:             domain.MaintenancePriority("high"),
		Status:               domain.WorkOrderStatusAssigned,
		Type:                 domain.WorkOrderTypeReactive,
		ContractorID:         &contractorID,
		AssignedAt:           tp("2025-02-01T09:00:00Z"),
		AssignedBy:           &assignedBy,
		ScheduledStartDate:   tp("2025-02-02T08:00:00Z"),
		ScheduledEndDate:     tp("2025-02-02T12:00:00Z"),
		ActualStartDate:      tp("2025-02-02T08:15:00Z"),
		ActualEndDate:        tp("2025-02-02T11:30:00Z"),
		EstimatedCost:        shared.Money{Amount: 100000, Currency: "XOF"},
		ActualCost:           &shared.Money{Amount: 95000, Currency: "XOF"},
		BudgetApproved:       true,
		ApprovedBy:           &approvedBy,
		ApprovedAt:           tp("2025-02-01T10:00:00Z"),
		Location:             "Apt 3B kitchen",
		AccessInstructions:   "Key at front desk",
		ContactPerson:        "Mr. Diop",
		ContactPhone:         "+221770000009",
		WorkPerformed:        "Replaced valve",
		MaterialsUsed: []domain.WorkOrderMaterial{{
			Name: "Valve", Quantity: 2, Unit: "pcs",
			UnitCost: shared.Money{Amount: 2500, Currency: "XOF"}, TotalCost: shared.Money{Amount: 5000, Currency: "XOF"},
			Supplier: "PlumbCo", PartNumber: "V-22",
		}},
		CompletionNotes:   "Done, tested",
		QualityRating:     ip(4),
		QualityNotes:      "Clean work",
		FollowUpRequired:  true,
		FollowUpDate:      tp("2025-03-01T00:00:00Z"),
		FollowUpNotes:     "Check for drips",
		WarrantyPeriod:    ip(365),
		WarrantyExpiry:    tp("2026-02-02T00:00:00Z"),
		WarrantyNotes:     "Parts + labor",
		BeforeImages:      []string{"https://x/b1.jpg"},
		AfterImages:       []string{"https://x/a1.jpg"},
		DocumentURLs:      []string{"https://x/doc1.pdf"},
		IsRecurring:       true,
		NextScheduledDate: tp("2025-08-02T08:00:00Z"),
		ParentWorkOrderID: &parentID,
		RecurrencePattern: &domain.RecurrencePattern{
			Frequency:      domain.RecurrenceFrequency("monthly"),
			Interval:       3,
			DayOfWeek:      ip(1),
			DayOfMonth:     ip(15),
			MonthOfYear:    ip(6),
			EndDate:        tp("2027-02-02T00:00:00Z"),
			MaxOccurrences: ip(12),
		},
	}
	w.AggregateRoot = shared.NewAggregateRoot(shared.NewID(), tenant, createdBy)
	w.UpdatedBy = createdBy
	return w
}

func TestWorkOrder_ExhaustiveRoundTrip(t *testing.T) {
	f := newWorkOrderFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	want := fullWorkOrder(f.tenA, shared.NewID())

	require.NoError(t, f.repo.Create(ctx, want))
	got, err := f.repo.GetByID(ctx, want.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.Equal(t, want.ID.String(), got.ID.String())
	assert.Equal(t, want.TenantID.String(), got.TenantID.String())
	assert.Equal(t, want.CreatedBy.String(), got.CreatedBy.String())
	assert.Equal(t, want.WorkOrderNumber, got.WorkOrderNumber)
	assert.Equal(t, want.MaintenanceRequestID.String(), got.MaintenanceRequestID.String())
	assert.Equal(t, want.PropertyID.String(), got.PropertyID.String())
	assert.Equal(t, want.Title, got.Title)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.Category, got.Category)
	assert.Equal(t, want.Priority, got.Priority)
	assert.Equal(t, want.Status, got.Status)
	assert.Equal(t, want.Type, got.Type)
	require.NotNil(t, got.ContractorID)
	assert.Equal(t, want.ContractorID.String(), got.ContractorID.String())
	require.NotNil(t, got.AssignedBy)
	assert.Equal(t, want.AssignedBy.String(), got.AssignedBy.String())
	require.NotNil(t, got.ApprovedBy)
	assert.Equal(t, want.ApprovedBy.String(), got.ApprovedBy.String())
	require.NotNil(t, got.ParentWorkOrderID)
	assert.Equal(t, want.ParentWorkOrderID.String(), got.ParentWorkOrderID.String())
	assert.Equal(t, want.BudgetApproved, got.BudgetApproved)
	assert.Equal(t, want.Location, got.Location)
	assert.Equal(t, want.AccessInstructions, got.AccessInstructions)
	assert.Equal(t, want.ContactPerson, got.ContactPerson)
	assert.Equal(t, want.ContactPhone, got.ContactPhone)
	assert.Equal(t, want.WorkPerformed, got.WorkPerformed)
	assert.Equal(t, want.CompletionNotes, got.CompletionNotes)
	assert.Equal(t, want.QualityNotes, got.QualityNotes)
	assert.Equal(t, want.FollowUpRequired, got.FollowUpRequired)
	assert.Equal(t, want.FollowUpNotes, got.FollowUpNotes)
	assert.Equal(t, want.WarrantyNotes, got.WarrantyNotes)
	assert.Equal(t, want.IsRecurring, got.IsRecurring)
	require.NotNil(t, got.QualityRating)
	assert.Equal(t, *want.QualityRating, *got.QualityRating)
	require.NotNil(t, got.WarrantyPeriod)
	assert.Equal(t, *want.WarrantyPeriod, *got.WarrantyPeriod)

	assertTimeEq(t, want.AssignedAt, got.AssignedAt, "assigned_at")
	assertTimeEq(t, want.ScheduledStartDate, got.ScheduledStartDate, "scheduled_start_date")
	assertTimeEq(t, want.ScheduledEndDate, got.ScheduledEndDate, "scheduled_end_date")
	assertTimeEq(t, want.ActualStartDate, got.ActualStartDate, "actual_start_date")
	assertTimeEq(t, want.ActualEndDate, got.ActualEndDate, "actual_end_date")
	assertTimeEq(t, want.ApprovedAt, got.ApprovedAt, "approved_at")
	assertTimeEq(t, want.FollowUpDate, got.FollowUpDate, "follow_up_date")
	assertTimeEq(t, want.WarrantyExpiry, got.WarrantyExpiry, "warranty_expiry")
	assertTimeEq(t, want.NextScheduledDate, got.NextScheduledDate, "next_scheduled_date")

	// Money (jsonb)
	assert.Equal(t, want.EstimatedCost.Amount, got.EstimatedCost.Amount)
	assert.Equal(t, want.EstimatedCost.Currency, got.EstimatedCost.Currency)
	require.NotNil(t, got.ActualCost)
	assert.Equal(t, want.ActualCost.Amount, got.ActualCost.Amount)
	assert.Equal(t, want.ActualCost.Currency, got.ActualCost.Currency)

	// Slices / VOs
	require.Len(t, got.MaterialsUsed, 1)
	assert.Equal(t, want.MaterialsUsed[0].Name, got.MaterialsUsed[0].Name)
	assert.Equal(t, want.MaterialsUsed[0].TotalCost.Amount, got.MaterialsUsed[0].TotalCost.Amount)
	assert.Equal(t, want.BeforeImages, got.BeforeImages)
	assert.Equal(t, want.AfterImages, got.AfterImages)
	assert.Equal(t, want.DocumentURLs, got.DocumentURLs)

	// Embedded recurrence pattern (flat columns)
	require.NotNil(t, got.RecurrencePattern)
	assert.Equal(t, want.RecurrencePattern.Frequency, got.RecurrencePattern.Frequency)
	assert.Equal(t, want.RecurrencePattern.Interval, got.RecurrencePattern.Interval)
	require.NotNil(t, got.RecurrencePattern.DayOfWeek)
	assert.Equal(t, *want.RecurrencePattern.DayOfWeek, *got.RecurrencePattern.DayOfWeek)
	require.NotNil(t, got.RecurrencePattern.DayOfMonth)
	assert.Equal(t, *want.RecurrencePattern.DayOfMonth, *got.RecurrencePattern.DayOfMonth)
	require.NotNil(t, got.RecurrencePattern.MonthOfYear)
	assert.Equal(t, *want.RecurrencePattern.MonthOfYear, *got.RecurrencePattern.MonthOfYear)
	require.NotNil(t, got.RecurrencePattern.MaxOccurrences)
	assert.Equal(t, *want.RecurrencePattern.MaxOccurrences, *got.RecurrencePattern.MaxOccurrences)
	assertTimeEq(t, want.RecurrencePattern.EndDate, got.RecurrencePattern.EndDate, "recurrence.end_date")
}

func TestWorkOrder_NonRecurringHasNilPattern(t *testing.T) {
	f := newWorkOrderFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	w := fullWorkOrder(f.tenA, shared.NewID())
	w.IsRecurring = false
	w.RecurrencePattern = nil
	require.NoError(t, f.repo.Create(ctx, w))
	got, err := f.repo.GetByID(ctx, w.ID)
	require.NoError(t, err)
	assert.Nil(t, got.RecurrencePattern, "no frequency ⇒ nil recurrence pattern")
}

func TestWorkOrder_FixedCostFinders(t *testing.T) {
	f := newWorkOrderFixture(t)
	ctx := database.ContextWithTenant(context.Background(), f.tenA.String())
	w := fullWorkOrder(f.tenA, shared.NewID()) // estimated 100000 XOF
	require.NoError(t, f.repo.Create(ctx, w))

	t.Run("FindByCostRange (estimated_cost jsonb)", func(t *testing.T) {
		got, err := f.repo.FindByCostRange(ctx, 50000, 150000, "XOF", f.tenA)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, w.ID.String(), got[0].ID.String())
	})

	t.Run("Search with MinEstimatedCost (jsonb) + text", func(t *testing.T) {
		min := int64(90000)
		txt := "leak"
		got, err := f.repo.Search(ctx, domain.WorkOrderSearchCriteria{
			TenantID: f.tenA, MinEstimatedCost: &min, SearchText: &txt, Currency: "XOF",
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, w.ID.String(), got[0].ID.String())
	})

	t.Run("tenant isolation", func(t *testing.T) {
		wb := fullWorkOrder(f.tenB, shared.NewID())
		wb.WorkOrderNumber = "WO-0002" // work_order_number has a global unique index
		require.NoError(t, f.repo.Create(database.ContextWithTenant(context.Background(), f.tenB.String()), wb))
		cnt, err := f.repo.Count(ctx, f.tenA)
		require.NoError(t, err)
		assert.EqualValues(t, 1, cnt)
	})
}
