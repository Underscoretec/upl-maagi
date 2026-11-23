package modules

import (
	"context"
	"encoding/json"
	"time"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// dueInvoicesReaderAdapter bridges the rental DueInvoicesReader port to the
// financial invoice repo's reminder queries (IF-11 G7), mapping InvoiceDueRow →
// the rental InvoiceReminderRow so the rental module stays free of a financial
// import.
type dueInvoicesReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a dueInvoicesReaderAdapter) UpcomingDueInvoices(ctx context.Context, leaseID, tenantID sharedDomain.ID, today time.Time) ([]rentalServices.InvoiceReminderRow, error) {
	rows, err := a.repo.UpcomingDueInvoicesForLease(ctx, leaseID, tenantID, today)
	if err != nil {
		return nil, err
	}
	return toReminderRows(rows), nil
}

func (a dueInvoicesReaderAdapter) OverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, today time.Time) ([]rentalServices.InvoiceReminderRow, error) {
	rows, err := a.repo.OverdueInvoicesForTenant(ctx, tenantID, today)
	if err != nil {
		return nil, err
	}
	return toReminderRows(rows), nil
}

func toReminderRows(rows []financialRepos.InvoiceDueRow) []rentalServices.InvoiceReminderRow {
	out := make([]rentalServices.InvoiceReminderRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, rentalServices.InvoiceReminderRow{
			InvoiceID: r.InvoiceID, LeaseID: r.LeaseID, DueDate: r.DueDate,
			Amount: sharedDomain.Money{Amount: r.Amount, Currency: r.Currency},
		})
	}
	return out
}

// invoiceOutstandingReaderAdapter bridges the rental InvoiceOutstandingReader
// port to the financial invoice repository's per-lease outstanding (IF-7).
// Bootstrap-wired so the rental module stays free of a financial import.
type invoiceOutstandingReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a invoiceOutstandingReaderAdapter) OutstandingForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return a.repo.OutstandingByLease(ctx, leaseID, tenantID)
}

// OutstandingByLeases satisfies the batched half of the
// rentalServices.InvoiceOutstandingReader port (N+1 fix for the
// renter-statements List() seam), delegating straight to the financial
// invoice repo's batched OutstandingByLeases.
func (a invoiceOutstandingReaderAdapter) OutstandingByLeases(ctx context.Context, tenantID sharedDomain.ID, leaseIDs []sharedDomain.ID) (map[string]sharedDomain.Money, error) {
	return a.repo.OutstandingByLeases(ctx, tenantID, leaseIDs)
}

// firstInvoiceStatusReaderAdapter bridges the rental FirstInvoiceStatusReader
// port (Phase 9 — lease-activation-flow design §9) to the financial invoice
// repository, so the invoice-mode activation gate / sub-state computation can
// ask "does this lease's first invoice exist, and is it settled?" without a
// financial import into rental. Reuses GetByLease (already used elsewhere for
// per-lease invoice reads) rather than adding a new query.
type firstInvoiceStatusReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a firstInvoiceStatusReaderAdapter) FirstInvoiceSettled(ctx context.Context, leaseID, tenantID sharedDomain.ID) (found bool, settled bool, err error) {
	invoices, err := a.repo.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return false, false, err
	}
	for _, inv := range invoices {
		if inv.BillingRole != financialDomain.BillingRoleFirst {
			continue
		}
		return true, inv.Status == financialDomain.InvoiceStatusPaid, nil
	}
	return false, false, nil
}

// initialObligationInvoiceReaderAdapter bridges the rental
// InitialObligationInvoiceReader port (Phase 9/10 prep — lease-activation-flow
// design §9/§10) to the financial invoice repository, building the full
// deposit/prepaid-rent/fees + total/paid/outstanding/settled breakdown from an
// invoice-mode lease's first invoice and its line items (classified by
// ItemType, which AddComposedItem stamps from LineKind — "deposit",
// "prepaid_rent", "fee"). Reuses GetByLease rather than adding a new query.
type initialObligationInvoiceReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a initialObligationInvoiceReaderAdapter) FirstInvoiceObligation(ctx context.Context, leaseID, tenantID sharedDomain.ID) (rentalDomain.InitialObligation, bool, error) {
	invoices, err := a.repo.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return rentalDomain.InitialObligation{}, false, err
	}
	for _, inv := range invoices {
		if inv.BillingRole != financialDomain.BillingRoleFirst {
			continue
		}
		currency := inv.TotalAmount.Currency
		ob := rentalDomain.InitialObligation{
			Deposit:     sharedDomain.Money{Currency: currency},
			PrepaidRent: sharedDomain.Money{Currency: currency},
			Fees:        []rentalDomain.InitialObligationFee{},
			Total:       inv.TotalAmount,
			Paid:        inv.PaidAmount,
			Outstanding: inv.OutstandingAmount,
			Settled:     inv.Status == financialDomain.InvoiceStatusPaid,
		}
		for _, item := range inv.Items {
			switch item.Kind {
			case financialDomain.LineKindDeposit:
				ob.Deposit.Amount += item.TotalPrice.Amount
			case financialDomain.LineKindPrepaidRent:
				ob.PrepaidRent.Amount += item.TotalPrice.Amount
			case financialDomain.LineKindFee:
				ob.Fees = append(ob.Fees, rentalDomain.InitialObligationFee{
					Code:   item.Code,
					Label:  item.Description,
					Amount: item.TotalPrice,
				})
			}
		}
		return ob, true, nil
	}
	return rentalDomain.InitialObligation{}, false, nil
}

