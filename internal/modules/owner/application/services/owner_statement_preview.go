package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/owner/application/services/aggregator"
	"maagi/internal/shared/domain"
)

// statementPreviewMark is printed across every page of a preview PDF.
const statementPreviewMark = "PREVIEW"

// ErrPreviewPeriodInvalid: the preview period is missing or ends before it starts.
var ErrPreviewPeriodInvalid = domain.NewDomainError("INVALID_PREVIEW_PERIOD", "the period must have a start date on or before its end date")

// PreviewPeriod is the inclusive day range a staff preview covers.
type PreviewPeriod struct {
	Start time.Time // first day
	End   time.Time // last day (inclusive)
}

// aggregatorPeriod turns the day range into the aggregator's period: from the
// first instant of Start to the last second of End. A whole calendar month is
// labelled like a monthly statement ("Novembre 2026").
func (p PreviewPeriod) aggregatorPeriod() (aggregator.Period, error) {
	if p.Start.IsZero() || p.End.IsZero() || p.End.Before(p.Start) {
		return aggregator.Period{}, ErrPreviewPeriodInvalid
	}
	start := time.Date(p.Start.Year(), p.Start.Month(), p.Start.Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(p.End.Year(), p.End.Month(), p.End.Day(), 0, 0, 0, 0, time.UTC)
	if start.Day() == 1 && endDay.Equal(start.AddDate(0, 1, -1)) {
		return aggregator.ParsePeriod(start.Format("2006-01"))
	}
	return aggregator.Period{
		Start: start,
		End:   endDay.AddDate(0, 0, 1).Add(-time.Second),
		Label: fmt.Sprintf("%s au %s", start.Format("02/01/2006"), endDay.Format("02/01/2006")),
	}, nil
}

// PreviewStatement computes what an owner's statement for the period would
// say, from the ledger, without saving anything. Same shape as the owner
// portal's preview.
func (s *OwnerStatementService) PreviewStatement(ctx context.Context, tenantID, ownerID domain.ID, period PreviewPeriod) (*StatementPreview, error) {
	p, err := period.aggregatorPeriod()
	if err != nil {
		return nil, err
	}
	if _, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID); err != nil {
		return nil, domain.NewNotFoundError("owner", ownerID.String())
	}
	currency := s.config.DefaultCurrency
	if currency == "" {
		currency = "XOF"
	}
	if s.stmtAggregator == nil {
		return nil, fmt.Errorf("statement preview: aggregator not configured")
	}
	snap, err := s.stmtAggregator.Aggregate(ctx, tenantID, ownerID, p, s.aggregateOptions(ctx, tenantID))
	if err != nil {
		return nil, fmt.Errorf("statement preview: %w", err)
	}
	if snap.Currency != "" {
		currency = snap.Currency
	}
	return projectSnapshotToPreview(snap, p, currency), nil
}

// aggregateOptions carries the agency's attribution mode (clearance when unset
// or unreadable), as saved statements use.
func (s *OwnerStatementService) aggregateOptions(ctx context.Context, tenantID domain.ID) aggregator.AggregateOptions {
	opts := aggregator.AggregateOptions{}
	if s.attributionModeProvider == nil {
		return opts
	}
	mode, err := s.attributionModeProvider.GetOwnerStatementAttributionMode(ctx, tenantID)
	if err != nil {
		s.logger.Warn("statement preview: attribution mode unavailable, using clearance",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return opts
	}
	opts.AttributionMode = aggregator.AttributionMode(mode)
	return opts
}
