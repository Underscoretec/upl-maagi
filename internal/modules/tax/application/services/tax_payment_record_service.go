package services

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_payment_record_service.go — property tax redesign P0.4f, payments to the tax authority made outside the
// Payment Center: a payment the owner made directly, the paid to date of the migration, and what a later receipt
// or payment does to the opening payment of a DGI account statement. None of them moves cash in MAAGI, so none
// posts to the ledger or touches the owner's tax reserve (F5). A payment by the owner counts at once and shows
// "receipt missing" until its receipt is in (F6).

// OwnerPaymentAllocationInput is an instalment a payment by the owner pays, with the amount.
type OwnerPaymentAllocationInput struct {
	InstallmentID sharedDomain.ID `json:"installment_id" validate:"required"`
	Amount        int64           `json:"amount" validate:"gt=0"`
}

// RecordOwnerPaymentRequest records a payment the owner made directly to the tax authority. The agency chooses the
// instalments it pays (allocations), on this tax file or another of the same taxpayer; without allocations the
// amount pays this tax file's instalments in due date order.
type RecordOwnerPaymentRequest struct {
	Date time.Time `json:"date" validate:"required"`
	// Amount is in minor units of the tax file's currency.
	Amount int64 `json:"amount" validate:"gt=0"`
	// AccountingPost is where the owner paid (the number as printed on the receipt).
	AccountingPost string `json:"accounting_post" validate:"omitempty,max=64"`
	// ReceiptNumber is the DGI receipt's number; optional at entry, the payment shows "receipt missing" without it.
	ReceiptNumber string                        `json:"receipt_number" validate:"omitempty,max=100"`
	Notes         string                        `json:"notes" validate:"omitempty,max=1000"`
	Allocations   []OwnerPaymentAllocationInput `json:"allocations" validate:"max=200,dive"`
}

// RecordPaidToDateRequest records what the owner paid to date when no statement is at hand.
type RecordPaidToDateRequest struct {
	Date   time.Time `json:"date" validate:"required"`
	Amount int64     `json:"amount" validate:"gt=0"`
}

// PaymentAppliedResponse is an instalment a payment paid.
type PaymentAppliedResponse struct {
	InstallmentID sharedDomain.ID `json:"installment_id"`
	DossierID     sharedDomain.ID `json:"dossier_id"`
	FiscalYear    int             `json:"fiscal_year"`
	Number        int             `json:"instalment_number"`
	Amount        int64           `json:"amount"`
}

// RecordedPaymentResponse says what a payment recorded outside the Payment Center did.
type RecordedPaymentResponse struct {
	// PaymentID names the payment (cancel_payment takes it); empty when nothing was written.
	PaymentID     *sharedDomain.ID         `json:"payment_id,omitempty"`
	Source        string                   `json:"source"`
	Amount        int64                    `json:"amount"`
	Currency      string                   `json:"currency"`
	ReceiptStatus string                   `json:"receipt_status,omitempty"`
	Applied       []PaymentAppliedResponse `json:"applied"`
	// ReplacedOpening is what the payment took over from the opening payment of a DGI account statement (F2).
	ReplacedOpening int64 `json:"replaced_opening_payment"`
	// Held is what MAAGI held for the file before a paid to date.
	Held int64 `json:"held,omitempty"`
}

