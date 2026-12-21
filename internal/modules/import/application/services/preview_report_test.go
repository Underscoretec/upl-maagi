package services

import (
	"testing"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// ─── Helpers ──────────────────────────────────────────────────────────────────

// makeSuccessResult builds a ProcessResult that looks like a successful dry-run
// row with the given entity actions in WouldCreate.
//
// entityActions maps entity_type → "would_create" | "would_use_existing".
func makeSuccessResult(entityActions map[string]string) *importDomain.ProcessResult {
	wc := make(map[string]interface{})
	for entityType, action := range entityActions {
		wc[entityType] = map[string]interface{}{
			"action": action,
		}
	}
	return &importDomain.ProcessResult{
		Success:     true,
		Action:      importDomain.ImportActionCreated,
		WouldCreate: wc,
	}
}

// makeLeaseResultWithSchedule builds a ProcessResult that represents a lease row
// with an embedded payment_schedule preview.
func makeLeaseResultWithSchedule(count int, currency string, amountMinor int64, earliest, latest time.Time, suppressed bool) *importDomain.ProcessResult {
	psMap := map[string]interface{}{
		"count":      count,
		"suppressed": suppressed,
		"total_amount_due": map[string]interface{}{
			"amount":   amountMinor,
			"currency": currency,
		},
		"earliest_due_date": earliest.UTC().Format(time.RFC3339),
		"latest_due_date":   latest.UTC().Format(time.RFC3339),
	}

	wc := map[string]interface{}{
		"lease": map[string]interface{}{
			"action":           "would_create",
			"payment_schedule": psMap,
		},
	}
	return &importDomain.ProcessResult{
		Success:     true,
		Action:      importDomain.ImportActionCreated,
		WouldCreate: wc,
	}
}

// makeSuppressedLeaseResult builds a ProcessResult where the lease payment
// schedule is suppressed (SkipPaymentSchedule=true).
func makeSuppressedLeaseResult() *importDomain.ProcessResult {
	wc := map[string]interface{}{
		"lease": map[string]interface{}{
			"action":    "would_create",
			"suppressed": true,
		},
	}
	return &importDomain.ProcessResult{
		Success:     true,
		Action:      importDomain.ImportActionCreated,
		WouldCreate: wc,
	}
}

// makeFailedResult builds a ProcessResult that simulates a row that failed
// validation.
func makeFailedResult(validationMessage string) *importDomain.ProcessResult {
	return &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
		ValidationErrors: []importDomain.ValidationError{
			{Column: "owner_email", Message: validationMessage},
		},
	}
}

// makeWarningResult builds a successful ProcessResult that carries a metadata
// warning.
func makeWarningResult(warningKey, warningMsg string) *importDomain.ProcessResult {
	return &importDomain.ProcessResult{
		Success: true,
		Action:  importDomain.ImportActionCreated,
		Metadata: map[string]interface{}{
			warningKey: warningMsg,
		},
	}
}

// ─── TestOrchestrator_DryRunJob_AggregatesPreview ────────────────────────────

