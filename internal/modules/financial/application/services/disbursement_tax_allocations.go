package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// disbursement_tax_allocations.go — property tax redesign P0.4b (docs/proposals/owner/tax/property-tax-management-
// redesign.md, "P0.4 design: paying the tax from the reserve"). A payment to the tax authority is made on the
// owners' behalf (product owner, 2026-12-22): it names the instalments it pays (tax_allocations), each drawing on
// the tax reserve of the instalment's owner. Like a vendor payment's bills:
//
//   - at draft creation, in one tenant transaction, the instalments are locked and checked and the allocations
//     saved (tax module, through the TaxPaymentAllocator port), then each owner's account is locked (owner id
//     order, after the instalments: the fixed lock order) and the owner's reserve part is checked against the
//     reserve less what other open drafts already hold; the draft itself is saved last;
//   - when the payment is sent (mark_deposited), each allocation's reserve part is paid out of the owner's
//     reserve (OwnerTaxReserveService.PayFromReserve, one ledger transaction per allocation, keyed on it), the
//     allocations are marked sent (instalments paid or partial, plan records, tax.payment.recorded), and the
//     disbursement's tax_payment transaction carries from_reserve_amount so the projector posts the agency cash
//     leg and no agency cost for the reserve part;
//   - cancelling or failing the payment before it is sent releases the allocations.
//
// An owner's shortfall may be advanced by the agency (P0.4c, decisions PC1 and PC3): the lines name an advance part,
// the draft requests one advance per owner (OwnerAdvanceService.RequestTaxAdvanceTx), the payment cannot be sent until
// each is approved, sending pays them (from the agency's own money) and posts the advanced part as the agency's, and
// cancelling withdraws them.
//
// Every step is idempotent on derived ids: allocation ids derive from the disbursement and the instalment, the
// reserve legs from the allocation, the disbursement transaction from the disbursement.

// TaxAllocationLine is one instalment a payment to the tax authority pays, in minor units.
type TaxAllocationLine struct {
	ObligationID sharedDomain.ID
	FromReserve  int64
	// Advance is the agency advance for the part the owner's reserve does not cover (P0.4c).
	Advance int64
}

// TaxAllocationPlanRequest allocates a draft payment to instalments.
type TaxAllocationPlanRequest struct {
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	AccountingPost string
	Currency       string
	Lines          []TaxAllocationLine
	CreatedBy      sharedDomain.ID
}

// PlannedTaxAllocation is an allocation saved with a draft payment.
type PlannedTaxAllocation struct {
	ID                sharedDomain.ID
	InstallmentID     sharedDomain.ID
	DossierID         sharedDomain.ID
	OwnerID           sharedDomain.ID
	PropertyID        *sharedDomain.ID
	Amount            int64
	FromReserve       int64
	Advance           int64
	Currency          string
	FiscalYear        int
	InstallmentNumber int
}

// SentTaxAllocation is an allocation whose payment was sent, with its reserve leg's ledger transaction.
type SentTaxAllocation struct {
	AllocationID        sharedDomain.ID
	LedgerTransactionID *sharedDomain.ID
}

