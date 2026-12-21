package processors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock implementations
// ---------------------------------------------------------------------------

// mockExpenseService is a controllable stub for ExpenseServiceInterface.
type mockExpenseService struct {
	created     []*financialDomain.Expense
	listed      []*financialDomain.Expense
	listedTotal int64
	listErr     error
	createErr   error
	submitErr   error
	approveErr  error
	paidErr     error
}

func (m *mockExpenseService) Create(_ context.Context, req financialServices.CreateExpenseRequest, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	e := &financialDomain.Expense{}
	e.ID = domain.NewID()
	e.TenantID = tenantID
	e.Category = req.Category
	e.Description = req.Description
	e.Reference = req.Reference
	e.Amount = req.Amount
	e.BearerType = req.BearerType
	e.BearerID = req.BearerID
	e.PropertyID = req.PropertyID
	e.VendorID = req.VendorID
	e.IncurredDate = req.IncurredDate
	e.Status = financialDomain.ExpenseStatusDraft
	e.SourceType = financialDomain.ExpenseSourceImport
	if err := e.SetLineAttributes(req.Line); err != nil {
		return nil, err
	}
	m.created = append(m.created, e)
	return e, nil
}

func (m *mockExpenseService) Update(_ context.Context, id domain.ID, req financialServices.UpdateExpenseRequest, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) Delete(_ context.Context, id, tenantID, actorID domain.ID) error {
	return nil
}

func (m *mockExpenseService) Submit(_ context.Context, id, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	if m.submitErr != nil {
		return nil, m.submitErr
	}
	e := &financialDomain.Expense{}
	e.ID = id
	e.Status = financialDomain.ExpenseStatusPendingApproval
	return e, nil
}

func (m *mockExpenseService) Approve(_ context.Context, id, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	if m.approveErr != nil {
		return nil, m.approveErr
	}
	e := &financialDomain.Expense{}
	e.ID = id
	e.Status = financialDomain.ExpenseStatusApproved
	return e, nil
}

func (m *mockExpenseService) Reject(_ context.Context, id domain.ID, req financialServices.RejectExpenseRequest, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) MarkPaid(_ context.Context, id domain.ID, req financialServices.MarkExpensePaidRequest, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	if m.paidErr != nil {
		return nil, m.paidErr
	}
	e := &financialDomain.Expense{}
	e.ID = id
	e.Status = financialDomain.ExpenseStatusPaid
	return e, nil
}

func (m *mockExpenseService) Void(_ context.Context, id domain.ID, req financialServices.VoidExpenseRequest, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) AttachReceipt(_ context.Context, id, fileID, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) RemoveReceipt(_ context.Context, id, fileID, tenantID, actorID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) GetByID(_ context.Context, id, tenantID domain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}

func (m *mockExpenseService) List(_ context.Context, tenantID domain.ID, filter financialDomain.ExpenseFilter, page, limit int) ([]*financialDomain.Expense, int64, error) {
	if m.listErr != nil {
		return nil, 0, m.listErr
	}
	return m.listed, m.listedTotal, nil
}

func (m *mockExpenseService) GetStatistics(_ context.Context, tenantID domain.ID, from, to time.Time) (*financialServices.ExpenseStatistics, error) {
	return nil, nil
}

// mockVendorService is a controllable stub for VendorServiceInterface.
type mockVendorService struct {
	vendors      []*financialDomain.Vendor
	vendorsTotal int64
	listErr      error
	createErr    error
	created      []*financialDomain.Vendor
}

func (m *mockVendorService) Create(_ context.Context, req financialServices.CreateVendorRequest, tenantID, actorID domain.ID) (*financialDomain.Vendor, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	v := &financialDomain.Vendor{}
	v.ID = domain.NewID()
	v.TenantID = tenantID
	v.DisplayName = req.DisplayName
	v.VendorKind = req.VendorKind
	m.created = append(m.created, v)
	return v, nil
}

func (m *mockVendorService) Update(_ context.Context, id domain.ID, req financialServices.UpdateVendorRequest, tenantID, actorID domain.ID) (*financialDomain.Vendor, error) {
	return nil, nil
}

func (m *mockVendorService) GetByID(_ context.Context, id, tenantID domain.ID) (*financialDomain.Vendor, error) {
	return nil, nil
}

func (m *mockVendorService) List(_ context.Context, tenantID domain.ID, filter financialDomain.VendorFilter, page, limit int) ([]*financialDomain.Vendor, int64, error) {
	if m.listErr != nil {
		return nil, 0, m.listErr
	}
	return m.vendors, m.vendorsTotal, nil
}

