package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// ReviewService runs the review bucket: imported statement lines that can't be
// placed with confidence. Holding a line records the cash leaving trust into
// the under_review bucket, charged to no one. Sorting it out creates the real
// record through its normal path (an owner cost, an agency cost, an advance or
// a payout to the owner), dated as the original line, then reverses the hold;
// a line settled before go-live or imported twice only reverses the hold.
type ReviewService struct {
	repo         domain.ReviewItemRepository
	tx           persistence.TxManager
	transactions AdvanceTransactionCreator
	projector    disbursementLedgerProjector
	expenses     reviewExpenseCreator
	advances     reviewAdvanceRecorder
	payouts      reviewPayoutMirror
	payments     reviewPaymentMirror
	ownerNames   reviewOwnerNames
	logger       sharedDomain.Logger
}

// reviewPayoutMirror shows a payout decided in review in the Payment Center,
// as imported payouts are.
type reviewPayoutMirror interface {
	Create(ctx context.Context, d *domain.Disbursement) error
}

type reviewPaymentMirror interface {
	Create(ctx context.Context, p *domain.DisbursementPayment) error
}

type reviewOwnerNames interface {
	OwnerNames(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error)
}

type reviewExpenseCreator interface {
	Create(ctx context.Context, req CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Submit(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	MarkPaid(ctx context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
}

type reviewAdvanceRecorder interface {
	RecordPaidAdvance(ctx context.Context, in PaidAdvanceInput, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
}

// NewReviewService constructs the review service. All dependencies are
// required: a hold must post, and a decision must be able to create its record.
func NewReviewService(
	repo domain.ReviewItemRepository,
	tx persistence.TxManager,
	transactions AdvanceTransactionCreator,
	projector disbursementLedgerProjector,
	expenses reviewExpenseCreator,
	advances reviewAdvanceRecorder,
	logger sharedDomain.Logger,
) *ReviewService {
	return &ReviewService{repo: repo, tx: tx, transactions: transactions, projector: projector,
		expenses: expenses, advances: advances, logger: logger}
}

// WithPayoutMirror wires the Payment Center mirror of payouts decided in review.
func (s *ReviewService) WithPayoutMirror(disbursements reviewPayoutMirror, payments reviewPaymentMirror, names reviewOwnerNames) *ReviewService {
	s.payouts, s.payments, s.ownerNames = disbursements, payments, names
	return s
}

// SetLedgerProjector wires the projector after construction (bootstrap builds
// the projector after this service). A nil projector is ignored.
func (s *ReviewService) SetLedgerProjector(p disbursementLedgerProjector) {
	if p != nil {
		s.projector = p
	}
}

// HoldInput describes a paid line going into review.
type HoldInput struct {
	Reason       domain.ReviewReason
	ReasonDetail string
	SourceType   string // import | manual
	SourceRef    string // e.g. the legacy line id; makes import holds idempotent
	OwnerID      *sharedDomain.ID
	PropertyID   *sharedDomain.ID
	Amount       sharedDomain.Money
	OccurredOn   time.Time
	Description  string
	Proposed     sharedDomain.JSONMap
}

// Hold puts a paid line into review and posts the hold, atomically. A line
// already held under the same source ref returns review_item_exists.
func (s *ReviewService) Hold(ctx context.Context, in HoldInput, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error) {
	item, err := domain.NewReviewItem(tenantID, actorID, in.Reason, in.SourceType, in.SourceRef, in.Amount, in.OccurredOn, in.Description)
	if err != nil {
		return nil, err
	}
	item.ReasonDetail = in.ReasonDetail
	item.OwnerID, item.PropertyID = in.OwnerID, in.PropertyID
	if in.Proposed != nil {
		item.Proposed = in.Proposed
	}
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.repo.Create(txCtx, item); err != nil {
			return err
		}
		txID, err := s.postTransfer(ctx, txCtx, item, domain.CategoryReviewHold, "Paid, under review — "+item.Description, tenantID, actorID)
		if err != nil {
			return err
		}
		item.HoldTransactionID = txID
		return s.repo.Update(txCtx, item)
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

// List returns review items.
func (s *ReviewService) List(ctx context.Context, tenantID sharedDomain.ID, f domain.ReviewItemFilter) ([]*domain.ReviewItem, int64, error) {
	return s.repo.List(ctx, tenantID, f)
}

// Get returns one review item.
func (s *ReviewService) Get(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.ReviewItem, error) {
	return s.repo.GetByID(ctx, id, tenantID)
}

// Summary counts open items and their total per reason.
func (s *ReviewService) Summary(ctx context.Context, tenantID sharedDomain.ID, currency string) ([]domain.ReviewItemSummary, error) {
	return s.repo.SummaryOpen(ctx, tenantID, currency)
}

// DecideInput is a reviewer's decision.
type DecideInput struct {
	Outcome  domain.ReviewOutcome
	OwnerID  *sharedDomain.ID // overrides the suspected owner
	Category domain.ExpenseCategory
	// Method is how a payout to the owner was paid; it defaults to the channel
	// the import proposed.
	Method domain.DisbursementMethod
	Note   string
}

// Decide creates the decided record through its normal path, dated as the
// line, then reverses the hold and closes the item. The record is created
// first: if the release then fails, the error names the record so it can be
// finished without creating a second one.
func (s *ReviewService) Decide(ctx context.Context, id sharedDomain.ID, in DecideInput, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error) {
	item, err := s.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if item.Status == domain.ReviewDecided {
		return nil, sharedDomain.NewDomainError("review_item_decided", "this line has already been decided")
	}
	if !in.Outcome.IsValid() {
		return nil, domain.ErrInvalidReviewOutcome
	}
	owner := item.OwnerID
	if in.OwnerID != nil {
		owner = in.OwnerID
	}
	if in.Outcome.NeedsOwner() && owner == nil {
		return nil, sharedDomain.NewDomainError("review_owner_required", "say which owner this line belongs to")
	}
	if in.Outcome == domain.OutcomeOwnerPayout {
		return s.decidePayout(ctx, item, in, *owner, tenantID, actorID)
	}

	var recordID *sharedDomain.ID
	if !in.Outcome.RecordsNothing() {
		id, err := s.createRecord(ctx, item, in, owner, tenantID, actorID)
		if err != nil {
			return nil, err
		}
		recordID = &id
	}

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.release(ctx, txCtx, item, in, owner, recordID, tenantID, actorID)
	})
	if err != nil {
		if recordID != nil {
			return nil, fmt.Errorf("the %s record %s was created but the review hold was not released: %w", in.Outcome, recordID, err)
		}
		return nil, err
	}
	return item, nil
}

// release reverses the hold and closes the item, inside the caller's unit of work.
func (s *ReviewService) release(ctx, txCtx context.Context, item *domain.ReviewItem, in DecideInput, owner, recordID *sharedDomain.ID, tenantID, actorID sharedDomain.ID) error {
	releaseID, err := s.postTransfer(ctx, txCtx, item, domain.CategoryReviewRelease, "Review decided — "+item.Description, tenantID, actorID)
	if err != nil {
		return err
	}
	item.OwnerID = owner
	if err := item.Decide(in.Outcome, recordID, releaseID, in.Note, actorID); err != nil {
		return err
	}
	return s.repo.Update(txCtx, item)
}

// decidePayout records the line as a completed payout to the owner, dated as
// the line, and reverses the hold in the same unit of work. The payout then
// shows in the Payment Center's history, as imported payouts do.
func (s *ReviewService) decidePayout(ctx context.Context, item *domain.ReviewItem, in DecideInput, owner sharedDomain.ID, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error) {
	method := in.Method
	if method == "" {
		method = reviewPayoutMethod(item.Proposed)
	}
	if !domain.IsValidDisbursementMethod(string(method)) {
		return nil, sharedDomain.NewDomainError("invalid_disbursement_method", "payment method is not valid")
	}
	when := item.OccurredOn
	net := item.Amount
	var payoutTxID sharedDomain.ID
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		created, err := s.transactions.CreateTransactionCtx(txCtx, CreateTransactionRequest{
			TransactionType: "owner_disbursement",
			Category:        domain.CategoryOwnerPeriodPayout,
			Description:     item.Description,
			Amount:          item.Amount,
			NetAmount:       &net,
			ClientID:        owner,
			ClientName:      "owner",
			AgentID:         actorID,
			AgentName:       actorID.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "review",
			SourceType:      "review_item",
			SourceID:        &item.ID,
			TransactionDate: &when,
			EffectiveDate:   &when,
			IdempotencyKey:  fmt.Sprintf("review_payout:%s:%s", tenantID, item.ID),
			Metadata:        map[string]interface{}{"payment_method": string(method), "review_item_id": item.ID.String()},
		}, tenantID, actorID)
		if err != nil {
			return fmt.Errorf("failed to post the payout: %w", err)
		}
		if s.projector == nil {
			return fmt.Errorf("failed to project the payout: the ledger projector is not wired")
		}
		if err := s.projector.ProjectInlineCtx(txCtx, created); err != nil {
			return fmt.Errorf("failed to project the payout: %w", err)
		}
		payoutTxID = created.ID
		return s.release(ctx, txCtx, item, in, &owner, &payoutTxID, tenantID, actorID)
	})
	if err != nil {
		return nil, err
	}
	s.mirrorPayout(ctx, item, owner, method, payoutTxID, tenantID, actorID)
	return item, nil
}

// mirrorPayout shows the payout in the Payment Center. The ledger transaction
// is the record; a failed mirror is logged, as for imported payouts.
func (s *ReviewService) mirrorPayout(ctx context.Context, item *domain.ReviewItem, owner sharedDomain.ID, method domain.DisbursementMethod, txID sharedDomain.ID, tenantID, actorID sharedDomain.ID) {
	if s.payouts == nil {
		return
	}
	name := ""
	if s.ownerNames != nil {
		if names, err := s.ownerNames.OwnerNames(ctx, tenantID, []sharedDomain.ID{owner}); err == nil {
			name = names[owner]
		}
	}
	snapshot, _ := json.Marshal(map[string]string{"name": name})
	d, err := domain.NewImportedDisbursement(tenantID, actorID, domain.PayeeTypeOwner, owner, sharedDomain.JSONRaw(snapshot),
		item.Amount, method, item.OccurredOn)
	if err == nil {
		d.LedgerTransactionID = &txID
		d.SourceType = "review_item"
		d.SourceID = &item.ID
		d.Reference = item.SourceRef
		if err = s.payouts.Create(ctx, d); err == nil && s.payments != nil {
			err = s.payments.Create(ctx, d.FullPayment(actorID))
		}
	}
	if err != nil && s.logger != nil {
		s.logger.Warn("review payout mirror failed",
			sharedDomain.Field{Key: "review_item_id", Value: item.ID.String()},
			sharedDomain.Field{Key: "transaction_id", Value: txID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}

// reviewPayoutMethod maps the channel the import proposed to a payout method.
func reviewPayoutMethod(proposed sharedDomain.JSONMap) domain.DisbursementMethod {
	channel, _ := proposed["channel"].(string)
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "orange_money", "wave", "mtn_momo", "moov_money", "mobile_money":
		return domain.DisbursementMethodMobileMoney
	case "cash":
		return domain.DisbursementMethodCash
	case "check", "cheque":
		return domain.DisbursementMethodCheck
	case "bank_transfer":
		return domain.DisbursementMethodBankTransfer
	}
	return domain.DisbursementMethodOther
}

func (s *ReviewService) createRecord(ctx context.Context, item *domain.ReviewItem, in DecideInput, owner *sharedDomain.ID, tenantID, actorID sharedDomain.ID) (sharedDomain.ID, error) {
	if in.Outcome == domain.OutcomeOwnerAdvance {
		a, err := s.advances.RecordPaidAdvance(ctx, PaidAdvanceInput{
			OwnerID: *owner, PropertyID: item.PropertyID, Amount: item.Amount,
			Description: item.Description, PaidOn: item.OccurredOn, SourceRef: item.SourceRef,
		}, tenantID, actorID)
		if err != nil {
			return sharedDomain.ID{}, err
		}
		return a.ID, nil
	}

	category := in.Category
	if category == "" {
		category = domain.CategoryOther
	}
	req := CreateExpenseRequest{
		Category:     category,
		Description:  item.Description,
		Amount:       item.Amount,
		PropertyID:   item.PropertyID,
		IncurredDate: item.OccurredOn,
		SourceType:   domain.ExpenseSourceImport,
		Metadata:     sharedDomain.JSONMap{"review_item_id": item.ID.String()},
	}
	if item.SourceType == "manual" {
		req.SourceType = domain.ExpenseSourceManual
	}
	if in.Outcome == domain.OutcomeOwnerCost {
		req.BearerType = domain.ExpenseBearerOwner
		req.BearerID = owner
	} else {
		req.BearerType = domain.ExpenseBearerAgency
	}
	e, err := s.expenses.Create(ctx, req, tenantID, actorID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if _, err := s.expenses.Submit(ctx, e.ID, tenantID, actorID); err != nil {
		return e.ID, err
	}
	if _, err := s.expenses.Approve(ctx, e.ID, tenantID, actorID); err != nil {
		return e.ID, err
	}
	if _, err := s.expenses.MarkPaid(ctx, e.ID, MarkExpensePaidRequest{PaidAt: item.OccurredOn}, tenantID, actorID); err != nil {
		return e.ID, err
	}
	return e.ID, nil
}

// postTransfer posts a review hold or release, dated as the line, inline in
// the caller's unit of work.
func (s *ReviewService) postTransfer(ctx, txCtx context.Context, item *domain.ReviewItem, category domain.FinancialMovementCategory, description string, tenantID, actorID sharedDomain.ID) (*sharedDomain.ID, error) {
	when := item.OccurredOn
	req := CreateTransactionRequest{
		TransactionType: "review",
		Category:        category,
		Description:     description,
		Amount:          item.Amount,
		ClientID:        tenantID,
		ClientName:      "review",
		AgentID:         actorID,
		AgentName:       actorID.String(),
		PropertyID:      tenantID,
		PropertyTitle:   "review",
		SourceType:      "review_item",
		SourceID:        &item.ID,
		TransactionDate: &when,
		IdempotencyKey:  fmt.Sprintf("%s:%s:%s", category, tenantID, item.ID),
		Metadata:        map[string]interface{}{"review_reason": string(item.Reason)},
	}
	if item.PropertyID != nil {
		req.PropertyID = *item.PropertyID
	}
	created, err := s.transactions.CreateTransactionCtx(txCtx, req, tenantID, actorID)
	if err != nil {
		return nil, fmt.Errorf("failed to post %s: %w", category, err)
	}
	if s.projector == nil {
		return nil, fmt.Errorf("failed to project %s: the ledger projector is not wired", category)
	}
	if err := s.projector.ProjectInlineCtx(txCtx, created); err != nil {
		return nil, fmt.Errorf("failed to project %s: %w", category, err)
	}
	id := created.ID
	return &id, nil
}
