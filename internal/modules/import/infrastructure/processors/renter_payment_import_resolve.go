package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// resolveLease resolves a lease by lease_id (UUID or lease number) or by renter_code.
// When renter_code is used, optional property_id and unit_id fields narrow the result when
// the renter has multiple active leases.
func (p *RenterPaymentImportProcessor) resolveLease(ctx context.Context, record map[string]string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	leaseIDStr := strings.TrimSpace(record["lease_id"])
	renterCode := strings.TrimSpace(record["renter_code"])
	propertyRef := strings.TrimSpace(record["property_id"])
	unitRef := strings.TrimSpace(record["unit_id"])

	// Priority 0: server-side legacy-id resolution (no export/bundle). Additive — only taken when
	// lease_id is blank, so a populated lease_id (the legacy export/bundle flow, during transition) is
	// unaffected. When the row carries legacy ids and the per-job maps are prefetched, resolve the lease
	// via legacy_lease_id → legacy_lease_number → (legacy_renter_id, legacy_unit_id) triangulation — the
	// KCRA path, since its leases have no legacy_lease_id. A legacy id that is present but does NOT resolve
	// is an error (reject), not a silent fall-through to the business-key paths, so an ambiguous/missing
	// legacy ref never mis-attributes a payment.
	if leaseIDStr == "" && p.legacyMaps != nil {
		legacyLeaseID := strings.TrimSpace(record["legacy_lease_id"])
		legacyLeaseNumber := strings.TrimSpace(record["legacy_lease_number"])
		legacyRenterID := strings.TrimSpace(record["legacy_renter_id"])
		legacyUnitID := strings.TrimSpace(record["legacy_unit_id"])
		if legacyLeaseID != "" || legacyLeaseNumber != "" || (legacyRenterID != "" && legacyUnitID != "") {
			leaseID, ok := p.legacyMaps.ResolveLease(legacyLeaseID, legacyLeaseNumber, legacyRenterID, legacyUnitID)
			if !ok {
				return nil, fmt.Errorf("legacy ids did not resolve to a lease (legacy_lease_id=%q legacy_lease_number=%q legacy_renter_id=%q legacy_unit_id=%q)",
					legacyLeaseID, legacyLeaseNumber, legacyRenterID, legacyUnitID)
			}
			lease, err := p.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
			if err != nil {
				return nil, fmt.Errorf("resolved legacy lease %s not loadable: %w", leaseID, err)
			}
			return lease, nil
		}
	}

	// Priority 1: lease_id (UUID or lease number)
	if leaseIDStr != "" {
		// Try as UUID first
		if leaseID, err := domain.ParseID(leaseIDStr); err == nil {
			if lease, err := p.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID); err == nil {
				return lease, nil
			}
		}
		// Try as lease number
		if lease, err := p.leaseRepo.FindByLeaseNumber(ctx, leaseIDStr, tenantID); err == nil {
			return lease, nil
		}
		return nil, fmt.Errorf("lease not found with ID or number: %s", leaseIDStr)
	}

	// Priority 2+: renter_code based resolution
	if renterCode == "" {
		return nil, fmt.Errorf("either lease_id or renter_code is required")
	}

	if p.renterRepo == nil {
		return nil, fmt.Errorf("renter_code lookup not available (renter repository not configured)")
	}

	renter, err := p.renterRepo.GetByRenterCode(ctx, renterCode, tenantID)
	if err != nil {
		return nil, fmt.Errorf("renter not found with code %s: %w", renterCode, err)
	}

	leases, err := p.leaseRepo.FindActiveByRenterID(ctx, renter.ID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active leases for renter %s: %w", renterCode, err)
	}
	if len(leases) == 0 {
		return nil, fmt.Errorf("no active lease found for renter %s", renterCode)
	}

	// Single lease and no property filter → unambiguous
	if len(leases) == 1 && propertyRef == "" {
		return leases[0], nil
	}

	// Multiple leases and no property reference → cannot disambiguate
	if len(leases) > 1 && propertyRef == "" {
		return nil, fmt.Errorf("renter %s has %d active leases; provide lease_id or property_id to disambiguate", renterCode, len(leases))
	}

	// Resolve property (UUID or property code)
	propertyID, err := p.resolvePropertyID(ctx, propertyRef)
	if err != nil {
		return nil, fmt.Errorf("property not found %s: %w", propertyRef, err)
	}

	// Filter active leases by property
	var propertyLeases []*rentalDomain.Lease
	for _, l := range leases {
		if l.PropertyID == propertyID {
			propertyLeases = append(propertyLeases, l)
		}
	}
	if len(propertyLeases) == 0 {
		return nil, fmt.Errorf("no active lease for renter %s on property %s", renterCode, propertyRef)
	}
	if len(propertyLeases) == 1 {
		return propertyLeases[0], nil
	}

	// Multiple leases on same property — need unit to disambiguate
	if unitRef == "" {
		return nil, fmt.Errorf("renter %s has %d active leases on property %s; provide unit_id to disambiguate", renterCode, len(propertyLeases), propertyRef)
	}

	unitID, err := p.resolveUnitID(ctx, unitRef, propertyID)
	if err != nil {
		return nil, fmt.Errorf("unit not found %s: %w", unitRef, err)
	}

	for _, l := range propertyLeases {
		if l.UnitID != nil && *l.UnitID == unitID {
			return l, nil
		}
	}
	return nil, fmt.Errorf("no active lease for renter %s on unit %s", renterCode, unitRef)
}

