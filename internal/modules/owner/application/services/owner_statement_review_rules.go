package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// ReviewRules decide which generated owner statements wait for review (agency
// setting "statements.owner.review_rules"). A statement that trips no rule is
// finalized as ready to send; sending stays manual either way.
type ReviewRules struct {
	OwnerOwesAgency  bool    `json:"owner_owes_agency"`  // net due is negative
	NetChangePercent float64 `json:"net_change_percent"` // net due differs from last month by more than this; 0 = off
	HeldOrAdjusted   bool    `json:"held_or_adjusted"`   // lines held for review, or an advance or manual adjustment in the period
	NoRent           bool    `json:"no_rent"`            // no rent collected in the period
	Always           bool    `json:"always"`             // review every statement
}

// DefaultReviewRules is the platform default (registry default of the setting).
var DefaultReviewRules = ReviewRules{OwnerOwesAgency: true, NetChangePercent: 30, HeldOrAdjusted: true}

// ReviewRulesReader reads an agency's review rules (DefaultReviewRules when unset).
type ReviewRulesReader interface {
	OwnerStatementReviewRules(ctx context.Context, tenantID domain.ID) (ReviewRules, error)
}

// StatementAttentionReader counts what makes a statement worth a second look:
// lines still held for review, and advances or manual adjustments in the period.
type StatementAttentionReader interface {
	HeldLines(ctx context.Context, tenantID, ownerID domain.ID) (int, error)
	AdvancesOrAdjustments(ctx context.Context, tenantID, ownerID domain.ID, start, end time.Time) (int, error)
}

// Review reason codes, stored on the statement (metadata.review_reasons) and
// localized by the frontend.
const (
	ReviewReasonOwnerOwes  = "owner_owes_agency"
	ReviewReasonNetChange  = "net_change"
	ReviewReasonHeldLines  = "held_lines"
	ReviewReasonAdjustment = "advance_or_adjustment"
	ReviewReasonNoRent     = "no_rent"
	ReviewReasonAlways     = "review_all"
	ReviewReasonAmendment  = "amendment" // a corrected revision of a sent statement
)

// ReviewReason is one rule a statement tripped.
type ReviewReason struct {
	Code    string   `json:"code"`
	Percent *float64 `json:"percent,omitempty"` // net_change: signed change vs last month, in %
	Count   int      `json:"count,omitempty"`   // held_lines / advance_or_adjustment
	// amendment: why the sent statement was corrected, and its number.
	Note     string `json:"note,omitempty"`
	Replaces string `json:"replaces,omitempty"`
}

// SetReviewRules wires the agency review rules and the attention counts.
func (s *OwnerStatementService) SetReviewRules(rules ReviewRulesReader, attention StatementAttentionReader) {
	s.reviewRules = rules
	s.attention = attention
}