func (m *mockVendorService) GetAccount(_ context.Context, vendorID, tenantID domain.ID) (*financialDomain.VendorAccount, error) {
	return nil, nil
}

func (m *mockVendorService) GetExpenses(_ context.Context, vendorID, tenantID domain.ID, page, limit int) ([]*financialDomain.Expense, int64, error) {
	return nil, 0, nil
}

func (m *mockVendorService) GetPayablesAgingReport(_ context.Context, tenantID domain.ID, asOf time.Time) (*financialDomain.VendorAgingReport, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestProcessor(expSvc financialServices.ExpenseServiceInterface, vndSvc financialServices.VendorServiceInterface) *ExpenseImportProcessor {
	return NewExpenseImportProcessor(expSvc, vndSvc, nil, nil)
}

func testTenantID() domain.ID { return domain.NewID() }
func testUserID() domain.ID   { return domain.NewID() }

func defaultOptions() importDomain.ProcessOptions {
	return importDomain.ProcessOptions{
		SkipDuplicates:  true,
		ContinueOnError: true,
	}
}

func validRecord() map[string]string {
	return map[string]string{
		"category":           "maintenance",
		"subcategory":        "plumbing",
		"description":        "Pipe repair ground floor",
		"reference":          "INV-TEST-001",
		"amount":             "150000",
		"currency":           "XOF",
		"tax_amount":         "",
		"bearer_type":        "agency",
		"bearer_identifier":  "",
		"property_reference": "",
		"vendor_name":        "",
		"incurred_date":      "2024-01-15",
		"due_date":           "",
		"status":             "draft",
		"notes":              "",
	}
}

// ---------------------------------------------------------------------------
// 1. GetEntityType
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_GetEntityType(t *testing.T) {
	p := newTestProcessor(nil, nil)
	if p.GetEntityType() != importDomain.EntityTypeExpenses {
		t.Errorf("expected EntityTypeExpenses, got %s", p.GetEntityType())
	}
}

// ---------------------------------------------------------------------------
// 2. GetTemplate
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_GetTemplate(t *testing.T) {
	p := newTestProcessor(nil, nil)
	tmpl := p.GetTemplate()
	if tmpl == nil {
		t.Fatal("expected template, got nil")
	}
	if tmpl.EntityType != importDomain.EntityTypeExpenses {
		t.Errorf("wrong entity type in template: %s", tmpl.EntityType)
	}
	requiredFields := map[string]bool{"category": true, "description": true, "amount": true, "bearer_type": true, "incurred_date": true}
	for _, field := range tmpl.Fields {
		if _, ok := requiredFields[field.Name]; ok && !field.Required {
			t.Errorf("field %s should be required", field.Name)
		}
	}
	if len(tmpl.SampleData) == 0 {
		t.Error("template should include sample data")
	}
}

// ---------------------------------------------------------------------------
// 3. ValidateRecord
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ValidateRecord_Valid(t *testing.T) {
	p := newTestProcessor(nil, nil)
	errs := p.ValidateRecord(context.Background(), validRecord())
	if len(errs) != 0 {
		t.Errorf("expected 0 errors for valid record, got %d: %v", len(errs), errs)
	}
}

func TestExpenseImportProcessor_ValidateRecord_InvalidCategory(t *testing.T) {
	p := newTestProcessor(nil, nil)
	rec := validRecord()
	rec["category"] = "not_a_real_category"
	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) == 0 {
		t.Error("expected validation error for invalid category")
	}
	found := false
	for _, e := range errs {
		if e.Column == "category" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected column=category in error list")
	}
}

func TestExpenseImportProcessor_ValidateRecord_MissingDescription(t *testing.T) {
	p := newTestProcessor(nil, nil)
	rec := validRecord()
	rec["description"] = ""
	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) == 0 {
		t.Error("expected validation error for missing description")
	}
}

func TestExpenseImportProcessor_ValidateRecord_NegativeAmount(t *testing.T) {
	p := newTestProcessor(nil, nil)
	rec := validRecord()
	rec["amount"] = "-5000"
	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) == 0 {
		t.Error("expected validation error for negative amount")
	}
}

func TestExpenseImportProcessor_ValidateRecord_BadDate(t *testing.T) {
	p := newTestProcessor(nil, nil)
	rec := validRecord()
	rec["incurred_date"] = "15/01/2024"
	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) == 0 {
		t.Error("expected validation error for bad incurred_date format")
	}
}