// OutsidePaymentResponse is a payment written outside the Payment Center, as the tax file lists it.
type OutsidePaymentResponse struct {
	ID sharedDomain.ID `json:"id"`
	// PaymentID ties the rows of one payment by the owner; cancel_payment takes it.
	PaymentID         *sharedDomain.ID `json:"payment_id,omitempty"`
	Source            string           `json:"source"`
	Status            string           `json:"status"`
	InstallmentID     *sharedDomain.ID `json:"installment_id,omitempty"`
	InstallmentNumber int              `json:"instalment_number,omitempty"`
	DueDate           *time.Time       `json:"due_date,omitempty"`
	FiscalYear        int              `json:"fiscal_year"`
	Amount            int64            `json:"amount"`
	Currency          string           `json:"currency"`
	PaymentDate       time.Time        `json:"payment_date"`
	AccountingPost    string           `json:"accounting_post,omitempty"`
	ReceiptNumber     string           `json:"receipt_number,omitempty"`
	// ReceiptStatus is missing, received or verified for a payment by the owner, statement for an opening payment
	// backed by the statement; empty for a paid to date (to confirm with a statement).
	ReceiptStatus string           `json:"receipt_status,omitempty"`
	StatementID   *sharedDomain.ID `json:"statement_id,omitempty"`
	// ReceiptID is the receipt that proves the payment; ReceiptNumber is then that receipt's number.
	ReceiptID *sharedDomain.ID `json:"receipt_id,omitempty"`
	// CountsAsPaid is false for a payment in progress or cancelled.
	CountsAsPaid bool `json:"counts_as_paid"`
	// Cancellable: a payment by the owner whose receipt is not verified.
	Cancellable bool `json:"cancellable"`
	// ReplacedAmount is what later payments took over from an opening payment.
	ReplacedAmount int64     `json:"replaced_amount"`
	CreatedAt      time.Time `json:"created_at"`
}

// TaxPaymentRecordService records the payments written outside the Payment Center.
type TaxPaymentRecordService struct {
	dossiers interfaces.DossierRepository
	records  interfaces.TaxPaymentRecordRepository
	locks    interfaces.TaxPaymentAllocationRepository
	receipts interfaces.OwnerPaymentReceipts // nil: a receipt number typed with a payment gets no receipt record
	tx       persistence.TxManager
	events   EventSaver // nil: no event
	now      func() time.Time
}

// NewTaxPaymentRecordService builds the service. events may be nil.
func NewTaxPaymentRecordService(dossiers interfaces.DossierRepository, records interfaces.TaxPaymentRecordRepository,
	locks interfaces.TaxPaymentAllocationRepository, tx persistence.TxManager, events EventSaver) *TaxPaymentRecordService {
	return &TaxPaymentRecordService{dossiers: dossiers, records: records, locks: locks, tx: tx, events: events, now: time.Now}
}

func recordError(code, msg string) error { return domain.NewFiscalError(code, msg) }

func notVoid(status string) bool { return status != "cancelled" && status != "waived" }

// heldPaid is what MAAGI holds as paid for a tax file: what its instalments are paid (payments, sent Payment
// Center allocations and opening payments, all recomputed into the instalments) and the credits of renter
// withholding, which the DGI books as paid. Relief is not paid, so it is left out.
func heldPaid(d *interfaces.DossierDetail) int64 {
	var held int64
	for _, o := range d.Obligations {
		if notVoid(o.Status) {
			held += o.Paid
		}
	}
	for _, c := range d.Credits {
		if c.Source == domain.TaxCreditSourceRenterWithholding {
			held += c.Amount
		}
	}
	return held
}

// instalmentRooms is what each instalment of the tax file can still take.
func instalmentRooms(d *interfaces.DossierDetail) []domain.InstalmentRoom {
	rooms := make([]domain.InstalmentRoom, 0, len(d.Obligations))
	for _, o := range d.Obligations {
		if notVoid(o.Status) && o.Amount > o.Paid {
			rooms = append(rooms, domain.InstalmentRoom{ID: o.ID, DueDate: o.DueDate, Number: o.Number, Room: o.Amount - o.Paid})
		}
	}
	return rooms
}

// fileRemaining is what MAAGI shows as still to pay on the tax file itself: its instalments less what they are
// paid and the credits applied (held credits are not), never below zero. Arrears carried in are not part of it.
func fileRemaining(d *interfaces.DossierDetail) int64 {
	var owed, paid, credits int64
	for _, o := range d.Obligations {
		if notVoid(o.Status) {
			owed += o.Amount
			paid += o.Paid
		}
	}
	for _, c := range d.Credits {
		if !creditHeld(c, d.Assessments) {
			credits += c.Amount
		}
	}
	if left := owed - paid - credits; left > 0 {
		return left
	}
	return 0
}

