package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerMonthStatement summarizes an owner's statement for a month.
type OwnerMonthStatement struct {
	ID                string         `json:"id"`
	StatementNumber   string         `json:"statement_number"`
	Status            string         `json:"status"`
	GrossRentalIncome domain.Money   `json:"gross_rental_income"`
	NetAmount         domain.Money   `json:"net_amount"`
	ReviewReasons     []ReviewReason `json:"review_reasons"`
	SentAt            string         `json:"sent_at,omitempty"`
}

// OwnerMonthRow is one active owner in the month overview: the month's
// statement when there is one (else nil: preview or generate).
type OwnerMonthRow struct {
	OwnerID   string `json:"owner_id"`
	OwnerName string `json:"owner_name"`
	// Salutation is the owner's title code when a person; omitted for a
	// represented owner (the name is then the company's) and when none is set.
	Salutation string               `json:"salutation,omitempty"`
	OwnerCode  string               `json:"owner_code"` // empty when the owner has no code
	HasEmail   bool                 `json:"has_email"`
	Statement  *OwnerMonthStatement `json:"statement"`
}

// OwnerMonthOverview lists every active owner for the month with the state of
// their statement, so the month is never empty before generation.
type OwnerMonthOverview struct {
	Period string          `json:"period"` // YYYY-MM
	Owners []OwnerMonthRow `json:"owners"`
}

// StatementMonth lists every active owner for the month (YYYY-MM) with their
// statement, if any (discarded and superseded ones are ignored). Owners are
// sorted by name.
func (s *OwnerStatementService) StatementMonth(ctx context.Context, tenantID domain.ID, month string) (*OwnerMonthOverview, error) {
	period, err := parseStatementMonth(month)
	if err != nil {
		return nil, err
	}
	owners, err := s.ownerRepo.List(ctx, tenantID, ownerDomain.OwnerFilters{Status: "active", Page: 1, Limit: 10000})
	if err != nil {
		return nil, fmt.Errorf("list active owners: %w", err)
	}
	ps, pe := period.StartDate, period.EndDate
	stmts, err := s.financialRepo.GetStatementsByTenant(ctx, tenantID, ownerDomain.StatementFilters{
		PeriodStart: &ps, PeriodEnd: &pe, Page: 1, Limit: 10000,
	})
	if err != nil {
		return nil, fmt.Errorf("list the month's statements: %w", err)
	}
	byOwner := map[domain.ID]*ownerDomain.OwnerStatement{}
	if stmts != nil {
		for i := range stmts.Statements {
			st := &stmts.Statements[i]
			if !statementCounts(st.Status) {
				continue
			}
			if cur, ok := byOwner[st.OwnerID]; !ok || st.CreatedAt.After(cur.CreatedAt) {
				byOwner[st.OwnerID] = st
			}
		}
	}

	out := &OwnerMonthOverview{Period: month, Owners: make([]OwnerMonthRow, 0, len(owners.Owners))}
	for i := range owners.Owners {
		o := owners.Owners[i]
		row := OwnerMonthRow{OwnerID: o.ID.String(), OwnerName: o.GetFullName(), HasEmail: strings.TrimSpace(o.Email) != ""}
		if o.OwnerCode != nil {
			row.OwnerCode = *o.OwnerCode
		}
		if o.OwnerType == "" || o.OwnerType == string(ownerDomain.OwnerTypeIndividual) {
			row.Salutation = o.Salutation
		}
		if st, ok := byOwner[o.ID]; ok {
			sum := &OwnerMonthStatement{
				ID:                st.ID.String(),
				StatementNumber:   st.StatementNumber,
				Status:            string(st.Status),
				GrossRentalIncome: st.GrossRentalIncome,
				NetAmount:         st.NetAmount,
				ReviewReasons:     StatementReviewReasons(st),
			}
			if sum.ReviewReasons == nil {
				sum.ReviewReasons = []ReviewReason{}
			}
			if st.SentAt != nil {
				sum.SentAt = st.SentAt.UTC().Format(time.RFC3339)
			}
			row.Statement = sum
		}
		out.Owners = append(out.Owners, row)
	}
	sort.SliceStable(out.Owners, func(i, j int) bool {
		return strings.ToLower(out.Owners[i].OwnerName) < strings.ToLower(out.Owners[j].OwnerName)
	})
	return out, nil
}

// GenerateMonthStatements generates the month's statement (YYYY-MM) for every
// active owner that has none (or only those in ownerIDs, when given), then
// applies the review rules (the same run the schedule triggers).
func (s *OwnerStatementService) GenerateMonthStatements(ctx context.Context, tenantID domain.ID, month string, actorID domain.ID, ownerIDs []domain.ID) (ScheduledStatementRun, error) {
	period, err := parseStatementMonth(month)
	if err != nil {
		return ScheduledStatementRun{}, err
	}
	var only map[domain.ID]bool
	if len(ownerIDs) > 0 {
		only = make(map[domain.ID]bool, len(ownerIDs))
		for _, id := range ownerIDs {
			only[id] = true
		}
	}
	return s.generateForOwners(ctx, tenantID, period, actorID, only)
}