// invoiceArrearsReaderAdapter bridges the documents assembler's
// InvoiceArrearsReader port to the financial invoice repo's
// ArrearsForLeaseBefore (IF-7), mapping the result to the port's primitives so
// the documents module stays free of a financial import.
type invoiceArrearsReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a invoiceArrearsReaderAdapter) ArrearsBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (int64, time.Time, time.Time, int, error) {
	s, err := a.repo.ArrearsForLeaseBefore(ctx, leaseID, tenantID, before)
	if err != nil {
		return 0, time.Time{}, time.Time{}, 0, err
	}
	return s.Amount, s.FirstPeriod, s.LastPeriod, s.Count, nil
}

// renterCreditBalanceReaderAdapter bridges the rental assembler's
// RenterCreditBalanceReader port to the financial renter-credit repo, so the avis
// can render the renter's standing "Credit carried forward" balance (#494)
// without a financial import into rental. Returns minor units.
type renterCreditBalanceReaderAdapter struct {
	repo financialDomain.RenterCreditRepository
}

func (a renterCreditBalanceReaderAdapter) CreditBalanceForClient(ctx context.Context, clientID, tenantID sharedDomain.ID) (int64, error) {
	bal, err := a.repo.BalanceByClient(ctx, tenantID, clientID)
	if err != nil {
		return 0, err
	}
	return bal.Amount, nil
}

// leaseInvoiceFiguresAdapter bridges the rental LeaseInvoiceFiguresReader port
// to the financial invoice repo's OwnerStatementFiguresForLease (IF-11 G6), so
// the per-lease payment summary reads invoice-ledger figures without a financial
// import into rental.
type leaseInvoiceFiguresAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a leaseInvoiceFiguresAdapter) FiguresForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (int64, int64, int64, int64, error) {
	f, err := a.repo.OwnerStatementFiguresForLease(ctx, leaseID, tenantID, periodStart, periodEnd)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return f.Arrears, f.RentDue, f.Recovered, f.Unpaid, nil
}

// leaseInvoiceSummaryAdapter bridges the rental LeaseInvoiceSummaryReader port
// (Alt A part 2) to the financial invoice repo's fuller per-lease summary figures
// so the payment-summary card reports arrears due now, receipt/overdue counts,
// and a billed-to-date collection rate for invoice-mode leases.
type leaseInvoiceSummaryAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a leaseInvoiceSummaryAdapter) SummaryForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, from, to, asOf time.Time) (rentalServices.LeaseInvoiceSummaryFigures, error) {
	f, err := a.repo.LeaseInvoiceSummaryFiguresForLease(ctx, leaseID, tenantID, from, to, asOf)
	if err != nil {
		return rentalServices.LeaseInvoiceSummaryFigures{}, err
	}
	return rentalServices.LeaseInvoiceSummaryFigures{
		Billed:          f.Billed,
		Collected:       f.Collected,
		BilledToDate:    f.BilledToDate,
		CollectedToDate: f.CollectedToDate,
		ArrearsDue:      f.ArrearsDue,
		ScheduledAhead:  f.ScheduledAhead,
		Expected:        f.Expected,
		Received:        f.Received,
		Overdue:         f.Overdue,
	}, nil
}