func quarterOf(t time.Time) *int {
	q := (int(t.Month())-1)/3 + 1
	return &q
}

func shortID(id sharedDomain.ID) string {
	s := strings.ReplaceAll(id.String(), "-", "")
	if len(s) > 8 {
		s = s[:8]
	}
	return s
}

func (s *TaxPaymentRecordService) loadOpenDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) (*interfaces.DossierDetail, error) {
	d, err := s.dossiers.GetDossier(ctx, tenantID, dossierID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if d.Dossier.Status == domain.DossierClosed || d.FiscalYearStatus == string(domain.FiscalYearClosed) {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierClosed, "the tax file is closed")
	}
	if d.Dossier.TaxpayerProfileID == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierTaxpayerRequired, "the tax file has no taxpayer profile")
	}
	return d, nil
}

// paymentLine is an amount applied to an instalment (locked).
type paymentLine struct {
	inst   interfaces.InstallmentForAllocation
	amount int64
}

// WithReceipts sets the receipts a payment by the owner typed with a receipt number gets, and loses when cancelled.
func (s *TaxPaymentRecordService) WithReceipts(r interfaces.OwnerPaymentReceipts) *TaxPaymentRecordService {
	s.receipts = r
	return s
}

// RecordOwnerPayment records a payment the owner made directly: one payment row per instalment it pays (source
// owner_direct, paid by the owner, no ledger leg), the instalments' paid amounts recomputed and
// tax.payment.recorded raised per tax file. It takes over the opening payment of a DGI account statement the
// tax file holds (F2). The owner's tax reserve is not touched.
func (s *TaxPaymentRecordService) RecordOwnerPayment(ctx context.Context, tenantID, dossierID sharedDomain.ID, req RecordOwnerPaymentRequest, userID sharedDomain.ID) (*RecordedPaymentResponse, error) {
	if req.Amount <= 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidAmount, "the amount must be positive")
	}
	var out *RecordedPaymentResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		d, err := s.loadOpenDossier(ctx, tenantID, dossierID)
		if err != nil {
			return err
		}
		lines, err := s.ownerPaymentLines(ctx, tenantID, d, req)
		if err != nil {
			return err
		}
		group := sharedDomain.NewID()
		receiptStatus := domain.ReceiptMissing
		receipt := strings.TrimSpace(req.ReceiptNumber)
		if receipt != "" {
			receiptStatus = domain.ReceiptReceived
		}
		paidOn := req.Date.UTC()
		post := domain.NormalizeAccountingPost(req.AccountingPost)
		records := make([]*interfaces.TaxPaymentRecord, 0, len(lines))
		out = &RecordedPaymentResponse{PaymentID: &group, Source: domain.PaymentSourceOwnerDirect, Amount: req.Amount, Currency: d.Dossier.Currency,
			ReceiptStatus: receiptStatus, Applied: []PaymentAppliedResponse{}}
		byDossier := map[sharedDomain.ID]int64{}
		instByDossier := map[sharedDomain.ID][]sharedDomain.ID{}
		var dossierOrder []sharedDomain.ID
		var recompute []sharedDomain.ID
		for i, l := range lines {
			id := l.inst.ID
			records = append(records, &interfaces.TaxPaymentRecord{
				ID:       sharedDomain.IDFromName("tax_owner_payment:" + tenantID.String() + ":" + group.String() + ":" + id.String()),
				TenantID: tenantID, ProfileID: *d.Dossier.TaxpayerProfileID, DossierID: l.inst.DossierID, InstallmentID: &id, GroupID: &group,
				Source: domain.PaymentSourceOwnerDirect, Status: string(domain.PaymentStatusCompleted),
				Number: "OWN-" + shortID(group) + "-" + strconv.Itoa(i+1), Amount: l.amount, Currency: l.inst.Currency, PaidOn: paidOn,
				PaidBy: "owner", AccountingPost: post, ReceiptNumber: receipt, ReceiptStatus: receiptStatus, TaxYear: l.inst.FiscalYear,
				Quarter: quarterOf(l.inst.DueDate), Notes: strings.TrimSpace(req.Notes), CreatedBy: userID,
			})
			if _, ok := byDossier[l.inst.DossierID]; !ok {
				dossierOrder = append(dossierOrder, l.inst.DossierID)
			}
			byDossier[l.inst.DossierID] += l.amount
			instByDossier[l.inst.DossierID] = append(instByDossier[l.inst.DossierID], id)
			recompute = append(recompute, id)
			out.Applied = append(out.Applied, PaymentAppliedResponse{InstallmentID: id, DossierID: l.inst.DossierID, FiscalYear: l.inst.FiscalYear,
				Number: l.inst.Number, Amount: l.amount})
		}
		// F2: a statement's opening payment stood for this payment; it gives way instead of adding to it.
		for _, did := range dossierOrder {
			replaced, touched, err := s.records.ReplaceOpeningPayments(ctx, tenantID, did, "owner_payment:"+group.String(), byDossier[did])
			if err != nil {
				return err
			}
			out.ReplacedOpening += replaced
			recompute = append(recompute, touched...)
		}
		if _, err := s.records.Insert(ctx, records); err != nil {
			return err
		}
		if err := s.records.RecomputeInstallments(ctx, tenantID, recompute); err != nil {
			return err
		}
		if receipt != "" && s.receipts != nil {
			rows := make([]interfaces.OwnerPaymentReceiptRow, 0, len(records))
			for _, rec := range records {
				rows = append(rows, interfaces.OwnerPaymentReceiptRow{PaymentID: rec.ID, Amount: rec.Amount})
			}
			if err := s.receipts.RecordForOwnerPayment(ctx, interfaces.OwnerPaymentReceiptInput{TenantID: tenantID, Number: receipt, Date: paidOn,
				AccountingPost: post, TaxpayerProfileID: *d.Dossier.TaxpayerProfileID, Currency: d.Dossier.Currency, Amount: req.Amount, Rows: rows, By: userID}); err != nil {
				return err
			}
		}
		return s.raisePaymentRecorded(ctx, domain.PaymentSourceOwnerDirect, tenantID, group, d.Dossier.TaxpayerOwnerID, dossierOrder, instByDossier, byDossier, d.Dossier.Currency, userID, paidOn)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ownerPaymentLines resolves what the payment pays: the allocations as given, or the owner's instalments in due
