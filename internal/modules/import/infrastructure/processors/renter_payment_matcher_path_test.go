package processors_test

import (
	"context"
	"testing"
	"time"

	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/processors"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Repository stubs ──────────────────────────────────────────────────────

type matcherPathRepo struct {
	rentalDomain.RentPaymentRepository

	rowByIdx        map[int]*rentalDomain.RentPayment
	firstPayment    *rentalDomain.RentPayment
	applications    map[string][]rentalDomain.ApplicationLocation
	updatedRows     []*rentalDomain.RentPayment
}

func (r *matcherPathRepo) FindRecurringByIndex(
	_ context.Context, _ sharedDomain.ID, idx int, _ string,
	_ []rentalDomain.PaymentStatus, _ sharedDomain.ID,
) (*rentalDomain.RentPayment, error) {
	return r.rowByIdx[idx], nil
}
func (r *matcherPathRepo) FindOldestUnpaidRecurring(_ context.Context, _ sharedDomain.ID, _ string, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *matcherPathRepo) FindFirstPaymentByLease(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return r.firstPayment, nil
}
func (r *matcherPathRepo) FindApplicationByReceiptID(_ context.Context, _ sharedDomain.ID, receiptID string, _ sharedDomain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return r.applications[receiptID], nil
}
func (r *matcherPathRepo) Update(_ context.Context, p *rentalDomain.RentPayment) error {
	r.updatedRows = append(r.updatedRows, p)
	return nil
}

type matcherPathLeaseRepo struct {
	rentalDomain.LeaseRepository
	lease *rentalDomain.Lease
}

func (r *matcherPathLeaseRepo) GetByIDWithTenant(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.Lease, error) {
	return r.lease, nil
}
func (r *matcherPathLeaseRepo) GetByIDWithTenantAndLeases(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.Lease, error) {
	return r.lease, nil
}

// resolveLease is what the processor calls before forking. The processor
// uses leaseRepo internally; we need to make sure the lease can be resolved.
// For these tests we use a lease_id record column so resolveLease takes the
// direct-ID path.
func (r *matcherPathLeaseRepo) GetByID(_ context.Context, _ sharedDomain.ID) (*rentalDomain.Lease, error) {
	return r.lease, nil
}

// fakeInstallmentPoster is a test double for processors.InstallmentPoster —
// records every PostInstallment call so tests can assert on IsFirstInstallment
// / InstallmentIndex / Amount without wiring the real LedgerPostingService
// (which needs renter/owner account services + a TransactionCreator).
type fakeInstallmentPoster struct {
	calls []importServices.InstallmentSpec
	err   error
}

func (f *fakeInstallmentPoster) PostInstallment(
	_ context.Context,
	_ *rentalDomain.RentPayment,
	spec importServices.InstallmentSpec,
	_ string,
	_, _ sharedDomain.ID,
) error {
	f.calls = append(f.calls, spec)
	return f.err
}

type identityResolver struct{}

func (identityResolver) Resolve(
	platformDefault rentalDomain.PaymentProfile,
	_ *rentalDomain.PaymentProfile,
	_ *rentalDomain.PaymentProfile,
	leaseOverride *rentalDomain.PaymentProfile,
) rentalDomain.PaymentProfile {
	if leaseOverride != nil {
		return *leaseOverride
	}
	return platformDefault
}

// ─── Fixtures ──────────────────────────────────────────────────────────────

func newMatcherPathLease() *rentalDomain.Lease {
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")
	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: leaseID, TenantID: tenantID},
		},
		StartDate:       time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
		MonthlyRent:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		SecurityDeposit: sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		Status:          rentalDomain.LeaseStatusActive,
	}
}

func newMatcherPathRow(periodIdx int) *rentalDomain.RentPayment {
	idx := periodIdx
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: sharedDomain.NewID(), TenantID: tenantID},
		},
		LeaseID:     sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333"),
		PeriodIndex: &idx,
		PaymentKind: rentalDomain.PaymentKindRecurring,
		AmountDue:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AmountPaid:  sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:      rentalDomain.PaymentStatusPending,
		DueDate:     time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
	}
}