// OwnerMonthEstimate is what an owner's statement for the month would say,
// computed now (nothing saved).
type OwnerMonthEstimate struct {
	GrossRentalIncome domain.Money `json:"gross_rental_income"`
	NetAmount         domain.Money `json:"net_amount"`
}

// MaxEstimateOwners caps one estimates call (a page of the month list).
const MaxEstimateOwners = 100

// EstimateMonth computes, for each owner given, the rent collected and the net
// due their statement for the month (YYYY-MM) would show, without saving. The
// month list asks for the owners on its current page that have no statement.
// An owner whose figures cannot be computed is left out.
func (s *OwnerStatementService) EstimateMonth(ctx context.Context, tenantID domain.ID, month string, ownerIDs []domain.ID) (map[string]OwnerMonthEstimate, error) {
	period, err := parseStatementMonth(month)
	if err != nil {
		return nil, err
	}
	if len(ownerIDs) > MaxEstimateOwners {
		ownerIDs = ownerIDs[:MaxEstimateOwners]
	}
	rng := PreviewPeriod{Start: period.StartDate, End: period.EndDate}
	out := make(map[string]OwnerMonthEstimate, len(ownerIDs))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // a few owners at a time: each is several queries
	for _, id := range ownerIDs {
		wg.Add(1)
		go func(ownerID domain.ID) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			p, perr := s.PreviewStatement(ctx, tenantID, ownerID, rng)
			if perr != nil {
				s.logger.Warn("statement estimate failed",
					domain.Field{Key: "owner_id", Value: ownerID.String()},
					domain.Field{Key: "error", Value: perr.Error()})
				return
			}
			mu.Lock()
			out[ownerID.String()] = OwnerMonthEstimate{
				GrossRentalIncome: domain.Money{Amount: p.Totals.GrossRentalIncome.Amount, Currency: p.Currency},
				NetAmount:         domain.Money{Amount: p.Totals.NetAmount.Amount, Currency: p.Currency},
			}
			mu.Unlock()
		}(id)
	}
	wg.Wait()
	return out, nil
}

// StatementSendRun reports a "send ready statements" run.
type StatementSendRun struct {
	Sent    int `json:"sent"`
	NoEmail int `json:"no_email"` // owners without an email address
	Failed  int `json:"failed"`
}

// SendReadyStatements emails every finalized (ready to send) statement of the
// month (YYYY-MM). Statements in review, drafts and those already sent are
// left alone; a failure does not stop the run.
func (s *OwnerStatementService) SendReadyStatements(ctx context.Context, tenantID domain.ID, month string, actorID domain.ID) (StatementSendRun, error) {
	var run StatementSendRun
	period, err := parseStatementMonth(month)
	if err != nil {
		return run, err
	}
	ps, pe := period.StartDate, period.EndDate
	stmts, err := s.financialRepo.GetStatementsByTenant(ctx, tenantID, ownerDomain.StatementFilters{
		PeriodStart: &ps, PeriodEnd: &pe, Page: 1, Limit: 10000,
	})
	if err != nil {
		return run, fmt.Errorf("list the month's statements: %w", err)
	}
	if stmts == nil {
		return run, nil
	}
	if s.mailer == nil {
		return run, ErrStatementDeliveryUnavailable
	}
	for i := range stmts.Statements {
		st := stmts.Statements[i]
		if st.Status != ownerDomain.OwnerStatementStatusFinalized {
			continue
		}
		_, dErr := s.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: st.ID, DeliveredBy: actorID})
		switch {
		case dErr == nil:
			run.Sent++
		case errors.Is(dErr, ErrOwnerEmailMissing):
			run.NoEmail++
		default:
			s.logger.Warn("ready statement not sent",
				domain.Field{Key: "statement_id", Value: st.ID},
				domain.Field{Key: "error", Value: dErr.Error()})
			run.Failed++
		}
	}
	return run, nil
}

// ErrStatementMonthInvalid: the month is not YYYY-MM.
var ErrStatementMonthInvalid = domain.NewDomainError("INVALID_STATEMENT_MONTH", "the month must be YYYY-MM")

func parseStatementMonth(month string) (ownerDomain.StatementPeriod, error) {
	var y, m int
	if _, err := fmt.Sscanf(month, "%4d-%2d", &y, &m); err != nil || m < 1 || m > 12 || len(month) != 7 {
		return ownerDomain.StatementPeriod{}, ErrStatementMonthInvalid
	}
	return MonthlyStatementPeriod(y, time.Month(m)), nil
}