func TestOrchestrator_DryRunJob_AggregatesPreview(t *testing.T) {
	t1 := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)

	results := []*importDomain.ProcessResult{
		// Row 1: new owner + new property
		makeSuccessResult(map[string]string{
			"owner":    "would_create",
			"property": "would_create",
		}),
		// Row 2: existing owner reused + new property
		makeSuccessResult(map[string]string{
			"owner":    "would_use_existing",
			"property": "would_create",
		}),
		// Row 3: lease with 12 payments, earliest t1, latest t3
		makeLeaseResultWithSchedule(12, "XOF", 120_000, t1, t3, false),
		// Row 4: lease with 6 payments, earliest t2(not-earliest), latest t2(latest)
		makeLeaseResultWithSchedule(6, "XOF", 60_000, t3, t2, false),
		// Row 5: failed row
		makeFailedResult("owner_email is required"),
	}

	report := buildPreviewReport(results, true)

	if report == nil {
		t.Fatal("expected non-nil report for dryRun=true")
	}

	// ── Row counts ──────────────────────────────────────────────────────────
	if report.DryRun != true {
		t.Errorf("DryRun: got %v, want true", report.DryRun)
	}
	if report.TotalRows != 5 {
		t.Errorf("TotalRows: got %d, want 5", report.TotalRows)
	}
	if report.ValidRows != 4 {
		t.Errorf("ValidRows: got %d, want 4", report.ValidRows)
	}
	if report.RejectedRows != 1 {
		t.Errorf("RejectedRows: got %d, want 1", report.RejectedRows)
	}

	// ── Rejection reasons ───────────────────────────────────────────────────
	if report.RejectionReasons == nil {
		t.Fatal("RejectionReasons should not be nil")
	}
	if report.RejectionReasons["owner_email is required"] != 1 {
		t.Errorf("RejectionReasons[owner_email is required]: got %d, want 1", report.RejectionReasons["owner_email is required"])
	}

	// ── WouldCreate counts ──────────────────────────────────────────────────
	if report.WouldCreate["owner"] != 1 {
		t.Errorf("WouldCreate[owner]: got %d, want 1", report.WouldCreate["owner"])
	}
	if report.WouldCreate["property"] != 2 {
		t.Errorf("WouldCreate[property]: got %d, want 2", report.WouldCreate["property"])
	}

	// ── WouldUseExisting counts ─────────────────────────────────────────────
	if report.WouldUseExisting["owner"] != 1 {
		t.Errorf("WouldUseExisting[owner]: got %d, want 1", report.WouldUseExisting["owner"])
	}

	// ── Payment schedule aggregate ──────────────────────────────────────────
	if report.PaymentSchedule == nil {
		t.Fatal("PaymentSchedule should not be nil when lease rows are present")
	}
	if report.PaymentSchedule.TotalPayments != 18 {
		t.Errorf("TotalPayments: got %d, want 18", report.PaymentSchedule.TotalPayments)
	}

	wantAmount := domain.Money{Amount: 180_000, Currency: "XOF"}
	if report.PaymentSchedule.TotalAmount != wantAmount {
		t.Errorf("TotalAmount: got %+v, want %+v", report.PaymentSchedule.TotalAmount, wantAmount)
	}

	// Earliest across [t1, t3] = t1
	if report.PaymentSchedule.EarliestDueDate == nil {
		t.Fatal("EarliestDueDate should not be nil")
	}
	if !report.PaymentSchedule.EarliestDueDate.Equal(t1) {
		t.Errorf("EarliestDueDate: got %v, want %v", *report.PaymentSchedule.EarliestDueDate, t1)
	}

	// Latest across [t3, t2] = t2
	if report.PaymentSchedule.LatestDueDate == nil {
		t.Fatal("LatestDueDate should not be nil")
	}
	if !report.PaymentSchedule.LatestDueDate.Equal(t2) {
		t.Errorf("LatestDueDate: got %v, want %v", *report.PaymentSchedule.LatestDueDate, t2)
	}

	if report.PaymentSchedule.SuppressedLeases != 0 {
		t.Errorf("SuppressedLeases: got %d, want 0", report.PaymentSchedule.SuppressedLeases)
	}
}

// ─── TestOrchestrator_NonDryRunJob_NoPreviewSection ──────────────────────────

func TestOrchestrator_NonDryRunJob_NoPreviewSection(t *testing.T) {
	results := []*importDomain.ProcessResult{
		makeSuccessResult(map[string]string{"owner": "would_create"}),
	}

	// dryRun=false must return nil — this is the regression guard.
	report := buildPreviewReport(results, false)

	if report != nil {
		t.Errorf("expected nil report for dryRun=false, got %+v", report)
	}
}

// ─── Edge: no lease rows → no PaymentSchedule block ─────────────────────────

func TestOrchestrator_DryRunJob_NoLeaseRows_NoPaymentSchedule(t *testing.T) {
	results := []*importDomain.ProcessResult{
		makeSuccessResult(map[string]string{"owner": "would_create"}),
		makeSuccessResult(map[string]string{"property": "would_create"}),
	}

	report := buildPreviewReport(results, true)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if report.PaymentSchedule != nil {
		t.Errorf("expected nil PaymentSchedule when no lease rows, got %+v", report.PaymentSchedule)
	}
}

// ─── Edge: some rejected rows → rejection_reasons populated ─────────────────

func TestOrchestrator_DryRunJob_RejectedRows_RejectionReasonsPopulated(t *testing.T) {
	results := []*importDomain.ProcessResult{
		makeFailedResult("owner_email is required"),
		makeFailedResult("owner_email is required"),
		makeFailedResult("property_ref is required"),
		makeSuccessResult(map[string]string{"owner": "would_create"}),
	}

	report := buildPreviewReport(results, true)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if report.RejectedRows != 3 {
		t.Errorf("RejectedRows: got %d, want 3", report.RejectedRows)
	}
	if report.ValidRows != 1 {
		t.Errorf("ValidRows: got %d, want 1", report.ValidRows)
	}
	if report.RejectionReasons["owner_email is required"] != 2 {
		t.Errorf("RejectionReasons[owner_email is required]: got %d, want 2", report.RejectionReasons["owner_email is required"])
	}
	if report.RejectionReasons["property_ref is required"] != 1 {
		t.Errorf("RejectionReasons[property_ref is required]: got %d, want 1", report.RejectionReasons["property_ref is required"])
	}
}

