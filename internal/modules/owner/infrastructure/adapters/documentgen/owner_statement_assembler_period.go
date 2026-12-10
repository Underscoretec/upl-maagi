package documentgen

import (
	"context"
	"fmt"
	"time"

	aggPkg "maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
)

// statementPeriodFromOptions reads the statement period from the generation
// options: "period_start" + "period_end" (YYYY-MM-DD, inclusive) for any
// range, as a staff preview uses, else "period" (YYYY-MM) for a calendar
// month, as saved monthly statements use.
func statementPeriodFromOptions(options map[string]interface{}) (aggPkg.Period, error) {
	startStr, _ := options["period_start"].(string)
	endStr, _ := options["period_end"].(string)
	if startStr != "" || endStr != "" {
		start, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			return aggPkg.Period{}, fmt.Errorf("period_start must be YYYY-MM-DD: %w", err)
		}
		endDay, err := time.Parse("2006-01-02", endStr)
		if err != nil {
			return aggPkg.Period{}, fmt.Errorf("period_end must be YYYY-MM-DD: %w", err)
		}
		if endDay.Before(start) {
			return aggPkg.Period{}, fmt.Errorf("period_end is before period_start")
		}
		return aggPkg.Period{
			Start: start,
			End:   endDay.AddDate(0, 0, 1).Add(-time.Second), // last second of the end day
			Label: fmt.Sprintf("%s au %s", start.Format("02/01/2006"), endDay.Format("02/01/2006")),
		}, nil
	}
	periodStr, _ := options["period"].(string)
	if periodStr == "" {
		return aggPkg.Period{}, fmt.Errorf("period option is required (YYYY-MM, or period_start and period_end as YYYY-MM-DD)")
	}
	p, err := aggPkg.ParsePeriod(periodStr)
	if err != nil {
		return aggPkg.Period{}, fmt.Errorf("invalid period format: %w", err)
	}
	return p, nil
}

// attributionModeReader is the agency's owner-statement attribution mode
// (services.AttributionModeProvider), so the PDF reads the ledger the same way
// the saved statement and the on-screen preview do.
type attributionModeReader interface {
	GetOwnerStatementAttributionMode(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// SetAttributionModeProvider wires the agency's attribution mode. Unset, the
// PDF attributes by clearance date (the aggregator's default).
func (a *OwnerStatementAssembler) SetAttributionModeProvider(p attributionModeReader) {
	a.attributionMode = p
}

func (a *OwnerStatementAssembler) aggregateOptions(ctx context.Context, tenantID sharedDomain.ID) aggPkg.AggregateOptions {
	opts := aggPkg.AggregateOptions{}
	if a.attributionMode == nil {
		return opts
	}
	mode, err := a.attributionMode.GetOwnerStatementAttributionMode(ctx, tenantID)
	if err != nil {
		a.logger.Warn("Owner statement PDF: attribution mode unavailable, using clearance",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return opts
	}
	opts.AttributionMode = aggPkg.AttributionMode(mode)
	return opts
}