// invoiceModeFinancialsAdapter bridges the rental InvoiceModeFinancialsReader
// port to the financial invoice repo's tenant-wide invoice-mode-only totals
// (IF-11 G3), so the agency financial summary includes invoice-mode leases
// without a financial import into rental.
type invoiceModeFinancialsAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a invoiceModeFinancialsAdapter) InvoiceModeTotals(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (int64, int64, int64, error) {
	t, err := a.repo.InvoiceModeTenantTotalsForPeriod(ctx, tenantID, from, to)
	if err != nil {
		return 0, 0, 0, err
	}
	return t.Collected, t.Billed, t.Outstanding, nil
}

// invoiceLeasePaymentsAdapter bridges the rental LeaseInvoicePaymentsReader port
// (IF-11 G5) to the financial invoice repo, mapping an invoice-mode lease's
// invoices to rent-payment rows for the agency per-lease payment ledger view.
// Invoice-mode leases have no rent_payments; the invoice IS the payment record.
type invoiceLeasePaymentsAdapter struct {
	repo *financialRepos.InvoiceRepository
	// allocRepo surfaces each invoice's settlement detail (the payment
	// allocations) so the per-lease view can show one row per invoice with its
	// payments underneath. Optional — a nil repo still renders the invoice rows,
	// just without the settlement journal.
	allocRepo financialDomain.PaymentAllocationRepository
	// pendingPayments (optional) surfaces staged, awaiting-clearance cheque/bank
	// payments on invoice-mode rows — the universal-clearance parity, so the
	// "À l'encaissement" badge + clear action light up exactly as in schedule-mode.
	pendingPayments pendingPaymentReader
}

// pendingPaymentReader is the narrow read port for staged (pending-clearance)
// payments against an invoice. Satisfied by the financial PaymentRepository.
type pendingPaymentReader interface {
	FindPendingByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*financialDomain.Payment, error)
}

