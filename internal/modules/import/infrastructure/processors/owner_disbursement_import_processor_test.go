package processors

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Minimal mock for financialDomain.HistoricalCommissionRateRepository
// ---------------------------------------------------------------------------

type mockHistoricalCommissionRateRepo struct {
	created   []*financialDomain.HistoricalCommissionRate
	createErr error
}

func (m *mockHistoricalCommissionRateRepo) Create(_ context.Context, row *financialDomain.HistoricalCommissionRate) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = append(m.created, row)
	return nil
}

func (m *mockHistoricalCommissionRateRepo) FindRateAt(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*financialDomain.HistoricalCommissionRate, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Minimal mock for financialDomain.TransactionRepository
// ---------------------------------------------------------------------------

type mockTransactionRepo struct {
	created    []*financialDomain.Transaction
	createErr  error
	findResult *financialDomain.Transaction
	findErr    error
}

func (m *mockTransactionRepo) Create(_ context.Context, tx *financialDomain.Transaction) error {
	if m.createErr != nil {
		return m.createErr
	}
	if tx.ID == (domain.ID{}) {
		tx.ID = domain.NewID()
	}
	m.created = append(m.created, tx)
	return nil
}

func (m *mockTransactionRepo) GetByID(_ context.Context, id domain.ID) (*financialDomain.Transaction, error) {
	return nil, nil
}

func (m *mockTransactionRepo) Update(_ context.Context, tx *financialDomain.Transaction) error {
	return nil
}

func (m *mockTransactionRepo) Delete(_ context.Context, id domain.ID) error {
	return nil
}

func (m *mockTransactionRepo) GetByTenant(_ context.Context, tenantID domain.ID, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) GetByProperty(_ context.Context, propertyID, tenantID domain.ID, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) GetByAgent(_ context.Context, agentID, tenantID domain.ID, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) GetByClient(_ context.Context, clientID, tenantID domain.ID, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) GetByType(_ context.Context, transactionType string, tenantID domain.ID, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) GetByDateRange(_ context.Context, tenantID domain.ID, startDate, endDate time.Time, limit, offset int) ([]*financialDomain.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockTransactionRepo) FindByPropertyOwnerDate(_ context.Context, propertyID, ownerID domain.ID, date time.Time, tenantID domain.ID) (*financialDomain.Transaction, error) {
	return m.findResult, m.findErr
}

func (m *mockTransactionRepo) GetCommissionTransactions(_ context.Context, agentID, tenantID domain.ID, from, to time.Time) ([]*financialDomain.Transaction, error) {
	return nil, nil
}

func (m *mockTransactionRepo) GetUnpaidCommissions(_ context.Context, tenantID domain.ID) ([]*financialDomain.Transaction, error) {
	return nil, nil
}

func (m *mockTransactionRepo) GetTransactionStats(_ context.Context, tenantID domain.ID, from, to time.Time) (*financialDomain.TransactionStats, error) {
	return nil, nil
}

func (m *mockTransactionRepo) GetAgentPerformance(_ context.Context, tenantID domain.ID, from, to time.Time) ([]*financialDomain.AgentPerformance, error) {
	return nil, nil
}

func (m *mockTransactionRepo) FindByIdempotencyKey(_ context.Context, tenantID domain.ID, key string) (*financialDomain.Transaction, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newDisbursementProcessor(repo *mockTransactionRepo) *OwnerDisbursementImportProcessor {
	propertyID := domain.NewID()
	ownerID := domain.NewID()

	resolveProperty := func(_ context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
		id := propertyID
		return &id, nil
	}
	resolveOwner := func(_ context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
		id := ownerID
		return &id, nil
	}

	p := NewOwnerDisbursementImportProcessor(
		repo,
		nil, // ledgerService — not needed for these tests
		nil, // ownerAccountSvc — not needed for these tests
		resolveProperty,
		resolveOwner,
		nil, // fileService
		nil, // zipExtractor
	)
	// TransactionService is the only ledger path now. Wire a mock creator that
	// mirrors each synthesized Transaction into repo so the many repo.created
	// assertions in this suite keep working without per-test rewrites.
	creator := newMockTransactionCreator()
	creator.mirrorRepo = repo
	p.withTransactionCreator(creator)
	// Initialize seenOwners as PreProcess would do.
	p.seenOwners = make(map[string]bool)
	return p
}

// validDisbursementRecord returns a minimal valid owner disbursement record.
func validDisbursementRecord() map[string]string {
	return map[string]string{
		"property_id":       "550e8400-e29b-41d4-a716-446655440000",
		"owner_email":       "owner@example.com",
		"amount":            "500000",
		"currency":          "XOF",
		"disbursement_date": "2024-01-15",
		"status":            "completed",
	}
}

func disbursementOptions() importDomain.ProcessOptions {
	return importDomain.ProcessOptions{
		SkipDuplicates:  true,
		ContinueOnError: true,
	}
}

// ---------------------------------------------------------------------------
// Test 1: opening_balance present on first row → synthetic transaction created
// ---------------------------------------------------------------------------

func TestOwnerOpeningBalance_FirstRowCreatesRecord(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	rec := validDisbursementRecord()
	rec["opening_balance"] = "630000"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true, got false; processing errors: %v", result.ProcessingErrors)
	}

	// Expect two transactions: opening_balance + regular disbursement.
	if len(repo.created) != 2 {
		t.Fatalf("expected 2 transactions created (opening_balance + disbursement), got %d", len(repo.created))
	}

	obTx := repo.created[0]
	if obTx.TransactionType != "opening_balance" {
		t.Errorf("first transaction should be opening_balance, got %s", obTx.TransactionType)
	}
	if obTx.Amount.Amount != 630000 {
		t.Errorf("opening_balance amount should be 630000, got %d", obTx.Amount.Amount)
	}
	if obTx.Amount.Currency != "XOF" {
		t.Errorf("opening_balance currency should be XOF, got %s", obTx.Amount.Currency)
	}
	if obTx.Source != "import" {
		t.Errorf("opening_balance source should be 'import', got %s", obTx.Source)
	}

	// NOTE: the opening-balance transaction status is owned by TransactionService
	// in the Alt-B path (the processor no longer persists a status on the request),
	// so status is validated at the service/projector layer, not here.

	// Regular disbursement should be second.
	disbTx := repo.created[1]
	if disbTx.TransactionType != "owner_disbursement" {
		t.Errorf("second transaction should be owner_disbursement, got %s", disbTx.TransactionType)
	}
}

// ---------------------------------------------------------------------------
// Test 2: opening_balance on second row for same owner → ignored
// ---------------------------------------------------------------------------

func TestOwnerOpeningBalance_SubsequentRowsIgnored(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	// First row — should create opening balance + disbursement.
	rec1 := validDisbursementRecord()
	rec1["opening_balance"] = "100000"
	rec1["disbursement_date"] = "2024-01-15"

	result1, err := p.ProcessRecord(ctx, rec1, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("row 1: unexpected error: %v", err)
	}
	if !result1.Success {
		t.Errorf("row 1: expected success=true, got false")
	}
	createdAfterRow1 := len(repo.created)
	if createdAfterRow1 != 2 {
		t.Fatalf("after row 1: expected 2 transactions, got %d", createdAfterRow1)
	}

	// Second row for the same owner — opening_balance must not trigger another synthetic record.
	rec2 := validDisbursementRecord()
	rec2["opening_balance"] = "999999" // different amount — must be ignored
	rec2["disbursement_date"] = "2024-02-15"

	result2, err := p.ProcessRecord(ctx, rec2, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("row 2: unexpected error: %v", err)
	}
	if !result2.Success {
		t.Errorf("row 2: expected success=true, got false")
	}

	// Only one additional transaction should have been created (the regular disbursement).
	if len(repo.created) != 3 {
		t.Errorf("after row 2: expected 3 total transactions (ob + 2 disbursements), got %d", len(repo.created))
	}

	// Verify the third transaction is NOT an opening_balance.
	if repo.created[2].TransactionType != "owner_disbursement" {
		t.Errorf("third transaction should be owner_disbursement, got %s", repo.created[2].TransactionType)
	}
}

// ---------------------------------------------------------------------------
// Test 3: opening_balance = 0 → no synthetic record created
// ---------------------------------------------------------------------------

func TestOwnerOpeningBalance_ZeroSkipped(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	rec := validDisbursementRecord()
	rec["opening_balance"] = "0"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true, got false")
	}

	// Zero opening_balance → only the regular disbursement should be created.
	if len(repo.created) != 1 {
		t.Errorf("expected 1 transaction (no opening_balance for zero value), got %d", len(repo.created))
	}
	if repo.created[0].TransactionType != "owner_disbursement" {
		t.Errorf("expected owner_disbursement, got %s", repo.created[0].TransactionType)
	}
}

