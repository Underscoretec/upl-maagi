package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// periodCapturingAggregator records the period and options of each Aggregate call.
type periodCapturingAggregator struct {
	snapshot *aggregator.OwnerStatementSnapshot
	periods  []aggregator.Period
	modes    []aggregator.AttributionMode
}

func (a *periodCapturingAggregator) Aggregate(_ context.Context, _, _ domain.ID, p aggregator.Period, opts aggregator.AggregateOptions) (*aggregator.OwnerStatementSnapshot, error) {
	a.periods = append(a.periods, p)
	a.modes = append(a.modes, opts.AttributionMode)
	return a.snapshot, nil
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func TestPreviewStatement_ComputesAnyPeriodWithoutSaving(t *testing.T) {
	ctx := context.Background()
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{ID: ownerID, TenantID: tenantID, FirstName: "Kouadio", LastName: "Marius"}))

	agg := &periodCapturingAggregator{snapshot: &aggregator.OwnerStatementSnapshot{
		Currency: "XOF",
		Totals:   aggregator.SnapshotTotals{TotalRecovered: 1_410_000},
	}}
	svc.SetAggregator(agg)
	svc.SetAttributionModeProvider(&staticAttributionModeProvider{mode: "billing_period"})

	// A whole month is the monthly statement's period and label.
	preview, err := svc.PreviewStatement(ctx, tenantID, ownerID, PreviewPeriod{Start: day(2026, 11, 1), End: day(2026, 11, 30)})
	require.NoError(t, err)
	assert.True(t, preview.IsPreview)
	assert.Equal(t, "XOF", preview.Currency)
	assert.Equal(t, day(2026, 11, 1), agg.periods[0].Start)
	assert.Equal(t, time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC), agg.periods[0].End)
	assert.Equal(t, "Novembre 2026", agg.periods[0].Label)
	assert.Equal(t, aggregator.AttributionMode("billing_period"), agg.modes[0], "the agency's attribution mode is used")

	// Any other range runs to the end of its last day.
	_, err = svc.PreviewStatement(ctx, tenantID, ownerID, PreviewPeriod{Start: day(2026, 1, 1), End: day(2026, 11, 23)})
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 11, 23, 23, 59, 59, 0, time.UTC), agg.periods[1].End)
	assert.Equal(t, "01/01/2026 au 23/11/2026", agg.periods[1].Label)

	statements, err := financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, ownerDomain.StatementFilters{})
	if err == nil {
		assert.Empty(t, statements.Statements, "a preview saves nothing")
	}
}

func TestPreviewStatement_Refusals(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerRepo, _, _ := setupStatementService()
	svc.SetAggregator(&periodCapturingAggregator{snapshot: &aggregator.OwnerStatementSnapshot{}})
	tenantID, ownerID := domain.NewID(), domain.NewID()
	require.NoError(t, ownerRepo.Create(ctx, &ownerDomain.Owner{ID: ownerID, TenantID: tenantID}))

	_, err := svc.PreviewStatement(ctx, tenantID, ownerID, PreviewPeriod{Start: day(2026, 11, 30), End: day(2026, 11, 1)})
	assert.True(t, errors.Is(err, ErrPreviewPeriodInvalid), "an end before the start is refused: %v", err)

	_, err = svc.PreviewStatement(ctx, tenantID, domain.NewID(), PreviewPeriod{Start: day(2026, 11, 1), End: day(2026, 11, 30)})
	var notFound *domain.NotFoundError
	assert.True(t, errors.As(err, &notFound), "an unknown owner is not found: %v", err)
}
