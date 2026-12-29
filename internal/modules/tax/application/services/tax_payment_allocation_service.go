package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_payment_allocation_service.go — property tax redesign P0.4b. The tax side of a Payment Center payment to
// the tax authority: it allocates the payment to instalments (locked, checked, saved with the draft), marks them
// sent once the payment leaves (each instalment's paid amount recomputed, the plan's reserve payment recorded,
// tax.payment.recorded raised per tax file) and releases them when the payment is cancelled or fails. The
// financial module calls it through its own port (TaxPaymentAllocator), implemented in bootstrap; every method
// joins the caller's transaction, so the disbursement and its allocations commit together.

// TaxAllocationLine is one instalment a payment pays.
type TaxAllocationLine struct {
	InstallmentID sharedDomain.ID
	FromReserve   int64
	Advance       int64
}

// PlanTaxAllocationsRequest allocates a draft payment to instalments.
type PlanTaxAllocationsRequest struct {
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	// AccountingPost is the post the payment pays (country pack code, empty for the authority itself).
	AccountingPost string
	Currency       string
	CountryCode    string
	Lines          []TaxAllocationLine
	CreatedBy      sharedDomain.ID
}

// SentTaxAllocation is an allocation whose payment left, with the ledger transaction of its reserve leg.
type SentTaxAllocation struct {
	AllocationID        sharedDomain.ID
	LedgerTransactionID *sharedDomain.ID
}

// PlanReserveRecorder records a payment from a plan's reserve on the plan (FundingPlanService).
type PlanReserveRecorder interface {
	RecordReservePayment(ctx context.Context, p PlanReservePayment) (bool, error)
}

// TaxPaymentAllocationResponse is an allocation as the API returns it (in the tax file and in the disbursement).
type TaxPaymentAllocationResponse struct {
	ID                sharedDomain.ID `json:"id"`
	DisbursementID    sharedDomain.ID `json:"disbursement_id"`
	DossierID         sharedDomain.ID `json:"dossier_id"`
	InstallmentID     sharedDomain.ID `json:"installment_id"`
	OwnerID           sharedDomain.ID `json:"owner_id"`
	OwnerName         string          `json:"owner_name"`
	OwnerSalutation   string          `json:"owner_salutation"`
	AssetLabel        string          `json:"asset_label"`
	FiscalYear        int             `json:"fiscal_year"`
	InstallmentNumber int             `json:"instalment_number"`
	DueDate           time.Time       `json:"due_date"`
	AccountingPost    string          `json:"accounting_post"`
	Amount            int64           `json:"amount"`
	FromReserve       int64           `json:"from_reserve"`
	Advance           int64           `json:"advance"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	// Source is payment_center for these payments; payments outside the Payment Center are in outside_payments.
	Source        string `json:"source"`
	ReceiptStatus string `json:"receipt_status"`
	// ReceiptID and ReceiptNumber name the receipt that proves the payment (empty while the receipt is missing).
	ReceiptID     *sharedDomain.ID `json:"receipt_id,omitempty"`
	ReceiptNumber string           `json:"receipt_number,omitempty"`
	SentAt        *time.Time       `json:"sent_at,omitempty"`
	ReleasedAt    *time.Time       `json:"released_at,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
}

// TaxPaymentAllocationService allocates payments to the tax authority to instalments.
type TaxPaymentAllocationService struct {
	taskSync
	repo   interfaces.TaxPaymentAllocationRepository
	plans  PlanReserveRecorder // nil: no plan record
	events EventSaver          // nil: no tax.payment.recorded
	tx     persistence.TxManager
	now    func() time.Time
}

// NewTaxPaymentAllocationService builds the service. plans and events may be nil.
func NewTaxPaymentAllocationService(repo interfaces.TaxPaymentAllocationRepository, tx persistence.TxManager, plans PlanReserveRecorder, events EventSaver) *TaxPaymentAllocationService {
	return &TaxPaymentAllocationService{repo: repo, tx: tx, plans: plans, events: events, now: time.Now}
}

// WithTaskSync asks for the tax tasks to be brought in step once a payment is sent (its receipt is then awaited).
func (s *TaxPaymentAllocationService) WithTaskSync(t TaxTaskSyncTrigger) *TaxPaymentAllocationService {
	s.taskTrigger = t
	return s
}

func paymentError(code, msg string) error { return domain.NewFiscalError(code, msg) }