func (a invoiceLeasePaymentsAdapter) PaymentsForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	invoices, err := a.repo.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	rows := make([]*rentalDomain.RentPayment, 0, len(invoices))
	for _, inv := range invoices {
		if inv == nil {
			continue
		}
		var allocs []financialDomain.PaymentAllocation
		if a.allocRepo != nil {
			// Best-effort: the row still renders without its settlement journal.
			allocs, _ = a.allocRepo.FindByInvoice(ctx, inv.ID)
		}
		row := invoiceToRentPayment(inv, leaseID, allocs)
		// Universal clearance: if an async cheque/bank payment is staged (pending)
		// against this invoice, surface it as 'pending clearance' (badge + staged
		// amount + the payment id the clear action targets), mirroring schedule-mode.
		if a.pendingPayments != nil && row.Status != rentalDomain.PaymentStatusPaid {
			if pend, perr := a.pendingPayments.FindPendingByInvoice(ctx, inv.ID, tenantID); perr == nil && len(pend) > 0 {
				var staged int64
				method := ""
				for _, p := range pend {
					staged += p.Amount.Amount
					if method == "" {
						method = string(p.PaymentMethod)
					}
				}
				stagedPaymentID := pend[0].ID
				row.ClearanceStatus = rentalDomain.ClearanceStatusPending
				row.PendingAmount = staged
				row.PendingPaymentMethod = method
				row.PaymentID = &stagedPaymentID // the financial payment the clear action settles
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// invoiceToRentPayment maps a financial invoice (+ its allocations) to the
// rent-payment DTO the agency payment list renders. Paid = total − outstanding;
// status is derived from the invoice status and outstanding balance so the list
// matches the schedule-mode semantics agencies already read. The invoice's
// identity + billed period are carried on the transient invoice_* fields, and
// each allocation becomes one Application entry (with the latest date/method
// denormalised onto the row) so single-payment invoices populate the Paid-on /
// Method columns directly and multi-payment invoices expand to the full journal.
func invoiceToRentPayment(inv *financialDomain.Invoice, leaseID sharedDomain.ID, allocs []financialDomain.PaymentAllocation) *rentalDomain.RentPayment {
	paid := inv.TotalAmount
	if !inv.OutstandingAmount.IsZero() {
		if p, err := inv.TotalAmount.Subtract(inv.OutstandingAmount); err == nil {
			paid = p
		}
	}

	// Derive overdue from the due date, not only the stored invoice status: an
	// unpaid invoice whose due date has passed is overdue even if it is still
	// marked `sent` (the status projection can lag). A partially-paid invoice
	// keeps `partial` so its progress stays visible.
	status := rentalDomain.PaymentStatusPending
	switch {
	case inv.OutstandingAmount.IsZero() && !inv.TotalAmount.IsZero():
		status = rentalDomain.PaymentStatusPaid
	case inv.Status == financialDomain.InvoiceStatusOverdue ||
		(paid.IsZero() && !inv.OutstandingAmount.IsZero() && inv.DueDate.Before(time.Now())):
		status = rentalDomain.PaymentStatusOverdue
	case !paid.IsZero():
		status = rentalDomain.PaymentStatusPartial
	}

	invoiceID := inv.ID
	rp := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(inv.ID, sharedDomain.ID{}, sharedDomain.ID{}),
		LeaseID:       leaseID,
		AmountDue:     inv.TotalAmount,
		AmountPaid:    paid,
		DueDate:       inv.DueDate,
		Status:        status,
		PaymentType:   rentalDomain.PaymentTypeRent,
		Source:        "invoice",
		// Carry the invoice id so the agency record-payment modal routes to the
		// invoice-settlement path (keyed on invoice_id + client_id) instead of the
		// schedule-mode processRentPayment(row.id) path, which 404s for invoice rows.
		InvoiceID:     &invoiceID,
		InvoiceNumber: inv.InvoiceNumber,
		PeriodStart:   inv.PeriodStart,
		PeriodEnd:     inv.PeriodEnd,
	}

	if len(allocs) > 0 {
		apps := make([]rentalDomain.Application, 0, len(allocs))
		var latest *time.Time
		latestMethod := ""
		for _, al := range allocs {
			ref := al.ReceiptRef
			if ref == "" {
				ref = al.ID.String()
			}
			apps = append(apps, rentalDomain.Application{
				ReceiptID:      ref,
				ReceivedAt:     al.AppliedAt,
				Amount:         al.Amount,
				Method:         al.Method,
				TransactionRef: al.ReceiptRef,
				RecordedAt:     al.AppliedAt,
			})
			at := al.AppliedAt
			if latest == nil || at.After(*latest) {
				latest = &at
				latestMethod = al.Method
			}
		}
		_ = rp.SetApplications(apps)
		rp.PaidDate = latest
		if latestMethod != "" {
			m := latestMethod
			rp.PaymentMethod = &m
		}
	}

	return rp
}

// invoiceTenantPaymentsAdapter bridges the rental TenantInvoicePaymentsReader
// port (IF-11 G5b) to the financial invoice repo's paginated agency payment
// lists, mapping each invoice row to a rent-payment row. Only reached for an
// all-invoice-mode tenant (the rental service gates on zero rent_payments).
type invoiceTenantPaymentsAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a invoiceTenantPaymentsAdapter) list(ctx context.Context, tenantID sharedDomain.ID, filter string, from, to time.Time, offset, limit int) ([]*rentalDomain.RentPayment, int64, error) {
	rows, total, err := a.repo.AgencyInvoicePayments(ctx, tenantID, filter, from, to, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*rentalDomain.RentPayment, 0, len(rows))
	for _, r := range rows {
		out = append(out, agencyRowToRentPayment(r))
	}
	return out, total, nil
}

func (a invoiceTenantPaymentsAdapter) AllForTenant(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error) {
	return a.list(ctx, tenantID, "all", time.Time{}, time.Time{}, offset, limit)
}

func (a invoiceTenantPaymentsAdapter) OverdueForTenant(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error) {
	return a.list(ctx, tenantID, "overdue", time.Time{}, time.Time{}, offset, limit)
}

func (a invoiceTenantPaymentsAdapter) PendingForTenant(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error) {
	return a.list(ctx, tenantID, "pending", time.Time{}, time.Time{}, offset, limit)
}

func (a invoiceTenantPaymentsAdapter) DueInRangeForTenant(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, offset, limit int) ([]*rentalDomain.RentPayment, int64, error) {
	return a.list(ctx, tenantID, "due_range", from, to, offset, limit)
}

// agencyRowToRentPayment maps a lightweight agency invoice-payment row to the
// rent-payment DTO the agency list renders (mirrors invoiceToRentPayment, from
// primitives). Paid = total − outstanding; status derived from the outstanding
// balance and the invoice status.
func agencyRowToRentPayment(r financialRepos.AgencyInvoicePaymentRow) *rentalDomain.RentPayment {
	currency := r.Currency
	if currency == "" {
		currency = "XOF"
	}
	total := sharedDomain.NewMoneyFromMinorUnits(r.TotalAmount, currency)
	paid := sharedDomain.NewMoneyFromMinorUnits(r.TotalAmount-r.Outstanding, currency)

	status := rentalDomain.PaymentStatusPending
	switch {
	case r.Outstanding <= 0 && r.TotalAmount > 0:
		status = rentalDomain.PaymentStatusPaid
	case string(r.Status) == string(financialDomain.InvoiceStatusOverdue):
		status = rentalDomain.PaymentStatusOverdue
	case r.TotalAmount-r.Outstanding > 0:
		status = rentalDomain.PaymentStatusPartial
	}

	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(r.InvoiceID, sharedDomain.ID{}, sharedDomain.ID{}),
		LeaseID:       r.LeaseID,
		AmountDue:     total,
		AmountPaid:    paid,
		DueDate:       r.DueDate,
		Status:        status,
		PaymentType:   rentalDomain.PaymentTypeRent,
		Source:        "invoice",
	}
}