// ---------------------------------------------------------------------------
// Test 4: opening_balance negative → creates record in pending status
// ---------------------------------------------------------------------------

func TestOwnerOpeningBalance_NegativeHandled(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	rec := validDisbursementRecord()
	rec["opening_balance"] = "-200000" // owner was overpaid / advance outstanding

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true, got false; errors: %v", result.ProcessingErrors)
	}

	if len(repo.created) != 2 {
		t.Fatalf("expected 2 transactions (opening_balance + disbursement), got %d", len(repo.created))
	}

	obTx := repo.created[0]
	if obTx.TransactionType != "opening_balance" {
		t.Errorf("first transaction should be opening_balance, got %s", obTx.TransactionType)
	}
	// Amount stored as absolute value.
	if obTx.Amount.Amount != 200000 {
		t.Errorf("opening_balance amount should be 200000, got %d", obTx.Amount.Amount)
	}
	// Negative opening balance → status must remain pending (manual review).
	if obTx.Status != financialDomain.TransactionStatusPending {
		t.Errorf("negative opening_balance should be pending, got %s", obTx.Status)
	}
}

// ---------------------------------------------------------------------------
// Test 5: duplicate detection — existing transaction for same property+owner+date → skipped
// ---------------------------------------------------------------------------

func TestOwnerDuplicateDetection(t *testing.T) {
	existingTx := financialDomain.NewTransaction(
		"owner_disbursement",
		"existing disbursement",
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID(),
		"owner@example.com", "Agent", "Property A",
	)

	repo := &mockTransactionRepo{
		findResult: existingTx,
	}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	rec := validDisbursementRecord()
	// No opening_balance so only the duplicate-check path runs.
	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Action != importDomain.ImportActionSkipped {
		t.Errorf("expected action=skipped for duplicate, got %s", result.Action)
	}
	if !result.Success {
		t.Errorf("expected success=true for skipped duplicate")
	}

	// No new disbursement should have been created.
	disbursementCreated := false
	for _, tx := range repo.created {
		if tx.TransactionType == "owner_disbursement" {
			disbursementCreated = true
		}
	}
	if disbursementCreated {
		t.Error("expected no owner_disbursement created when duplicate detected")
	}

	// The duplicate transaction ID must be in the metadata.
	if _, ok := result.Metadata["duplicate_transaction_id"]; !ok {
		t.Error("expected duplicate_transaction_id in metadata")
	}
}

// ---------------------------------------------------------------------------
// Test 6: backward compatibility — CSV without opening_balance column works normally
// ---------------------------------------------------------------------------

func TestOwnerDisbursement_BackwardCompatible(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	// Record has no opening_balance key at all.
	rec := map[string]string{
		"property_id":       "550e8400-e29b-41d4-a716-446655440000",
		"owner_email":       "owner@example.com",
		"amount":            "500000",
		"disbursement_date": "2024-01-15",
		"status":            "completed",
	}

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true for backward-compatible record; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if result.Action != importDomain.ImportActionCreated {
		t.Errorf("expected action=created, got %s", result.Action)
	}

	// Exactly one transaction should be created (no opening_balance).
	if len(repo.created) != 1 {
		t.Errorf("expected 1 transaction for backward-compatible record, got %d", len(repo.created))
	}
	if repo.created[0].TransactionType != "owner_disbursement" {
		t.Errorf("expected owner_disbursement, got %s", repo.created[0].TransactionType)
	}
}

// ---------------------------------------------------------------------------
// Test 7: ValidateRecord accepts valid opening_balance values
// ---------------------------------------------------------------------------