func TestExpenseImportProcessor_ValidateRecord_InvalidStatus(t *testing.T) {
	p := newTestProcessor(nil, nil)
	rec := validRecord()
	rec["status"] = "rejected" // rejected is not a valid import target
	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) == 0 {
		t.Error("expected validation error for status=rejected")
	}
}

func TestExpenseImportProcessor_ValidateRecord_AllRequiredMissing(t *testing.T) {
	p := newTestProcessor(nil, nil)
	errs := p.ValidateRecord(context.Background(), map[string]string{})
	// expect errors for: category, description, amount, bearer_type, incurred_date
	if len(errs) < 5 {
		t.Errorf("expected at least 5 validation errors for empty record, got %d", len(errs))
	}
}

// ---------------------------------------------------------------------------
// 4. ProcessRecord — valid single row
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_ValidSingleRow(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	result, err := p.ProcessRecord(ctx, validRecord(), tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true, got false; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if result.Action != importDomain.ImportActionCreated {
		t.Errorf("expected action=created, got %s", result.Action)
	}
	if len(expSvc.created) != 1 {
		t.Errorf("expected 1 expense created, got %d", len(expSvc.created))
	}
}

// ---------------------------------------------------------------------------
// 5. ProcessRecord — 10 rows with mixed bearer types
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_MixedBearerTypes(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()
	opts := defaultOptions()

	bearers := []string{"owner", "renter", "agency", "passthrough", "owner", "renter", "agency", "passthrough", "agency", "agency"}
	for i, bearer := range bearers {
		rec := validRecord()
		rec["bearer_type"] = bearer
		rec["reference"] = fmt.Sprintf("INV-%d", i)
		rec["incurred_date"] = "2024-01-01"
		_, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
		if err != nil {
			t.Fatalf("row %d: unexpected error: %v", i, err)
		}
	}

	if len(expSvc.created) != 10 {
		t.Errorf("expected 10 expenses created, got %d", len(expSvc.created))
	}
}

// ---------------------------------------------------------------------------
// 6. ProcessRecord — invalid category is skipped, others processed
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_InvalidCategorySkipped(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()
	opts := defaultOptions()

	// Row 1: invalid category
	badRow := validRecord()
	badRow["category"] = "not_valid"
	badRow["reference"] = "INV-BAD"
	result1, _ := p.ProcessRecord(ctx, badRow, tenantID, userID, opts)
	if result1.Success {
		t.Error("expected row with invalid category to fail")
	}
	if len(result1.ValidationErrors) == 0 {
		t.Error("expected validation errors for bad category row")
	}

	// Row 2: valid — should still be created
	goodRow := validRecord()
	goodRow["reference"] = "INV-GOOD"
	result2, _ := p.ProcessRecord(ctx, goodRow, tenantID, userID, opts)
	if !result2.Success {
		t.Error("expected valid row to succeed")
	}

	if len(expSvc.created) != 1 {
		t.Errorf("expected only 1 expense created (valid row), got %d", len(expSvc.created))
	}
}

// ---------------------------------------------------------------------------
// 7. ProcessRecord — duplicate row is skipped
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_DuplicateSkipped(t *testing.T) {
	// Pre-seed the mock with an existing expense that matches the reference
	existingRef := "INV-DUPE-001"
	existing := &financialDomain.Expense{}
	existing.ID = domain.NewID()
	existing.Reference = existingRef
	existing.IncurredDate, _ = time.Parse("2006-01-02", "2024-01-15")

	expSvc := &mockExpenseService{
		listed:      []*financialDomain.Expense{existing},
		listedTotal: 1,
	}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()
	opts := defaultOptions()
	opts.SkipDuplicates = true

	rec := validRecord()
	rec["reference"] = existingRef

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("expected action=skipped, got %s", result.Action)
	}
	if len(expSvc.created) != 0 {
		t.Error("expected no new expense created for duplicate row")
	}
}