// renterInvoicePaymentsAdapter bridges the rental RenterInvoicePaymentsReader
// port (IF-11 G2b) to the financial invoice repo, mapping a renter's invoice-mode
// invoices to the renter portal's payment-history DTO. Only reached for a renter
// with zero rent_payments rows (the rental service gates on it).
type renterInvoicePaymentsAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a renterInvoicePaymentsAdapter) RenterPayments(ctx context.Context, renterID, tenantID sharedDomain.ID, filters rentalRepos.PaymentFilters) (*rentalRepos.PaginatedRenterPayments, error) {
	page, limit := filters.Page, filters.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	rows, total, err := a.repo.RenterInvoicePayments(ctx, renterID, tenantID, filters.Year, filters.LeaseID, filters.Status, limit, offset)
	if err != nil {
		return nil, err
	}

	payments := make([]rentalRepos.RenterPaymentDetail, 0, len(rows))
	for _, r := range rows {
		detail := rentalRepos.RenterPaymentDetail{
			PaymentID:     r.InvoiceID,
			LeaseID:       r.LeaseID,
			PropertyName:  r.PropertyName,
			PeriodStart:   r.PeriodStart.Format("2006-01-02"),
			PeriodEnd:     r.PeriodEnd.Format("2006-01-02"),
			DueDate:       r.DueDate.Format("2006-01-02"),
			Amount:        r.Amount,
			Currency:      r.Currency,
			PaidAmount:    r.PaidAmount,
			Balance:       r.Balance,
			Status:        r.Status,
			TotalWithFees: r.Amount, // invoice total already includes any billed fees
			PaymentType:   "rent",
			PaymentMethod: r.PaymentMethod,
		}
		if r.PaymentDate != nil {
			d := r.PaymentDate.Format("2006-01-02")
			detail.PaymentDate = &d
		}
		payments = append(payments, detail)
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int(total) / limit
		if int(total)%limit > 0 {
			totalPages++
		}
	}
	return &rentalRepos.PaginatedRenterPayments{
		Payments:    payments,
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// DashboardPayments builds the renter dashboard's invoice-native next-due and
// recent (last 5) payment cards (IF-11 G2c). Satisfies
// rentalServices.RenterInvoiceDashboardReader on the same adapter as G2b.
func (a renterInvoicePaymentsAdapter) DashboardPayments(ctx context.Context, renterID, tenantID sharedDomain.ID) (*rentalRepos.NextPaymentInfo, []rentalRepos.RecentPaymentInfo, error) {
	var next *rentalRepos.NextPaymentInfo
	if nd, err := a.repo.RenterNextDueInvoice(ctx, renterID, tenantID); err != nil {
		return nil, nil, err
	} else if nd != nil {
		next = &rentalRepos.NextPaymentInfo{
			PaymentID: nd.InvoiceID,
			LeaseID:   nd.LeaseID,
			DueDate:   nd.DueDate.Format("2006-01-02"),
			Amount:    nd.Amount,
			Currency:  nd.Currency,
			Status:    nd.Status,
		}
	}

	rows, _, err := a.repo.RenterInvoicePayments(ctx, renterID, tenantID, 0, nil, "", 5, 0)
	if err != nil {
		return nil, nil, err
	}
	recent := make([]rentalRepos.RecentPaymentInfo, 0, len(rows))
	for _, r := range rows {
		info := rentalRepos.RecentPaymentInfo{
			PaymentID: r.InvoiceID,
			LeaseID:   r.LeaseID,
			Amount:    r.Amount,
			Currency:  r.Currency,
			DueDate:   r.DueDate.Format("2006-01-02"),
			Status:    r.Status,
		}
		if r.PaymentDate != nil {
			d := r.PaymentDate.Format("2006-01-02")
			info.PaymentDate = &d
		}
		recent = append(recent, info)
	}
	return next, recent, nil
}

// invoiceReceiptReaderAdapter bridges the lease-receipt assembler's
// InvoiceReceiptReader port (IF-11 G9) to the financial invoice + allocation
// repos, building a synthetic RentPayment from an invoice-mode lease's invoice
// so its receipt shows the real billed/paid figures (allocations = paid, latest
// applied_at = payment date, method from the allocation/payment) instead of the
// lease-template fallback. Keeps the documents module free of a financial import.
type invoiceReceiptReaderAdapter struct {
	invoiceRepo *financialRepos.InvoiceRepository
	allocRepo   financialDomain.PaymentAllocationRepository
	paymentRepo financialDomain.PaymentRepository
}

func (a invoiceReceiptReaderAdapter) SyntheticPaymentByInvoiceID(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	inv, err := a.invoiceRepo.FindByID(ctx, tenantID, invoiceID)
	if err != nil || inv == nil {
		// Not an invoice: the id may be a completed lease-level payment (paid
		// toward the account, in advance, or through a payment link), which has
		// no invoice of its own.
		return a.syntheticFromAccountPayment(ctx, invoiceID, tenantID), nil
	}
	return a.buildSynthetic(ctx, inv), nil
}

// syntheticFromAccountPayment maps a completed financial payment with a lease
// (contract) and no invoice into the receipt-ready RentPayment, so such payments
// get the same receipt template as invoice payments. Nil when the id is not one.
func (a invoiceReceiptReaderAdapter) syntheticFromAccountPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID) *rentalDomain.RentPayment {
	if a.paymentRepo == nil {
		return nil
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	pay, err := a.paymentRepo.GetByID(ctx, paymentID)
	if err != nil || pay == nil || pay.TenantID != tenantID || pay.Status != financialDomain.PaymentStatusCompleted ||
		pay.ContractID == nil || pay.ContractID.IsEmpty() {
		return nil
	}
	paidAt := pay.UpdatedAt
	if pay.CompletedAt != nil {
		paidAt = *pay.CompletedAt
	}
	method := string(pay.PaymentMethod)
	rp := &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(pay.ID, pay.TenantID, pay.CreatedBy),
		LeaseID:         *pay.ContractID,
		AmountDue:       pay.Amount,
		AmountPaid:      pay.Amount,
		DueDate:         paidAt,
		PaidDate:        &paidAt,
		Status:          rentalDomain.PaymentStatusPaid,
		PaymentType:     rentalDomain.PaymentTypeRent,
		PaymentMethod:   &method,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared,
		Source:          "payment",
	}
	if len(pay.PaymentMethodDetails) > 0 {
		rp.Metadata = json.RawMessage(pay.PaymentMethodDetails)
	}
	return rp
}

func (a invoiceReceiptReaderAdapter) SyntheticPaymentByLeaseMonth(ctx context.Context, leaseID, tenantID sharedDomain.ID, monthStart time.Time) (*rentalDomain.RentPayment, error) {
	invoices, err := a.invoiceRepo.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	monthEnd := monthStart.AddDate(0, 1, 0)
	for _, inv := range invoices {
		if inv == nil {
			continue
		}
		// Match the invoice covering this month by period_start, falling back to
		// due date when the invoice carries no period.
		anchor := inv.DueDate
		if inv.PeriodStart != nil {
			anchor = *inv.PeriodStart
		}
		if !anchor.Before(monthStart) && anchor.Before(monthEnd) {
			return a.buildSynthetic(ctx, inv), nil
		}
	}
	return nil, nil
}

// buildSynthetic maps a financial invoice (+ its allocations) into the
// receipt-ready RentPayment the assembler's buildTemplateData already knows how
// to render.
func (a invoiceReceiptReaderAdapter) buildSynthetic(ctx context.Context, inv *financialDomain.Invoice) *rentalDomain.RentPayment {
	leaseID := sharedDomain.ID{}
	if inv.LeaseID != nil {
		leaseID = *inv.LeaseID
	} else if inv.ContractID != nil {
		leaseID = *inv.ContractID
	}

	// Paid = Σ allocations; payment date = latest applied_at; method from the
	// latest allocation (fallback to its payment).
	paid := sharedDomain.NewMoneyFromMinorUnits(0, inv.TotalAmount.Currency)
	var paidDate *time.Time
	method := ""
	var latestPaymentID sharedDomain.ID
	if allocs, err := a.allocRepo.FindByInvoice(ctx, inv.ID); err == nil {
		for _, al := range allocs {
			paid = sharedDomain.Money{Amount: paid.Amount + al.Amount.Amount, Currency: inv.TotalAmount.Currency}
			at := al.AppliedAt
			if paidDate == nil || at.After(*paidDate) {
				d := at
				paidDate = &d
				if al.Method != "" {
					method = al.Method
				}
				latestPaymentID = al.PaymentID
			}
		}
	}

	rp := &rentalDomain.RentPayment{
		AggregateRoot:   sharedDomain.NewAggregateRoot(inv.ID, inv.TenantID, inv.CreatedBy),
		LeaseID:         leaseID,
		AmountDue:       inv.TotalAmount,
		AmountPaid:      paid,
		DueDate:         inv.DueDate,
		PaidDate:        paidDate,
		Status:          rentalDomain.PaymentStatusPaid,
		PaymentType:     rentalDomain.PaymentTypeRent,
		ClearanceStatus: rentalDomain.ClearanceStatusCleared,
		Source:          "invoice",
	}

	// Method + cheque details: prefer the allocation's method; enrich from the
	// payment record (method label + cheque metadata + recorder for agent name).
	if !latestPaymentID.IsEmpty() && a.paymentRepo != nil {
		if pay, err := a.paymentRepo.GetByID(ctx, latestPaymentID); err == nil && pay != nil {
			if method == "" {
				method = string(pay.PaymentMethod)
			}
			if !pay.CreatedBy.IsEmpty() {
				rp.CreatedBy = pay.CreatedBy
			}
			if len(pay.PaymentMethodDetails) > 0 {
				// The cheque-details keys (cheque_bank/cheque_number/cheque_scan_id)
				// match rentalDomain.GetChequeDetails; pass the JSON straight through.
				rp.Metadata = json.RawMessage(pay.PaymentMethodDetails)
			}
		}
	}
	if method != "" {
		m := method
		rp.PaymentMethod = &m
	}
	return rp
}

// statementOpenInvoicesReaderAdapter bridges the financial RenterStatementIssuer's
// StatementOpenInvoicesReader port to the invoice repo's OpenInvoicesForLeaseBefore,
// mapping repositories.OpenInvoiceRef → the service-layer OpenInvoiceLine so the
// issuer depends on the application-layer port, not the infrastructure package.
type statementOpenInvoicesReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a statementOpenInvoicesReaderAdapter) OpenInvoicesForLeaseBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) ([]financialServices.OpenInvoiceLine, error) {
	refs, err := a.repo.OpenInvoicesForLeaseBefore(ctx, leaseID, tenantID, before)
	if err != nil {
		return nil, err
	}
	out := make([]financialServices.OpenInvoiceLine, 0, len(refs))
	for _, r := range refs {
		out = append(out, financialServices.OpenInvoiceLine{
			InvoiceID:     r.InvoiceID,
			InvoiceNumber: r.InvoiceNumber,
			PeriodStart:   r.PeriodStart,
			Outstanding:   r.Outstanding,
		})
	}
	return out, nil
}