// TaxAllocationView is an allocation as the disbursement API shows it.
type TaxAllocationView struct {
	ID                string     `json:"id"`
	DisbursementID    string     `json:"disbursement_id"`
	DossierID         string     `json:"dossier_id"`
	InstallmentID     string     `json:"installment_id"`
	OwnerID           string     `json:"owner_id"`
	OwnerName         string     `json:"owner_name"`
	OwnerSalutation   string     `json:"owner_salutation"`
	AssetLabel        string     `json:"asset_label"`
	FiscalYear        int        `json:"fiscal_year"`
	InstallmentNumber int        `json:"instalment_number"`
	DueDate           time.Time  `json:"due_date"`
	AccountingPost    string     `json:"accounting_post"`
	Amount            int64      `json:"amount"`
	FromReserve       int64      `json:"from_reserve"`
	Advance           int64      `json:"advance"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	ReceiptStatus     string     `json:"receipt_status"`
	ReceiptID         string     `json:"receipt_id,omitempty"`
	ReceiptNumber     string     `json:"receipt_number,omitempty"`
	SentAt            *time.Time `json:"sent_at,omitempty"`
	ReleasedAt        *time.Time `json:"released_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

// TaxPaymentAllocator is the financial module's port to the tax module's instalments. Owned here, implemented in
// bootstrap over the tax TaxPaymentAllocationService; every method joins the caller's transaction. Errors about
// the allocations come back as domain errors with the codes below.
type TaxPaymentAllocator interface {
	Plan(ctx context.Context, req TaxAllocationPlanRequest) ([]PlannedTaxAllocation, error)
	// PlannedFromReserve is each owner's reserve part held by open drafts other than exclude.
	PlannedFromReserve(ctx context.Context, tenantID sharedDomain.ID, exclude *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error)
	// Open returns a payment's planned allocations, ordered by owner.
	Open(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]PlannedTaxAllocation, error)
	MarkSent(ctx context.Context, tenantID, disbursementID sharedDomain.ID, sent []SentTaxAllocation, at time.Time, by sharedDomain.ID) error
	Release(ctx context.Context, tenantID, disbursementID sharedDomain.ID) error
	ForDisbursements(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]TaxAllocationView, error)
}

// taxAdvanceAccess requests, reads, pays and withdraws the advances for owners' shortfalls on a payment to the tax
// authority. Implemented by *OwnerAdvanceService; every method joins the caller's transaction.
type taxAdvanceAccess interface {
	RequestTaxAdvanceTx(txCtx context.Context, req TaxAdvanceRequest) (*domain.OwnerAdvance, error)
	TaxAdvanceTx(txCtx context.Context, tenantID, disbursementID, ownerID sharedDomain.ID) (*domain.OwnerAdvance, error)
	PayTaxAdvanceTx(txCtx context.Context, a *domain.OwnerAdvance, at time.Time, actorID sharedDomain.ID) error
	WithdrawTaxAdvanceTx(txCtx context.Context, a *domain.OwnerAdvance, actorID sharedDomain.ID) error
}

// taxReserveAccess locks and reads an owner's tax reserve and pays out of it. Implemented by
// *OwnerTaxReserveService.
type taxReserveAccess interface {
	LockOwnerReserve(ctx context.Context, tenantID, ownerID sharedDomain.ID) (sharedDomain.Money, error)
	PayFromReserve(ctx context.Context, p TaxReservePayment) (*TaxReservePosting, error)
}

// Error codes of payments to the tax authority (tax module codes tax.payment.* are mapped onto these).
var (
	ErrTaxAllocationsRequired = sharedDomain.NewDomainError("tax_allocations_required",
		"a payment to the tax authority is made on the owners' behalf and names the instalments it pays")
	ErrTaxAllocationsOnlyForTaxAuthority = sharedDomain.NewDomainError("tax_allocations_only_for_tax_authority",
		"only a payment to the tax authority pays tax instalments")
	ErrTaxPaymentUnavailable = sharedDomain.NewDomainError("tax_payment_unavailable",
		"tax instalments cannot be paid right now")
	ErrTaxPaymentAmountMismatch = sharedDomain.NewDomainError("tax_payment_amount_mismatch",
		"the amount must be the total of the instalments paid")
	ErrTaxPaymentReserveInsufficient = sharedDomain.NewDomainError("tax_payment_reserve_insufficient",
		"an owner's tax reserve, less what other payments in progress hold, is less than their part")
	ErrTaxPaymentInvalidAllocation = sharedDomain.NewDomainError("tax_payment_invalid_allocation",
		"each instalment is named once and paid a positive amount")
	ErrTaxPaymentAdvanceNotAvailable = sharedDomain.NewDomainError("tax_payment_advance_not_available",
		"an advance for a shortfall is not available")
	ErrTaxPaymentAdvancePending = sharedDomain.NewDomainError("tax_payment_advance_pending",
		"an advance for an owner's shortfall is waiting for approval")
	ErrTaxPaymentAdvanceRejected = sharedDomain.NewDomainError("tax_payment_advance_rejected",
		"an advance for an owner's shortfall was rejected: cancel this payment and prepare it again")
	ErrDisbursementPaysTaxInFull = sharedDomain.NewDomainError("disbursement_pays_tax_in_full",
		"a payment of tax instalments is sent in one go")
)

