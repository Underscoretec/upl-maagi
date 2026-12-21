package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ExpenseServiceInterface defines the mockable surface for the ExpenseService.
// Handlers and integration tests depend on this interface; they must not import
// the concrete struct.
type ExpenseServiceInterface interface {
	Create(ctx context.Context, req CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Update(ctx context.Context, id sharedDomain.ID, req UpdateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Delete(ctx context.Context, id, tenantID, actorID sharedDomain.ID) error
	Submit(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Reject(ctx context.Context, id sharedDomain.ID, req RejectExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	MarkPaid(ctx context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	Void(ctx context.Context, id sharedDomain.ID, req VoidExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	AttachReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	RemoveReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error)
	// GetStatistics accepts optional date-range parameters (Phase 11).
	// Passing zero-value times causes the implementation to default to the last 12 months.
	GetStatistics(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*ExpenseStatistics, error)
}

// ExpenseStatistics holds a summary of expense data for a given tenant.
// Fields added in Phase 11 are marked accordingly; all pre-existing fields remain.
type ExpenseStatistics struct {
	// Existing (Phase 1)
	TotalCount    int64                          `json:"total_count"`
	CountByStatus map[domain.ExpenseStatus]int64 `json:"count_by_status"`

	// Phase 11 — new fields (additive, non-breaking)
	TotalAmountByCategory map[domain.ExpenseCategory]sharedDomain.Money   `json:"total_amount_by_category"`
	TotalAmountByStatus   map[domain.ExpenseStatus]sharedDomain.Money     `json:"total_amount_by_status"`
	TotalAmountByBearer   map[domain.ExpenseBearerType]sharedDomain.Money `json:"total_amount_by_bearer"`
	MonthlyTrend          []domain.ExpenseMonthlyPoint                    `json:"monthly_trend"`
	TopVendorsByAmount    []domain.VendorAmountEntry                      `json:"top_vendors_by_amount"`
	PendingApprovalCount  int64                                           `json:"pending_approval_count"`
	PendingApprovalAmount sharedDomain.Money                              `json:"pending_approval_amount"`
}

// CreateExpenseRequest carries all data needed to create a new expense.
type CreateExpenseRequest struct {
	Category     domain.ExpenseCategory
	Subcategory  string
	Description  string
	Reference    string
	Amount       sharedDomain.Money
	TaxAmount    *sharedDomain.Money
	BearerType   domain.ExpenseBearerType
	BearerID     *sharedDomain.ID
	PropertyID   *sharedDomain.ID
	UnitID       *sharedDomain.ID
	LeaseID      *sharedDomain.ID
	VendorID     *sharedDomain.ID
	IncurredDate time.Time
	DueDate      *time.Time
	Metadata     sharedDomain.JSONMap
	// SourceType and SourceID allow callers (e.g. the WorkOrderCompletedExpenseHandler)
	// to override the default ExpenseSourceManual value. When SourceType is zero, the
	// Create method falls back to ExpenseSourceManual to preserve backward compatibility.
	SourceType domain.ExpenseSourceType
	SourceID   *sharedDomain.ID
	// Line carries the statement-line attributes. Zero values take defaults from
	// the bearer; a vendor without a recipient makes the vendor the recipient.
	Line domain.LineAttributes
}

// UpdateExpenseRequest carries the fields that may be updated on a draft expense.
// Nil pointer fields are treated as "no change".
type UpdateExpenseRequest struct {
	Description *string
	Reference   *string
	Amount      *sharedDomain.Money
	TaxAmount   *sharedDomain.Money
	DueDate     *time.Time
	Subcategory *string
	Metadata    sharedDomain.JSONMap
	// Line, when set, replaces the statement-line attributes.
	Line *domain.LineAttributes
}

// RejectExpenseRequest carries the mandatory rejection reason.
type RejectExpenseRequest struct {
	Reason string
}

// MarkExpensePaidRequest carries the date on which payment was made and,
// optionally, how it was paid. Empty channel fields keep what the expense has.
type MarkExpensePaidRequest struct {
	PaidAt           time.Time
	Channel          string
	ChannelDetail    string
	PaymentReference string
}

// ExpenseChannelValidator reports whether code is a payment method the tenant
// has turned on. Wired from the payment-method catalog at bootstrap.
type ExpenseChannelValidator func(ctx context.Context, tenantID sharedDomain.ID, code string) bool

// VoidExpenseRequest carries the mandatory void reason.
type VoidExpenseRequest struct {
	Reason string
}

// LedgerServiceForExpenses is a narrow interface over LedgerService covering
// only the three expense-lifecycle posting methods. Using an interface rather
// than the concrete *LedgerService keeps the dependency mockable in unit tests
// and avoids a fat import of the full ledger service surface.
type LedgerServiceForExpenses interface {
	PostExpenseAccrual(ctx context.Context, req PostExpenseAccrualRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error)
	PostExpensePayment(ctx context.Context, req PostExpensePaymentRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error)
	PostExpenseVoid(ctx context.Context, req PostExpenseVoidRequest, tenantID, postedBy sharedDomain.ID) (*ExpenseLedgerResult, error)
}

// ExpenseService implements the core lifecycle operations for the Expense aggregate.
type ExpenseService struct {
	expenseRepo       domain.ExpenseRepository
	vendorRepo        domain.VendorRepository
	vendorAccountRepo domain.VendorAccountRepository // nil-safe; used in Phase 2
	ledgerService     LedgerServiceForExpenses       // Phase 2: ledger posting on state transitions
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	// propertyOwner resolves a property's owner_id (pgx, driver-free) for
	// owner-bearer bearer resolution in Approve — replaces the raw
	// s.db.Raw("SELECT owner_id FROM ...") lookup. Reuses the propertyOwnerResolver
	// port defined in payment_service.go; satisfied by *repositories.PropertyOwnerReader.
	propertyOwner propertyOwnerResolver
	outboxStore   outbox.Writer
	// channelValidator checks expense channels against the tenant's payment
	// methods. Unset, any expense carrying a channel is refused rather than
	// stored unchecked.
	channelValidator ExpenseChannelValidator
	// costAdvances records the advance behind an owner cost funded by the
	// agency (funded_by = agency_advance) when the expense is approved.
	costAdvances costAdvanceRecorder
	// openPayments finds bills a vendor disbursement is paying; such a bill can't be marked paid
	// or voided by hand. Nil-safe.
	openPayments billOpenPaymentReader
}

// billOpenPaymentReader finds the disbursement under way that pays each bill. Implemented by
// *repositories.DisbursementBillRepository.
type billOpenPaymentReader interface {
	OpenPayments(ctx context.Context, tenantID sharedDomain.ID, expenseIDs []sharedDomain.ID) (map[string]OpenBillPayment, error)
}

// WithOpenBillPayments stops a bill being paid or voided by hand while a vendor disbursement pays it.
func (s *ExpenseService) WithOpenBillPayments(r billOpenPaymentReader) *ExpenseService {
	s.openPayments = r
	return s
}

// refuseIfBeingPaid refuses a change to a bill a vendor disbursement is paying.
func (s *ExpenseService) refuseIfBeingPaid(ctx context.Context, tenantID, id sharedDomain.ID) error {
	if s.openPayments == nil {
		return nil
	}
	open, err := s.openPayments.OpenPayments(ctx, tenantID, []sharedDomain.ID{id})
	if err != nil {
		return err
	}
	if _, ok := open[id.String()]; ok {
		return sharedDomain.NewDomainError("expense_payment_in_progress", "a payment of this bill is under way")
	}
	return nil
}

type costAdvanceRecorder interface {
	RecordCostAdvance(ctx context.Context, in CostAdvanceInput, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
}

// SetCostAdvanceRecorder wires the advance register for agency-funded owner costs.
func (s *ExpenseService) SetCostAdvanceRecorder(r costAdvanceRecorder) { s.costAdvances = r }

// SetChannelValidator wires the payment-method check for expense channels.
func (s *ExpenseService) SetChannelValidator(v ExpenseChannelValidator) { s.channelValidator = v }

func (s *ExpenseService) checkChannel(ctx context.Context, tenantID sharedDomain.ID, code string) error {
	if code == "" {
		return nil
	}
	if s.channelValidator == nil {
		return sharedDomain.NewDomainError("channel_validation_unavailable", "payment channels cannot be checked right now")
	}
	if !s.channelValidator(ctx, tenantID, code) {
		return sharedDomain.NewDomainError("invalid_channel", "payment channel is not one of the agency's payment methods")
	}
	return nil
}

// NewExpenseService constructs an ExpenseService with all required dependencies.
// ledgerSvc may be nil only in Phase 1 tests that pre-date Phase 2; production
// callers must always pass the real LedgerService.
func NewExpenseService(
	expenseRepo domain.ExpenseRepository,
	vendorRepo domain.VendorRepository,
	vendorAccountRepo domain.VendorAccountRepository,
	ledgerSvc LedgerServiceForExpenses,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	propertyOwner propertyOwnerResolver,
	outboxStore outbox.Writer,
) *ExpenseService {
	return &ExpenseService{
		expenseRepo:       expenseRepo,
		vendorRepo:        vendorRepo,
		vendorAccountRepo: vendorAccountRepo,
		ledgerService:     ledgerSvc,
		eventBus:          eventBus,
		logger:            logger,
		propertyOwner:     propertyOwner,
		outboxStore:       outboxStore,
	}
}

// Create constructs a new expense aggregate and persists it within a transaction,
// publishing the ExpenseCreatedEvent to the outbox atomically.
func (s *ExpenseService) Create(ctx context.Context, req CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Creating expense",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "actor_id", Value: actorID},
		sharedDomain.Field{Key: "category", Value: string(req.Category)},
	)

	// Validate required fields before hitting the domain constructor so we
	// produce service-level errors early.
	if req.Description == "" {
		return nil, sharedDomain.NewDomainError("invalid_description", "description is required")
	}
	if !req.Amount.IsPositive() {
		return nil, sharedDomain.NewDomainError("invalid_amount", "amount must be positive")
	}
	if req.IncurredDate.After(time.Now().UTC().Add(25 * time.Hour)) {
		return nil, sharedDomain.NewDomainError("invalid_incurred_date", "incurred date cannot be more than a day in the future")
	}

	// Vendor lookup: if provided, verify the vendor exists within this tenant.
	var vendorName string
	if req.VendorID != nil {
		vendor, err := s.vendorRepo.GetByID(ctx, *req.VendorID, tenantID)
		if err != nil {
			return nil, sharedDomain.NewDomainError("vendor_not_found", "vendor not found or does not belong to this tenant")
		}
		vendorName = vendor.DisplayName
	}

	// Compute TotalAmount.
	totalAmount := req.Amount
	if req.TaxAmount != nil {
		sum, err := req.Amount.Add(*req.TaxAmount)
		if err != nil {
			return nil, fmt.Errorf("failed to compute total amount: %w", err)
		}
		totalAmount = sum
	}

	// Resolve sourceType: callers may supply a non-zero SourceType (e.g. work_order);
	// fall back to manual for backwards-compatible UI-created expenses.
	sourceType := req.SourceType
	if !sourceType.IsValid() {
		sourceType = domain.ExpenseSourceManual
	}

	// Construct the aggregate. NewExpense already validates category, bearerType, and sourceType.
	expense, err := domain.NewExpense(
		tenantID,
		actorID,
		req.Category,
		req.Description,
		req.Amount,
		req.BearerType,
		sourceType,
		req.IncurredDate,
	)
	if err != nil {
		return nil, err
	}

	// Apply optional fields.
	expense.Subcategory = req.Subcategory
	expense.Reference = req.Reference
	expense.TaxAmount = req.TaxAmount
	expense.TotalAmount = totalAmount
	expense.BearerID = req.BearerID
	expense.PropertyID = req.PropertyID
	expense.UnitID = req.UnitID
	expense.LeaseID = req.LeaseID
	expense.VendorID = req.VendorID
	expense.VendorName = vendorName
	expense.DueDate = req.DueDate
	expense.SourceID = req.SourceID
	if req.Metadata != nil {
		expense.Metadata = req.Metadata
	}

	line := req.Line
	if line.RecipientType == "" && line.RecipientName == "" && req.VendorID != nil {
		line.RecipientType, line.RecipientName = domain.RecipientVendor, vendorName
	}
	if err := expense.SetLineAttributes(line); err != nil {
		return nil, err
	}
	if err := s.checkChannel(ctx, tenantID, expense.Channel); err != nil {
		return nil, err
	}

	// Persist the expense and its domain events atomically (ONE pgx
	// transaction inside ExpenseRepository.Create — Phase B, Bundle 3: Create
	// has no ledger dependency, so the old GORM RunInTransaction +
	// outboxStore.SaveEvent flow is fully retired for this op).
	if err := s.expenseRepo.Create(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist expense: %w", err)
	}

	return expense, nil
}

// Update applies field-level updates to a draft expense.
// Returns expense_not_editable if the expense is not in draft status.
func (s *ExpenseService) Update(ctx context.Context, id sharedDomain.ID, req UpdateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Updating expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if !expense.CanBeEdited() {
		return nil, sharedDomain.NewDomainError("expense_not_editable", "only draft expenses can be edited")
	}

	if req.Description != nil {
		expense.Description = *req.Description
	}
	if req.Reference != nil {
		expense.Reference = *req.Reference
	}
	if req.Subcategory != nil {
		expense.Subcategory = *req.Subcategory
	}
	if req.Amount != nil {
		expense.Amount = *req.Amount
	}
	if req.TaxAmount != nil {
		expense.TaxAmount = req.TaxAmount
	}
	if req.DueDate != nil {
		expense.DueDate = req.DueDate
	}
	if req.Metadata != nil {
		expense.Metadata = req.Metadata
	}
	if req.Line != nil {
		if err := expense.SetLineAttributes(*req.Line); err != nil {
			return nil, err
		}
		if err := s.checkChannel(ctx, tenantID, expense.Channel); err != nil {
			return nil, err
		}
	}

	// Recompute total if amount or tax changed.
	if req.Amount != nil || req.TaxAmount != nil {
		if expense.TaxAmount != nil {
			sum, err := expense.Amount.Add(*expense.TaxAmount)
			if err != nil {
				return nil, fmt.Errorf("failed to recompute total amount: %w", err)
			}
			expense.TotalAmount = sum
		} else {
			expense.TotalAmount = expense.Amount
		}
	}

	expense.IncrementVersion()

	// The generic field-level edit never calls AddEvent on the aggregate, so
	// there is nothing to save to the outbox for this op.
	if err := s.expenseRepo.Update(ctx, expense, nil); err != nil {
		return nil, fmt.Errorf("failed to update expense: %w", err)
	}

	return expense, nil
}

// Delete removes a draft expense. Returns expense_not_deletable for non-draft expenses.
func (s *ExpenseService) Delete(ctx context.Context, id, tenantID, actorID sharedDomain.ID) error {
	s.logger.Info("Deleting expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if !expense.CanBeDeleted() {
		return sharedDomain.NewDomainError("expense_not_deletable", "only draft expenses can be deleted")
	}

	return s.expenseRepo.Delete(ctx, id, tenantID)
}

// Submit transitions the expense from draft to pending_approval.
func (s *ExpenseService) Submit(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Submitting expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := expense.Submit(); err != nil {
		return nil, err
	}

	// No ledger dependency for Submit — ONE pgx transaction persists the row
	// and its domain event atomically (Phase B, Bundle 3).
	if err := s.expenseRepo.Update(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist submitted expense: %w", err)
	}

	return expense, nil
}

// Approve transitions the expense from pending_approval to approved and persists it.
// If a LedgerService is wired, the accrual ledger transaction is posted atomically
// inside the same database transaction as the state-change persist. If the ledger
// call fails the entire transaction rolls back and the expense remains in
// pending_approval state.
func (s *ExpenseService) Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Approving expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "approver_id", Value: actorID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := expense.Approve(actorID); err != nil {
		return nil, err
	}

	// Resolve BearerID for owner-bearer expenses: if BearerID is nil but PropertyID is set,
	// look up the owner from the property record (pgx resolver; a not-found/empty
	// or error result is treated as "skip", matching the prior raw-SQL behavior).
	if expense.BearerType == domain.ExpenseBearerOwner && expense.BearerID == nil && expense.PropertyID != nil {
		if resolved, lookupErr := s.propertyOwner.OwnerIDForProperty(ctx, *expense.PropertyID, tenantID); lookupErr == nil && !resolved.IsEmpty() {
			ownerID := resolved
			expense.BearerID = &ownerID
		}
	}

	// LedgerService.PostExpenseAccrual manages its own tenant-scoped pgx tx, and
	// ExpenseRepository.Update persists the expense row (+ its outbox events) in a
	// SEPARATE tenant-scoped pgx tx (see expense_sqlc_writer.go's header comment) —
	// so there is no shared unit-of-work to open here. Ordering preserves the prior
	// guarantee: post the accrual first (a failure returns before the row is
	// persisted, leaving it in pending_approval with no orphaned accrual), then
	// persist the approved expense as the LAST step.
	if s.ledgerService != nil {
		accrualReq := PostExpenseAccrualRequest{
			ExpenseID:   expense.ID,
			BearerType:  expense.BearerType,
			BearerID:    expense.BearerID,
			VendorID:    expense.VendorID,
			PropertyID:  expense.PropertyID,
			Amount:      expense.TotalAmount,
			Category:    string(expense.Category),
			Description: expense.Description,
			OccurredAt:  expense.IncurredDate,
		}
		result, err := s.ledgerService.PostExpenseAccrual(ctx, accrualReq, tenantID, actorID)
		if err != nil {
			return nil, fmt.Errorf("failed to post expense accrual: %w", err)
		}
		expense.AccrualTransactionID = &result.TransactionID
	}

	if err := s.expenseRepo.Update(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist approved expense: %w", err)
	}

	s.recordCostAdvance(ctx, expense, tenantID, actorID)
	return expense, nil
}

// recordCostAdvance records the advance behind an approved owner cost the
// agency funded, so the amount is recovered like any other advance. The
// expense is already approved and posted, so a failure here is logged as an
// error for follow-up rather than undoing the approval.
func (s *ExpenseService) recordCostAdvance(ctx context.Context, e *domain.Expense, tenantID, actorID sharedDomain.ID) {
	if e.FundedBy != domain.FundedByAgencyAdvance || e.BearerID == nil || e.AccrualTransactionID == nil {
		return
	}
	if s.costAdvances == nil {
		s.logger.Error("Agency-funded owner cost approved but the advance register is not wired",
			sharedDomain.Field{Key: "expense_id", Value: e.ID})
		return
	}
	_, err := s.costAdvances.RecordCostAdvance(ctx, CostAdvanceInput{
		OwnerID: *e.BearerID, PropertyID: e.PropertyID, Amount: e.TotalAmount,
		ExpenseID: e.ID, Description: e.Description, CostTransactionID: *e.AccrualTransactionID,
	}, tenantID, actorID)
	if err != nil {
		s.logger.Error("Failed to record the advance for an agency-funded owner cost",
			sharedDomain.Field{Key: "expense_id", Value: e.ID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}

// Reject transitions the expense from pending_approval to rejected.
// RejectExpenseRequest.Reason must be at least 5 characters.
func (s *ExpenseService) Reject(ctx context.Context, id sharedDomain.ID, req RejectExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Rejecting expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "rejecter_id", Value: actorID},
	)

	if len(req.Reason) < 5 {
		return nil, sharedDomain.NewDomainError("invalid_rejection_reason", "rejection reason must be at least 5 characters")
	}

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := expense.Reject(actorID, req.Reason); err != nil {
		return nil, err
	}

	// No ledger dependency for Reject — ONE pgx transaction persists the row
	// and its domain event atomically (Phase B, Bundle 3).
	if err := s.expenseRepo.Update(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist rejected expense: %w", err)
	}

	return expense, nil
}

// MarkPaid transitions the expense from approved to paid.
// If a LedgerService is wired, the payment ledger transaction is posted atomically
// inside the same database transaction. A missing AccrualTransactionID (which
// should never occur for a properly-approved expense) is rejected before the
// ledger is called so we don't produce an orphaned payment entry.
func (s *ExpenseService) MarkPaid(ctx context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	if err := s.refuseIfBeingPaid(ctx, tenantID, id); err != nil {
		return nil, err
	}
	return s.markPaid(ctx, id, req, tenantID, actorID)
}

// PayFromDisbursement marks a bill paid when the vendor disbursement that pays it is sent, and posts
// its payment in the caller's transaction. The disbursement's method is kept as the bill's channel
// when it is one of the agency's payment methods. Returns the payment's ledger transaction.
func (s *ExpenseService) PayFromDisbursement(ctx context.Context, id sharedDomain.ID, req BillPaymentByDisbursement, tenantID, actorID sharedDomain.ID) (*sharedDomain.ID, error) {
	in := MarkExpensePaidRequest{PaidAt: req.PaidAt, PaymentReference: req.Reference}
	if req.Channel != "" && s.channelValidator != nil && s.channelValidator(ctx, tenantID, req.Channel) {
		in.Channel = req.Channel
	}
	expense, err := s.markPaid(ctx, id, in, tenantID, actorID)
	if err != nil {
		return nil, err
	}
	return expense.PaymentTransactionID, nil
}

func (s *ExpenseService) markPaid(ctx context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Marking expense as paid",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	if req.PaidAt.IsZero() {
		return nil, sharedDomain.NewDomainError("invalid_paid_at", "paid_at date is required")
	}

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Guard: refuse to post a payment without a prior accrual transaction.
	// This should never trigger for expenses that went through the Approve path
	// with ledger wiring, but we check defensively to avoid creating orphaned
	// payment entries in the ledger.
	if s.ledgerService != nil && expense.AccrualTransactionID == nil {
		return nil, sharedDomain.NewDomainError(
			"expense_missing_accrual",
			"Cannot mark paid without a prior accrual transaction — approve the expense first",
		)
	}

	if req.Channel != "" || req.ChannelDetail != "" || req.PaymentReference != "" {
		line := expense.LineAttributes()
		if req.Channel != "" {
			line.Channel = req.Channel
		}
		if req.ChannelDetail != "" {
			line.ChannelDetail = req.ChannelDetail
		}
		if req.PaymentReference != "" {
			line.PaymentReference = req.PaymentReference
		}
		if err := expense.SetLineAttributes(line); err != nil {
			return nil, err
		}
		if err := s.checkChannel(ctx, tenantID, expense.Channel); err != nil {
			return nil, err
		}
	}

	if err := expense.MarkPaid(req.PaidAt); err != nil {
		return nil, err
	}

	// Same pattern as Approve: the payment ledger call manages its own pgx tx and
	// ExpenseRepository.Update persists the expense row in its own; post the
	// payment first, then persist the paid expense as the LAST step.
	if s.ledgerService != nil {
		paymentReq := PostExpensePaymentRequest{
			ExpenseID:            expense.ID,
			AccrualTransactionID: *expense.AccrualTransactionID,
			BearerType:           expense.BearerType,
			VendorID:             expense.VendorID,
			Amount:               expense.TotalAmount,
			Description:          "Payment for " + expense.Description,
			OccurredAt:           req.PaidAt,
		}
		result, err := s.ledgerService.PostExpensePayment(ctx, paymentReq, tenantID, actorID)
		if err != nil {
			return nil, fmt.Errorf("failed to post expense payment: %w", err)
		}
		expense.PaymentTransactionID = &result.TransactionID
	}

	if err := s.expenseRepo.Update(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist paid expense: %w", err)
	}

	return expense, nil
}

// Void transitions the expense from approved or paid to voided.
// VoidExpenseRequest.Reason must be at least 5 characters.
//
// Ledger reversal strategy:
//   - If AccrualTransactionID is non-nil, PostExpenseVoid is called to post
//     mirror (negated) entries for the original accrual and, if present, the
//     payment. This nets the economic effect of the expense to zero.
//   - If AccrualTransactionID is nil the expense was never approved through the
//     Phase 2 ledger path (e.g. a legacy pre-Phase-2 expense), so there are no
//     ledger entries to reverse. We void the expense record only.
func (s *ExpenseService) Void(ctx context.Context, id sharedDomain.ID, req VoidExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Voiding expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	if len(req.Reason) < 5 {
		return nil, sharedDomain.NewDomainError("invalid_void_reason", "void reason must be at least 5 characters")
	}

	if err := s.refuseIfBeingPaid(ctx, tenantID, id); err != nil {
		return nil, err
	}

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := expense.Void(req.Reason); err != nil {
		return nil, err
	}

	// Same pattern as Approve/MarkPaid: the void (reversal) ledger call, when
	// applicable, manages its own pgx tx and ExpenseRepository.Update persists the
	// expense row in its own; post the reversal first, then persist the voided
	// expense as the LAST step.
	//
	// Post the void (reversal) ledger transaction only when the expense was
	// previously accrued via the ledger path. If AccrualTransactionID is nil, the
	// expense has no ledger footprint — skip the ledger call entirely (legacy /
	// pre-Phase-2 void path).
	if s.ledgerService != nil && expense.AccrualTransactionID != nil {
		voidReq := PostExpenseVoidRequest{
			ExpenseID:            expense.ID,
			AccrualTransactionID: *expense.AccrualTransactionID,
			PaymentTransactionID: expense.PaymentTransactionID, // nil if never paid
			Reason:               req.Reason,
			OccurredAt:           time.Now().UTC(),
		}
		result, err := s.ledgerService.PostExpenseVoid(ctx, voidReq, tenantID, actorID)
		if err != nil {
			return nil, fmt.Errorf("failed to post expense void: %w", err)
		}
		expense.VoidTransactionID = &result.TransactionID
	}

	if err := s.expenseRepo.Update(ctx, expense, expense.GetEvents()); err != nil {
		return nil, fmt.Errorf("failed to persist voided expense: %w", err)
	}

	return expense, nil
}

// AttachReceipt appends a file ID to the expense's receipt list and persists.
func (s *ExpenseService) AttachReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Attaching receipt to expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "file_id", Value: fileID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	expense.AttachReceipt(fileID)

	// AttachReceipt never calls AddEvent — nothing to save to the outbox.
	if err := s.expenseRepo.Update(ctx, expense, nil); err != nil {
		return nil, fmt.Errorf("failed to persist expense after attaching receipt: %w", err)
	}

	return expense, nil
}

// RemoveReceipt removes a file ID from the expense's receipt list and persists.
func (s *ExpenseService) RemoveReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	s.logger.Info("Removing receipt from expense",
		sharedDomain.Field{Key: "expense_id", Value: id},
		sharedDomain.Field{Key: "file_id", Value: fileID},
	)

	expense, err := s.expenseRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := expense.RemoveReceipt(fileID); err != nil {
		return nil, err
	}

	// RemoveReceipt never calls AddEvent — nothing to save to the outbox.
	if err := s.expenseRepo.Update(ctx, expense, nil); err != nil {
		return nil, fmt.Errorf("failed to persist expense after removing receipt: %w", err)
	}

	return expense, nil
}

// GetByID retrieves a single expense by ID within the tenant.
func (s *ExpenseService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	return s.expenseRepo.GetByID(ctx, id, tenantID)
}

// List returns a filtered, paginated list of expenses for the tenant.
func (s *ExpenseService) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	return s.expenseRepo.List(ctx, tenantID, filter, page, limit)
}

// GetStatistics returns aggregate statistics for the tenant's expenses.
// Phase 11: `from` and `to` define the reporting window for amount-based aggregations.
// Passing zero-value times defaults to the last 12 months.
func (s *ExpenseService) GetStatistics(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*ExpenseStatistics, error) {
	// Default window: last 12 months
	now := time.Now().UTC()
	if to.IsZero() {
		to = now
	}
	if from.IsZero() {
		from = now.AddDate(-1, 0, 0)
	}

	currency := "XOF"

	// --- Existing ---
	countByStatus, err := s.expenseRepo.CountByStatus(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count expenses by status: %w", err)
	}
	var totalCount int64
	for _, count := range countByStatus {
		totalCount += count
	}

	// --- Phase 11 aggregations ---
	rawByCategory, err := s.expenseRepo.TotalByCategory(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to total expenses by category: %w", err)
	}
	byCategory := make(map[domain.ExpenseCategory]sharedDomain.Money, len(rawByCategory))
	for cat, amt := range rawByCategory {
		byCategory[cat] = sharedDomain.NewMoneyFromMinorUnits(amt, currency)
	}

	rawByStatus, err := s.expenseRepo.TotalByStatus(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to total expenses by status: %w", err)
	}
	byStatus := make(map[domain.ExpenseStatus]sharedDomain.Money, len(rawByStatus))
	for st, amt := range rawByStatus {
		byStatus[st] = sharedDomain.NewMoneyFromMinorUnits(amt, currency)
	}

	rawByBearer, err := s.expenseRepo.TotalByBearer(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to total expenses by bearer: %w", err)
	}
	byBearer := make(map[domain.ExpenseBearerType]sharedDomain.Money, len(rawByBearer))
	for bt, amt := range rawByBearer {
		byBearer[bt] = sharedDomain.NewMoneyFromMinorUnits(amt, currency)
	}

	trend, err := s.expenseRepo.MonthlyTrend(ctx, tenantID, 12)
	if err != nil {
		return nil, fmt.Errorf("failed to compute expense monthly trend: %w", err)
	}

	topVendors, err := s.expenseRepo.TopVendors(ctx, tenantID, 10, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to compute top vendors: %w", err)
	}

	pendingCount, pendingTotal, err := s.expenseRepo.PendingApprovalTotal(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending approval total: %w", err)
	}

	return &ExpenseStatistics{
		TotalCount:            totalCount,
		CountByStatus:         countByStatus,
		TotalAmountByCategory: byCategory,
		TotalAmountByStatus:   byStatus,
		TotalAmountByBearer:   byBearer,
		MonthlyTrend:          trend,
		TopVendorsByAmount:    topVendors,
		PendingApprovalCount:  pendingCount,
		PendingApprovalAmount: sharedDomain.NewMoneyFromMinorUnits(pendingTotal, currency),
	}, nil
}