// statementNumberReaderAdapter bridges the documents assembler's
// StatementNumberReader port to the financial renter-statement repo's
// FindByLeasePeriod, so the avis d'échéance renders the official statement number
// (AV-…) as its N°. Returns found=false when no statement has been issued for the
// period (the assembler then falls back to the invoice number).
type statementNumberReaderAdapter struct {
	repo financialDomain.RenterStatementRepository
}

// newStatementNumberReaderAdapter builds the adapter from a repository-registry
// value, so the documents bootstrap can wire it without importing the financial
// domain package. ok=false when the value is not a RenterStatementRepository.
func newStatementNumberReaderAdapter(raw interface{}) (statementNumberReaderAdapter, bool) {
	repo, ok := raw.(financialDomain.RenterStatementRepository)
	return statementNumberReaderAdapter{repo: repo}, ok
}

func (a statementNumberReaderAdapter) StatementNumberForLeasePeriod(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart time.Time) (string, bool, error) {
	s, err := a.repo.FindByLeasePeriod(ctx, leaseID, tenantID, periodStart)
	if err != nil {
		return "", false, err
	}
	if s == nil {
		return "", false, nil
	}
	return s.StatementNumber, true, nil
}

// ownerStatementInvoiceReaderAdapter bridges the owner-statement aggregator's
// OwnerStatementInvoiceReader port to the financial invoice repo's
// OwnerStatementFiguresForLease (IF-7), mapping the struct to the port's
// primitives so the owner module stays free of a financial import.
type ownerStatementInvoiceReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a ownerStatementInvoiceReaderAdapter) OwnerStatementFiguresForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (ownerAggregator.MonthlyLeaseFigures, error) {
	f, err := a.repo.OwnerStatementFiguresForLease(ctx, leaseID, tenantID, periodStart, periodEnd)
	if err != nil {
		return ownerAggregator.MonthlyLeaseFigures{}, err
	}
	return ownerAggregator.MonthlyLeaseFigures{
		Arrears:                 f.Arrears,
		RentDue:                 f.RentDue,
		Recovered:               f.Recovered,
		CommissionableRecovered: f.CommissionableRecovered,
		Unpaid:                  f.Unpaid,
		PostedCommission:        f.PostedCommission,
		HasPostedCommission:     f.HasPostedCommission,
	}, nil
}