func TestValidateRecord_OpeningBalanceValid(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	cases := []struct {
		name  string
		value string
	}{
		{"positive integer", "630000"},
		{"negative integer", "-200000"},
		{"zero", "0"},
		{"decimal", "500000.00"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := validDisbursementRecord()
			rec["opening_balance"] = tc.value
			errs := p.ValidateRecord(context.Background(), rec)
			for _, e := range errs {
				if e.Column == "opening_balance" {
					t.Errorf("unexpected validation error for opening_balance=%q: %s", tc.value, e.Message)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Test 8: ValidateRecord rejects invalid opening_balance values
// ---------------------------------------------------------------------------

func TestValidateRecord_OpeningBalanceInvalid(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	invalidValues := []string{
		"abc",
		"not-a-number",
		"1.2.3",
		"XYZ123",
	}

	for _, val := range invalidValues {
		t.Run(val, func(t *testing.T) {
			rec := validDisbursementRecord()
			rec["opening_balance"] = val
			errs := p.ValidateRecord(context.Background(), rec)
			found := false
			for _, e := range errs {
				if e.Column == "opening_balance" {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected validation error for opening_balance=%q", val)
			}
		})
	}
}

func TestValidateRecord_RejectsImplausibleDisbursementYear(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	dateErrors := func(date string) []string {
		rec := validDisbursementRecord()
		rec["disbursement_date"] = date
		var msgs []string
		for _, e := range p.ValidateRecord(context.Background(), rec) {
			if e.Column == "disbursement_date" {
				msgs = append(msgs, e.Message)
			}
		}
		return msgs
	}

	if msgs := dateErrors("0200-09-03"); len(msgs) != 1 || msgs[0] != "disbursement_date year is not plausible" {
		t.Errorf("a year-0200 payout must be rejected, got %v", msgs)
	}
	if msgs := dateErrors("2026-09-03"); len(msgs) != 0 {
		t.Errorf("a normal date must pass, got %v", msgs)
	}
}

// ---------------------------------------------------------------------------
// Test 9: PreProcess resets seenOwners between jobs
// ---------------------------------------------------------------------------

func TestPreProcess_ResetsSeenOwners(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	// Manually mark an owner as seen.
	p.seenOwners["owner@example.com"] = true

	// PreProcess should clear the map.
	if err := p.PreProcess(context.Background(), nil); err != nil {
		t.Fatalf("PreProcess returned error: %v", err)
	}

	if p.seenOwners["owner@example.com"] {
		t.Error("expected seenOwners to be cleared after PreProcess")
	}

	// Now opening_balance should be processed again.
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["opening_balance"] = "50000"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true after PreProcess reset; errors: %v", result.ProcessingErrors)
	}
	if len(repo.created) != 2 {
		t.Errorf("expected 2 transactions after reset (ob + disbursement), got %d", len(repo.created))
	}
}

// ---------------------------------------------------------------------------
// Test 10: Large batch — multiple owners, each gets opening_balance on first row only
// ---------------------------------------------------------------------------

func TestProcessRecord_MultipleOwnersOpeningBalance(t *testing.T) {
	repo := &mockTransactionRepo{}

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	owners := []string{"ownerA@example.com", "ownerB@example.com", "ownerC@example.com"}
	rowsPerOwner := 3

	// Build a processor with per-owner resolution.
	ownerIDs := make(map[string]domain.ID)
	for _, email := range owners {
		ownerIDs[email] = domain.NewID()
	}

	propertyID := domain.NewID()
	resolveProperty := func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
		id := propertyID
		return &id, nil
	}
	resolveOwner := func(_ context.Context, _ domain.ID, email string) (*domain.ID, error) {
		id, ok := ownerIDs[email]
		if !ok {
			return nil, fmt.Errorf("owner not found: %s", email)
		}
		return &id, nil
	}

	pp := NewOwnerDisbursementImportProcessor(
		repo, nil, nil,
		resolveProperty, resolveOwner,
		nil, nil,
	)
	ppCreator := newMockTransactionCreator()
	ppCreator.mirrorRepo = repo
	pp.withTransactionCreator(ppCreator)
	pp.seenOwners = make(map[string]bool)

	baseDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	for _, email := range owners {
		for row := 0; row < rowsPerOwner; row++ {
			date := baseDate.AddDate(0, row, 0)
			rec := map[string]string{
				"property_id":       "P001",
				"owner_email":       email,
				"amount":            "100000",
				"currency":          "XOF",
				"disbursement_date": date.Format("2006-01-02"),
				"status":            "completed",
				"opening_balance":   "200000",
			}
			result, err := pp.ProcessRecord(ctx, rec, tenantID, userID, opts)
			if err != nil {
				t.Fatalf("owner=%s row=%d: unexpected error: %v", email, row, err)
			}
			if !result.Success {
				t.Errorf("owner=%s row=%d: expected success=true; errors: %v", email, row, result.ProcessingErrors)
			}
		}
	}

	// Expected: 3 opening_balance + 9 owner_disbursement = 12 total.
	var obCount, disbCount int
	for _, tx := range repo.created {
		switch tx.TransactionType {
		case "opening_balance":
			obCount++
		case "owner_disbursement":
			disbCount++
		}
	}

	if obCount != 3 {
		t.Errorf("expected 3 opening_balance transactions (one per owner), got %d", obCount)
	}
	if disbCount != 9 {
		t.Errorf("expected 9 owner_disbursement transactions, got %d", disbCount)
	}
}

// ---------------------------------------------------------------------------
// Test 11: TestOwnerDisbursement_PropertyCodeResolution
// Verifies that a non-UUID property identifier (a property code) is correctly
// routed through the resolveProperty closure and the record processes successfully.
// ---------------------------------------------------------------------------

func TestOwnerDisbursement_PropertyCodeResolution(t *testing.T) {
	repo := &mockTransactionRepo{}

	const propertyCode = "ALM01-01-K"
	resolvedPropertyID := domain.NewID()
	ownerID := domain.NewID()

	// resolveProperty accepts a property code string and returns a fixed ID,
	// simulating the UUID-first → code-fallback behaviour wired in bootstrap.
	resolveProperty := func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
		if identifier == propertyCode {
			id := resolvedPropertyID
			return &id, nil
		}
		return nil, fmt.Errorf("property not found: %s", identifier)
	}
	resolveOwner := func(_ context.Context, _ domain.ID, _ string) (*domain.ID, error) {
		id := ownerID
		return &id, nil
	}

	p := NewOwnerDisbursementImportProcessor(
		repo, nil, nil,
		resolveProperty, resolveOwner,
		nil, nil,
	)
	pCreator := newMockTransactionCreator()
	pCreator.mirrorRepo = repo
	p.withTransactionCreator(pCreator)
	p.seenOwners = make(map[string]bool)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["property_id"] = propertyCode // property code, not UUID

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true for property code resolution; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	if result.Action != importDomain.ImportActionCreated {
		t.Errorf("expected action=created, got %s", result.Action)
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected 1 transaction created, got %d", len(repo.created))
	}
	// The transaction must reference the ID returned by the resolver.
	if repo.created[0].PropertyID != resolvedPropertyID {
		t.Errorf("expected PropertyID=%s, got %s", resolvedPropertyID, repo.created[0].PropertyID)
	}
}

// ---------------------------------------------------------------------------
// Test 12: TestOwnerDisbursement_CommissionAutoCalculation
// When commission_amount is absent but commission_rate is present, the processor
// must auto-compute commissionAmount = amount * rate / 100.
// ---------------------------------------------------------------------------

func TestOwnerDisbursement_CommissionAutoCalculation(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["amount"] = "500000"
	rec["commission_rate"] = "10" // 10 % of 500000 = 50000
	rec["commission_amount"] = "" // intentionally absent — must be derived
	delete(rec, "commission_amount")

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(repo.created) == 0 {
		t.Fatal("expected at least one transaction")
	}

	// Find the owner_disbursement transaction.
	var disbTx *financialDomain.Transaction
	for _, tx := range repo.created {
		if tx.TransactionType == "owner_disbursement" {
			disbTx = tx
			break
		}
	}
	if disbTx == nil {
		t.Fatal("owner_disbursement transaction not found")
	}

	// In the Alt-B path the processor's responsibility is to emit the correct
	// commission RATE on the transaction request; TransactionService derives the
	// commission AMOUNT (10% of 500000 = 50000) downstream. Assert the rate the
	// processor passed through.
	if disbTx.CommissionRate != 10 {
		t.Errorf("expected CommissionRate=10 passed to TransactionService, got %v", disbTx.CommissionRate)
	}
}

// =============================================================================
// Alt-B migration tests (P4.1)
// =============================================================================

// mockTransactionCreator is a lightweight stand-in for TransactionService that
// records every call to CreateTransaction for test assertions. It satisfies the
// disbursementTransactionCreator interface defined in the processor file.
type mockTransactionCreator struct {
	calls     []financialServices.CreateTransactionRequest
	returnErr error
	// idempotencyStore maps key → returned transaction so that duplicate calls
	// with the same key return the same object (simulating the service's behaviour).
	idempotencyStore map[string]*financialDomain.Transaction
	// mirrorRepo, when set, receives every synthesized Transaction via Create so
	// tests that assert on repo.created keep working now that the processor's only
	// ledger path is TransactionService (there is no legacy repo.Create path). It
	// also propagates repo.createErr so create-failure tests still exercise the
	// error branch.
	mirrorRepo *mockTransactionRepo
}

func newMockTransactionCreator() *mockTransactionCreator {
	return &mockTransactionCreator{
		idempotencyStore: make(map[string]*financialDomain.Transaction),
	}
}

func (m *mockTransactionCreator) CreateTransaction(
	ctx context.Context,
	req financialServices.CreateTransactionRequest,
	tenantID, createdBy domain.ID,
) (*financialDomain.Transaction, error) {
	if m.returnErr != nil {
		return nil, m.returnErr
	}
	// Idempotency: return the same record on duplicate keys.
	if req.IdempotencyKey != "" {
		if existing, ok := m.idempotencyStore[req.IdempotencyKey]; ok {
			return existing, nil
		}
	}
	m.calls = append(m.calls, req)
	tx := financialDomain.NewTransaction(
		req.TransactionType,
		req.Description,
		req.Amount,
		req.ClientID,
		req.AgentID,
		req.PropertyID,
		tenantID,
		createdBy,
		req.ClientName,
		req.AgentName,
		req.PropertyTitle,
	)
	tx.Category = req.Category
	tx.SourceType = req.SourceType
	tx.SourceID = req.SourceID
	// Mirror the request fields the caller controls so repo.created assertions on
	// them keep working. (The real TransactionService copies these too; fields it
	// derives — status, commission/net amounts — are validated at the service /
	// projector layer, not here.)
	if req.Source != "" {
		tx.Source = req.Source
	}
	tx.CommissionRate = req.CommissionRate
	if req.IdempotencyKey != "" {
		k := req.IdempotencyKey
		tx.IdempotencyKey = &k
		m.idempotencyStore[req.IdempotencyKey] = tx
	}
	// Mirror into the repo sink so repo.created assertions keep working, and
	// propagate a simulated create error (repo.createErr) to exercise the error
	// branch as the legacy repo.Create path used to.
	if m.mirrorRepo != nil {
		if err := m.mirrorRepo.Create(ctx, tx); err != nil {
			return nil, err
		}
	}
	return tx, nil
}

// newDisbursementProcessorWithAltB returns a processor wired with the
// TransactionService creator (the only ledger path).
func newDisbursementProcessorWithAltB(repo *mockTransactionRepo, svc disbursementTransactionCreator) *OwnerDisbursementImportProcessor {
	p := newDisbursementProcessor(repo)
	p.withTransactionCreator(svc)
	return p
}

// ---------------------------------------------------------------------------
// Alt-B Test: disbursement row routes through CreateTransaction; repo.Create
// NOT called (there is no longer a legacy repo path).
// ---------------------------------------------------------------------------

func TestAltB_FlagOn_UsesService(t *testing.T) {
	repo := &mockTransactionRepo{}
	svc := newMockTransactionCreator()

	p := newDisbursementProcessorWithAltB(repo, svc)
	jobID := domain.NewID()
	p.currentJobID = jobID

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v", result.ProcessingErrors)
	}

	// Exactly 1 service call for the disbursement row.
	if len(svc.calls) != 1 {
		t.Fatalf("expected 1 service call with flag ON, got %d", len(svc.calls))
	}
	// Repo must NOT have been called (flag ON takes the service path).
	if len(repo.created) != 0 {
		t.Errorf("expected 0 repo.Create calls with flag ON, got %d", len(repo.created))
	}

	call := svc.calls[0]

	// Category must be owner_period_payout.
	if call.Category != financialDomain.CategoryOwnerPeriodPayout {
		t.Errorf("expected category=%s, got %s", financialDomain.CategoryOwnerPeriodPayout, call.Category)
	}

	// SourceType must be "import_job".
	if call.SourceType != "import_job" {
		t.Errorf("expected source_type=import_job, got %s", call.SourceType)
	}

	// SourceID must be the job ID.
	if call.SourceID == nil || *call.SourceID != jobID {
		t.Errorf("expected source_id=%s, got %v", jobID, call.SourceID)
	}

	// IdempotencyKey must follow "import:<job_id>:<row_idx>" format.
	expectedKeyPrefix := fmt.Sprintf("import:%s:", jobID.String())
	if !strings.HasPrefix(call.IdempotencyKey, expectedKeyPrefix) {
		t.Errorf("idempotency key %q does not start with %q", call.IdempotencyKey, expectedKeyPrefix)
	}
}

// ---------------------------------------------------------------------------
// Alt-B Test 3: opening balance row also routes through service when flag ON
// ---------------------------------------------------------------------------

func TestAltB_FlagOn_OpeningBalance_UsesService(t *testing.T) {
	repo := &mockTransactionRepo{}
	svc := newMockTransactionCreator()

	p := newDisbursementProcessorWithAltB(repo, svc)
	jobID := domain.NewID()
	p.currentJobID = jobID

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["opening_balance"] = "300000"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v", result.ProcessingErrors)
	}

	// Two service calls: one for opening balance, one for disbursement row.
	if len(svc.calls) != 2 {
		t.Fatalf("expected 2 service calls (ob + disbursement), got %d", len(svc.calls))
	}

	obCall := svc.calls[0]
	disbCall := svc.calls[1]

	// Both must have CategoryOwnerPeriodPayout.
	if obCall.Category != financialDomain.CategoryOwnerPeriodPayout {
		t.Errorf("ob: expected category=%s, got %s", financialDomain.CategoryOwnerPeriodPayout, obCall.Category)
	}
	if disbCall.Category != financialDomain.CategoryOwnerPeriodPayout {
		t.Errorf("disb: expected category=%s, got %s", financialDomain.CategoryOwnerPeriodPayout, disbCall.Category)
	}

	// Opening balance key must contain ":ob" suffix.
	if !strings.Contains(obCall.IdempotencyKey, ":ob") {
		t.Errorf("ob idempotency key %q should contain ':ob'", obCall.IdempotencyKey)
	}

	// Disbursement key must NOT contain ":ob".
	if strings.Contains(disbCall.IdempotencyKey, ":ob") {
		t.Errorf("disbursement key %q should not contain ':ob'", disbCall.IdempotencyKey)
	}

	// Repo must not have been called.
	if len(repo.created) != 0 {
		t.Errorf("expected 0 repo.Create calls, got %d", len(repo.created))
	}
}

// ---------------------------------------------------------------------------
// Alt-B Test 4: idempotency — same job+row_idx on rerun returns existing record
// ---------------------------------------------------------------------------

func TestAltB_Idempotency_SameKeyReturnsSameRecord(t *testing.T) {
	repo := &mockTransactionRepo{}
	svc := newMockTransactionCreator()

	p := newDisbursementProcessorWithAltB(repo, svc)
	jobID := domain.NewID()
	p.currentJobID = jobID

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	// First run.
	result1, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil || !result1.Success {
		t.Fatalf("first run failed: err=%v result=%+v", err, result1)
	}
	callsAfterFirst := len(svc.calls)
	idAfterFirst := result1.EntityID

	// Second run with the same row (simulates a job re-run). Reset row counter
	// to 0 so the idempotency key is identical.
	p.currentRowIdx = 0

	result2, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil || !result2.Success {
		t.Fatalf("second run failed: err=%v result=%+v", err, result2)
	}

	// The second call must have hit the idempotency cache — no new calls logged.
	callsAfterSecond := len(svc.calls)
	if callsAfterSecond != callsAfterFirst {
		t.Errorf("expected no new service calls on rerun (idempotency), got %d new call(s)",
			callsAfterSecond-callsAfterFirst)
	}

	// Both runs must return the same entity ID.
	if idAfterFirst != nil && result2.EntityID != nil && *idAfterFirst != *result2.EntityID {
		t.Errorf("expected same entity ID on rerun: first=%s second=%s", idAfterFirst, result2.EntityID)
	}
}

// ---------------------------------------------------------------------------
// Alt-B Test: service nil → fail loud (no silent legacy fallback)
// ---------------------------------------------------------------------------

func TestAltB_ServiceNil_FailsLoud(t *testing.T) {
	repo := &mockTransactionRepo{}

	p := newDisbursementProcessor(repo)
	// Override the default wiring: leave the service nil — simulates misconfiguration.
	p.transactionService = nil
	jobID := domain.NewID()
	p.currentJobID = jobID

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Fail loud: the row must be reported as failed with a pipeline-not-wired error,
	// and nothing may be written.
	if result.Success {
		t.Error("expected success=false when the ledger pipeline is unwired")
	}
	if len(result.ProcessingErrors) == 0 {
		t.Error("expected a ProcessingError when the transaction service is nil")
	}
	if len(repo.created) != 0 {
		t.Errorf("expected 0 transactions written when service is nil, got %d", len(repo.created))
	}
}

// ---------------------------------------------------------------------------
// Test 13: TestOwnerDisbursement_NetAmountAutoCalculation
// When net_amount is absent, net is computed as gross - commission. In the Alt-B
// path the computed net flows to the financial.disbursement mirror
// (NewImportedDisbursement uses transaction.NetAmount), so we assert it there.
// ---------------------------------------------------------------------------

func TestOwnerDisbursement_NetAmountAutoCalculation(t *testing.T) {
	repo := &mockTransactionRepo{}
	disbRepo := &mockDisbursementRepo{}
	p := newDisbursementProcessor(repo).WithDisbursementRepository(disbRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["amount"] = "500000"
	rec["commission_amount"] = "50000"
	delete(rec, "net_amount") // absent — processor should compute 500000 - 50000 = 450000

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}

	// The disbursement mirror carries the computed net amount as its Amount.
	if len(disbRepo.created) == 0 {
		t.Fatal("expected a mirrored disbursement to be created")
	}
	expectedNet := int64(450000)
	if disbRepo.created[0].Amount.Amount != expectedNet {
		t.Errorf("expected mirrored disbursement Amount=%d (net = gross - commission), got %d",
			expectedNet, disbRepo.created[0].Amount.Amount)
	}
}

// ---------------------------------------------------------------------------
// Soft transition: owner_code (preferred) ↔ owner_email (deprecated)
// ---------------------------------------------------------------------------

// TestValidate_OwnerCodeOnly_Passes verifies a record with owner_code and no
// owner_email is accepted. This is the new preferred shape — supports legacy
// owners that have no registered email.
func TestValidate_OwnerCodeOnly_Passes(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})
	rec := validDisbursementRecord()
	delete(rec, "owner_email")
	rec["owner_code"] = "P-DR6K2"

	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) > 0 {
		t.Errorf("expected no validation errors, got: %v", errs)
	}
}