// ---------------------------------------------------------------------------
// 8. ProcessRecord — vendor already exists → linked to existing vendor
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_VendorAlreadyExists(t *testing.T) {
	existingVendor := &financialDomain.Vendor{}
	existingVendor.ID = domain.NewID()
	existingVendor.DisplayName = "Senelec"

	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{
		vendors:      []*financialDomain.Vendor{existingVendor},
		vendorsTotal: 1,
	}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["vendor_name"] = "Senelec"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got errors: %v", result.ProcessingErrors)
	}
	// No new vendor should have been created
	if len(vndSvc.created) != 0 {
		t.Error("expected no new vendor created when one already exists")
	}
	// Expense should be linked to the existing vendor
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created")
	}
	if expSvc.created[0].VendorID == nil || *expSvc.created[0].VendorID != existingVendor.ID {
		t.Error("expected expense to be linked to the existing vendor")
	}
}

// ---------------------------------------------------------------------------
// 9. ProcessRecord — vendor does not exist → no vendor created, name kept as recipient
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_UnknownVendorNotCreated(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{vendors: nil, vendorsTotal: 0}
	p := newTestProcessor(expSvc, vndSvc)

	rec := validRecord()
	rec["vendor_name"] = "Nouvelle Entreprise SARL"

	result, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success, got errors: %v", result.ProcessingErrors)
	}
	if len(vndSvc.created) != 0 {
		t.Errorf("the import must never create vendors, created %d", len(vndSvc.created))
	}
	if got := result.Metadata["vendor_unmatched"]; got != "Nouvelle Entreprise SARL" {
		t.Errorf("expected vendor_unmatched metadata, got %v", got)
	}
	req := expSvc.created[0]
	if req.VendorID != nil {
		t.Errorf("expected no vendor link, got %v", *req.VendorID)
	}
	if req.RecipientType != financialDomain.RecipientVendor || req.RecipientName != "Nouvelle Entreprise SARL" {
		t.Errorf("expected the name kept as a vendor recipient, got %q %q", req.RecipientType, req.RecipientName)
	}
}

// ---------------------------------------------------------------------------
// 9b. ProcessRecord — a third-party recipient is never looked up as a vendor
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_ThirdPartyRecipientSkipsVendorLookup(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{vendors: []*financialDomain.Vendor{{DisplayName: "M. TEH Toh"}}, vendorsTotal: 1}
	p := newTestProcessor(expSvc, vndSvc)

	rec := validRecord()
	rec["vendor_name"] = "M. TEH Toh"
	rec["recipient_type"] = "third_party"
	rec["channel"] = "cash"

	result, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions())
	if err != nil || !result.Success {
		t.Fatalf("expected success, got %v %v", err, result.ProcessingErrors)
	}
	req := expSvc.created[0]
	if req.VendorID != nil || len(vndSvc.created) != 0 {
		t.Errorf("a third-party recipient must not become or link a vendor")
	}
	if req.RecipientType != financialDomain.RecipientThirdParty || req.Channel != "cash" {
		t.Errorf("expected third_party recipient paid in cash, got %q %q", req.RecipientType, req.Channel)
	}
}

// ---------------------------------------------------------------------------
// 10. ProcessRecord — property reference not found → nil property_id with warning
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_PropertyNotFound(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		nil,
		func(_ context.Context, _ domain.ID, ref string) (*domain.ID, error) {
			return nil, fmt.Errorf("property not found: %s", ref)
		},
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["property_reference"] = "MISSING-CODE"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should succeed — expense created with nil property_id
	if !result.Success {
		t.Errorf("expected success even when property lookup fails, got errors: %v", result.ProcessingErrors)
	}
	if _, ok := result.Metadata["property_lookup_warning"]; !ok {
		t.Error("expected property_lookup_warning in metadata")
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense created despite missing property")
	}
	if expSvc.created[0].PropertyID != nil {
		t.Error("expected PropertyID to be nil when property lookup fails")
	}
}

// ---------------------------------------------------------------------------
// 11. ProcessRecord — status=paid → full lifecycle traversal (mock ledger passes)
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_StatusPaidHappyPath(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["status"] = "paid"
	rec["bearer_type"] = "agency" // agency bearer does not need bearer_id for ledger

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success for paid import, got errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if result.Action != importDomain.ImportActionCreated {
		t.Errorf("expected action=created, got %s", result.Action)
	}
	// No processing errors expected — mock approve/submit/paid all succeed
	if len(result.ProcessingErrors) > 0 {
		t.Errorf("expected no processing errors, got %v", result.ProcessingErrors)
	}
}