// OwnerStatementFiguresForLeaseMonths satisfies the aggregator's optional
// BatchedOwnerStatementInvoiceReader capability — one query returns all 12
// months, so the annual owner statement avoids the per-month invoice fan-out.
func (a ownerStatementInvoiceReaderAdapter) OwnerStatementFiguresForLeaseMonths(ctx context.Context, leaseID, tenantID sharedDomain.ID, year int) ([12]ownerAggregator.MonthlyLeaseFigures, error) {
	f, err := a.repo.OwnerStatementFiguresForLeaseMonths(ctx, leaseID, tenantID, year)
	if err != nil {
		return [12]ownerAggregator.MonthlyLeaseFigures{}, err
	}
	var out [12]ownerAggregator.MonthlyLeaseFigures
	for i := range f {
		out[i] = ownerAggregator.MonthlyLeaseFigures{
			Arrears:                 f[i].Arrears,
			RentDue:                 f[i].RentDue,
			Recovered:               f[i].Recovered,
			CommissionableRecovered: f[i].CommissionableRecovered,
			Unpaid:                  f[i].Unpaid,
			PostedCommission:        f[i].PostedCommission,
			HasPostedCommission:     f[i].HasPostedCommission,
		}
	}
	return out, nil
}

// latestAvisInvoicesReaderAdapter bridges the eager avis-generation batch's
// LatestAvisInvoicesReader port to the invoice repo's
// LatestRecurringInvoicesForTenant, mapping repositories.LatestRecurringInvoiceRef
// → the service-layer LatestInvoiceRef so the batch service depends on the
// application-layer port, not the infrastructure package.
type latestAvisInvoicesReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a latestAvisInvoicesReaderAdapter) LatestRecurringInvoicesForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]financialServices.LatestInvoiceRef, error) {
	refs, err := a.repo.LatestRecurringInvoicesForTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]financialServices.LatestInvoiceRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, financialServices.LatestInvoiceRef{LeaseID: r.LeaseID, InvoiceID: r.InvoiceID})
	}
	return out, nil
}