// resolvePropertyID resolves a property reference (UUID or property code) to a domain.ID.
func (p *RenterPaymentImportProcessor) resolvePropertyID(ctx context.Context, ref string) (domain.ID, error) {
	// Try UUID first
	if id, err := domain.ParseID(ref); err == nil {
		return id, nil
	}
	if p.propertyRepo == nil {
		return domain.ID{}, fmt.Errorf("property code lookup not available (property repository not configured)")
	}
	property, err := p.propertyRepo.FindByPropertyCode(ctx, ref)
	if err != nil {
		return domain.ID{}, err
	}
	return property.ID, nil
}

// resolveUnitID resolves a unit reference (UUID or unit number) to a domain.ID.
func (p *RenterPaymentImportProcessor) resolveUnitID(ctx context.Context, ref string, propertyID domain.ID) (domain.ID, error) {
	// Try UUID first
	if id, err := domain.ParseID(ref); err == nil {
		return id, nil
	}
	if p.unitRepo == nil {
		return domain.ID{}, fmt.Errorf("unit number lookup not available (unit repository not configured)")
	}
	unit, err := p.unitRepo.FindByPropertyAndNumber(ctx, propertyID, ref)
	if err != nil {
		return domain.ID{}, err
	}
	return unit.ID, nil
}

// postToLedger posts the payment to the double-entry ledger
func (p *RenterPaymentImportProcessor) postToLedger(ctx context.Context, payment *rentalDomain.RentPayment, lease *rentalDomain.Lease, tenantID domain.ID) error {
	// Inline ledger posting during import is not supported — the double-entry
	// posting service (PostRentPaymentDoubleEntry) is not yet implemented.
	//
	// When skip_ledger=false, set ledger_status to "pending" so the batch
	// POST /imports/jobs/:id/post-ledger endpoint can process it later.
	// This is the same approach used by the LedgerPostingService.
	payment.LedgerStatus = "pending"
	return nil
}