// date order, then locks and checks them.
func (s *TaxPaymentRecordService) ownerPaymentLines(ctx context.Context, tenantID sharedDomain.ID, d *interfaces.DossierDetail, req RecordOwnerPaymentRequest) ([]paymentLine, error) {
	type want struct {
		id     sharedDomain.ID
		amount int64
	}
	var wants []want
	if len(req.Allocations) > 0 {
		var sum int64
		seen := map[sharedDomain.ID]bool{}
		for _, a := range req.Allocations {
			if a.InstallmentID.IsZero() || a.Amount <= 0 || seen[a.InstallmentID] {
				return nil, recordError(domain.ErrCodePaymentInvalidAllocation, "each instalment is named once with a positive amount")
			}
			seen[a.InstallmentID] = true
			sum += a.Amount
			wants = append(wants, want{a.InstallmentID, a.Amount})
		}
		if sum != req.Amount {
			return nil, recordError(domain.ErrCodePaymentInvalidAllocation, "the allocations must add up to the amount")
		}
	} else {
		candidates, err := s.records.ListPayableInstalments(ctx, tenantID, d.Dossier.TaxpayerOwnerID, d.Dossier.TaxableAssetID, d.CountryCode, d.FiscalYear)
		if err != nil {
			return nil, err
		}
		left := req.Amount
		for _, c := range candidates {
			if left <= 0 {
				break
			}
			if c.DossierID != d.Dossier.ID {
				continue // the agency chooses another file's instalments explicitly
			}
			take := c.Room
			if take > left {
				take = left
			}
			wants = append(wants, want{c.ID, take})
			left -= take
		}
		if left > 0 {
			return nil, recordError(domain.ErrCodePaymentOverallocated, "the amount is more than this tax file's instalments still owe")
		}
	}
	ids := make([]sharedDomain.ID, len(wants))
	for i, w := range wants {
		ids[i] = w.id
	}
	locked, err := s.locks.LockInstallmentsForAllocation(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	if len(locked) != len(ids) {
		return nil, recordError(domain.ErrCodePaymentObligationNotFound, "an instalment to pay was not found")
	}
	byID := make(map[sharedDomain.ID]interfaces.InstallmentForAllocation, len(locked))
	for _, inst := range locked {
		byID[inst.ID] = inst
	}
	post := domain.NormalizeAccountingPost(req.AccountingPost)
	lines := make([]paymentLine, 0, len(wants))
	for _, w := range wants {
		inst := byID[w.id]
		switch {
		case inst.OwnerID != d.Dossier.TaxpayerOwnerID:
			return nil, recordError(domain.ErrCodePaymentInvalidAllocation, "an instalment belongs to another taxpayer")
		case inst.Status == "paid" || inst.Status == "cancelled" || inst.Status == "waived":
			return nil, recordError(domain.ErrCodePaymentObligationNotPayable, "an instalment is paid, cancelled or waived")
		case inst.Currency != "" && d.Dossier.Currency != "" && inst.Currency != d.Dossier.Currency:
			return nil, recordError(domain.ErrCodePaymentCurrencyMismatch, "every instalment must be in the tax file's currency")
		case post != "" && inst.AccountingPost != "" && inst.AccountingPost != post:
			return nil, recordError(domain.ErrCodePaymentMixedPosts, "an instalment is at another accounting post")
		case w.amount > inst.Amount-inst.Paid:
			return nil, recordError(domain.ErrCodePaymentOverallocated, "an instalment would be paid more than it still owes")
		}
		lines = append(lines, paymentLine{inst: inst, amount: w.amount})
	}
	// Due date order, past years first: the order the rows and the payment's numbers read in.
	sort.SliceStable(lines, func(i, j int) bool {
		if lines[i].inst.FiscalYear != lines[j].inst.FiscalYear {
			return lines[i].inst.FiscalYear < lines[j].inst.FiscalYear
		}
		return lines[i].inst.DueDate.Before(lines[j].inst.DueDate)
	})
	return lines, nil
}

func (s *TaxPaymentRecordService) raisePaymentRecorded(ctx context.Context, source string, tenantID, paymentID, ownerID sharedDomain.ID, dossierOrder []sharedDomain.ID,
	instalments map[sharedDomain.ID][]sharedDomain.ID, amounts map[sharedDomain.ID]int64, currency string, by sharedDomain.ID, at time.Time) error {
	if s.events == nil {
		return nil
	}
	for _, did := range dossierOrder {
		if err := s.events.SaveEventCtx(ctx, domain.NewTaxPaymentRecordedEventFor(source, tenantID, did, paymentID, ownerID, instalments[did], amounts[did], currency, by, at)); err != nil {
			return err
		}
	}
	return nil
}

// RecordPaidToDate records what the owner paid to date when no statement is at hand: a payment (source migration,
// to confirm with a statement) for the amount above what MAAGI already holds for the tax file, applied to its
// instalments in due date order. An amount below what MAAGI holds is refused with the amount it holds
// (tax.payment.paid_to_date_below_held, data held). An amount equal to what it holds writes nothing.
func (s *TaxPaymentRecordService) RecordPaidToDate(ctx context.Context, tenantID, dossierID sharedDomain.ID, req RecordPaidToDateRequest, userID sharedDomain.ID) (*RecordedPaymentResponse, error) {
	if req.Amount <= 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidAmount, "the amount must be positive")
	}
	var out *RecordedPaymentResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		d, err := s.loadOpenDossier(ctx, tenantID, dossierID)
		if err != nil {
			return err
		}
		held := heldPaid(d)
		out = &RecordedPaymentResponse{Source: domain.PaymentSourceMigration, Currency: d.Dossier.Currency, Applied: []PaymentAppliedResponse{}, Held: held}
		if req.Amount < held {
			return domain.NewFiscalError(domain.ErrCodePaymentPaidToDateBelowHeld, "MAAGI already holds more than this").WithData("held", held)
		}
		delta := req.Amount - held
		if delta == 0 {
			return nil
		}
		apps, left := domain.ApplyByDueDate(instalmentRooms(d), delta)
		if left > 0 {
			return recordError(domain.ErrCodePaymentOverallocated, "the amount is more than the instalments owe")
		}
		group := sharedDomain.NewID()
		paidOn := req.Date.UTC()
		byInst := map[sharedDomain.ID]interfaces.ObligationView{}
		for _, o := range d.Obligations {
			byInst[o.ID] = o
		}
		records := make([]*interfaces.TaxPaymentRecord, 0, len(apps))
		var ids []sharedDomain.ID
		for i, a := range apps {
			id, o := a.InstallmentID, byInst[a.InstallmentID]
			records = append(records, &interfaces.TaxPaymentRecord{
				ID: sharedDomain.IDFromName("tax_paid_to_date:" + tenantID.String() + ":" + group.String() + ":" + id.String()), TenantID: tenantID,
				ProfileID: *d.Dossier.TaxpayerProfileID, DossierID: dossierID, InstallmentID: &id, GroupID: &group, Source: domain.PaymentSourceMigration,
				Status: string(domain.PaymentStatusCompleted), Number: "MIG-" + shortID(group) + "-" + strconv.Itoa(i+1), Amount: a.Amount,
				Currency: d.Dossier.Currency, PaidOn: paidOn, PaidBy: "other", TaxYear: d.FiscalYear, Quarter: quarterOf(o.DueDate), CreatedBy: userID,
			})
			ids = append(ids, id)
			out.Applied = append(out.Applied, PaymentAppliedResponse{InstallmentID: id, DossierID: dossierID, FiscalYear: d.FiscalYear, Number: o.Number, Amount: a.Amount})
		}
		if _, err := s.records.Insert(ctx, records); err != nil {
			return err
		}
		if err := s.records.RecomputeInstallments(ctx, tenantID, ids); err != nil {
			return err
		}
		out.PaymentID, out.Amount = &group, delta
		return s.raisePaymentRecorded(ctx, domain.PaymentSourceMigration, tenantID, group, d.Dossier.TaxpayerOwnerID, []sharedDomain.ID{dossierID},
			map[sharedDomain.ID][]sharedDomain.ID{dossierID: ids}, map[sharedDomain.ID]int64{dossierID: delta}, d.Dossier.Currency, userID, paidOn)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CancelPayment cancels a payment by the owner while none of its receipts is verified: its rows stop counting as
