package services

// DisbursementBatchService prepares Payment Center batches with a funding plan
// (docs/proposals/agency/payments/owner-funds-before-payout.md §3.5–§3.7).
//
// Each row pays one owner. The part covered by the owner's available funds becomes a draft
// disbursement, created with the locked funds check (EnforceAvailable), so two people preparing
// payments at once cannot use the same money. Any part above that becomes an owner advance
// request, which the agency owner approves through the existing advance flow. Owners who owe the
// agency are left out. The batch's progress is read from those disbursements and advances, so it
// always agrees with the Payables tab and the Owner Advances screen.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// Batch statuses, worked out from the rows' disbursements and advances.
const (
	DisbursementBatchAwaitingApproval = "awaiting_approval" // an advance waits for the agency owner
	DisbursementBatchReady            = "ready"             // prepared; disbursements follow their steps in Payables
	DisbursementBatchSending          = "sending"           // some disbursements have left
	DisbursementBatchCompleted        = "completed"         // every prepared row is paid
	DisbursementBatchFailed           = "failed"            // no row could be prepared
	DisbursementBatchCancelled        = "cancelled"         // every prepared row was stopped before paying
)

// Row states.
const (
	DisbursementBatchRowPrepared = "prepared"
	DisbursementBatchRowFailed   = "failed"
)

const maxDisbursementBatchRows = 200

var disbursementBatchMethods = map[string]bool{
	string(domain.DisbursementMethodBankTransfer): true,
	string(domain.DisbursementMethodMobileMoney):  true,
	string(domain.DisbursementMethodCash):         true,
	string(domain.DisbursementMethodCheck):        true,
}

// ErrDisbursementBatchNotFound is returned when the batch does not exist for the tenant.
var ErrDisbursementBatchNotFound = errors.New("disbursement batch not found")

// DisbursementBatchRowInput is one owner to pay: the total amount (minor units), the part of it
// the person preparing the batch agreed to pay as an agency advance, and the method.
type DisbursementBatchRowInput struct {
	OwnerID sharedDomain.ID
	Amount  int64
	Advance int64
	Method  string
}

// CreateDisbursementBatchRequest is the funding plan sent by the Payment Center.
type CreateDisbursementBatchRequest struct {
	Rows  []DisbursementBatchRowInput
	Notes string
}

// DisbursementBatchRow is one owner in a batch with its funding plan and where it stands.
type DisbursementBatchRow struct {
	ID                 string  `json:"id"`
	OwnerID            string  `json:"owner_id"`
	OwnerName          string  `json:"owner_name"`
	OwnerSalutation    string  `json:"owner_salutation,omitempty"`
	Currency           string  `json:"currency"`
	Amount             int64   `json:"amount"`
	FromFunds          int64   `json:"from_funds"`
	Advance            int64   `json:"advance"`
	Method             string  `json:"method"`
	State              string  `json:"state"`
	ErrorCode          string  `json:"error_code,omitempty"`
	DisbursementID     *string `json:"disbursement_id"`
	DisbursementStatus string  `json:"disbursement_status,omitempty"`
	AdvanceID          *string `json:"advance_id"`
	AdvanceStatus      string  `json:"advance_status,omitempty"`
	// DestinationLabel names the account the payment goes to (no account numbers).
	DestinationLabel string `json:"destination_label,omitempty"`
}

// DisbursementBatch is a batch with its totals and status; Rows is filled on the detail read.
type DisbursementBatch struct {
	ID                   string                 `json:"id"`
	Reference            string                 `json:"reference"`
	Notes                string                 `json:"notes"`
	CreatedAt            time.Time              `json:"created_at"`
	CreatedByName        string                 `json:"created_by_name"`
	Status               string                 `json:"status"`
	HasIssues            bool                   `json:"has_issues"`
	Currency             string                 `json:"currency"`
	Total                int64                  `json:"total"`
	FromFundsTotal       int64                  `json:"from_funds_total"`
	AdvanceTotal         int64                  `json:"advance_total"`
	RowsTotal            int                    `json:"rows_total"`
	RowsFailed           int                    `json:"rows_failed"`
	RowsAwaitingApproval int                    `json:"rows_awaiting_approval"`
	RowsAdvanceRejected  int                    `json:"rows_advance_rejected"`
	RowsPaid             int                    `json:"rows_paid"`
	RowsStopped          int                    `json:"rows_stopped"`
	Rows                 []DisbursementBatchRow `json:"rows,omitempty"`
}