// ---------------------------------------------------------------------------
// 12. ProcessRecord — status=approved but owner bearer_id not resolved → degraded to draft
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_ApprovedDegradedToDraft(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	// Owner lookup always fails
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, id string) (*domain.ID, error) {
			return nil, fmt.Errorf("owner not found: %s", id)
		},
		nil,
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = "unknown@owner.sn"
	rec["status"] = "approved"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should create as draft (degraded) — no submit/approve calls
	if !result.Success {
		t.Errorf("expected success (draft fallback), got errors: %v", result.ProcessingErrors)
	}
	if _, ok := result.Metadata["status_degraded_to_draft"]; !ok {
		t.Error("expected status_degraded_to_draft in metadata")
	}
}

// ---------------------------------------------------------------------------
// 13. ProcessRecord — large batch (100 rows, 95 valid + 5 invalid)
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_LargeBatch(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()
	opts := defaultOptions()

	successes, failures := 0, 0
	for i := 0; i < 100; i++ {
		rec := validRecord()
		rec["reference"] = fmt.Sprintf("INV-BATCH-%03d", i)
		// rows 10, 25, 50, 75, 90 are invalid (bad category)
		if i == 10 || i == 25 || i == 50 || i == 75 || i == 90 {
			rec["category"] = "invalid_cat"
		}
		result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
		if err != nil {
			t.Fatalf("row %d: unexpected error: %v", i, err)
		}
		if result.Success {
			successes++
		} else {
			failures++
		}
	}

	if successes != 95 {
		t.Errorf("expected 95 successes, got %d", successes)
	}
	if failures != 5 {
		t.Errorf("expected 5 failures, got %d", failures)
	}
	if len(expSvc.created) != 95 {
		t.Errorf("expected 95 expenses created, got %d", len(expSvc.created))
	}
}

// ---------------------------------------------------------------------------
// 14. ProcessRecord — validate_only skips creation
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_ValidateOnly(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()
	opts := importDomain.ProcessOptions{ValidateOnly: true}

	result, err := p.ProcessRecord(ctx, validRecord(), tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("expected action=skipped in validate_only mode, got %s", result.Action)
	}
	if len(expSvc.created) != 0 {
		t.Error("expected no expense created in validate_only mode")
	}
}

// ---------------------------------------------------------------------------
// 15. SupportsOperation
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_SupportsOperation(t *testing.T) {
	p := newTestProcessor(nil, nil)
	if !p.SupportsOperation(importDomain.OperationCreate) {
		t.Error("expected OperationCreate to be supported")
	}
	if !p.SupportsOperation(importDomain.OperationValidate) {
		t.Error("expected OperationValidate to be supported")
	}
	if p.SupportsOperation(importDomain.OperationDelete) {
		t.Error("expected OperationDelete to NOT be supported")
	}
}

// ---------------------------------------------------------------------------
// 16. ProcessRecord — submit fails → expense still marked as success but with error in metadata
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_SubmitFails(t *testing.T) {
	expSvc := &mockExpenseService{submitErr: fmt.Errorf("submit denied")}
	vndSvc := &mockVendorService{}
	p := newTestProcessor(expSvc, vndSvc)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["status"] = "pending_approval"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expense was created; we report success=true with a status_advance_error metadata key
	if !result.Success {
		t.Error("expected success=true even when advance fails (expense was created)")
	}
	if _, ok := result.Metadata["status_advance_error"]; !ok {
		t.Error("expected status_advance_error metadata key when submit fails")
	}
}

// ---------------------------------------------------------------------------
// 17. ProcessRecord — owner-bearer linking: bearer_type=owner + bearer_identifier
//     resolves correctly and sets BearerID on the created expense.
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_OwnerBearerLinking(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	resolvedOwnerID := domain.NewID()
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
			// Simulate successful owner lookup by email
			if identifier == "mamadou.fall@example.sn" {
				return &resolvedOwnerID, nil
			}
			return nil, fmt.Errorf("owner not found: %s", identifier)
		},
		nil,
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = "mamadou.fall@example.sn"
	rec["status"] = "draft" // stay at draft so we don't need ledger wiring

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created")
	}

	created := expSvc.created[0]

	// BearerType must be "owner"
	if created.BearerType != financialDomain.ExpenseBearerOwner {
		t.Errorf("expected BearerType=owner, got %s", created.BearerType)
	}

	// BearerID must be set to the resolved owner ID
	if created.BearerID == nil {
		t.Fatal("expected BearerID to be set (owner resolved successfully)")
	}
	if *created.BearerID != resolvedOwnerID {
		t.Errorf("expected BearerID=%s, got %s", resolvedOwnerID, *created.BearerID)
	}

	// No bearer_lookup_warning should be present — lookup succeeded
	if _, ok := result.Metadata["bearer_lookup_warning"]; ok {
		t.Errorf("unexpected bearer_lookup_warning in metadata: %v", result.Metadata["bearer_lookup_warning"])
	}
}

