package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// ReviewService runs the review bucket: lines that were paid but can't be
// placed with confidence. Holding a line records the cash leaving trust into
// the under_review bucket, charged to no one. Deciding it creates the real
// record through its normal path (an owner cost, an agency cost, or an
// advance), dated as the original line, then reverses the hold.
type ReviewService struct {
	repo         domain.ReviewItemRepository
	tx           persistence.TxManager
	transactions AdvanceTransactionCreator
	projector    disbursementLedgerProjector
	expenses     reviewExpenseCreator
	advances     reviewAdvanceRecorder
	logger       sharedDomain.Logger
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

// Move records that a line belongs to another owner; it stays in review.
func (s *ReviewService) Move(ctx context.Context, id, ownerID sharedDomain.ID, note string, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error) {
	item, err := s.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := item.MoveTo(ownerID, actorID, note); err != nil {
		return nil, err
	}
	return item, s.repo.Update(ctx, item)
}

// Ask marks a line as waiting on the agency or the owner.
func (s *ReviewService) Ask(ctx context.Context, id sharedDomain.ID, question string, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error) {
	item, err := s.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := item.Ask(question, actorID); err != nil {
		return nil, err
	}
	return item, s.repo.Update(ctx, item)
}

// DecideInput is a reviewer's decision.
type DecideInput struct {
	Outcome  domain.ReviewOutcome
	OwnerID  *sharedDomain.ID // overrides the suspected owner
	Category domain.ExpenseCategory
	Note     string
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
		return nil, sharedDomain.NewDomainError("invalid_review_outcome", "outcome must be owner_cost, agency_cost or owner_advance")
	}
	owner := item.OwnerID
	if in.OwnerID != nil {
		owner = in.OwnerID
	}
	if in.Outcome != domain.OutcomeAgencyCost && owner == nil {
		return nil, sharedDomain.NewDomainError("review_owner_required", "say which owner this line belongs to")
	}

	recordID, err := s.createRecord(ctx, item, in, owner, tenantID, actorID)
	if err != nil {
		return nil, err
	}

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		releaseID, err := s.postTransfer(ctx, txCtx, item, domain.CategoryReviewRelease, "Review decided — "+item.Description, tenantID, actorID)
		if err != nil {
			return err
		}
		item.OwnerID = owner
		if err := item.Decide(in.Outcome, recordID, releaseID, in.Note, actorID); err != nil {
			return err
		}
		return s.repo.Update(txCtx, item)
	})
	if err != nil {
		return nil, fmt.Errorf("the %s record %s was created but the review hold was not released: %w", in.Outcome, recordID, err)
	}
	return item, nil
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