// ─── Edge: warning-only rows → Warnings populated ───────────────────────────

func TestOrchestrator_DryRunJob_WarningRows_WarningsPopulated(t *testing.T) {
	results := []*importDomain.ProcessResult{
		makeWarningResult("warning_recurring_fees", "failed to parse recurring fees: invalid JSON"),
		makeWarningResult("warning_payment_schedule", "could not generate schedule: end_date before start_date"),
		makeSuccessResult(map[string]string{"owner": "would_create"}), // no warning
	}

	report := buildPreviewReport(results, true)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if len(report.Warnings) != 2 {
		t.Errorf("len(Warnings): got %d, want 2", len(report.Warnings))
	}

	// First warning: row 1, type warning_recurring_fees
	if report.Warnings[0].Row != 1 {
		t.Errorf("Warnings[0].Row: got %d, want 1", report.Warnings[0].Row)
	}
	if report.Warnings[0].Type != "warning_recurring_fees" {
		t.Errorf("Warnings[0].Type: got %q, want %q", report.Warnings[0].Type, "warning_recurring_fees")
	}

	// Second warning: row 2, type warning_payment_schedule
	if report.Warnings[1].Row != 2 {
		t.Errorf("Warnings[1].Row: got %d, want 2", report.Warnings[1].Row)
	}
	if report.Warnings[1].Type != "warning_payment_schedule" {
		t.Errorf("Warnings[1].Type: got %q, want %q", report.Warnings[1].Type, "warning_payment_schedule")
	}
}

// ─── Edge: suppressed leases → SuppressedLeases count ───────────────────────

func TestOrchestrator_DryRunJob_SuppressedLeases_Counted(t *testing.T) {
	t1 := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 12, 15, 0, 0, 0, 0, time.UTC)

	results := []*importDomain.ProcessResult{
		makeLeaseResultWithSchedule(12, "XOF", 120_000, t1, t2, false),
		makeSuppressedLeaseResult(), // suppressed
		makeSuppressedLeaseResult(), // suppressed
	}

	report := buildPreviewReport(results, true)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if report.PaymentSchedule == nil {
		t.Fatal("expected non-nil PaymentSchedule")
	}
	if report.PaymentSchedule.SuppressedLeases != 2 {
		t.Errorf("SuppressedLeases: got %d, want 2", report.PaymentSchedule.SuppressedLeases)
	}
	if report.PaymentSchedule.TotalPayments != 12 {
		t.Errorf("TotalPayments: got %d, want 12 (suppressed leases don't add payments)", report.PaymentSchedule.TotalPayments)
	}
}

// ─── TestBuildPreviewReport_EmptyResults ─────────────────────────────────────

func TestBuildPreviewReport_EmptyResults(t *testing.T) {
	report := buildPreviewReport([]*importDomain.ProcessResult{}, true)

	if report == nil {
		t.Fatal("expected non-nil report even for empty results")
	}
	if report.TotalRows != 0 {
		t.Errorf("TotalRows: got %d, want 0", report.TotalRows)
	}
	if report.PaymentSchedule != nil {
		t.Errorf("expected nil PaymentSchedule for empty results, got %+v", report.PaymentSchedule)
	}
	if report.RejectionReasons != nil {
		t.Errorf("expected nil RejectionReasons for empty results, got %+v", report.RejectionReasons)
	}
}

func TestBuildPreviewReport_MissingPropertyTitleWarningCarriesParams(t *testing.T) {
	r := makeSuccessResult(map[string]string{"property": "would_create"})
	r.Metadata = map[string]interface{}{
		"warning_property_title_missing":        "legacy_property_id=248 has no property_title",
		"warning_property_title_missing_params": map[string]string{"legacy_property_id": "248", "title": "Property 248"},
	}
	report := buildPreviewReport([]*importDomain.ProcessResult{r}, true)
	if len(report.Warnings) != 1 {
		t.Fatalf("warnings = %d, want 1", len(report.Warnings))
	}
	w := report.Warnings[0]
	if w.Type != "warning_property_title_missing" || w.Params["legacy_property_id"] != "248" || w.Params["title"] != "Property 248" {
		t.Fatalf("unexpected warning %+v", w)
	}
}