// ---------------------------------------------------------------------------
// 18. ProcessRecord — owner not found → error returned, expense not created
//     (owner lookup fails → returns error when owner is required).
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_OwnerNotFound(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
			return nil, fmt.Errorf("owner not found by email or code: %s", identifier)
		},
		nil,
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = "ghost@example.sn"
	rec["status"] = "draft"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expense should still be created (lookup failure is a warning, not an abort)
	// but BearerID should be nil.
	if !result.Success {
		t.Errorf("expected success even when owner lookup fails (expense created as draft), got errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created even when owner lookup fails")
	}
	if expSvc.created[0].BearerID != nil {
		t.Error("expected BearerID to be nil when owner lookup fails")
	}

	// A bearer_lookup_warning should be recorded in metadata
	if _, ok := result.Metadata["bearer_lookup_warning"]; !ok {
		t.Error("expected bearer_lookup_warning in metadata when owner lookup fails")
	}
}

// ---------------------------------------------------------------------------
// 19. ProcessRecord — backward compatibility: CSV without bearer_identifier
//     (empty string) for agency bearer_type works normally — no lookup attempted.
// ---------------------------------------------------------------------------

func TestExpenseImportProcessor_ProcessRecord_BackwardCompatNoBearerIdentifier(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	// lookupOwner is configured but should never be called for agency bearer
	lookupCalled := false
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, _ string) (*domain.ID, error) {
			lookupCalled = true
			return nil, fmt.Errorf("should not be called")
		},
		nil,
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	// CSV row without bearer_identifier column — map key absent (zero value "")
	rec := map[string]string{
		"category":    "maintenance",
		"description": "Pipe repair ground floor",
		"amount":      "150000",
		"currency":    "XOF",
		"bearer_type": "agency",
		// bearer_identifier intentionally omitted
		"incurred_date": "2024-01-15",
		"status":        "draft",
	}

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success for agency bearer without bearer_identifier: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created")
	}
	if lookupCalled {
		t.Error("expected owner lookup NOT to be called for agency bearer_type")
	}
	if expSvc.created[0].BearerID != nil {
		t.Error("expected BearerID to be nil for agency bearer")
	}
}

// ---------------------------------------------------------------------------
// Phase 4 — Edge case verification tests
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 20. TestExpenseImport_PropertyCodeResolution
// property_reference holds a property code (not a UUID). The lookupProperty
// closure must handle it and return the correct ID.
// ---------------------------------------------------------------------------

func TestExpenseImport_PropertyCodeResolution(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	const propertyCode = "ALM01-01-K"
	resolvedPropertyID := domain.NewID()

	// lookupProperty simulates the UUID-first → code-fallback logic used in production.
	// Here the input is not a UUID, so it resolves via the code path.
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		nil,
		func(_ context.Context, _ domain.ID, reference string) (*domain.ID, error) {
			if reference == propertyCode {
				id := resolvedPropertyID
				return &id, nil
			}
			return nil, fmt.Errorf("property not found: %s", reference)
		},
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["property_reference"] = propertyCode

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success for property code resolution; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created")
	}

	created := expSvc.created[0]
	if created.PropertyID == nil {
		t.Fatal("expected PropertyID to be set")
	}
	if *created.PropertyID != resolvedPropertyID {
		t.Errorf("expected PropertyID=%s, got %s", resolvedPropertyID, *created.PropertyID)
	}
	// No property_lookup_warning should appear — lookup succeeded.
	if _, ok := result.Metadata["property_lookup_warning"]; ok {
		t.Errorf("unexpected property_lookup_warning in metadata: %v", result.Metadata["property_lookup_warning"])
	}
}

// ---------------------------------------------------------------------------
// 21. TestExpenseImport_NeverCreatesVendors
// An unknown vendor_name across many rows still creates no vendor record.
// ---------------------------------------------------------------------------