func checkAllocationLines(lines []TaxAllocationLine) ([]sharedDomain.ID, error) {
	if len(lines) == 0 {
		return nil, paymentError(domain.ErrCodePaymentInvalidAllocation, "a payment to the tax authority names the instalments it pays")
	}
	seen := map[sharedDomain.ID]bool{}
	ids := make([]sharedDomain.ID, 0, len(lines))
	for _, l := range lines {
		switch {
		case l.InstallmentID.IsEmpty() || seen[l.InstallmentID]:
			return nil, paymentError(domain.ErrCodePaymentInvalidAllocation, "each instalment is named once")
		case l.FromReserve < 0 || l.Advance < 0 || l.FromReserve+l.Advance <= 0:
			return nil, paymentError(domain.ErrCodePaymentInvalidAllocation, "each instalment is paid a positive amount")
		case l.Advance > 0 && !domain.TaxPaymentAdvanceAllowed:
			return nil, paymentError(domain.ErrCodePaymentAdvanceNotAvailable, "an advance for a shortfall is not available yet")
		}
		seen[l.InstallmentID] = true
		ids = append(ids, l.InstallmentID)
	}
	return ids, nil
}

// Plan locks the instalments, checks the allocations and saves them as planned for the draft payment. It does
// not check the owners' reserves: the financial module does, under the owner account locks taken after the
// instalment locks (the fixed lock order).
func (s *TaxPaymentAllocationService) Plan(ctx context.Context, req PlanTaxAllocationsRequest) ([]*domain.TaxPaymentAllocation, error) {
	ids, err := checkAllocationLines(req.Lines)
	if err != nil {
		return nil, err
	}
	post := domain.NormalizeAccountingPost(req.AccountingPost)
	var out []*domain.TaxPaymentAllocation
	err = s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(ctx context.Context) error {
		locked, err := s.repo.LockInstallmentsForAllocation(ctx, req.TenantID, ids)
		if err != nil {
			return err
		}
		if len(locked) != len(ids) {
			return paymentError(domain.ErrCodePaymentObligationNotFound, "an instalment to pay was not found")
		}
		planned, err := s.repo.PlannedForInstallments(ctx, req.TenantID, ids)
		if err != nil {
			return err
		}
		byID := make(map[sharedDomain.ID]interfaces.InstallmentForAllocation, len(locked))
		for _, inst := range locked {
			byID[inst.ID] = inst
		}
		out = make([]*domain.TaxPaymentAllocation, 0, len(req.Lines))
		for _, l := range req.Lines {
			inst := byID[l.InstallmentID]
			amount := l.FromReserve + l.Advance
			switch {
			case inst.Status == "paid" || inst.Status == "cancelled" || inst.Status == "waived":
				return paymentError(domain.ErrCodePaymentObligationNotPayable, "an instalment is paid, cancelled or waived")
			case inst.Currency != "" && inst.Currency != req.Currency:
				return paymentError(domain.ErrCodePaymentCurrencyMismatch, "every instalment must be in the payment's currency")
			case domain.NormalizeAccountingPost(domain.PackAccountingPost(req.CountryCode, inst.AccountingPost)) != post:
				return paymentError(domain.ErrCodePaymentMixedPosts, "every instalment must be paid at the payment's accounting post")
			case amount > inst.Amount-inst.Paid-planned[inst.ID]:
				return paymentError(domain.ErrCodePaymentOverallocated, "an instalment would be paid more than it still owes")
			}
			planID, versionID, err := s.repo.FindPlanForAsset(ctx, req.TenantID, inst.OwnerID, inst.AssetID)
			if err != nil {
				return err
			}
			out = append(out, &domain.TaxPaymentAllocation{
				ID: domain.TaxPaymentAllocationID(req.TenantID, req.DisbursementID, inst.ID), TenantID: req.TenantID,
				DisbursementID: req.DisbursementID, DossierID: inst.DossierID, InstallmentID: inst.ID, OwnerID: inst.OwnerID,
				TaxableAssetID: inst.AssetID, PropertyID: inst.PropertyID, PlanID: planID, PlanVersionID: versionID,
				AccountingPost: post, Amount: amount, FromReserve: l.FromReserve, Advance: l.Advance, Currency: req.Currency,
				Status: domain.AllocationPlanned, CreatedBy: req.CreatedBy, FiscalYear: inst.FiscalYear, InstallmentNumber: inst.Number,
			})
		}
		return s.repo.Insert(ctx, out)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Open returns the payment's planned allocations, ordered by owner (the owner account lock order).
func (s *TaxPaymentAllocationService) Open(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]*domain.TaxPaymentAllocation, error) {
	list, err := s.repo.ListByDisbursement(ctx, tenantID, disbursementID, domain.AllocationPlanned)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].OwnerID.String() < list[j].OwnerID.String() })
	return list, nil
}

// PlannedFromReserve is each owner's reserve part held by payments not yet sent, other than exclude.
func (s *TaxPaymentAllocationService) PlannedFromReserve(ctx context.Context, tenantID sharedDomain.ID, exclude *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	return s.repo.PlannedFromReserve(ctx, tenantID, exclude, ownerIDs)
}