// WithTaxAllocations lets payments to the tax authority pay instalments from the owners' tax reserves. Without it
// a new payment to the tax authority is refused (it must name instalments).
func (s *DisbursementService) WithTaxAllocations(allocator TaxPaymentAllocator, reserves taxReserveAccess) *DisbursementService {
	s.taxAllocator, s.taxReserves = allocator, reserves
	return s
}

// WithTaxAdvances lets a payment to the tax authority advance owners' shortfalls. Without it a line with an advance
// part is refused.
func (s *DisbursementService) WithTaxAdvances(advances taxAdvanceAccess) *DisbursementService {
	s.taxAdvances = advances
	return s
}

// ownerAdvanceParts sums the advance part of planned allocations per owner, with the instalments it pays and the
// property when all of them share one.
type ownerAdvancePart struct {
	amount      int64
	instalments []string
	property    *sharedDomain.ID
	mixed       bool
}

func sameProperty(a, b *sharedDomain.ID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ownerAdvanceParts(planned []PlannedTaxAllocation) (map[sharedDomain.ID]*ownerAdvancePart, []sharedDomain.ID) {
	parts := map[sharedDomain.ID]*ownerAdvancePart{}
	var owners []sharedDomain.ID
	for _, a := range planned {
		if a.Advance <= 0 {
			continue
		}
		p := parts[a.OwnerID]
		if p == nil {
			p = &ownerAdvancePart{property: a.PropertyID}
			parts[a.OwnerID] = p
			owners = append(owners, a.OwnerID)
		}
		p.amount += a.Advance
		p.instalments = append(p.instalments, fmt.Sprintf("%d/%d", a.InstallmentNumber, a.FiscalYear))
		if !sameProperty(p.property, a.PropertyID) {
			p.mixed = true
		}
	}
	sort.Slice(owners, func(i, j int) bool { return owners[i].String() < owners[j].String() })
	for _, p := range parts {
		if p.mixed {
			p.property = nil
		}
	}
	return parts, owners
}

// checkTaxAllocationLines validates the request's lines before anything is locked.
func checkTaxAllocationLines(lines []TaxAllocationLine, amount sharedDomain.Money) error {
	seen := map[sharedDomain.ID]bool{}
	var total int64
	for _, l := range lines {
		switch {
		case l.ObligationID.IsEmpty() || seen[l.ObligationID]:
			return ErrTaxPaymentInvalidAllocation
		case l.FromReserve < 0 || l.Advance < 0 || l.FromReserve+l.Advance <= 0:
			return ErrTaxPaymentInvalidAllocation
		}
		seen[l.ObligationID] = true
		total += l.FromReserve + l.Advance
	}
	if total != amount.Amount {
		return ErrTaxPaymentAmountMismatch
	}
	return nil
}

// createWithTaxAllocations saves a draft payment to the tax authority with its allocations, after locking and
// checking the instalments and each owner's reserve, in one tenant transaction.
func (s *DisbursementService) createWithTaxAllocations(ctx context.Context, d *domain.Disbursement, req CreateDisbursementRequest, tenantID, userID sharedDomain.ID) error {
	if s.taxAllocator == nil || s.taxReserves == nil || s.tx == nil {
		return ErrTaxPaymentUnavailable
	}
	if err := checkTaxAllocationLines(req.TaxAllocations, req.Amount); err != nil {
		return err
	}
	for _, l := range req.TaxAllocations {
		if l.Advance > 0 && s.taxAdvances == nil {
			return ErrTaxPaymentAdvanceNotAvailable
		}
	}
	d.SourceType = "tax_payment"
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		planned, err := s.taxAllocator.Plan(txCtx, TaxAllocationPlanRequest{
			TenantID: tenantID, DisbursementID: d.ID, AccountingPost: req.AccountingPost, Currency: req.Amount.Currency,
			Lines: req.TaxAllocations, CreatedBy: userID,
		})
		if err != nil {
			return err
		}
		want := map[sharedDomain.ID]int64{}
		for _, a := range planned {
			want[a.OwnerID] += a.FromReserve
		}
		owners := make([]sharedDomain.ID, 0, len(want))
		for o, amt := range want {
			if amt > 0 {
				owners = append(owners, o)
			}
		}
		sort.Slice(owners, func(i, j int) bool { return owners[i].String() < owners[j].String() })
		reserved := make(map[sharedDomain.ID]int64, len(owners))
		for _, o := range owners {
			// Locked: a concurrent draft for this owner waits here, then sees this draft's allocations.
			r, err := s.taxReserves.LockOwnerReserve(txCtx, tenantID, o)
			if err != nil {
				return err
			}
			if r.Currency != "" && r.Currency != req.Amount.Currency {
				return sharedDomain.NewDomainError("tax_payment_currency_mismatch", "every instalment must be in the payment's currency")
			}
			reserved[o] = r.Amount
		}
		held, err := s.taxAllocator.PlannedFromReserve(txCtx, tenantID, &d.ID, owners)
		if err != nil {
			return err
		}
		for _, o := range owners {
			if want[o] > reserved[o]-held[o] {
				return ErrTaxPaymentReserveInsufficient
			}
		}
		// One advance request per owner for the part their reserve does not cover, approved like any advance.
		parts, advOwners := ownerAdvanceParts(planned)
		for _, o := range advOwners {
			p := parts[o]
			if _, err := s.taxAdvances.RequestTaxAdvanceTx(txCtx, TaxAdvanceRequest{
				TenantID: tenantID, DisbursementID: d.ID, OwnerID: o, PropertyID: p.property,
				Amount: sharedDomain.NewMoneyFromMinorUnits(p.amount, req.Amount.Currency), Instalments: strings.Join(p.instalments, ", "),
				RequestedBy: userID,
			}); err != nil {
				return err
			}
		}
		// Saved last: the disbursement store writes in its own transaction, so a refused draft leaves nothing.
		return s.disbursementRepo.Create(txCtx, d)
	})
}