// TestValidate_OwnerEmailOnly_StillPasses verifies the deprecated path —
// records with only owner_email are still accepted (soft transition).
func TestValidate_OwnerEmailOnly_StillPasses(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})
	rec := validDisbursementRecord() // already has owner_email
	delete(rec, "owner_code")

	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) > 0 {
		t.Errorf("expected no validation errors (soft transition), got: %v", errs)
	}
}

// TestValidate_BothIdentifiers_Passes verifies both can be present —
// owner_code wins at processing time but neither is rejected at validation.
func TestValidate_BothIdentifiers_Passes(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})
	rec := validDisbursementRecord()
	rec["owner_code"] = "P-DR6K2"
	// owner_email also present from validDisbursementRecord()

	errs := p.ValidateRecord(context.Background(), rec)
	if len(errs) > 0 {
		t.Errorf("expected no validation errors, got: %v", errs)
	}
}

// TestValidate_NeitherIdentifier_Rejected verifies the joint requirement —
// at least one of owner_code OR owner_email must be present.
func TestValidate_NeitherIdentifier_Rejected(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})
	rec := validDisbursementRecord()
	delete(rec, "owner_email")
	// no owner_code either

	errs := p.ValidateRecord(context.Background(), rec)
	found := false
	for _, e := range errs {
		if e.Column == "owner_code/owner_email" {
			found = true
			if e.Message != "either owner_code (preferred), owner_email, or legacy_owner_id is required" {
				t.Errorf("unexpected message: %s", e.Message)
			}
		}
	}
	if !found {
		t.Errorf("expected joint owner_code/owner_email validation error, got: %v", errs)
	}
}

