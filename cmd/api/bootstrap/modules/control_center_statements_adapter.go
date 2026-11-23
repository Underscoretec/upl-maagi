package modules

import (
	"context"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

// control_center_statements_adapter.go — Financial Control Center, Increment 2
// (statements status) bootstrap adapter. Combines the owner module's existing
// period-scoped statement read (OwnerStatementService.GetStatementsByPeriod)
// with financial's renter-statement count (RenterStatementRepository.
// CountForPeriod, financial/domain/renter_statement.go) into ONE adapter
// satisfying reportingServices.StatementsStatusReader.
//
// Wired from financial_startup.go, not owner.go or reporting.go: Financial
// (priority 10) starts after BOTH Owner (priority 9) and Reporting
// (priority 3) within the same app.StartupModules() pass, so it is the only
// module guaranteed to see every dependency this adapter needs already
// constructed — mirroring the existing precedent of financial_startup.go
// reaching into the Owner module (see owner.go's statementService wiring into
// financial's PaymentBatchService, the same cross-module reach in the other
// direction).

// statementsStatusAdapter wraps the owner module's statement service +
// financial's renter-statement repository to satisfy
// reportingServices.StatementsStatusReader.
type statementsStatusAdapter struct {
	ownerStatements  *ownerServices.OwnerStatementService
	renterStatements financialDomain.RenterStatementRepository
}

func newStatementsStatusAdapter(
	ownerStatements *ownerServices.OwnerStatementService,
	renterStatements financialDomain.RenterStatementRepository,
) reportingServices.StatementsStatusReader {
	return &statementsStatusAdapter{ownerStatements: ownerStatements, renterStatements: renterStatements}
}

// GetStatementsStatus buckets the current month's owner statements by review
// outcome and counts the current month's renter statements.
//
// Owner buckets (ownerDomain.OwnerStatementStatus, owner/domain/financial.go):
//   - verified:   finalized, sent, viewed, paid — reviewed and on its way out
//   - to_correct: draft, pending_review, reopened, issued — needs attention
//     before it can go out
//   - errors:     disputed — the owner flagged a problem
//   - excluded:   discarded, cancelled, superseded — dead rows, neither
//     actionable nor an error
//
// Renter: financial.renter_statements has no status column and no
// delivery-status signal exists anywhere in the codebase today — only Total
// is populated; RenterDelivered/RenterErrors stay at 0 (TODO on
// reportingServices.ControlCenterStatementsStatus until a delivery signal
// ships).
func (a *statementsStatusAdapter) GetStatementsStatus(ctx context.Context, tenantID domain.ID, periodStart, periodEnd time.Time) (reportingServices.ControlCenterStatementsStatus, error) {
	var status reportingServices.ControlCenterStatementsStatus

	if a.ownerStatements != nil {
		statements, err := a.ownerStatements.GetStatementsByPeriod(ctx, tenantID, ownerDomain.StatementPeriod{
			Month: int(periodStart.Month()),
			Year:  periodStart.Year(),
		})
		if err == nil {
			for _, st := range statements {
				switch classifyOwnerStatementStatus(string(st.Status)) {
				case ownerStatementBucketVerified:
					status.OwnerVerified++
				case ownerStatementBucketToCorrect:
					status.OwnerToCorrect++
				case ownerStatementBucketError:
					status.OwnerErrors++
				}
			}
		}
	}

	if a.renterStatements != nil {
		if total, err := a.renterStatements.CountForPeriod(ctx, tenantID, periodStart, periodEnd); err == nil {
			status.RenterTotal = int(total)
		}
	}

	return status, nil
}

// ownerStatementBucket is the Control Center's three statement-review
// buckets (plus "excluded", the zero value, for dead rows).
type ownerStatementBucket int

const (
	ownerStatementBucketExcluded ownerStatementBucket = iota
	ownerStatementBucketVerified
	ownerStatementBucketToCorrect
	ownerStatementBucketError
)

// classifyOwnerStatementStatus maps an ownerDomain.OwnerStatementStatus
// string value onto one of the Control Center's three buckets — a pure
// function so the mapping is unit-testable without constructing a real
// OwnerStatementService. See GetStatementsStatus's doc comment for the
// rationale behind each bucket.
func classifyOwnerStatementStatus(status string) ownerStatementBucket {
	switch status {
	case "finalized", "sent", "viewed", "paid":
		return ownerStatementBucketVerified
	case "draft", "pending_review", "reopened", "issued":
		return ownerStatementBucketToCorrect
	case "disputed":
		return ownerStatementBucketError
	default:
		// discarded, cancelled, superseded (and anything unrecognized): dead
		// rows, excluded from every bucket.
		return ownerStatementBucketExcluded
	}
}