// sendTaxAllocations posts a payment to the tax authority that names instalments, when it is sent. handled is
// false for any other payment (and for a draft created before P0.4b without allocations, which posts the
// P0.4a way: the whole amount as the agency's own cost).
func (s *DisbursementService) sendTaxAllocations(ctx, txCtx context.Context, d *domain.Disbursement, payload TransitionPayload, tenantID, userID sharedDomain.ID) (bool, error) {
	if d.PayeeType != domain.PayeeTypeTaxAuthority || s.taxAllocator == nil {
		return false, nil
	}
	open, err := s.taxAllocator.Open(txCtx, tenantID, d.ID)
	if err != nil {
		return false, err
	}
	if len(open) == 0 {
		// A draft made through the allocations path (source tax_payment) is saved just before its allocations
		// commit; if that commit failed it has none and must not be sent as the agency's own cost.
		if d.SourceType == "tax_payment" {
			return false, ErrTaxAllocationsRequired
		}
		return false, nil
	}
	if s.taxReserves == nil {
		return false, ErrTaxPaymentUnavailable
	}
	// Every owner's advance must be approved before the payment goes; sending pays them.
	parts, advOwners := ownerAdvanceParts(open)
	advances := make([]*domain.OwnerAdvance, 0, len(advOwners))
	var advanced int64
	for _, o := range advOwners {
		if s.taxAdvances == nil {
			return false, ErrTaxPaymentAdvanceNotAvailable
		}
		a, err := s.taxAdvances.TaxAdvanceTx(txCtx, tenantID, d.ID, o)
		if err != nil {
			return false, err
		}
		switch a.Status {
		case domain.AdvanceApproved:
			advances = append(advances, a)
		case domain.AdvanceRequested:
			return false, ErrTaxPaymentAdvancePending
		case domain.AdvanceRejected:
			return false, ErrTaxPaymentAdvanceRejected
		}
		advanced += parts[o].amount
	}
	if err := d.MarkDeposited(time.Now().UTC(), payload.DepositDocumentID, payload.DepositReference, userID); err != nil {
		return false, err
	}
	sentAt := time.Now().UTC()
	if d.DepositedAt != nil {
		sentAt = *d.DepositedAt
	}
	sent := make([]SentTaxAllocation, 0, len(open))
	var fromReserve int64
	for _, a := range open {
		row := SentTaxAllocation{AllocationID: a.ID}
		if a.FromReserve > 0 {
			posting, err := s.taxReserves.PayFromReserve(txCtx, TaxReservePayment{
				TenantID: tenantID, OwnerID: a.OwnerID, PostedBy: userID,
				Amount: sharedDomain.NewMoneyFromMinorUnits(a.FromReserve, a.Currency), SourceID: a.ID,
				PropertyID: a.PropertyID, Label: fmt.Sprintf("%s — %d/%d", TaxReservePaymentLabel, a.InstallmentNumber, a.FiscalYear),
				Metadata: map[string]any{
					"disbursement_id": d.ID.String(), "tax_file_id": a.DossierID.String(),
					"instalment_id": a.InstallmentID.String(), "fiscal_year": a.FiscalYear, "instalment_number": a.InstallmentNumber,
				},
				OccurredAt: sentAt,
			})
			if err != nil {
				return false, err
			}
			txID := posting.TransactionID
			row.LedgerTransactionID = &txID
			fromReserve += a.FromReserve
		}
		sent = append(sent, row)
	}
	for _, a := range advances {
		if err := s.taxAdvances.PayTaxAdvanceTx(txCtx, a, sentAt, userID); err != nil {
			return false, err
		}
	}
	if err := s.taxAllocator.MarkSent(txCtx, tenantID, d.ID, sent, sentAt, userID); err != nil {
		return false, err
	}
	key := fmt.Sprintf("disbursement:%s:%s", tenantID.String(), d.ID.String())
	meta := map[string]interface{}{"from_reserve_amount": fromReserve}
	if advanced > 0 {
		meta["advance_amount"] = advanced
	}
	txID, err := s.postDisbursementLedger(ctx, txCtx, d, d.Amount, key, meta, tenantID, userID)
	if err != nil {
		return false, err
	}
	d.LedgerTransactionID = txID
	if err := s.paymentRepo.Create(txCtx, d.FullPayment(userID)); err != nil {
		return false, err
	}
	return true, nil
}