// DisbursementBatchRaw is a batch as read from the store, before its status is worked out.
type DisbursementBatchRaw struct {
	ID                   string
	Reference            string
	Notes                string
	CreatedAt            time.Time
	CreatedByName        string
	Currency             string
	FromFundsTotal       int64
	AdvanceTotal         int64
	RowsTotal            int
	RowsFailed           int
	RowsAwaitingApproval int
	RowsAdvanceRejected  int
	RowsPaid             int
	RowsSending          int
	RowsStopped          int
}

// DisbursementBatchDraft is what the store writes when a batch is created.
type DisbursementBatchDraft struct {
	ID        sharedDomain.ID
	TenantID  sharedDomain.ID
	Reference string
	Notes     string
	CreatedBy sharedDomain.ID
	Rows      []DisbursementBatchDraftRow
}

// DisbursementBatchDraftRow is one row of a new batch.
type DisbursementBatchDraftRow struct {
	ID        sharedDomain.ID
	OwnerID   sharedDomain.ID
	OwnerName string
	Currency  string
	Amount    int64
	FromFunds int64
	Advance   int64
	Method    string
}

// AgencyAdvanceFunds is what the agency can still lend to owners (§3.4), in minor units.
type AgencyAdvanceFunds struct {
	Currency string `json:"currency"`
	// AgencyFunds is the agency's own money: the commission it has earned and kept.
	AgencyFunds int64 `json:"agency_funds"`
	// AdvancesOutstanding is what agency-funded advances already paid still owe the agency.
	AdvancesOutstanding int64 `json:"advances_outstanding"`
	// ApprovedUnpaid is advances approved but not yet paid out.
	ApprovedUnpaid int64 `json:"approved_unpaid"`
	// Available = AgencyFunds − AdvancesOutstanding − ApprovedUnpaid.
	Available int64 `json:"available"`
	// AwaitingApproval is advances requested and not yet decided (not deducted from Available).
	AwaitingApproval int64 `json:"awaiting_approval"`
}

// AgencyAdvanceFundsRaw is the store's answer for AgencyAdvanceFunds.
type AgencyAdvanceFundsRaw struct {
	Commission, Outstanding, ApprovedUnpaid, AwaitingApproval int64
}

// DisbursementBatchStore persists batches. Implemented by *repositories.DisbursementBatchRepository.
type DisbursementBatchStore interface {
	CountBatchesSince(ctx context.Context, tenantID sharedDomain.ID, since time.Time) (int, error)
	CreateBatch(ctx context.Context, draft DisbursementBatchDraft) error
	SettleRow(ctx context.Context, tenantID, rowID sharedDomain.ID, state string, disbursementID, advanceID *sharedDomain.ID, errorCode string) error
	SettleBatch(ctx context.Context, tenantID, batchID sharedDomain.ID, succeeded, failed int) error
	ListBatches(ctx context.Context, tenantID sharedDomain.ID, batchID *sharedDomain.ID, limit int) ([]DisbursementBatchRaw, error)
	ListRows(ctx context.Context, tenantID, batchID sharedDomain.ID) ([]DisbursementBatchRow, error)
	AgencyAdvanceFunds(ctx context.Context, tenantID sharedDomain.ID) (AgencyAdvanceFundsRaw, error)
}

type batchFundsLister interface {
	List(ctx context.Context, tenantID sharedDomain.ID, asOf *time.Time) (*OwnerFundsList, error)
}