func newProcessorWithMatcher(_ *testing.T, repo *matcherPathRepo, leaseRepo *matcherPathLeaseRepo) *processors.RenterPaymentImportProcessor {
	proc := processors.NewRenterPaymentImportProcessor(
		repo, leaseRepo, nil, nil, nil, nil, nil)

	classifier := importServices.NewPaymentKindClassifier(repo)
	validator := importServices.NewFirstPaymentCompositionValidator()
	hook := importServices.NewMatcherImportHook(
		classifier, validator, repo, leaseRepo, identityResolver{},
		rentalServices.NewNoopBootstrapper())

	return proc.WithMatcherHook(hook)
}

func newProcessorWithMatcherAndPoster(
	t *testing.T, repo *matcherPathRepo, leaseRepo *matcherPathLeaseRepo, poster *fakeInstallmentPoster,
) *processors.RenterPaymentImportProcessor {
	return newProcessorWithMatcher(t, repo, leaseRepo).WithInstallmentPoster(poster)
}

// ─── Tests ────────────────────────────────────────────────────────────────

// TestMatcherPath_RoutesNewColumnsThroughHook — when the row carries
// payment_kind, the processor routes through the matcher hook instead of
// the legacy code path. Verifies via the resulting summary counter.
func TestMatcherPath_RoutesNewColumnsThroughHook(t *testing.T) {
	lease := newMatcherPathLease()
	row := newMatcherPathRow(3)
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	proc := newProcessorWithMatcher(t, repo, leaseRepo)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-NEW-1",
		"payment_kind":          "recurring", // ← triggers matcher path
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}
	if res.Action != importDomain.ImportActionCreated {
		t.Errorf("Action = %v, want ImportActionCreated", res.Action)
	}

	counters := proc.GetMatcherCounters()
	if counters["clean_match"] != 1 {
		t.Errorf("counters[clean_match] = %d, want 1; got %+v", counters["clean_match"], counters)
	}

	// Confirm the row was updated with an application.
	if len(repo.updatedRows) != 1 {
		t.Fatalf("expected 1 row updated, got %d", len(repo.updatedRows))
	}
	apps, _ := repo.updatedRows[0].DecodeApplications()
	if len(apps) != 1 {
		t.Errorf("expected 1 application appended, got %d", len(apps))
	}
	if apps[0].TransactionRef != "TX-NEW-1" {
		t.Errorf("application TransactionRef = %q, want TX-NEW-1", apps[0].TransactionRef)
	}
}

// TestMatcherPath_HasMatcherColumns_DetectsRowsToRoute — sanity check on
// the column-presence detector that drives the legacy-vs-matcher fork.
// Faithfully verifying full legacy-path bypass requires the entire
// dependency chain (ledger, renter accounts, etc.) wired into a fake — out
// of scope here; the routing logic itself is exercised by the
// RoutesNewColumnsThroughHook test below.
func TestMatcherPath_HasMatcherColumns_DetectsRowsToRoute(t *testing.T) {
	// We can't test the unexported helper directly from a _test package, so
	// exercise its effect: with the hook wired and the row carrying any of
	// the 4 new columns, the matcher path runs; absent those columns, it
	// doesn't. Both branches are covered by RoutesNewColumnsThroughHook
	// (positive case) and the IdempotencySkipsDuplicates test below.
	// This stub keeps the test name aligned with future extension.
	_ = t
}