func TestExpenseImport_NeverCreatesVendors(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{vendors: nil, vendorsTotal: 0}
	p := NewExpenseImportProcessor(expSvc, vndSvc, nil, nil)

	for i, name := range []string{"Unknown Artisan SARL", "SEVEN FORCE", "Mme FLIN"} {
		rec := validRecord()
		rec["reference"] = fmt.Sprintf("REF-%d", i)
		rec["vendor_name"] = name
		if _, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if len(vndSvc.created) != 0 {
		t.Fatalf("expected no vendors created, got %d", len(vndSvc.created))
	}
	if len(expSvc.created) != 3 {
		t.Fatalf("expected 3 expenses, got %d", len(expSvc.created))
	}
}

// ---------------------------------------------------------------------------
// 22. TestExpenseImport_OwnerCodeAsBearerIdentifier
// bearer_type=owner with a bearer_identifier that is an owner code (not email).
// The lookupOwner closure must try the code path and resolve the owner ID.
// ---------------------------------------------------------------------------

func TestExpenseImport_OwnerCodeAsBearerIdentifier(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	const ownerCode = "OWN-4521"
	resolvedOwnerID := domain.NewID()

	// lookupOwner simulates the email-first → code-fallback resolution used in production.
	// Here the identifier is a code, not an email, so the second lookup path is taken.
	ownerLookupCalled := false
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
			ownerLookupCalled = true
			if identifier == ownerCode {
				id := resolvedOwnerID
				return &id, nil
			}
			return nil, fmt.Errorf("owner not found by email or code: %s", identifier)
		},
		nil,
	)

	ctx := context.Background()
	tenantID := testTenantID()
	userID := testUserID()

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = ownerCode // owner code, not email
	rec["status"] = "draft"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success for owner code bearer resolution; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if !ownerLookupCalled {
		t.Error("expected lookupOwner to be called")
	}
	if len(expSvc.created) == 0 {
		t.Fatal("expected expense to be created")
	}

	created := expSvc.created[0]
	if created.BearerType != financialDomain.ExpenseBearerOwner {
		t.Errorf("expected BearerType=owner, got %s", created.BearerType)
	}
	if created.BearerID == nil {
		t.Fatal("expected BearerID to be set (owner code resolved)")
	}
	if *created.BearerID != resolvedOwnerID {
		t.Errorf("expected BearerID=%s, got %s", resolvedOwnerID, *created.BearerID)
	}
	// No bearer_lookup_warning — lookup succeeded.
	if _, ok := result.Metadata["bearer_lookup_warning"]; ok {
		t.Errorf("unexpected bearer_lookup_warning: %v", result.Metadata["bearer_lookup_warning"])
	}
}

// ---------------------------------------------------------------------------
// 23. TestExpenseImport_OwnerEmailBearer_LogsDeprecation
// Soft transition: bearer_type=owner with an email-shaped bearer_identifier
// must still resolve, but emit a DEPRECATION line to stdout to nudge customers
// toward owner_code.
// ---------------------------------------------------------------------------