// processViaMatcherHook is the Phase 4b matcher path for rows that carry
// any of the 4 new optional columns. Delegates the per-row decision to
// MatcherImportHook.EvaluateRow, then maps the resulting HookAction to
// the importDomain.ProcessResult shape the orchestrator expects.
//
// The legacy path (existing 600+ lines below ProcessRecord) is untouched —
// only the routing in ProcessRecord forks based on hasMatcherColumns. So
// CSVs that don't carry the new columns keep using the legacy logic and
// keep passing every legacy test unchanged.
func (p *RenterPaymentImportProcessor) processViaMatcherHook(
	ctx context.Context,
	record map[string]string,
	lease *rentalDomain.Lease,
	tenantID, userID domain.ID,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Parse the matcher-relevant columns. Validation upstream guarantees
	// the required fields are present; failures here surface as processing
	// errors.
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF" // platform default
	}
	amountPaid, _ := parseAmount(strings.TrimSpace(record["amount_paid"]))

	paidAtStr := strings.TrimSpace(record["paid_date"])
	if paidAtStr == "" {
		paidAtStr = strings.TrimSpace(record["due_date"])
	}
	paidAt, _ := parseDate(paidAtStr)

	coveragePeriods := 1
	if cpStr := strings.TrimSpace(record["coverage_periods"]); cpStr != "" {
		if cp, err := parseAmount(cpStr); err == nil && cp >= 1 {
			coveragePeriods = int(cp)
		}
	}

	in := importServices.HookInput{
		TenantID:            tenantID,
		LeaseID:             lease.ID,
		PaidAt:              paidAt,
		AmountPaid:          domain.Money{Amount: amountPaid, Currency: currency},
		AmountDue:           lease.MonthlyRent,
		TransactionRef:      strings.TrimSpace(record["transaction_reference"]),
		ChequeNumber:        strings.TrimSpace(record["cheque_number"]),
		ExplicitPaymentKind: strings.TrimSpace(record["payment_kind"]),
		LineItemsRaw:        strings.TrimSpace(record["line_items"]),
		CoveragePeriods:     coveragePeriods,
		BundleID:            strings.TrimSpace(record["bundle_id"]),
	}

	outcome, err := p.matcherHook.EvaluateRow(ctx, in)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorUnknown,
				Message: fmt.Sprintf("matcher hook: %v", err),
			},
		}
		return result, nil
	}

	if outcome.SourceMarkerMissing {
		p.bumpMatcherCounter(importServices.HookAction(-1), "source_marker_missing")
		// Use a known sentinel string for the source_marker_missing counter
		// since it doesn't map to any HookAction.
		if p.matcherCounters == nil {
			p.matcherCounters = map[string]int{}
		}
		p.matcherCounters["source_marker_missing"]++
	}

	switch outcome.Action {
	case importServices.ActionRecurringApply, importServices.ActionRecurringDrift:
		// Happy path: apply the receipt to the target row.
		//
		// Captured BEFORE AppendApplication/the AmountPaid recompute below —
		// drives the charge-once decision for PostInstallment further down:
		// a row with priorPaid==0 hasn't had a renter-charge leg posted yet
		// (this is its first payment), so IsFirstInstallment=true fires the
		// full 4-leg projection; a non-zero priorPaid means a previous CSV
		// row already charged this period, so this installment posts
		// payment-only (3 legs).
		priorPaid := outcome.TargetRow.AmountPaid.Amount
		//
		// AppendApplication writes to the JSONB column (drives the timeline
		// drawer + the paid_amount trigger). But the legacy flat columns
		// (status, paid_date, payment_method, transaction_reference) are
		// what the desktop table renders directly — leaving them blank
		// makes the row look stuck at "Pending" with no method/date info.
		// Mirror the application's fields onto the row before saving.
		app := buildApplicationFromRecord(outcome.ReceiptID, paidAt, in.AmountPaid, record, userID)
		if err := outcome.TargetRow.AppendApplication(app); err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorUnknown, Message: fmt.Sprintf("append application: %v", err)},
			}
			return result, nil
		}

		// Recompute the flat fields from the cumulative total. We own these
		// writes — there is no trigger; migration 20260606151009 dropped
		// the auto-recompute from applications because it conflicted with
		// the manual modal flow (GORM Save was clobbering the just-set
		// amount_paid on every Update).
		newPaid := outcome.TargetRow.AmountPaid.Amount + in.AmountPaid.Amount
		due := outcome.TargetRow.AmountDue.Amount
		outcome.TargetRow.AmountPaid = domain.Money{
			Amount:   newPaid,
			Currency: outcome.TargetRow.AmountDue.Currency,
		}
		switch {
		case newPaid >= due && due > 0:
			outcome.TargetRow.Status = rentalDomain.PaymentStatusPaid
		case newPaid > 0:
			outcome.TargetRow.Status = rentalDomain.PaymentStatusPartial
		}
		paidDateCopy := paidAt
		outcome.TargetRow.PaidDate = &paidDateCopy
		if app.Method != "" {
			method := app.Method
			outcome.TargetRow.PaymentMethod = &method
		}
		if app.TransactionRef != "" {
			ref := app.TransactionRef
			outcome.TargetRow.ExternalTransactionID = &ref
		}
		// Stamp UpdatedBy so PaymentService.enrichWithAuthors resolves
		// updated_by_name → the FE Recorded By column. Without this the
		// row would show "—" even for rows the matcher hook applied.
		outcome.TargetRow.UpdatedBy = userID

		if err := p.paymentRepo.Update(ctx, outcome.TargetRow); err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorUnknown, Message: fmt.Sprintf("save row: %v", err)},
			}
			return result, nil
		}

		// Write the timeline event so the per-payment drawer renders the
		// audit trail. Nil-safe: when eventLog isn't wired (tests, legacy
		// callers), skip silently. Error tolerant: a failed event write
		// does NOT fail the apply — operator sees the payment on the row
		// but the drawer history is empty.
		if p.eventLog != nil {
			_ = p.eventLog.Create(ctx, &rentalDomain.RentPaymentEvent{
				TenantID:      tenantID,
				RentPaymentID: outcome.TargetRow.ID,
				EventType:     rentalDomain.RentPaymentEventPaymentRecorded,
				Amount:        in.AmountPaid.Amount,
				Currency:      in.AmountPaid.Currency,
				PaymentMethod: app.Method,
				TransactionID: app.TransactionRef,
				ChequeBank:    app.ChequeBank,
				ChequeNumber:  app.ChequeNumber,
				Notes:         app.Notes,
				ActorID:       userID,
				OccurredAt:    paidAt,
			})
		}

		p.bumpMatcherCounter(outcome.Action, outcome.RejectionReason)
		result.Success = true
		result.Action = importDomain.ImportActionCreated
		// Bug fix (ledger-posting regression): matcher-hook rows never reach
		// the legacy ProcessRecord tail (~line 1204) that calls
		// PostInstallment, so every matcher-routed payment was previously
		// left with no financial.transactions row despite being marked
		// ledger_status='posted'. Post it here, mirroring the legacy path's
		// charge-once semantics.
		p.postInstallmentForMatcherRow(ctx, record, lease.ID, outcome.TargetRow, priorPaid, paidAt, in.AmountPaid, app.Method, app.TransactionRef, tenantID, userID, lease.BillingMode)
		// Inline invoice: matcher-hook rows never reach the legacy ProcessRecord
		// tail, so upsert + correlate the row's legacy invoice here too.
		p.maybeSettleInlineInvoice(ctx, record, outcome.TargetRow, lease, tenantID, userID)
		entityID := outcome.TargetRow.ID
		result.EntityID = &entityID
		return result, nil

	case importServices.ActionRecurringBootstrap:
		// Bootstrap delegated to the schedule generator path in the legacy
		// processor — for Phase 4b.3 we surface as a deferred row so the
		// operator can re-import after the schedule extends. Phase 4b.5
		// will wire the real bootstrapper here.
		p.bumpMatcherCounter(outcome.Action, "")
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("no scheduled row at period_index %d — bootstrap deferred to Phase 4b.5", outcome.PeriodIndex),
			},
		}
		return result, nil

	case importServices.ActionRecurringDuplicate:
		// Idempotency hit — skip cleanly.
		p.bumpMatcherCounter(outcome.Action, "")
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil

	case importServices.ActionRecurringRejected:
		p.bumpMatcherCounter(outcome.Action, outcome.RejectionReason)
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorValidation, Message: outcome.RejectionReason},
		}
		return result, nil

	case importServices.ActionFirstPaymentClean, importServices.ActionFirstPaymentPartial:
		// Apply the receipt to the existing first-payment row. The hook
		// populated TargetRow with the row from FindFirstPaymentByLease.
		// If TargetRow is nil, the lease was created before Phase 1's
		// cadence work and has no first-payment artefact — surface as
		// an operator-review case.
		if outcome.TargetRow == nil {
			p.bumpMatcherCounter(outcome.Action, "")
			result.Success = true
			result.Action = importDomain.ImportActionSkipped
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorNotFound,
					Message: "first-payment row missing on lease — pre-cadence lease, retroactive synthesis required",
				},
			}
			return result, nil
		}
		// Captured BEFORE AppendApplication — see the identical comment in the
		// ActionRecurringApply/Drift branch above for why this drives
		// PostInstallment's IsFirstInstallment decision.
		priorPaid := outcome.TargetRow.AmountPaid.Amount
		app := buildApplicationFromRecord(outcome.ReceiptID, paidAt, in.AmountPaid, record, userID)
		if err := outcome.TargetRow.AppendApplication(app); err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorUnknown, Message: fmt.Sprintf("append first-payment application: %v", err)},
			}
			return result, nil
		}
		if err := p.paymentRepo.Update(ctx, outcome.TargetRow); err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{Code: importDomain.ProcessingErrorUnknown, Message: fmt.Sprintf("save first-payment row: %v", err)},
			}
			return result, nil
		}
		p.bumpMatcherCounter(outcome.Action, "")
		result.Success = true
		result.Action = importDomain.ImportActionCreated
		// Bug fix (ledger-posting regression) — see the identical
		// PostInstallment call + comment in the ActionRecurringApply/Drift
		// branch above.
		p.postInstallmentForMatcherRow(ctx, record, lease.ID, outcome.TargetRow, priorPaid, paidAt, in.AmountPaid, app.Method, app.TransactionRef, tenantID, userID, lease.BillingMode)
		// Inline invoice for first-payment rows applied via the matcher hook.
		p.maybeSettleInlineInvoice(ctx, record, outcome.TargetRow, lease, tenantID, userID)
		entityID := outcome.TargetRow.ID
		result.EntityID = &entityID
		return result, nil

	case importServices.ActionFirstPaymentExcess, importServices.ActionFirstPaymentMisclassified:
		// Operator review required — bump the counter and skip apply.
		// The composition diagnostic is captured by the counter; the
		// processor's summary report surfaces the count to the operator.
		p.bumpMatcherCounter(outcome.Action, "")
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Unknown action — defensive default.
	result.ProcessingErrors = []importDomain.ProcessingError{
		{Code: importDomain.ProcessingErrorUnknown, Message: "unhandled matcher action"},
	}
	return result, nil
}