// NewRentalLeaseArrearsResolver builds a LeaseArrearsResolver wired with the
// invoice-ledger outstanding reader when the financial invoice repository is
// registered — the same wiring RentalModule.RegisterRoutes uses for the
// renter portal (IF-7). Exported for reuse by other bootstrap call sites that
// need the same per-lease outstanding (e.g. the renter statements Source,
// registerStatementsRoutes in cmd/api/register_routes.go) without duplicating
// the invoice-repo type assertion.
func NewRentalLeaseArrearsResolver(app *bootstrap.Application) *rentalServices.LeaseArrearsResolver {
	resolver := rentalServices.NewLeaseArrearsResolver(
		rentalRepos.NewLeaseRepositoryWithStoreHydration(app.PilotPgxPool),
		rentalRepos.NewRentPaymentRepository(app.PilotPgxPool),
	)
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			resolver = resolver.WithInvoiceReader(invoiceOutstandingReaderAdapter{repo: concreteInv})
		}
	}
	return resolver
}

// renterLedgerInvoiceReaderAdapter bridges the Renter Account Statement
// reader's RenterLedgerInvoiceReader port
// (financial/application/services.RenterAccountStatementReader, build-order
// step 2) to the financial invoice repository. GetByLease and
// OutstandingByLease delegate directly (their signatures already match);
// ArrearsBefore narrows ArrearsForLeaseBefore's LeaseArrearsBefore struct down
// to just the amount the ledger reader needs.
type renterLedgerInvoiceReaderAdapter struct {
	repo *financialRepos.InvoiceRepository
}

func (a renterLedgerInvoiceReaderAdapter) GetByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*financialDomain.Invoice, error) {
	return a.repo.GetByLease(ctx, leaseID, tenantID)
}

func (a renterLedgerInvoiceReaderAdapter) OutstandingByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return a.repo.OutstandingByLease(ctx, leaseID, tenantID)
}

func (a renterLedgerInvoiceReaderAdapter) ArrearsBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (sharedDomain.Money, error) {
	s, err := a.repo.ArrearsForLeaseBefore(ctx, leaseID, tenantID, before)
	if err != nil {
		return sharedDomain.Money{}, err
	}
	return sharedDomain.Money{Amount: s.Amount, Currency: "XOF"}, nil
}

// renterAccountLedgerReaderAdapter bridges the rental module's
// RenterAccountLedgerReader port to the financial RenterAccountStatementReader
// (build-order step 2), translating the financial-shaped ledger DTO into the
// rental-shaped one so the rental module never imports the financial package.
type renterAccountLedgerReaderAdapter struct {
	reader *financialServices.RenterAccountStatementReader
}

func (a renterAccountLedgerReaderAdapter) ComputeLedger(
	ctx context.Context,
	tenantID, leaseID, clientID sharedDomain.ID,
	opts rentalServices.LedgerOptions,
) (*rentalServices.RenterAccountLedger, error) {
	ledger, err := a.reader.ComputeLedger(ctx, tenantID, leaseID, clientID, financialServices.LedgerOptions{
		From: opts.From,
		To:   opts.To,
	})
	if err != nil {
		return nil, err
	}
	out := &rentalServices.RenterAccountLedger{
		OpeningBalance:  ledger.OpeningBalance,
		TotalCharged:    ledger.TotalCharged,
		TotalPaid:       ledger.TotalPaid,
		ClosingBalance:  ledger.ClosingBalance,
		Currency:        ledger.Currency,
		CreditAvailable: ledger.CreditAvailable,
	}
	out.Transactions = make([]rentalServices.LedgerTxn, 0, len(ledger.Transactions))
	for _, t := range ledger.Transactions {
		out.Transactions = append(out.Transactions, rentalServices.LedgerTxn{
			Date:      t.Date,
			DocType:   t.DocType,
			Reference: t.Reference,
			Label:     t.Label,
			Debit:     t.Debit,
			Credit:    t.Credit,
			Balance:   t.Balance,
		})
	}
	return out, nil
}