// TestValidate_BadEmailFormat_OnlyMattersWhenEmailIsTheOnlyID verifies that a
// malformed email is tolerated when owner_code is also present (operator
// passed both, code wins) but rejected when email is the sole identifier.
func TestValidate_BadEmailFormat_OnlyMattersWhenEmailIsTheOnlyID(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	// Case 1: code is present → bad email is irrelevant.
	rec := validDisbursementRecord()
	rec["owner_code"] = "P-DR6K2"
	rec["owner_email"] = "not-an-email"
	errs := p.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "owner_email" {
			t.Errorf("did not expect owner_email validation error when owner_code is present, got: %v", e)
		}
	}

	// Case 2: only email, malformed → reject.
	rec = validDisbursementRecord()
	delete(rec, "owner_code")
	rec["owner_email"] = "not-an-email"
	errs = p.ValidateRecord(context.Background(), rec)
	found := false
	for _, e := range errs {
		if e.Column == "owner_email" && strings.Contains(e.Message, "invalid email") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected invalid email error when email is sole identifier, got: %v", errs)
	}
}

// TestProcess_OwnerCodePreferredOverEmail verifies that when both identifiers
// are present, the resolver receives the owner_code (not the email). This
// pins the preference contract and ensures legacy emails don't accidentally
// override the canonical code.
func TestProcess_OwnerCodePreferredOverEmail(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)

	// Spy on the resolveOwner callback by re-injecting a custom one that
	// records what identifier was passed in.
	var capturedIdentifier string
	expectedOwnerID := domain.NewID()
	p.resolveOwner = func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
		capturedIdentifier = identifier
		return &expectedOwnerID, nil
	}

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	rec := validDisbursementRecord()
	rec["owner_code"] = "P-DR6K2"
	// owner_email also present (from validDisbursementRecord)

	_, _ = p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())

	if capturedIdentifier != "P-DR6K2" {
		t.Errorf("expected resolver to receive owner_code 'P-DR6K2', got %q (probable regression: email used despite code being present)", capturedIdentifier)
	}
}

// ---------------------------------------------------------------------------
// Historical commission rate persistence (D4, P6b)
// ---------------------------------------------------------------------------

// newDisbursementProcessorWithHCRRepo returns a processor wired with both a
// transaction repo and a historical-commission-rate repo.
func newDisbursementProcessorWithHCRRepo(
	txRepo *mockTransactionRepo,
	hcrRepo *mockHistoricalCommissionRateRepo,
) *OwnerDisbursementImportProcessor {
	p := newDisbursementProcessor(txRepo)
	p.WithHistoricalCommissionRateRepo(hcrRepo)
	return p
}

// validDisbursementRecordWithPeriod returns a record that includes period_start,
// period_end, and a commission_rate so the HCR persistence path is exercised.
func validDisbursementRecordWithPeriod() map[string]string {
	rec := validDisbursementRecord()
	rec["period_start"] = "2024-01-01"
	rec["period_end"] = "2024-01-31"
	rec["commission_rate"] = "10"
	rec["transaction_reference"] = "STMT-2024-001"
	return rec
}

// TestHistoricalCommissionRate_PersistsOnValidRow verifies that a row with a
// non-zero commission_rate and both period dates causes a HistoricalCommissionRate
// row to be inserted.
func TestHistoricalCommissionRate_PersistsOnValidRow(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	hcrRepo := &mockHistoricalCommissionRateRepo{}
	p := newDisbursementProcessorWithHCRRepo(txRepo, hcrRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecordWithPeriod()
	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}

	if len(hcrRepo.created) != 1 {
		t.Fatalf("expected 1 HistoricalCommissionRate row created, got %d", len(hcrRepo.created))
	}

	hcr := hcrRepo.created[0]
	if hcr.Rate != 10.0 {
		t.Errorf("expected Rate=10.0, got %v", hcr.Rate)
	}
	if hcr.TenantID != tenantID {
		t.Errorf("expected TenantID=%s, got %s", tenantID, hcr.TenantID)
	}
	if hcr.PeriodStart.IsZero() || hcr.PeriodEnd.IsZero() {
		t.Error("expected PeriodStart and PeriodEnd to be set")
	}
	if hcr.SourceStatementID == nil || *hcr.SourceStatementID != "STMT-2024-001" {
		t.Errorf("expected SourceStatementID=STMT-2024-001, got %v", hcr.SourceStatementID)
	}
}