// paid and the instalments' paid amounts are recomputed. Cancelling a payment already cancelled changes nothing.
// Any other payment is refused (tax.payment.not_cancellable).
func (s *TaxPaymentRecordService) CancelPayment(ctx context.Context, tenantID, dossierID, paymentID, userID sharedDomain.ID) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		rows, err := s.records.ListGroup(ctx, tenantID, paymentID)
		if err != nil {
			return err
		}
		belongs := false
		for _, r := range rows {
			if r.DossierID == dossierID {
				belongs = true
			}
		}
		if !belongs {
			return recordError(domain.ErrCodePaymentNotFound, "payment not found")
		}
		var ids []sharedDomain.ID
		for _, r := range rows {
			if r.Source != domain.PaymentSourceOwnerDirect || r.ReceiptStatus == domain.ReceiptVerified {
				return recordError(domain.ErrCodePaymentNotCancellable, "only a payment by the owner without a verified receipt can be cancelled")
			}
			if r.Status != string(domain.PaymentStatusCancelled) {
				ids = append(ids, r.ID)
			}
		}
		instalments, err := s.records.Cancel(ctx, tenantID, ids, userID)
		if err != nil {
			return err
		}
		if s.receipts != nil {
			if err := s.receipts.RemovePayments(ctx, tenantID, ids); err != nil {
				return err
			}
		}
		return s.records.RecomputeInstallments(ctx, tenantID, instalments)
	})
}