// hasOpenTaxAllocations reports whether a payment to the tax authority still holds planned allocations.
func (s *DisbursementService) hasOpenTaxAllocations(ctx context.Context, d *domain.Disbursement, tenantID sharedDomain.ID) (bool, error) {
	if d.PayeeType != domain.PayeeTypeTaxAuthority || s.taxAllocator == nil {
		return false, nil
	}
	open, err := s.taxAllocator.Open(ctx, tenantID, d.ID)
	return len(open) > 0, err
}

// releaseTaxAllocations frees the instalments of a payment cancelled or failed before it was sent, and withdraws the
// advances requested for it.
func (s *DisbursementService) releaseTaxAllocations(txCtx context.Context, d *domain.Disbursement, tenantID, userID sharedDomain.ID) error {
	if d.PayeeType != domain.PayeeTypeTaxAuthority || s.taxAllocator == nil {
		return nil
	}
	if s.taxAdvances != nil {
		open, err := s.taxAllocator.Open(txCtx, tenantID, d.ID)
		if err != nil {
			return err
		}
		_, advOwners := ownerAdvanceParts(open)
		for _, o := range advOwners {
			a, err := s.taxAdvances.TaxAdvanceTx(txCtx, tenantID, d.ID, o)
			if err != nil {
				return err
			}
			if err := s.taxAdvances.WithdrawTaxAdvanceTx(txCtx, a, userID); err != nil {
				return err
			}
		}
	}
	return s.taxAllocator.Release(txCtx, tenantID, d.ID)
}

// TaxAllocationsFor returns each payment's allocations (released ones included), for the API.
func (s *DisbursementService) TaxAllocationsFor(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]TaxAllocationView, error) {
	if s.taxAllocator == nil || len(ids) == 0 {
		return map[string][]TaxAllocationView{}, nil
	}
	return s.taxAllocator.ForDisbursements(ctx, tenantID, ids)
}