func TestExpenseImport_OwnerEmailBearer_LogsDeprecation(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	resolvedOwnerID := domain.NewID()
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
			return &resolvedOwnerID, nil
		},
		nil,
	)

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = "fatou.diop@example.sn"
	rec["status"] = "draft"

	stdout := captureStdout(t, func() {
		_, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if !strings.Contains(stdout, "DEPRECATION") {
		t.Errorf("expected DEPRECATION log when bearer_identifier is an email; stdout=%q", stdout)
	}
	if !strings.Contains(stdout, "fatou.diop@example.sn") {
		t.Errorf("expected the offending email in the deprecation log; stdout=%q", stdout)
	}
}

// ---------------------------------------------------------------------------
// 24. TestExpenseImport_OwnerCodeBearer_NoDeprecation
// Soft transition: bearer_type=owner with a non-email identifier (owner_code)
// must NOT emit a deprecation log.
// ---------------------------------------------------------------------------

func TestExpenseImport_OwnerCodeBearer_NoDeprecation(t *testing.T) {
	expSvc := &mockExpenseService{}
	vndSvc := &mockVendorService{}

	resolvedOwnerID := domain.NewID()
	p := NewExpenseImportProcessor(
		expSvc,
		vndSvc,
		func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
			return &resolvedOwnerID, nil
		},
		nil,
	)

	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = "OWN-7788"
	rec["status"] = "draft"

	stdout := captureStdout(t, func() {
		_, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if strings.Contains(stdout, "DEPRECATION") {
		t.Errorf("did not expect DEPRECATION log for owner_code bearer; stdout=%q", stdout)
	}
}

// captureStdout temporarily replaces os.Stdout with a pipe and returns whatever
// fn writes to it. Used to assert on fmt.Printf-based deprecation logs.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan struct{})
	var buf bytes.Buffer
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	fn()

	_ = w.Close()
	os.Stdout = orig
	<-done
	return buf.String()
}

// ---------------------------------------------------------------------------
// Server-side legacy-id resolution (internal-legacy-id-resolution.md)
// ---------------------------------------------------------------------------

// legacyOwnerPropertyRecord is an owner-borne expense row carrying legacy ids but NO
// bearer_identifier / property_reference — so resolution can ONLY come from the legacy maps.
func legacyOwnerPropertyRecord(legacyOwnerID, legacyPropertyID string) map[string]string {
	rec := validRecord()
	rec["bearer_type"] = "owner"
	rec["bearer_identifier"] = ""
	rec["property_reference"] = ""
	rec["legacy_owner_id"] = legacyOwnerID
	rec["legacy_property_id"] = legacyPropertyID
	return rec
}

func TestExpenseImportProcessor_ProcessRecord_ResolvesLegacyOwnerAndProperty(t *testing.T) {
	expSvc := &mockExpenseService{}
	p := newTestProcessor(expSvc, &mockVendorService{})

	ownerID := domain.NewID()
	propertyID := domain.NewID()
	p.legacyMaps = &resolvers.LegacyEntityMaps{
		OwnerByLegacyID:    map[string]domain.ID{"63": ownerID},
		PropertyByLegacyID: map[string]domain.ID{"329": propertyID},
	}

	result, err := p.ProcessRecord(context.Background(), legacyOwnerPropertyRecord("63", "329"),
		testTenantID(), testUserID(), defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(expSvc.created) != 1 {
		t.Fatalf("expected 1 expense created, got %d", len(expSvc.created))
	}
	got := expSvc.created[0]
	if got.BearerID == nil || *got.BearerID != ownerID {
		t.Errorf("bearer_id: expected resolved owner %s, got %v", ownerID, got.BearerID)
	}
	if got.PropertyID == nil || *got.PropertyID != propertyID {
		t.Errorf("property_id: expected resolved property %s, got %v", propertyID, got.PropertyID)
	}
}

// Legacy owner id resolves AHEAD of the bearer_identifier email/code lookup.
func TestExpenseImportProcessor_ProcessRecord_LegacyOwnerIDTakesPrecedence(t *testing.T) {
	expSvc := &mockExpenseService{}
	legacyOwnerID := domain.NewID()
	fallbackOwnerID := domain.NewID()

	// lookupOwner would resolve bearer_identifier to a DIFFERENT owner — must NOT win.
	p := NewExpenseImportProcessor(expSvc, &mockVendorService{},
		func(_ context.Context, _ domain.ID, _ string) (*domain.ID, error) { return &fallbackOwnerID, nil },
		nil)
	p.legacyMaps = &resolvers.LegacyEntityMaps{OwnerByLegacyID: map[string]domain.ID{"63": legacyOwnerID}}

	rec := legacyOwnerPropertyRecord("63", "")
	rec["bearer_identifier"] = "owner@example.com" // present, but legacy id should win

	if _, err := p.ProcessRecord(context.Background(), rec, testTenantID(), testUserID(), defaultOptions()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(expSvc.created) != 1 {
		t.Fatalf("expected 1 expense created, got %d", len(expSvc.created))
	}
	if got := expSvc.created[0]; got.BearerID == nil || *got.BearerID != legacyOwnerID {
		t.Errorf("expected legacy owner %s to win over fallback %s, got %v", legacyOwnerID, fallbackOwnerID, got.BearerID)
	}
}

// An unresolved legacy id warns (no fallback identifier present) rather than silently dropping.
// An owner cost whose legacy owner MAAGI doesn't know fails the row instead of
// being charged to no one.
func TestExpenseImportProcessor_ProcessRecord_UnresolvedLegacyOwnerFails(t *testing.T) {
	expSvc := &mockExpenseService{}
	p := newTestProcessor(expSvc, &mockVendorService{})
	p.legacyMaps = &resolvers.LegacyEntityMaps{OwnerByLegacyID: map[string]domain.ID{}} // empty — "99" won't resolve

	result, err := p.ProcessRecord(context.Background(), legacyOwnerPropertyRecord("99", "88"),
		testTenantID(), testUserID(), defaultOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success || len(result.ProcessingErrors) != 1 {
		t.Fatalf("expected the row to fail with one error, got %+v", result)
	}
	if len(expSvc.created) != 0 {
		t.Errorf("no expense is created for an unknown owner, got %d", len(expSvc.created))
	}
}