// postInstallmentForMatcherRow posts one matcher-hook CSV row's payment to
// the double-entry ledger via PostInstallment (Bug B Phase 2 semantics).
//
// Regression fixed here: rows carrying any of the 4 matcher columns
// (payment_kind, line_items, coverage_periods, bundle_id) are routed through
// processViaMatcherHook, which applies the receipt to the target row and
// settles the inline invoice but — before this fix — never called
// PostInstallment. Because every transform-produced row now carries those
// columns, this meant NO renter payment ever posted to
// financial.renter_accounts.balance: 4575 payments were marked
// ledger_status='posted' with only 45 real ledger entries behind them.
//
// priorPaid MUST be captured from row.AmountPaid by the caller BEFORE
// AppendApplication / any AmountPaid recompute — it is the row's cumulative
// paid amount immediately prior to this CSV row's application. It decides
// IsFirstInstallment (priorPaid == 0): the renter-charge leg fires only once
// per scheduled row (the first payment applied to it — full 4-leg
// projection); every subsequent installment on the same row posts
// payment-only (3 legs, no re-charge), exactly like the legacy code path at
// ~line 1204-1246.
//
// Nil-safe: no-op when installmentPoster isn't wired (unit tests / legacy
// callers) or amountPaid <= 0. Posting failures are logged and non-fatal —
// the row's ledger_status is left "pending" (persisted before the post
// attempt) so the end-of-job drain retries it.
//
// billingMode implements IF-9 (per-lease ledger-feeder exclusivity): when the
// lease is invoice-mode, this is a clean no-op — the schedule-driven 4-leg
// projection must not post, because InvoiceLedgerPoster already owns
// renter_accounts for this lease (via maybeSettleInlineInvoice, called
// separately by the caller for this same row).
func (p *RenterPaymentImportProcessor) postInstallmentForMatcherRow(
	ctx context.Context,
	record map[string]string,
	leaseID domain.ID,
	row *rentalDomain.RentPayment,
	priorPaid int64,
	paidAt time.Time,
	amountPaid domain.Money,
	method string,
	transactionRef string,
	tenantID, userID domain.ID,
	billingMode rentalDomain.BillingMode,
) {
	if p.installmentPoster == nil || amountPaid.Amount <= 0 {
		return
	}

	if billingMode == rentalDomain.BillingModeInvoice {
		// IF-9 — this lease is fed by the invoice lifecycle, not the
		// schedule-driven 4-leg projection. Skip as a clean no-op and flip
		// ledger_status so the pending-drain never revisits this row on the
		// schedule path.
		fmt.Printf("Info: skipping schedule-driven PostInstallment (matcher row) for payment %s — lease %s is invoice-mode\n",
			row.ID.String(), leaseID.String())
		row.LedgerStatus = "posted"
		if updErr := p.paymentRepo.Update(ctx, row); updErr != nil {
			fmt.Printf("Warning: failed to mark ledger_status='posted' (invoice-mode skip) for payment %s: %v\n",
				row.ID.String(), updErr)
		}
		return
	}

	if method == "" {
		method = strings.TrimSpace(record["payment_method"])
	}
	if transactionRef == "" {
		transactionRef = strings.TrimSpace(record["transaction_reference"])
	}

	// Per-(lease, due_date) installment ordinal — same map/format the legacy
	// path uses (line ~1216), so a lease that mixes legacy and matcher rows
	// within one job still gets collision-free ordinals.
	seqKey := leaseID.String() + ":" + row.DueDate.Format("2006-01-02")
	if p.installmentSeq == nil {
		p.installmentSeq = make(map[string]int)
	}
	p.installmentSeq[seqKey]++

	spec := importServices.InstallmentSpec{
		Amount:               amountPaid,
		PaidDate:             paidAt,
		PaymentMethod:        method,
		TransactionReference: transactionRef,
		InstallmentIndex:     p.installmentSeq[seqKey],
		IsFirstInstallment:   priorPaid == 0,
	}

	// Correct ledger_status to "pending" and stamp the current import job
	// BEFORE attempting to post. Matcher-hook rows were previously left
	// mis-marked (often "posted", the domain default) with no corresponding
	// ledger entry; persisting the correction now — rather than only on a
	// failed post — makes the end-of-job drain a safety net even if the
	// process is interrupted between here and the PostInstallment call.
	row.LedgerStatus = "pending"
	if p.currentImportJobID != "" {
		jobID := p.currentImportJobID
		row.ImportJobID = &jobID
	}
	if updErr := p.paymentRepo.Update(ctx, row); updErr != nil {
		fmt.Printf("Warning: failed to mark ledger_status='pending' before PostInstallment for payment %s: %v\n",
			row.ID.String(), updErr)
		return
	}

	if postErr := p.installmentPoster.PostInstallment(ctx, row, spec, p.currentImportJobID, tenantID, userID); postErr != nil {
		// Non-fatal — leave ledger_status='pending' so the end-of-job drain
		// retries (with cumulative semantics, losing per-installment audit
		// for this row but recovering the money).
		fmt.Printf("Warning: PostInstallment failed for payment %s (ref=%s): %v\n",
			row.ID.String(), spec.TransactionReference, postErr)
		return
	}

	// Inline post succeeded — flip ledger_status so the drain skips this
	// rent_payment at end-of-job.
	row.LedgerStatus = "posted"
	if updErr := p.paymentRepo.Update(ctx, row); updErr != nil {
		// Drain would re-post with cumulative — non-fatal for the row
		// itself, but a warning so operators can investigate.
		fmt.Printf("Warning: PostInstallment OK but failed to mark ledger_status='posted' for payment %s: %v\n",
			row.ID.String(), updErr)
	}
}