type batchDisbursementCreator interface {
	Create(ctx context.Context, req CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
	Transition(ctx context.Context, id sharedDomain.ID, action TransitionAction, payload TransitionPayload, tenantID, userID sharedDomain.ID) (*domain.Disbursement, error)
}

type batchAdvanceRequester interface {
	Request(ctx context.Context, req CreateOwnerAdvanceRequest, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	SendApproved(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
}

// DisbursementBatchService prepares and reads disbursement batches.
type DisbursementBatchService struct {
	store         DisbursementBatchStore
	funds         batchFundsLister
	disbursements batchDisbursementCreator
	advances      batchAdvanceRequester
	tx            persistence.TxManager
	now           func() time.Time
}

// WithTxManager makes sending a row atomic: its advance and its disbursement go out together or
// not at all.
func (s *DisbursementBatchService) WithTxManager(tx persistence.TxManager) *DisbursementBatchService {
	s.tx = tx
	return s
}

// NewDisbursementBatchService wires the service.
func NewDisbursementBatchService(store DisbursementBatchStore, funds batchFundsLister, disbursements batchDisbursementCreator, advances batchAdvanceRequester) *DisbursementBatchService {
	return &DisbursementBatchService{store: store, funds: funds, disbursements: disbursements, advances: advances, now: time.Now}
}

// Create prepares a batch: one draft disbursement per owner for the part their funds cover, and
// one advance request for any part above it. A row that cannot be prepared is kept with its
// reason; the others go ahead.
func (s *DisbursementBatchService) Create(ctx context.Context, tenantID, actorID sharedDomain.ID, req CreateDisbursementBatchRequest) (*DisbursementBatch, error) {
	if len(req.Rows) == 0 {
		return nil, sharedDomain.NewDomainError("batch_empty", "a batch needs at least one owner")
	}
	if len(req.Rows) > maxDisbursementBatchRows {
		return nil, sharedDomain.NewDomainError("batch_too_many_rows", fmt.Sprintf("a batch takes at most %d owners", maxDisbursementBatchRows))
	}

	list, err := s.funds.List(ctx, tenantID, nil)
	if err != nil {
		return nil, fmt.Errorf("owner funds: %w", err)
	}
	byOwner := make(map[string]OwnerFundsSummary, len(list.Owners))
	for _, o := range list.Owners {
		byOwner[o.OwnerID] = o
	}

	now := s.now().UTC()
	reference, err := s.nextReference(ctx, tenantID, now)
	if err != nil {
		return nil, err
	}
	draft := DisbursementBatchDraft{
		ID: sharedDomain.NewID(), TenantID: tenantID, Reference: reference,
		Notes: strings.TrimSpace(req.Notes), CreatedBy: actorID,
	}
	seen := map[string]bool{}
	for _, in := range req.Rows {
		key := in.OwnerID.String()
		if seen[key] {
			return nil, sharedDomain.NewDomainError("batch_duplicate_owner", "an owner appears twice in the batch")
		}
		seen[key] = true
		if in.Amount <= 0 {
			return nil, sharedDomain.NewDomainError("batch_invalid_amount", "every amount must be greater than zero")
		}
		if !disbursementBatchMethods[in.Method] {
			return nil, sharedDomain.NewDomainError("batch_invalid_method", fmt.Sprintf("unknown payment method %q", in.Method))
		}
		owner, ok := byOwner[key]
		if !ok {
			return nil, sharedDomain.NewDomainError("batch_owner_not_found", "an owner in the batch has no open account")
		}
		if owner.Balance+owner.Deferred < 0 { // a debt on a recovery plan only counts for the instalments due
			return nil, sharedDomain.NewDomainError("batch_owner_owes_agency", "an owner in the batch owes the agency")
		}
		fromFunds := in.Amount
		if owner.Available < fromFunds {
			fromFunds = owner.Available
		}
		if fromFunds < 0 {
			fromFunds = 0
		}
		// The advance is never decided by the server: when the owner's funds changed since the plan
		// was made (someone else paid them meanwhile), the row is refused instead of silently
		// becoming a bigger advance.
		if in.Amount-fromFunds != in.Advance {
			return nil, sharedDomain.NewDomainError("batch_funds_changed",
				fmt.Sprintf("%s now has %d available; prepare the batch again", owner.OwnerName, owner.Available))
		}
		draft.Rows = append(draft.Rows, DisbursementBatchDraftRow{
			ID: sharedDomain.NewID(), OwnerID: in.OwnerID, OwnerName: owner.OwnerName, Currency: owner.Currency,
			Amount: in.Amount, FromFunds: fromFunds, Advance: in.Amount - fromFunds, Method: in.Method,
		})
	}

	if err := s.store.CreateBatch(ctx, draft); err != nil {
		return nil, fmt.Errorf("create disbursement batch: %w", err)
	}

	succeeded, failed := 0, 0
	for _, row := range draft.Rows {
		disbursementID, advanceID, code := s.prepareRow(ctx, tenantID, actorID, reference, row)
		state := DisbursementBatchRowPrepared
		if code != "" {
			state = DisbursementBatchRowFailed
			failed++
		} else {
			succeeded++
		}
		if err := s.store.SettleRow(ctx, tenantID, row.ID, state, disbursementID, advanceID, code); err != nil {
			return nil, fmt.Errorf("record batch row: %w", err)
		}
	}
	if err := s.store.SettleBatch(ctx, tenantID, draft.ID, succeeded, failed); err != nil {
		return nil, fmt.Errorf("record batch totals: %w", err)
	}
	return s.Get(ctx, tenantID, draft.ID)
}

// prepareRow creates the row's disbursement and advance request. It returns an error code when
// the row could not be prepared; the advance is only requested once the funds part exists, so a
// failed row never leaves an advance behind.
func (s *DisbursementBatchService) prepareRow(ctx context.Context, tenantID, actorID sharedDomain.ID, reference string, row DisbursementBatchDraftRow) (*sharedDomain.ID, *sharedDomain.ID, string) {
	var disbursementID, advanceID *sharedDomain.ID
	if row.FromFunds > 0 {
		d, err := s.disbursements.Create(ctx, CreateDisbursementRequest{
			PayeeType:        string(domain.PayeeTypeOwner),
			PayeeID:          row.OwnerID,
			Amount:           sharedDomain.NewMoneyFromMinorUnits(row.FromFunds, row.Currency),
			Method:           row.Method,
			Notes:            reference,
			EnforceAvailable: true,
		}, tenantID, actorID)
		if err != nil {
			return nil, nil, batchErrorCode(err, "disbursement_failed")
		}
		id := d.ID
		disbursementID = &id
	}
	if row.Advance > 0 {
		a, err := s.advances.Request(ctx, CreateOwnerAdvanceRequest{
			OwnerID:         row.OwnerID,
			PrincipalAmount: sharedDomain.NewMoneyFromMinorUnits(row.Advance, row.Currency),
			RecoupmentMode:  domain.RecoupmentFull,
			Reason:          "Disbursement batch " + reference,
			Terms:           domain.AdvanceTerms{FundingSource: domain.FundingAgencyFunds},
		}, tenantID, actorID)
		if err != nil {
			return disbursementID, nil, batchErrorCode(err, "advance_request_failed")
		}
		id := a.ID
		advanceID = &id
	}
	return disbursementID, advanceID, ""
}

func batchErrorCode(err error, fallback string) string {
	if errors.Is(err, ErrInsufficientClearedFunds) {
		return "insufficient_funds"
	}
	var de *sharedDomain.DomainError
	if errors.As(err, &de) && de.Type != "" {
		return de.Type
	}
	return fallback
}

func (s *DisbursementBatchService) nextReference(ctx context.Context, tenantID sharedDomain.ID, now time.Time) (string, error) {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	n, err := s.store.CountBatchesSince(ctx, tenantID, start)
	if err != nil {
		return "", fmt.Errorf("count batches: %w", err)
	}
	return fmt.Sprintf("B%s-%02d", now.Format("20060102"), n+1), nil
}

// List returns the most recent batches, newest first.
func (s *DisbursementBatchService) List(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]DisbursementBatch, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	raws, err := s.store.ListBatches(ctx, tenantID, nil, limit)
	if err != nil {
		return nil, fmt.Errorf("list disbursement batches: %w", err)
	}
	out := make([]DisbursementBatch, 0, len(raws))
	for _, r := range raws {
		out = append(out, BuildDisbursementBatch(r))
	}
	return out, nil
}

// Get returns one batch with its rows.
func (s *DisbursementBatchService) Get(ctx context.Context, tenantID, batchID sharedDomain.ID) (*DisbursementBatch, error) {
	raws, err := s.store.ListBatches(ctx, tenantID, &batchID, 1)
	if err != nil {
		return nil, fmt.Errorf("get disbursement batch: %w", err)
	}
	if len(raws) == 0 {
		return nil, ErrDisbursementBatchNotFound
	}
	batch := BuildDisbursementBatch(raws[0])
	rows, err := s.store.ListRows(ctx, tenantID, batchID)
	if err != nil {
		return nil, fmt.Errorf("list disbursement batch rows: %w", err)
	}
	batch.Rows = rows
	return &batch, nil
}

// AgencyFunds returns the agency funds available for advances.
func (s *DisbursementBatchService) AgencyFunds(ctx context.Context, tenantID sharedDomain.ID) (*AgencyAdvanceFunds, error) {
	raw, err := s.store.AgencyAdvanceFunds(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("agency advance funds: %w", err)
	}
	return &AgencyAdvanceFunds{
		Currency:            "XOF",
		AgencyFunds:         raw.Commission,
		AdvancesOutstanding: raw.Outstanding,
		ApprovedUnpaid:      raw.ApprovedUnpaid,
		Available:           raw.Commission - raw.Outstanding - raw.ApprovedUnpaid,
		AwaitingApproval:    raw.AwaitingApproval,
	}, nil
}

// DisbursementBatchRowIssue is a row an action could not handle, with the reason as a code.
type DisbursementBatchRowIssue struct {
	RowID           string `json:"row_id"`
	OwnerName       string `json:"owner_name"`
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	Code            string `json:"code"`
}

// DisbursementBatchActionResult is the batch after an action, how many rows it moved, and the
// rows it could not move.
type DisbursementBatchActionResult struct {
	Batch   *DisbursementBatch          `json:"batch"`
	Done    int                         `json:"done"`
	NotDone []DisbursementBatchRowIssue `json:"not_done"`
}

// MarkDisbursementBatchSentRequest records that the batch's payments went out. RowIDs limits it
// to some rows (empty: every row that can go); Reference is the bank, mobile money or cheque
// reference the agency keeps.
type MarkDisbursementBatchSentRequest struct {
	RowIDs    []sharedDomain.ID
	Reference string
}

// RequestSignatures sends the batch's draft disbursements for signature.
func (s *DisbursementBatchService) RequestSignatures(ctx context.Context, tenantID, actorID, batchID sharedDomain.ID, rowIDs []sharedDomain.ID) (*DisbursementBatchActionResult, error) {
	return s.eachRow(ctx, tenantID, batchID, rowIDs, func(row DisbursementBatchRow) (bool, string) {
		if row.State == DisbursementBatchRowFailed || row.DisbursementID == nil || row.DisbursementStatus != string(domain.DisbursementStatusDraft) {
			return false, ""
		}
		id, err := sharedDomain.ParseID(*row.DisbursementID)
		if err != nil {
			return false, "send_failed"
		}
		if _, err := s.disbursements.Transition(ctx, id, ActionRequestSignature, TransitionPayload{}, tenantID, actorID); err != nil {
			return false, batchErrorCode(err, "send_failed")
		}
		return true, ""
	})
}

// MarkSent records that the batch's signed payments went out. Each owner's payment leaves as one:
// the advance is paid at the same moment as the part from the owner's funds.
func (s *DisbursementBatchService) MarkSent(ctx context.Context, tenantID, actorID, batchID sharedDomain.ID, req MarkDisbursementBatchSentRequest) (*DisbursementBatchActionResult, error) {
	reference := strings.TrimSpace(req.Reference)
	if reference == "" {
		return nil, sharedDomain.NewDomainError("batch_reference_required", "a payment reference is needed to record the batch as sent")
	}
	return s.eachRow(ctx, tenantID, batchID, req.RowIDs, func(row DisbursementBatchRow) (bool, string) {
		if row.State == DisbursementBatchRowFailed {
			return false, ""
		}
		switch row.DisbursementStatus {
		case string(domain.DisbursementStatusCancelled), string(domain.DisbursementStatusFailed):
			return false, ""
		case string(domain.DisbursementStatusDraft):
			return false, "signature_needed"
		}
		if row.AdvanceStatus == string(domain.AdvanceRequested) {
			return false, "advance_awaiting_approval"
		}
		sendAdvance := row.AdvanceID != nil && row.AdvanceStatus == string(domain.AdvanceApproved)
		sendFunds := row.DisbursementID != nil && row.DisbursementStatus == string(domain.DisbursementStatusPendingSignature)
		if !sendAdvance && !sendFunds {
			return false, ""
		}
		err := s.inTx(ctx, tenantID, func(ctx context.Context) error {
			// The advance first: once it is paid, the disbursement may be sent.
			if sendAdvance {
				id, err := sharedDomain.ParseID(*row.AdvanceID)
				if err != nil {
					return err
				}
				if _, err := s.advances.SendApproved(ctx, id, tenantID, actorID); err != nil {
					return err
				}
			}
			if sendFunds {
				id, err := sharedDomain.ParseID(*row.DisbursementID)
				if err != nil {
					return err
				}
				if _, err := s.disbursements.Transition(ctx, id, ActionMarkDeposited, TransitionPayload{DepositReference: reference}, tenantID, actorID); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return false, batchErrorCode(err, "send_failed")
		}
		return true, ""
	})
}

// eachRow runs fn on the batch's rows (or the chosen ones) and collects what happened. fn returns
// whether it moved the row, or a code saying why it could not; a row with nothing to do returns
// neither.
func (s *DisbursementBatchService) eachRow(ctx context.Context, tenantID, batchID sharedDomain.ID, rowIDs []sharedDomain.ID, fn func(DisbursementBatchRow) (bool, string)) (*DisbursementBatchActionResult, error) {
	batch, err := s.Get(ctx, tenantID, batchID)
	if err != nil {
		return nil, err
	}
	chosen := map[string]bool{}
	for _, id := range rowIDs {
		chosen[id.String()] = true
	}
	result := &DisbursementBatchActionResult{NotDone: []DisbursementBatchRowIssue{}}
	for _, row := range batch.Rows {
		if len(chosen) > 0 && !chosen[row.ID] {
			continue
		}
		done, code := fn(row)
		if done {
			result.Done++
		} else if code != "" {
			result.NotDone = append(result.NotDone, DisbursementBatchRowIssue{RowID: row.ID, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, Code: code})
		}
	}
	if result.Batch, err = s.Get(ctx, tenantID, batchID); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *DisbursementBatchService) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(context.Context) error) error {
	if s.tx == nil {
		return fn(ctx)
	}
	return s.tx.WithinTenantTx(ctx, tenantID.String(), fn)
}

// BuildDisbursementBatch works out a batch's status from where its rows stand.
func BuildDisbursementBatch(r DisbursementBatchRaw) DisbursementBatch {
	b := DisbursementBatch{
		ID: r.ID, Reference: r.Reference, Notes: r.Notes, CreatedAt: r.CreatedAt, CreatedByName: r.CreatedByName,
		Currency: r.Currency, FromFundsTotal: r.FromFundsTotal, AdvanceTotal: r.AdvanceTotal,
		Total: r.FromFundsTotal + r.AdvanceTotal, RowsTotal: r.RowsTotal, RowsFailed: r.RowsFailed,
		RowsAwaitingApproval: r.RowsAwaitingApproval, RowsAdvanceRejected: r.RowsAdvanceRejected,
		RowsPaid: r.RowsPaid, RowsStopped: r.RowsStopped,
	}
	b.HasIssues = r.RowsFailed > 0 || r.RowsAdvanceRejected > 0 || r.RowsStopped > 0
	prepared := r.RowsTotal - r.RowsFailed - r.RowsStopped
	switch {
	case r.RowsTotal == 0 || r.RowsFailed == r.RowsTotal:
		b.Status = DisbursementBatchFailed
	case r.RowsAwaitingApproval > 0:
		b.Status = DisbursementBatchAwaitingApproval
	case prepared > 0 && r.RowsPaid >= prepared:
		b.Status = DisbursementBatchCompleted
	case prepared <= 0:
		b.Status = DisbursementBatchCancelled
	case r.RowsSending > 0 || r.RowsPaid > 0:
		b.Status = DisbursementBatchSending
	default:
		b.Status = DisbursementBatchReady
	}
	return b
}