func (s *OwnerStatementService) rulesFor(ctx context.Context, tenantID domain.ID) ReviewRules {
	if s.reviewRules == nil {
		return DefaultReviewRules
	}
	r, err := s.reviewRules.OwnerStatementReviewRules(ctx, tenantID)
	if err != nil {
		s.logger.Warn("owner statement review rules unavailable, using the defaults",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return DefaultReviewRules
	}
	return r
}

// reviewReasons evaluates the rules for a statement. A check that cannot be
// read counts as a reason to review (better a look too many than a wrong send).
func (s *OwnerStatementService) reviewReasons(ctx context.Context, stmt *ownerDomain.OwnerStatement, rules ReviewRules) []ReviewReason {
	var out []ReviewReason
	if rules.Always {
		out = append(out, ReviewReason{Code: ReviewReasonAlways})
	}
	if rules.OwnerOwesAgency && stmt.NetAmount.Amount < 0 {
		out = append(out, ReviewReason{Code: ReviewReasonOwnerOwes})
	}
	if rules.NoRent && stmt.GrossRentalIncome.Amount == 0 {
		out = append(out, ReviewReason{Code: ReviewReasonNoRent})
	}
	if rules.NetChangePercent > 0 {
		if prev, ok := s.previousNet(ctx, stmt); ok && prev != 0 {
			change := float64(stmt.NetAmount.Amount-prev) / math.Abs(float64(prev)) * 100
			if math.Abs(change) > rules.NetChangePercent {
				pct := math.Round(change)
				out = append(out, ReviewReason{Code: ReviewReasonNetChange, Percent: &pct})
			}
		}
	}
	if rules.HeldOrAdjusted {
		if s.attention == nil {
			out = append(out, ReviewReason{Code: ReviewReasonHeldLines})
		} else {
			if n, err := s.attention.HeldLines(ctx, stmt.TenantID, stmt.OwnerID); err != nil || n > 0 {
				out = append(out, ReviewReason{Code: ReviewReasonHeldLines, Count: n})
			}
			if n, err := s.attention.AdvancesOrAdjustments(ctx, stmt.TenantID, stmt.OwnerID, stmt.Period.StartDate, stmt.Period.EndDate); err != nil || n > 0 {
				out = append(out, ReviewReason{Code: ReviewReasonAdjustment, Count: n})
			}
		}
	}
	return out
}

// previousNet is the net due of the owner's statement for the month before
// (ignoring discarded and superseded ones).
func (s *OwnerStatementService) previousNet(ctx context.Context, stmt *ownerDomain.OwnerStatement) (int64, bool) {
	start := time.Date(stmt.Period.StartDate.Year(), stmt.Period.StartDate.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	end := start.AddDate(0, 1, 0).Add(-time.Second)
	res, err := s.financialRepo.GetStatementsByOwner(ctx, stmt.TenantID, stmt.OwnerID, ownerDomain.StatementFilters{
		PeriodStart: &start, PeriodEnd: &end, Page: 1, Limit: 10,
	})
	if err != nil || res == nil {
		return 0, false
	}
	for _, p := range res.Statements {
		if statementCounts(p.Status) {
			return p.NetAmount.Amount, true
		}
	}
	return 0, false
}

// statementCounts: a discarded or superseded statement is not the month's statement.
func statementCounts(st ownerDomain.OwnerStatementStatus) bool {
	return st != ownerDomain.OwnerStatementStatusDiscarded && st != ownerDomain.OwnerStatementStatusSuperseded
}

// settleGenerated runs a freshly generated (draft) statement through the review
// rules: it is opened for review, then finalized (ready to send) when no rule
// trips, or left in review with its reasons recorded. Returns the reasons.
func (s *OwnerStatementService) settleGenerated(ctx context.Context, stmt *ownerDomain.OwnerStatement, actorID domain.ID) ([]ReviewReason, error) {
	reasons := s.reviewReasons(ctx, stmt, s.rulesFor(ctx, stmt.TenantID))
	opened, err := s.OpenForReview(ctx, stmt.ID, stmt.TenantID, actorID)
	if err != nil {
		return reasons, err
	}
	if len(reasons) == 0 {
		_, err = s.FinalizeStatement(ctx, stmt.ID, stmt.TenantID, actorID)
		return nil, err
	}
	meta := map[string]interface{}{}
	if len(opened.Metadata) > 0 {
		_ = json.Unmarshal(opened.Metadata, &meta)
	}
	meta["review_reasons"] = reasons
	raw, err := json.Marshal(meta)
	if err != nil {
		return reasons, err
	}
	opened.Metadata = raw
	return reasons, s.financialRepo.UpdateStatement(ctx, opened)
}

// StatementReviewReasons reads the reasons recorded on a statement.
func StatementReviewReasons(stmt *ownerDomain.OwnerStatement) []ReviewReason {
	if stmt == nil || len(stmt.Metadata) == 0 {
		return nil
	}
	var meta struct {
		ReviewReasons []ReviewReason `json:"review_reasons"`
	}
	if json.Unmarshal(stmt.Metadata, &meta) != nil {
		return nil
	}
	return meta.ReviewReasons
}

// SettleGeneratedStatement applies the review rules to a statement just
// generated on demand (one owner) and returns it as saved: finalized (ready to
// send) or in review with its reasons.
func (s *OwnerStatementService) SettleGeneratedStatement(ctx context.Context, stmt *ownerDomain.OwnerStatement, actorID domain.ID) (*ownerDomain.OwnerStatement, error) {
	if _, err := s.settleGenerated(ctx, stmt, actorID); err != nil {
		return stmt, err
	}
	return s.financialRepo.GetStatementByID(ctx, stmt.TenantID, stmt.ID)
}

// SettleLegacyIssuedStatement settles a statement that generation left in the
// legacy status 'issued' (never sent): it returns to draft, then the review
// rules finalize it (ready to send) or hold it for review with its reasons.
// Nothing is sent. If the rules cannot be applied it stays a draft.
func (s *OwnerStatementService) SettleLegacyIssuedStatement(ctx context.Context, tenantID, statementID, actorID domain.ID) (*ownerDomain.OwnerStatement, error) {
	stmt, err := s.financialRepo.GetStatementByID(ctx, tenantID, statementID)
	if err != nil {
		return nil, fmt.Errorf("load statement: %w", err)
	}
	if err := stmt.ReturnLegacyIssuedToDraft(actorID); err != nil {
		return stmt, err
	}
	if err := s.financialRepo.UpdateStatement(ctx, stmt); err != nil {
		return stmt, fmt.Errorf("return statement to draft: %w", err)
	}
	return s.SettleGeneratedStatement(ctx, stmt, actorID)
}