// ReplaceForCredit lowers the opening payments of the tax files a verified renter withholding credit applies to
// (F2): the credit stands for what the DGI showed as paid. The key identifies the credit, so a replay replaces
// nothing twice.
func (s *TaxPaymentRecordService) ReplaceForCredit(ctx context.Context, tenantID, ownerID, propertyID sharedDomain.ID, fiscalYear int, key string, amount int64) error {
	if amount <= 0 {
		return nil
	}
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		files, err := s.records.ListDossiersForCredit(ctx, tenantID, ownerID, propertyID, fiscalYear)
		if err != nil {
			return err
		}
		left := amount
		var touched []sharedDomain.ID
		for _, did := range files {
			if left <= 0 {
				break
			}
			replaced, ids, err := s.records.ReplaceOpeningPayments(ctx, tenantID, did, key, left)
			if err != nil {
				return err
			}
			left -= replaced
			touched = append(touched, ids...)
		}
		return s.records.RecomputeInstallments(ctx, tenantID, touched)
	})
}

// ListForDossier returns the tax file's payments outside the Payment Center, newest first.
func (s *TaxPaymentRecordService) ListForDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]OutsidePaymentResponse, error) {
	views, err := s.records.ListForDossier(ctx, tenantID, dossierID)
	if err != nil {
		return nil, err
	}
	out := make([]OutsidePaymentResponse, 0, len(views))
	for _, v := range views {
		var replaced int64
		for _, a := range v.ReplacedBy {
			replaced += a
		}
		out = append(out, OutsidePaymentResponse{
			ID: v.ID, PaymentID: v.GroupID, Source: v.Source, Status: v.Status, InstallmentID: v.InstallmentID,
			InstallmentNumber: v.InstallmentNumber, DueDate: v.InstallmentDue, FiscalYear: v.TaxYear, Amount: v.Amount, Currency: v.Currency,
			PaymentDate: v.PaidOn, AccountingPost: v.AccountingPost, ReceiptNumber: receiptNumberOf(v), ReceiptStatus: v.ReceiptStatus, ReceiptID: v.ReceiptID,
			StatementID: v.StatementID, CountsAsPaid: v.Status == string(domain.PaymentStatusCompleted),
			Cancellable:    v.Source == domain.PaymentSourceOwnerDirect && v.Status == string(domain.PaymentStatusCompleted) && v.ReceiptStatus != domain.ReceiptVerified,
			ReplacedAmount: replaced, CreatedAt: v.CreatedAt,
		})
	}
	return out, nil
}

// receiptNumberOf is the number of the receipt record that proves the payment, else the number typed with the payment.
func receiptNumberOf(v interfaces.TaxPaymentRecordView) string {
	if v.ReceiptID != nil && v.ReceiptRecordNumber != "" {
		return v.ReceiptRecordNumber
	}
	return v.ReceiptNumber
}