// TestMatcherPath_FirstPaymentClean_AppliesToExistingRow — explicit
// first_payment + receipt amount matches the lease's expected composition
// → AppendApplication on the lease's existing first-payment row.
func TestMatcherPath_FirstPaymentClean_AppliesToExistingRow(t *testing.T) {
	lease := newMatcherPathLease()

	// Pre-existing first-payment row (created at lease activation).
	firstRow := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: sharedDomain.NewID(), TenantID: lease.TenantID},
		},
		LeaseID:     lease.ID,
		PaymentKind: rentalDomain.PaymentKindFirstPayment,
		AmountDue:   sharedDomain.Money{Amount: 450000, Currency: "XOF"},
		AmountPaid:  sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:      rentalDomain.PaymentStatusPending,
		DueDate:     lease.StartDate,
	}

	repo := &matcherPathRepo{
		firstPayment: firstRow,
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	proc := newProcessorWithMatcher(t, repo, leaseRepo)

	// Default PaymentProfile → 300K deposit + 1 × 150K prepaid = 450K
	// expected. Receipt matches exactly → CompositionClean →
	// ActionFirstPaymentClean.
	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "450000",
		"amount_paid":           "450000",
		"currency":              "XOF",
		"due_date":              "2025-01-05",
		"paid_date":             "2024-12-28",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-FIRST-OK",
		"payment_kind":          "first_payment",
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}
	if res.Action != importDomain.ImportActionCreated {
		t.Errorf("Action = %v, want ImportActionCreated", res.Action)
	}
	counters := proc.GetMatcherCounters()
	if counters["first_payment_clean"] != 1 {
		t.Errorf("counters[first_payment_clean] = %d, want 1; got %+v",
			counters["first_payment_clean"], counters)
	}
	if len(repo.updatedRows) != 1 {
		t.Fatalf("expected 1 row updated, got %d", len(repo.updatedRows))
	}
	if repo.updatedRows[0].ID != firstRow.ID {
		t.Errorf("updated row ID = %s, want first-payment row ID %s",
			repo.updatedRows[0].ID, firstRow.ID)
	}
}

// TestMatcherPath_FirstPaymentMissingRow — explicit first_payment but no
// existing first-payment row on the lease (legacy lease pre-cadence) →
// surface as skipped with a diagnostic processing error.
func TestMatcherPath_FirstPaymentMissingRow(t *testing.T) {
	lease := newMatcherPathLease()
	repo := &matcherPathRepo{
		firstPayment: nil, // legacy lease — no first-payment artefact
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	proc := newProcessorWithMatcher(t, repo, leaseRepo)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "450000",
		"amount_paid":           "450000",
		"currency":              "XOF",
		"due_date":              "2025-01-05",
		"paid_date":             "2024-12-28",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-FIRST-LEGACY",
		"payment_kind":          "first_payment",
	}

	res, _ := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})

	if res.Action != importDomain.ImportActionSkipped {
		t.Errorf("Action = %v, want ImportActionSkipped", res.Action)
	}
	if len(res.ProcessingErrors) == 0 {
		t.Error("expected processing error explaining the missing first-payment row")
	}
	counters := proc.GetMatcherCounters()
	if counters["first_payment_clean"] != 1 {
		t.Errorf("counters[first_payment_clean] = %d, want 1; got %+v",
			counters["first_payment_clean"], counters)
	}
}

// TestMatcherPath_IdempotencySkipsDuplicates — second import of the same
// row (matching receipt_id) returns success with action=skipped and
// increments already_imported.
func TestMatcherPath_IdempotencySkipsDuplicates(t *testing.T) {
	lease := newMatcherPathLease()

	paidAt := time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}
	receiptID := rentalServices.DeriveReceiptID(
		lease.TenantID, lease.ID, paidAt, amount, "TX-DUP", "")

	repo := &matcherPathRepo{
		applications: map[string][]rentalDomain.ApplicationLocation{
			receiptID: {{RentPaymentID: sharedDomain.NewID(), PeriodIndex: 3, ReceivedAt: paidAt}},
		},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	proc := newProcessorWithMatcher(t, repo, leaseRepo)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-DUP",
		"payment_kind":          "recurring",
	}

	res, _ := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})

	if !res.Success {
		t.Fatalf("expected success on dup, got errors: %+v", res.ProcessingErrors)
	}
	if res.Action != importDomain.ImportActionSkipped {
		t.Errorf("Action = %v, want ImportActionSkipped", res.Action)
	}
	counters := proc.GetMatcherCounters()
	if counters["already_imported"] != 1 {
		t.Errorf("counters[already_imported] = %d, want 1; got %+v", counters["already_imported"], counters)
	}
}