// MarkSent marks the payment's allocations sent: each instalment's paid amount and status are recomputed, the
// reserve payment is recorded on the owner's plan and tax.payment.recorded is raised per tax file. Allocations
// already sent are skipped, so a replay changes nothing.
func (s *TaxPaymentAllocationService) MarkSent(ctx context.Context, tenantID, disbursementID sharedDomain.ID, sent []SentTaxAllocation, at time.Time, by sharedDomain.ID) error {
	if at.IsZero() {
		at = s.now()
	}
	at = at.UTC()
	ledgerTx := make(map[sharedDomain.ID]*sharedDomain.ID, len(sent))
	for _, a := range sent {
		ledgerTx[a.AllocationID] = a.LedgerTransactionID
	}
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		open, err := s.repo.ListByDisbursement(ctx, tenantID, disbursementID, domain.AllocationPlanned)
		if err != nil {
			return err
		}
		byDossier := map[sharedDomain.ID][]*domain.TaxPaymentAllocation{}
		var dossiers []sharedDomain.ID
		for _, a := range open {
			txID := ledgerTx[a.ID]
			changed, err := s.repo.MarkSent(ctx, tenantID, a.ID, txID, at)
			if err != nil {
				return err
			}
			if !changed {
				continue
			}
			if err := s.repo.RecomputeInstallmentPaid(ctx, tenantID, a.InstallmentID); err != nil {
				return err
			}
			if s.plans != nil && a.PlanID != nil && a.PlanVersionID != nil && a.FromReserve > 0 && txID != nil {
				if _, err := s.plans.RecordReservePayment(ctx, PlanReservePayment{
					TenantID: tenantID, PlanID: *a.PlanID, VersionID: *a.PlanVersionID, OwnerID: a.OwnerID,
					AllocationID: a.ID, LedgerTransactionID: *txID, PropertyID: a.PropertyID,
					Amount: a.FromReserve, Currency: a.Currency, PaidOn: at,
				}); err != nil {
					return err
				}
			}
			if _, ok := byDossier[a.DossierID]; !ok {
				dossiers = append(dossiers, a.DossierID)
			}
			byDossier[a.DossierID] = append(byDossier[a.DossierID], a)
		}
		if s.events == nil {
			return nil
		}
		for _, id := range dossiers {
			if err := s.events.SaveEventCtx(ctx, domain.NewTaxPaymentRecordedEvent(tenantID, id, disbursementID, byDossier[id], by, at)); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		// The sync runs a few seconds later in the background, after the caller's transaction commits.
		s.syncTasks(ctx, tenantID)
	}
	return err
}

// Release releases the payment's planned allocations (cancelled or failed before it left).
func (s *TaxPaymentAllocationService) Release(ctx context.Context, tenantID, disbursementID sharedDomain.ID) error {
	_, err := s.repo.ReleaseByDisbursement(ctx, tenantID, disbursementID, s.now().UTC())
	return err
}

// ForDisbursements returns each payment's allocations (released ones included), keyed by disbursement id.
func (s *TaxPaymentAllocationService) ForDisbursements(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]TaxPaymentAllocationResponse, error) {
	out := map[string][]TaxPaymentAllocationResponse{}
	if len(ids) == 0 {
		return out, nil
	}
	views, err := s.repo.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DisbursementIDs: ids})
	if err != nil {
		return nil, err
	}
	for _, v := range views {
		out[v.DisbursementID.String()] = append(out[v.DisbursementID.String()], allocationResponse(v))
	}
	return out, nil
}

// ForDossier returns the tax file's allocations, newest first.
func (s *TaxPaymentAllocationService) ForDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]TaxPaymentAllocationResponse, error) {
	return listAllocationResponses(ctx, s.repo, tenantID, dossierID)
}

func listAllocationResponses(ctx context.Context, repo interfaces.TaxPaymentAllocationRepository, tenantID, dossierID sharedDomain.ID) ([]TaxPaymentAllocationResponse, error) {
	views, err := repo.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DossierID: &dossierID})
	if err != nil {
		return nil, err
	}
	out := make([]TaxPaymentAllocationResponse, 0, len(views))
	for _, v := range views {
		out = append(out, allocationResponse(v))
	}
	return out, nil
}

func allocationResponse(v interfaces.TaxPaymentAllocationView) TaxPaymentAllocationResponse {
	return TaxPaymentAllocationResponse{
		ID: v.ID, DisbursementID: v.DisbursementID, DossierID: v.DossierID, InstallmentID: v.InstallmentID, OwnerID: v.OwnerID,
		OwnerName: v.OwnerName, OwnerSalutation: v.OwnerSalutation, AssetLabel: v.AssetLabel, FiscalYear: v.FiscalYear,
		InstallmentNumber: v.InstallmentNumber, DueDate: v.DueDate, AccountingPost: v.AccountingPost, Amount: v.Amount,
		FromReserve: v.FromReserve, Advance: v.Advance, Currency: v.Currency, Status: v.Status, Source: "payment_center", ReceiptStatus: v.ReceiptStatus, ReceiptID: v.ReceiptID, ReceiptNumber: v.ReceiptNumber,
		SentAt: v.SentAt, ReleasedAt: v.ReleasedAt, CreatedAt: v.CreatedAt,
	}
}