// TestHistoricalCommissionRate_SkippedWhenNoPeriod verifies that no HCR row is
// created when period_start or period_end is absent (cannot form a valid range).
func TestHistoricalCommissionRate_SkippedWhenNoPeriod(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	hcrRepo := &mockHistoricalCommissionRateRepo{}
	p := newDisbursementProcessorWithHCRRepo(txRepo, hcrRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	// No period_start / period_end
	rec := validDisbursementRecord()
	rec["commission_rate"] = "10"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(hcrRepo.created) != 0 {
		t.Errorf("expected 0 HCR rows when period absent, got %d", len(hcrRepo.created))
	}
}

// TestHistoricalCommissionRate_DerivedFromCommissionAmount verifies that when
// commission_rate is absent but commission_amount is present, the effective rate
// is computed as commission_amount / amount * 100 and persisted.
func TestHistoricalCommissionRate_DerivedFromCommissionAmount(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	hcrRepo := &mockHistoricalCommissionRateRepo{}
	p := newDisbursementProcessorWithHCRRepo(txRepo, hcrRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecord()
	rec["period_start"] = "2024-02-01"
	rec["period_end"] = "2024-02-29"
	rec["amount"] = "500000"
	rec["commission_amount"] = "50000" // 10% implied
	// no commission_rate field

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success=true; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(hcrRepo.created) != 1 {
		t.Fatalf("expected 1 HCR row (derived from commission_amount), got %d", len(hcrRepo.created))
	}
	if hcrRepo.created[0].Rate != 10.0 {
		t.Errorf("expected derived Rate=10.0, got %v", hcrRepo.created[0].Rate)
	}
}

// TestHistoricalCommissionRate_NegativeRateSkipped verifies the D4 edge guard:
// a computed rate < 0 must not produce a HCR row (and must not fail the record).
func TestHistoricalCommissionRate_NegativeRateSkipped(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	hcrRepo := &mockHistoricalCommissionRateRepo{}
	p := newDisbursementProcessorWithHCRRepo(txRepo, hcrRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	// Craft a record where commission_amount > amount so derived rate > 100.
	// Use a negative commission_rate string that passes the validator (it won't —
	// validator rejects negatives). Instead, test the >100 path: commission_amount
	// larger than amount.
	rec := validDisbursementRecord()
	rec["period_start"] = "2024-03-01"
	rec["period_end"] = "2024-03-31"
	rec["amount"] = "100000"
	rec["commission_amount"] = "150000" // commission > gross → rate 150% → invalid

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The disbursement record itself should still succeed.
	if !result.Success {
		t.Errorf("expected success=true even when HCR rate is invalid; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	// No HCR row must have been created.
	if len(hcrRepo.created) != 0 {
		t.Errorf("expected 0 HCR rows for out-of-range rate, got %d", len(hcrRepo.created))
	}
}

// TestHistoricalCommissionRate_RepoErrorNonFatal verifies that a repository
// failure when inserting the HCR row does NOT fail the disbursement record —
// the error is captured in metadata only.
func TestHistoricalCommissionRate_RepoErrorNonFatal(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	hcrRepo := &mockHistoricalCommissionRateRepo{
		createErr: fmt.Errorf("database write error"),
	}
	p := newDisbursementProcessorWithHCRRepo(txRepo, hcrRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	rec := validDisbursementRecordWithPeriod()

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Errorf("HCR repo failure must not fail the disbursement record; errors: %v %v",
			result.ValidationErrors, result.ProcessingErrors)
	}
	// Error must be surfaced in metadata.
	if errVal, ok := result.Metadata["historical_commission_rate_error"]; !ok || errVal == "" {
		t.Error("expected historical_commission_rate_error in metadata when repo fails")
	}
	// The disbursement transaction must still have been created.
	if len(txRepo.created) == 0 {
		t.Error("expected disbursement transaction to be created even when HCR write fails")
	}
}

// ---------------------------------------------------------------------------
// F2 payment_method regression tests — guard against enum drift
// ---------------------------------------------------------------------------

// TestValidateRecord_PaymentMethod_BankDepositAccepted is the primary regression
// guard for the KCRA case: bank_deposit was missing from the old hardcoded list
// and caused every row to fail validation.
func TestValidateRecord_PaymentMethod_BankDepositAccepted(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	rec := validDisbursementRecord()
	rec["payment_method"] = "bank_deposit"

	errs := p.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "payment_method" {
			t.Errorf("bank_deposit must be accepted; got error: %s", e.Message)
		}
	}
}

// TestValidateRecord_PaymentMethod_AllEnumValuesAccepted verifies that every
// method in the domain enum is accepted without a validation error.
func TestValidateRecord_PaymentMethod_AllEnumValuesAccepted(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	allMethods := []string{
		"card", "bank_transfer", "bank_deposit",
		"orange_money", "wave", "moov_money",
		"crypto", "cash", "check",
	}

	for _, method := range allMethods {
		t.Run(method, func(t *testing.T) {
			rec := validDisbursementRecord()
			rec["payment_method"] = method
			errs := p.ValidateRecord(context.Background(), rec)
			for _, e := range errs {
				if e.Column == "payment_method" {
					t.Errorf("payment_method %q must be accepted; got error: %s", method, e.Message)
				}
			}
		})
	}
}

// TestValidateRecord_PaymentMethod_InvalidRejected verifies that an unrecognised
// method is rejected with an error message that lists valid values.
func TestValidateRecord_PaymentMethod_InvalidRejected(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	rec := validDisbursementRecord()
	rec["payment_method"] = "invalid_method"

	errs := p.ValidateRecord(context.Background(), rec)
	found := false
	for _, e := range errs {
		if e.Column == "payment_method" {
			found = true
			// Error message must list all valid methods (not a hardcoded subset).
			if !strings.Contains(e.Message, "bank_deposit") {
				t.Errorf("error message should mention bank_deposit; got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Error("expected a validation error for invalid payment_method")
	}
}

// TestValidateRecord_PaymentMethod_EmptySkipped verifies that an empty
// payment_method field is allowed (the field is optional).
func TestValidateRecord_PaymentMethod_EmptySkipped(t *testing.T) {
	p := newDisbursementProcessor(&mockTransactionRepo{})

	rec := validDisbursementRecord()
	rec["payment_method"] = ""

	errs := p.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "payment_method" {
			t.Errorf("empty payment_method must not produce a validation error; got: %s", e.Message)
		}
	}
}

// ---------------------------------------------------------------------------
// C7 — Payment Method Catalog Phase 2, Stage C: catalog-based validation
// (decision #2 — tenant-custom method codes must be accepted).
// ---------------------------------------------------------------------------

// fakePaymentMethodTenantOverrideReader is a minimal in-memory stand-in for
// financialServices.PaymentMethodTenantOverrideReader (the L2 port), letting
// this test exercise the REAL production resolve path (ListForTenant ->
// customizations.Resolve -> MergePaymentMethodsByCode -> IsValidForTenant)
// without a database. Mirrors testTenantOverrideReader in
// internal/modules/financial/integration_tests/payment_methods_endpoint_test.go,
// just backed by an in-memory map instead of a real tenant repository.
type fakePaymentMethodTenantOverrideReader struct {
	tenantID  domain.ID
	overrides customizations.PaymentMethodSet
}

func (f fakePaymentMethodTenantOverrideReader) GetPaymentMethodOverrides(_ context.Context, tenantID domain.ID) (customizations.PaymentMethodSet, error) {
	if tenantID != f.tenantID {
		return nil, nil
	}
	return f.overrides, nil
}

// TestValidateRecord_PaymentMethod_TenantCustomCode_AcceptedViaCatalog is the
// C7 regression guard: before Stage C, ValidateRecord rejected any
// payment_method not in the static financialDomain enum
// (IsValidPaymentMethod), which would reject a tenant-custom method code
// added via the Stage C L2 editor (decision #2) even though the tenant's
// resolved catalog legitimately offers it. After wiring WithCatalog, a
// custom code accepted into the tenant's L2 override must pass validation.
func TestValidateRecord_PaymentMethod_TenantCustomCode_AcceptedViaCatalog(t *testing.T) {
	tenantID := domain.NewID()
	const customCode = "my_agency_wallet"

	// Sanity check: this code must NOT be in the static enum — otherwise the
	// test wouldn't actually prove the catalog path is doing anything.
	if financialDomain.IsValidPaymentMethod(customCode) {
		t.Fatalf("test setup invalid: %q must not be a recognised domain PaymentMethod", customCode)
	}

	catalog, err := financialServices.NewPaymentMethodCatalog()
	if err != nil {
		t.Fatalf("failed to load payment method catalog: %v", err)
	}
	catalog.SetResolverPorts(nil, fakePaymentMethodTenantOverrideReader{
		tenantID: tenantID,
		overrides: customizations.PaymentMethodSet{
			{Code: customCode, LabelEN: "My Agency Wallet", LabelFR: "Portefeuille de l'agence"},
		},
	})

	p := newDisbursementProcessor(&mockTransactionRepo{})
	p.WithCatalog(catalog, func(_ context.Context, _ domain.ID) string { return "" })

	job := &importDomain.ImportJob{}
	job.TenantID = tenantID
	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess returned error: %v", err)
	}

	rec := validDisbursementRecord()
	rec["payment_method"] = customCode

	errs := p.ValidateRecord(context.Background(), rec)
	for _, e := range errs {
		if e.Column == "payment_method" {
			t.Errorf("tenant-custom method code %q must be accepted once a catalog is wired (C7); got error: %s", customCode, e.Message)
		}
	}
}

// TestValidateRecord_PaymentMethod_UnknownCode_RejectedEvenWithCatalog proves
// the catalog path still rejects a code that is neither in the platform
// default/country pack NOR in the tenant's L2 override — catalog wiring
// widens what's accepted, it doesn't disable validation.
func TestValidateRecord_PaymentMethod_UnknownCode_RejectedEvenWithCatalog(t *testing.T) {
	tenantID := domain.NewID()

	catalog, err := financialServices.NewPaymentMethodCatalog()
	if err != nil {
		t.Fatalf("failed to load payment method catalog: %v", err)
	}
	catalog.SetResolverPorts(nil, fakePaymentMethodTenantOverrideReader{tenantID: tenantID})

	p := newDisbursementProcessor(&mockTransactionRepo{})
	p.WithCatalog(catalog, func(_ context.Context, _ domain.ID) string { return "" })

	job := &importDomain.ImportJob{}
	job.TenantID = tenantID
	if err := p.PreProcess(context.Background(), job); err != nil {
		t.Fatalf("PreProcess returned error: %v", err)
	}

	rec := validDisbursementRecord()
	rec["payment_method"] = "totally_unknown_method"

	errs := p.ValidateRecord(context.Background(), rec)
	found := false
	for _, e := range errs {
		if e.Column == "payment_method" {
			found = true
		}
	}
	if !found {
		t.Error("expected a validation error for a code absent from L0/L1/L2")
	}
}

// ---------------------------------------------------------------------------
// DisbursementRepository mirroring tests
// ---------------------------------------------------------------------------

// mockDisbursementRepo is a minimal in-memory mock of
// financialDomain.DisbursementRepository sufficient for the Create-path tests.
type mockDisbursementRepo struct {
	created   []*financialDomain.Disbursement
	createErr error
}

func (m *mockDisbursementRepo) Create(_ context.Context, d *financialDomain.Disbursement) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = append(m.created, d)
	return nil
}

func (m *mockDisbursementRepo) FindByID(_ context.Context, _, _ domain.ID) (*financialDomain.Disbursement, error) {
	return nil, financialDomain.ErrDisbursementNotFound
}

func (m *mockDisbursementRepo) Update(_ context.Context, _ *financialDomain.Disbursement) error {
	return nil
}

func (m *mockDisbursementRepo) List(_ context.Context, _ financialDomain.DisbursementFilters, _ domain.ID) ([]*financialDomain.Disbursement, int64, error) {
	return nil, 0, nil
}

// TestProcessRecord_MirrorsDisbursement asserts that when the disbursement
// repository is wired, ProcessRecord creates exactly one paid (confirmed) disbursement
// per imported transaction, linked back via LedgerTransactionID.
func TestProcessRecord_MirrorsDisbursement(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	disbRepo := &mockDisbursementRepo{}
	p := newDisbursementProcessor(txRepo).WithDisbursementRepository(disbRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()
	opts := disbursementOptions()

	rec := validDisbursementRecord()
	rec["transaction_reference"] = "TX-2024-0001"

	result, err := p.ProcessRecord(ctx, rec, tenantID, userID, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; validation=%v processing=%v", result.ValidationErrors, result.ProcessingErrors)
	}

	if len(disbRepo.created) != 1 {
		t.Fatalf("expected exactly 1 mirrored disbursement, got %d", len(disbRepo.created))
	}
	d := disbRepo.created[0]

	if d.Status != financialDomain.DisbursementStatusConfirmed {
		t.Errorf("expected status=confirmed (paid), got %s", d.Status)
	}
	if d.PayeeType != financialDomain.PayeeTypeOwner {
		t.Errorf("expected payee_type=owner, got %s", d.PayeeType)
	}
	if d.LedgerTransactionID == nil {
		t.Errorf("expected LedgerTransactionID to be linked to the imported transaction")
	} else if len(txRepo.created) > 0 && *d.LedgerTransactionID != txRepo.created[0].ID {
		t.Errorf("LedgerTransactionID mismatch: disbursement=%s transaction=%s",
			d.LedgerTransactionID.String(), txRepo.created[0].ID.String())
	}
	if d.Reference != "TX-2024-0001" {
		t.Errorf("expected reference to be copied from transaction_reference, got %q", d.Reference)
	}
	if d.SourceType != "import_job" {
		t.Errorf("expected source_type=import_job, got %q", d.SourceType)
	}
	if d.Method != financialDomain.DisbursementMethodBankTransfer {
		t.Errorf("expected method=bank_transfer (historical default), got %s", d.Method)
	}
	if d.ConfirmedAt == nil || d.ConfirmedBy == nil {
		t.Errorf("expected ConfirmedAt/ConfirmedBy to be populated for historical row")
	}
}

// TestProcessRecord_MirrorIsNonFatal asserts that a disbursement-mirror failure
// does NOT fail the import — the transaction is the source of truth and the
// mirror is best-effort. The error must be captured in result metadata so
// operators can review later.
func TestProcessRecord_MirrorIsNonFatal(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	disbRepo := &mockDisbursementRepo{createErr: fmt.Errorf("simulated db failure")}
	p := newDisbursementProcessor(txRepo).WithDisbursementRepository(disbRepo)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true despite mirror failure; got errors %v", result.ProcessingErrors)
	}
	if msg, ok := result.Metadata["disbursement_mirror_error"].(string); !ok || !strings.Contains(msg, "simulated db failure") {
		t.Errorf("expected disbursement_mirror_error in metadata, got %#v", result.Metadata)
	}
}

// TestPostProcess_SweepRepairsOrphans asserts that when an import job finishes
// with some owner_period_payout transactions that lack a disbursement mirror
// (e.g. transient DB failure during ProcessRecord), PostProcess scans for
// orphans and creates the missing disbursements.
func TestPostProcess_SweepRepairsOrphans(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	disbRepo := &mockDisbursementRepo{}

	// Build a fake orphan transaction the sweep should pick up.
	orphanID := domain.NewID()
	orphanTenant := domain.NewID()
	orphanOwner := domain.NewID()
	orphanCreatedBy := domain.NewID()
	orphan := &financialDomain.Transaction{
		ClientID:        orphanOwner,
		ClientName:      "Owner Name",
		PropertyTitle:   "Maison Plateau",
		Amount:          domain.Money{Amount: 250000, Currency: "XOF"},
		NetAmount:       domain.Money{Amount: 250000, Currency: "XOF"},
		Currency:        "XOF",
		TransactionDate: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
	}
	orphan.ID = orphanID
	orphan.TenantID = orphanTenant
	orphan.CreatedBy = orphanCreatedBy

	jobID := domain.NewID()
	finderCalls := 0
	p := newDisbursementProcessor(txRepo).
		WithDisbursementRepository(disbRepo).
		WithOrphanFinder(func(_ context.Context, tid, jid domain.ID) ([]*financialDomain.Transaction, error) {
			finderCalls++
			if tid != orphanTenant || jid != jobID {
				return nil, fmt.Errorf("finder called with unexpected ids")
			}
			return []*financialDomain.Transaction{orphan}, nil
		})

	job := &importDomain.ImportJob{}
	job.ID = jobID
	job.TenantID = orphanTenant

	if err := p.PostProcess(context.Background(), job, &importDomain.BatchResults{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if finderCalls != 1 {
		t.Errorf("expected orphanFinder to be called once, got %d", finderCalls)
	}
	if len(disbRepo.created) != 1 {
		t.Fatalf("expected 1 disbursement created by the sweep, got %d", len(disbRepo.created))
	}
	d := disbRepo.created[0]
	if d.Status != financialDomain.DisbursementStatusConfirmed {
		t.Errorf("expected status=confirmed (paid), got %s", d.Status)
	}
	if d.SourceType != "import_job_sweep" {
		t.Errorf("expected source_type=import_job_sweep, got %q", d.SourceType)
	}
	if d.LedgerTransactionID == nil || *d.LedgerTransactionID != orphanID {
		t.Errorf("expected LedgerTransactionID to link to the orphan transaction")
	}
}

// TestPostProcess_NoOpWithoutOrphanFinder asserts that PostProcess is a no-op
// when the orphan finder is not wired (legacy bootstrap).
func TestPostProcess_NoOpWithoutOrphanFinder(t *testing.T) {
	disbRepo := &mockDisbursementRepo{}
	p := newDisbursementProcessor(&mockTransactionRepo{}).WithDisbursementRepository(disbRepo)
	job := &importDomain.ImportJob{}
	job.ID = domain.NewID()
	job.TenantID = domain.NewID()

	if err := p.PostProcess(context.Background(), job, &importDomain.BatchResults{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(disbRepo.created) != 0 {
		t.Errorf("expected no Create calls when orphan finder is not wired")
	}
}

// TestProcessRecord_NoMirrorWhenRepoNil asserts that when the disbursement
// repository is not wired (legacy bootstrap), no mirroring happens and no
// error is reported — this preserves backward compatibility.
func TestProcessRecord_NoMirrorWhenRepoNil(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	p := newDisbursementProcessor(txRepo) // no WithDisbursementRepository

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	result, err := p.ProcessRecord(ctx, validDisbursementRecord(), tenantID, userID, disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success=true; got errors %v", result.ProcessingErrors)
	}
	if _, has := result.Metadata["disbursement_mirror_error"]; has {
		t.Errorf("did not expect any mirror error when repo is nil")
	}
	if _, has := result.Metadata["disbursement_id"]; has {
		t.Errorf("did not expect disbursement_id when repo is nil")
	}
}

// ---------------------------------------------------------------------------
// Inline (synchronous) ledger projection for disbursements
// ---------------------------------------------------------------------------

// fakeInlineProjector records CreateAndProjectInline calls so tests can assert the
// processor took the synchronous path (and passed the net amount through).
type fakeInlineProjector struct {
	calls []financialServices.CreateTransactionRequest
}

func (f *fakeInlineProjector) CreateAndProjectInline(
	_ context.Context,
	req financialServices.CreateTransactionRequest,
	_, _ domain.ID,
) (*financialDomain.Transaction, error) {
	f.calls = append(f.calls, req)
	tx := financialDomain.NewTransaction(
		req.TransactionType, req.Description, req.Amount,
		req.ClientID, req.AgentID, req.PropertyID,
		domain.NewID(), domain.NewID(),
		req.ClientName, req.AgentName, req.PropertyTitle,
	)
	return tx, nil
}

// When an inline projector is wired, the disbursement row routes through it
// (synchronous create+project) instead of the async CreateTransaction path, and
// the net amount (gross − commission) is passed so the owner payout uses net.
func TestOwnerDisbursement_InlineProjectorPostsSynchronously(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)
	fake := &fakeInlineProjector{}
	p.withInlineProjector(fake)

	rec := validDisbursementRecord()
	rec["amount"] = "500000"
	rec["commission_amount"] = "50000" // net = 450000

	ctx := context.Background()
	result, err := p.ProcessRecord(ctx, rec, domain.NewID(), domain.NewID(), disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success || result.Action != importDomain.ImportActionCreated {
		t.Fatalf("expected created success; got action=%v errors=%v", result.Action, result.ProcessingErrors)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("expected exactly 1 inline projection call; got %d", len(fake.calls))
	}
	req := fake.calls[0]
	if req.Category != financialDomain.CategoryOwnerPeriodPayout {
		t.Errorf("expected category owner_period_payout; got %s", req.Category)
	}
	if req.Amount.Amount != 500000 {
		t.Errorf("expected gross amount 500000; got %d", req.Amount.Amount)
	}
	if req.NetAmount == nil {
		t.Fatalf("expected NetAmount to be passed (non-nil) for the payout base")
	}
	if req.NetAmount.Amount != 450000 {
		t.Errorf("expected net amount 450000 (gross 500000 − commission 50000); got %d", req.NetAmount.Amount)
	}
}

// ---------------------------------------------------------------------------
// Server-side legacy-id resolution (internal-legacy-id-resolution.md)
// A disbursement is owner-level with no property in the source: legacy_owner_id
// resolves BOTH the owner (→ ClientID) and a representative property (→ PropertyID).
// ---------------------------------------------------------------------------

func TestDisbursement_ResolvesLegacyOwnerAndRepresentativeProperty(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo) // its closures return fixed ids we must NOT see
	legacyOwnerID := domain.NewID()
	reprPropertyID := domain.NewID()
	p.legacyMaps = &resolvers.LegacyEntityMaps{
		OwnerByLegacyID:                       map[string]domain.ID{"105": legacyOwnerID},
		RepresentativePropertyByLegacyOwnerID: map[string]domain.ID{"105": reprPropertyID},
	}

	rec := map[string]string{
		"legacy_owner_id":   "105", // no property_id / owner_code / owner_email
		"amount":            "500000",
		"currency":          "XOF",
		"disbursement_date": "2024-01-15",
		"status":            "completed",
	}
	result, err := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success; errors: %v %v", result.ValidationErrors, result.ProcessingErrors)
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected 1 transaction created, got %d", len(repo.created))
	}
	if got := repo.created[0].ClientID; got != legacyOwnerID {
		t.Errorf("owner (ClientID): expected legacy-resolved %s, got %s", legacyOwnerID, got)
	}
	if got := repo.created[0].PropertyID; got != reprPropertyID {
		t.Errorf("property: expected representative %s, got %s", reprPropertyID, got)
	}
}

func TestDisbursement_UnresolvedLegacyOwnerRejects(t *testing.T) {
	repo := &mockTransactionRepo{}
	p := newDisbursementProcessor(repo)
	p.legacyMaps = &resolvers.LegacyEntityMaps{OwnerByLegacyID: map[string]domain.ID{}} // empty

	rec := map[string]string{
		"legacy_owner_id": "999", "amount": "500000", "currency": "XOF",
		"disbursement_date": "2024-01-15", "status": "completed",
	}
	result, err := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Fatal("expected rejection for unresolved legacy_owner_id")
	}
	if len(repo.created) != 0 {
		t.Errorf("expected no transaction created, got %d", len(repo.created))
	}
}

// A row whose net (solde à reverser) is zero or negative paid the owner nothing: it is
// skipped, with no transaction (so no ledger payout of the gross) and no disbursement.
func TestProcessRecord_NothingPaidOutIsSkipped(t *testing.T) {
	for _, net := range []string{"0", "-289000"} {
		t.Run("net "+net, func(t *testing.T) {
			txRepo := &mockTransactionRepo{}
			disbRepo := &mockDisbursementRepo{}
			p := newDisbursementProcessor(txRepo).WithDisbursementRepository(disbRepo)

			rec := validDisbursementRecord()
			rec["net_amount"] = net

			result, err := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), disbursementOptions())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !result.Success || result.Action != importDomain.ImportActionSkipped {
				t.Fatalf("expected a skipped row, got success=%v action=%s", result.Success, result.Action)
			}
			if len(txRepo.created) != 0 || len(disbRepo.created) != 0 {
				t.Errorf("expected no transaction and no disbursement, got %d and %d",
					len(txRepo.created), len(disbRepo.created))
			}
		})
	}
}

type mockDisbursementPaymentRepo struct {
	created []*financialDomain.DisbursementPayment
}

func (m *mockDisbursementPaymentRepo) Create(_ context.Context, p *financialDomain.DisbursementPayment) error {
	m.created = append(m.created, p)
	return nil
}

func (m *mockDisbursementPaymentRepo) ListByDisbursement(_ context.Context, _, _ domain.ID) ([]*financialDomain.DisbursementPayment, error) {
	return m.created, nil
}

// An imported payout was paid in full on its date: its mirror gets exactly one
// payment, for the full amount, linked to the imported transaction.
func TestProcessRecord_MirrorsDisbursementPayment(t *testing.T) {
	txRepo := &mockTransactionRepo{}
	disbRepo := &mockDisbursementRepo{}
	payRepo := &mockDisbursementPaymentRepo{}
	p := newDisbursementProcessor(txRepo).WithDisbursementRepository(disbRepo).WithDisbursementPaymentRepository(payRepo)

	rec := validDisbursementRecord()
	rec["transaction_reference"] = "TX-2024-0002"
	result, err := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), disbursementOptions())
	if err != nil || !result.Success {
		t.Fatalf("expected success; err=%v validation=%v processing=%v", err, result.ValidationErrors, result.ProcessingErrors)
	}
	if len(disbRepo.created) != 1 || len(payRepo.created) != 1 {
		t.Fatalf("expected 1 disbursement and 1 payment, got %d and %d", len(disbRepo.created), len(payRepo.created))
	}
	d, pay := disbRepo.created[0], payRepo.created[0]
	if pay.DisbursementID != d.ID || pay.Amount != d.Amount {
		t.Errorf("payment must settle the whole mirrored payout: %+v vs %+v", pay.Amount, d.Amount)
	}
	if pay.TransactionID == nil || d.LedgerTransactionID == nil || *pay.TransactionID != *d.LedgerTransactionID {
		t.Errorf("payment must link the imported transaction")
	}
	if pay.RecipientType != financialDomain.PaymentRecipientOwner || pay.Channel != string(d.Method) {
		t.Errorf("unexpected recipient/channel %q/%q", pay.RecipientType, pay.Channel)
	}
	if pay.Reference != "TX-2024-0002" {
		t.Errorf("expected the import reference on the payment, got %q", pay.Reference)
	}
}

// A payout made on a statement line shares the owner and date of the
// statement's main payout; it is matched by its line, so it is not skipped.
func TestStatementLinePayoutIsNotAPropertyOwnerDateDuplicate(t *testing.T) {
	mainPayout := financialDomain.NewTransaction(
		"owner_disbursement", "statement payout", domain.Money{Amount: 973800, Currency: "XOF"},
		domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID(),
		"owner@example.com", "Agent", "Property A",
	)
	repo := &mockTransactionRepo{findResult: mainPayout}
	p := newDisbursementProcessor(repo)
	rec := validDisbursementRecord()
	rec["statement_line_ref"] = "legacy:18839"
	rec["payment_method"] = "orange_money"
	result, err := p.ProcessRecord(context.Background(), rec, domain.NewID(), domain.NewID(), disbursementOptions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, dup := result.Metadata["duplicate_transaction_id"]; dup || result.Action == importDomain.ImportActionSkipped {
		t.Errorf("a statement-line payout must not be skipped as the statement payout's duplicate: %+v", result)
	}
}