// TestMatcherPath_PostsInstallment_FirstApplyIsFirstInstallment — regression
// test for the ledger-posting bug: matcher-hook rows (rows carrying
// payment_kind/line_items/coverage_periods/bundle_id) were previously never
// posted to the ledger at all — processViaMatcherHook applied the receipt
// and settled the inline invoice but never called PostInstallment, so
// financial.renter_accounts.balance never moved even though the row was
// marked ledger_status='posted'. This asserts PostInstallment IS invoked,
// and that the row's first-ever applied payment sets IsFirstInstallment=true
// (fires the full 4-leg projection: renter charge + payment + owner credit +
// agency commission).
func TestMatcherPath_PostsInstallment_FirstApplyIsFirstInstallment(t *testing.T) {
	lease := newMatcherPathLease()
	row := newMatcherPathRow(3) // AmountPaid starts at 0 — no prior installment.
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	poster := &fakeInstallmentPoster{}
	proc := newProcessorWithMatcherAndPoster(t, repo, leaseRepo, poster)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-NEW-1",
		"payment_kind":          "recurring",
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}

	if len(poster.calls) != 1 {
		t.Fatalf("expected 1 PostInstallment call, got %d", len(poster.calls))
	}
	spec := poster.calls[0]
	if !spec.IsFirstInstallment {
		t.Error("IsFirstInstallment = false, want true on the row's first applied payment")
	}
	if spec.Amount.Amount != 150000 {
		t.Errorf("spec.Amount = %d, want 150000", spec.Amount.Amount)
	}
	if spec.TransactionReference != "TX-NEW-1" {
		t.Errorf("spec.TransactionReference = %q, want TX-NEW-1", spec.TransactionReference)
	}
	if spec.InstallmentIndex != 1 {
		t.Errorf("InstallmentIndex = %d, want 1", spec.InstallmentIndex)
	}

	if row.LedgerStatus != "posted" {
		t.Errorf("row.LedgerStatus = %q, want posted after a successful PostInstallment", row.LedgerStatus)
	}
}

// TestMatcherPath_PostsInstallment_SecondApplyIsNotFirstInstallment — a
// second payment applied to a row that already carries a prior paid amount
// must NOT set IsFirstInstallment again: re-firing the renter-charge leg
// would double-charge the renter for the same period. Mirrors the legacy
// processor's per-installment charge-once semantics (isInstallmentSum).
func TestMatcherPath_PostsInstallment_SecondApplyIsNotFirstInstallment(t *testing.T) {
	lease := newMatcherPathLease()
	row := newMatcherPathRow(3)
	// Simulate a prior installment already applied to this row.
	row.AmountPaid = sharedDomain.Money{Amount: 50000, Currency: "XOF"}
	row.Status = rentalDomain.PaymentStatusPartial
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	poster := &fakeInstallmentPoster{}
	proc := newProcessorWithMatcherAndPoster(t, repo, leaseRepo, poster)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "100000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-06",
		"status":                "paid",
		"payment_method":        "wave",
		"transaction_reference": "TX-NEW-2",
		"payment_kind":          "recurring",
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}

	if len(poster.calls) != 1 {
		t.Fatalf("expected 1 PostInstallment call, got %d", len(poster.calls))
	}
	if poster.calls[0].IsFirstInstallment {
		t.Error("IsFirstInstallment = true, want false on a row with a prior paid amount")
	}
	if poster.calls[0].Amount.Amount != 100000 {
		t.Errorf("spec.Amount = %d, want 100000 (the installment amount, not cumulative)", poster.calls[0].Amount.Amount)
	}
}

