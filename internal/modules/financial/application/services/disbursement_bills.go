package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// A vendor is paid through a disbursement that names the approved bills (expenses) it settles; its
// amount is their total. While the disbursement is under way the bills can't be paid again. When it
// is sent, each bill is marked paid and its payment posted (the expense payment, which clears what
// the agency owes the vendor), in place of a disbursement posting. Cancelling or failing the
// disbursement releases the bills.

// BillForPayment is a bill locked while a vendor disbursement is created.
type BillForPayment struct {
	ID        sharedDomain.ID
	VendorID  *sharedDomain.ID
	Status    string
	Amount    int64
	Currency  string
	Accrued   bool
	InPayment bool
}

// DisbursementBill is a bill paid by a disbursement.
type DisbursementBill struct {
	ExpenseID     string `json:"expense_id"`
	Reference     string `json:"reference"`
	Description   string `json:"description"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	ExpenseStatus string `json:"expense_status"`
	Released      bool   `json:"released"`
}

// OpenBillPayment is the disbursement under way that pays a bill.
type OpenBillPayment struct {
	DisbursementID     string `json:"disbursement_id"`
	DisbursementStatus string `json:"disbursement_status"`
}

// DisbursementBillStore keeps which bills each vendor disbursement pays. Every method joins the
// caller's transaction. Implemented by *repositories.DisbursementBillRepository.
type DisbursementBillStore interface {
	LockBillsForPayment(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) ([]BillForPayment, error)
	AddBills(ctx context.Context, tenantID, disbursementID sharedDomain.ID, bills []BillForPayment) error
	ListBills(ctx context.Context, tenantID sharedDomain.ID, disbursementIDs []sharedDomain.ID) (map[string][]DisbursementBill, error)
	OpenPayments(ctx context.Context, tenantID sharedDomain.ID, expenseIDs []sharedDomain.ID) (map[string]OpenBillPayment, error)
	Release(ctx context.Context, tenantID, disbursementID sharedDomain.ID) error
}

// BillPaymentByDisbursement is how a disbursement paid a bill.
type BillPaymentByDisbursement struct {
	PaidAt    time.Time
	Channel   string
	Reference string
}

// disbursementBillPayer marks a bill paid when the disbursement that pays it is sent, and posts the
// payment. Implemented by *ExpenseService.
type disbursementBillPayer interface {
	PayFromDisbursement(ctx context.Context, expenseID sharedDomain.ID, req BillPaymentByDisbursement, tenantID, actorID sharedDomain.ID) (*sharedDomain.ID, error)
}

// WithBills lets vendor disbursements pay approved bills. Without it a vendor disbursement can't be
// created (it would post as a new cost rather than a payment).
func (s *DisbursementService) WithBills(store DisbursementBillStore, payer disbursementBillPayer) *DisbursementService {
	s.bills, s.billPayer = store, payer
	return s
}

// checkBills validates the bills a vendor disbursement pays: all found, approved and not being paid
// already, from this vendor, in the disbursement's currency, adding up to its amount.
func checkBills(bills []BillForPayment, want int, vendorID sharedDomain.ID, amount sharedDomain.Money) error {
	if len(bills) != want {
		return sharedDomain.NewDomainError("bill_not_found", "a bill to pay was not found")
	}
	var total int64
	for _, b := range bills {
		switch {
		case b.Status != string(domain.ExpenseStatusApproved) || !b.Accrued:
			return sharedDomain.NewDomainError("bill_not_approved", "only approved bills can be paid")
		case b.InPayment:
			return sharedDomain.NewDomainError("bill_payment_in_progress", "a bill is already being paid")
		case b.VendorID == nil || *b.VendorID != vendorID:
			return sharedDomain.NewDomainError("bill_vendor_mismatch", "every bill must be from this vendor")
		case b.Currency != amount.Currency:
			return sharedDomain.NewDomainError("bill_currency_mismatch", "every bill must be in the payment's currency")
		}
		total += b.Amount
	}
	if total != amount.Amount {
		return sharedDomain.NewDomainError("bill_amount_mismatch", "the amount must be the total of the bills")
	}
	return nil
}

// uniqueIDs drops repeated ids.
func uniqueIDs(ids []sharedDomain.ID) []sharedDomain.ID {
	seen := make(map[sharedDomain.ID]bool, len(ids))
	out := make([]sharedDomain.ID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// openBills returns the bills a disbursement pays and has not released.
func (s *DisbursementService) openBills(ctx context.Context, tenantID, id sharedDomain.ID) ([]DisbursementBill, error) {
	if s.bills == nil {
		return nil, nil
	}
	all, err := s.bills.ListBills(ctx, tenantID, []sharedDomain.ID{id})
	if err != nil {
		return nil, err
	}
	open := make([]DisbursementBill, 0, len(all[id.String()]))
	for _, b := range all[id.String()] {
		if !b.Released {
			open = append(open, b)
		}
	}
	return open, nil
}

// BillsFor returns the bills each disbursement pays (released ones included), for the API.
func (s *DisbursementService) BillsFor(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]DisbursementBill, error) {
	if s.bills == nil || len(ids) == 0 {
		return map[string][]DisbursementBill{}, nil
	}
	return s.bills.ListBills(ctx, tenantID, ids)
}

// payBills marks each bill paid and posts its payment when the disbursement is sent. It returns the
// first payment's ledger transaction, which the disbursement keeps.
func (s *DisbursementService) payBills(txCtx context.Context, d *domain.Disbursement, bills []DisbursementBill, reference string, tenantID, userID sharedDomain.ID) (*sharedDomain.ID, error) {
	if s.billPayer == nil {
		return nil, sharedDomain.NewDomainError("bill_payment_unavailable", "bills cannot be paid right now")
	}
	var first *sharedDomain.ID
	for _, b := range bills {
		expenseID, err := sharedDomain.ParseID(b.ExpenseID)
		if err != nil {
			return nil, err
		}
		txID, err := s.billPayer.PayFromDisbursement(txCtx, expenseID, BillPaymentByDisbursement{
			PaidAt: time.Now().UTC(), Channel: string(d.Method), Reference: reference,
		}, tenantID, userID)
		if err != nil {
			return nil, err
		}
		if first == nil {
			first = txID
		}
	}
	return first, nil
}