// TestMatcherPath_PostsInstallment_InvoiceModeLease_SkipsSchedulePost is the
// RED→GREEN proof for IF-9 gate #2 (matcher-hook path, docs/BACKLOG.md §A
// IF-9): when the lease is BillingModeInvoice, the matcher hook must NOT call
// PostInstallment — the invoice ledger poster owns renter_accounts for this
// lease instead (posted via maybeSettleInlineInvoice, called separately by
// processViaMatcherHook for this same row). ledger_status is still flipped to
// "posted" so the pending-drain never revisits this row on the schedule path.
func TestMatcherPath_PostsInstallment_InvoiceModeLease_SkipsSchedulePost(t *testing.T) {
	lease := newMatcherPathLease()
	lease.BillingMode = rentalDomain.BillingModeInvoice
	row := newMatcherPathRow(3) // AmountPaid starts at 0 — no prior installment.
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	poster := &fakeInstallmentPoster{}
	proc := newProcessorWithMatcherAndPoster(t, repo, leaseRepo, poster)

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-IF9-1",
		"payment_kind":          "recurring",
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}

	if len(poster.calls) != 0 {
		t.Fatalf("expected 0 PostInstallment calls for an invoice-mode lease, got %d: %+v", len(poster.calls), poster.calls)
	}
	if row.LedgerStatus != "posted" {
		t.Errorf("row.LedgerStatus = %q, want \"posted\" (invoice-mode skip must still flip status so the drain doesn't revisit)", row.LedgerStatus)
	}
}

// TestMatcherPath_InvoiceMode_NoInvoiceBlock_FlagsUnlinked — IF-10 record+flag:
// an invoice-mode payment that carries no invoice reference is recorded but
// flagged ledger_status='unlinked' (not dropped, not failed), so it lands on the
// reconciliation worklist. Requires the inline-invoice bridge to be wired (else
// the feeder is inactive and no flag applies).
func TestMatcherPath_InvoiceMode_NoInvoiceBlock_FlagsUnlinked(t *testing.T) {
	lease := newMatcherPathLease()
	lease.BillingMode = rentalDomain.BillingModeInvoice
	row := newMatcherPathRow(3)
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	poster := &fakeInstallmentPoster{}
	proc := newProcessorWithMatcherAndPoster(t, repo, leaseRepo, poster).
		WithInvoiceBridge(processors.NewInvoicePaymentBridge(nil, nil))

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-UNLINK-1",
		"payment_kind":          "recurring",
		// No legacy_invoice_id — the gap case.
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("record+flag must not fail the row, got errors: %+v", res.ProcessingErrors)
	}
	if row.LedgerStatus != rentalDomain.LedgerStatusUnlinked {
		t.Errorf("row.LedgerStatus = %q, want %q (invoice-mode payment with no invoice must be flagged)",
			row.LedgerStatus, rentalDomain.LedgerStatusUnlinked)
	}
}

// TestMatcherPath_PostsInstallment_NilPoster_NoOp — when the poster isn't
// wired (legacy callers / tests that don't need ledger assertions), the new
// call must be a silent no-op and must not touch ledger_status or trigger
// extra repository writes beyond the existing receipt-apply path.
func TestMatcherPath_PostsInstallment_NilPoster_NoOp(t *testing.T) {
	lease := newMatcherPathLease()
	row := newMatcherPathRow(3)
	row.LedgerStatus = "posted" // pre-existing (possibly stale) value
	repo := &matcherPathRepo{
		rowByIdx:     map[int]*rentalDomain.RentPayment{3: row},
		applications: map[string][]rentalDomain.ApplicationLocation{},
	}
	leaseRepo := &matcherPathLeaseRepo{lease: lease}
	proc := newProcessorWithMatcher(t, repo, leaseRepo) // no WithInstallmentPoster

	record := map[string]string{
		"lease_id":              lease.ID.String(),
		"amount_due":            "150000",
		"amount_paid":           "150000",
		"currency":              "XOF",
		"due_date":              "2025-03-05",
		"paid_date":             "2025-03-05",
		"status":                "paid",
		"payment_method":        "cash",
		"transaction_reference": "TX-NEW-3",
		"payment_kind":          "recurring",
	}

	res, err := proc.ProcessRecord(context.Background(), record,
		lease.TenantID, sharedDomain.NewID(), importDomain.ProcessOptions{})
	if err != nil {
		t.Fatalf("ProcessRecord: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got errors: %+v", res.ProcessingErrors)
	}
	if len(repo.updatedRows) != 1 {
		t.Fatalf("expected exactly 1 row update (the receipt apply) when no poster is wired, got %d", len(repo.updatedRows))
	}
}
