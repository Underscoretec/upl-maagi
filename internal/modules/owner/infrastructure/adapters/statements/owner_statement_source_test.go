package statements

import (
	"context"
	"testing"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/statements"
)

// fakeFinancialRepository implements ownerDomain.FinancialRepository with
// configurable hooks for the three statement-read methods the Source adapter
// calls; every other method is a no-op/zero-value stub (unused by the
// adapter, but required to satisfy the interface).
type fakeFinancialRepository struct {
	getStatementByIDFn    func(ctx context.Context, tenantID, statementID sharedDomain.ID) (*ownerDomain.OwnerStatement, error)
	getStatementsByOwner  func(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error)
	getStatementsByTenant func(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error)
}

func (f *fakeFinancialRepository) CreateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return nil
}
func (f *fakeFinancialRepository) GetStatementByID(ctx context.Context, tenantID, statementID sharedDomain.ID) (*ownerDomain.OwnerStatement, error) {
	if f.getStatementByIDFn != nil {
		return f.getStatementByIDFn(ctx, tenantID, statementID)
	}
	return nil, nil
}
func (f *fakeFinancialRepository) GetStatementsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	if f.getStatementsByOwner != nil {
		return f.getStatementsByOwner(ctx, tenantID, ownerID, filters)
	}
	return &ownerDomain.PaginatedStatements{}, nil
}
func (f *fakeFinancialRepository) GetStatementsByTenant(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	if f.getStatementsByTenant != nil {
		return f.getStatementsByTenant(ctx, tenantID, filters)
	}
	return &ownerDomain.PaginatedStatements{}, nil
}
func (f *fakeFinancialRepository) UpdateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return nil
}
func (f *fakeFinancialRepository) UpdateStatementDocumentPath(ctx context.Context, statementID sharedDomain.ID, documentPath string) error {
	return nil
}
func (f *fakeFinancialRepository) DeleteStatement(ctx context.Context, tenantID, ownerID, statementID sharedDomain.ID) error {
	return nil
}
func (f *fakeFinancialRepository) GetStatementsByPeriod(ctx context.Context, tenantID sharedDomain.ID, period ownerDomain.StatementPeriod) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) CreateRentalIncome(ctx context.Context, income *ownerDomain.OwnerRentalIncome) error {
	return nil
}
func (f *fakeFinancialRepository) GetRentalIncomes(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) GetRentalIncomesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) CreateExpense(ctx context.Context, expense *ownerDomain.OwnerExpense) error {
	return nil
}
func (f *fakeFinancialRepository) GetExpenses(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) GetExpensesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) ApproveExpense(ctx context.Context, tenantID, expenseID, approvedBy sharedDomain.ID) error {
	return nil
}
func (f *fakeFinancialRepository) CreateAdjustment(ctx context.Context, adjustment *ownerDomain.OwnerAdjustment) error {
	return nil
}
func (f *fakeFinancialRepository) GetAdjustments(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) GetAdjustmentsByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) ApproveAdjustment(ctx context.Context, tenantID, adjustmentID, approvedBy sharedDomain.ID) error {
	return nil
}
func (f *fakeFinancialRepository) CreatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}
func (f *fakeFinancialRepository) GetPaymentSchedule(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) UpdatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}
func (f *fakeFinancialRepository) GetSchedulesDueForExecution(ctx context.Context, tenantID sharedDomain.ID, executionDate time.Time) ([]ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) GetOwnerBalance(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.OwnerBalance, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) GetPendingStatements(ctx context.Context, tenantID sharedDomain.ID) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (f *fakeFinancialRepository) ProcessPaymentBatch(ctx context.Context, tenantID sharedDomain.ID, paymentBatch *ownerDomain.PaymentBatch) error {
	return nil
}
func (f *fakeFinancialRepository) FindIssuedStatementForLeasePayment(ctx context.Context, tenantID, leaseID sharedDomain.ID, paidDate time.Time) (*sharedDomain.ID, error) {
	return nil, nil
}

var _ ownerDomain.FinancialRepository = (*fakeFinancialRepository)(nil)

func newTestOwnerStatement(status ownerDomain.OwnerStatementStatus) ownerDomain.OwnerStatement {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	stmt := ownerDomain.NewOwnerStatement(
		ownerID, tenantID, sharedDomain.NewID(),
		"Jane Owner", "jane@example.com",
		ownerDomain.StatementTypeMonthly,
		ownerDomain.StatementPeriod{
			StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC),
		},
		"XOF",
	)
	stmt.Status = status
	stmt.AmountDue = sharedDomain.Money{Amount: 123456, Currency: "XOF"}
	stmt.DocumentPath = "owner/statements/stmt-1.pdf"
	return *stmt
}

func TestMapOwnerStatement_FieldMapping(t *testing.T) {
	stmt := newTestOwnerStatement(ownerDomain.StatementStatusSent)

	mapped := mapOwnerStatement(stmt)

	if mapped.ID != stmt.ID.String() {
		t.Errorf("ID: expected %s, got %s", stmt.ID.String(), mapped.ID)
	}
	if mapped.StatementNumber != stmt.StatementNumber {
		t.Errorf("StatementNumber: expected %s, got %s", stmt.StatementNumber, mapped.StatementNumber)
	}
	if mapped.PartyType != statements.PartyOwner {
		t.Errorf("PartyType: expected %s, got %s", statements.PartyOwner, mapped.PartyType)
	}
	if mapped.PartyID != stmt.OwnerID.String() {
		t.Errorf("PartyID: expected %s, got %s", stmt.OwnerID.String(), mapped.PartyID)
	}
	if mapped.PartyName != stmt.OwnerName {
		t.Errorf("PartyName: expected %s, got %s", stmt.OwnerName, mapped.PartyName)
	}
	if mapped.PeriodStart == nil || !mapped.PeriodStart.Equal(stmt.Period.StartDate) {
		t.Errorf("PeriodStart: expected %v, got %v", stmt.Period.StartDate, mapped.PeriodStart)
	}
	if mapped.PeriodEnd == nil || !mapped.PeriodEnd.Equal(stmt.Period.EndDate) {
		t.Errorf("PeriodEnd: expected %v, got %v", stmt.Period.EndDate, mapped.PeriodEnd)
	}
	if mapped.AmountDue != stmt.AmountDue.Amount {
		t.Errorf("AmountDue: expected %d, got %d", stmt.AmountDue.Amount, mapped.AmountDue)
	}
	if mapped.Currency != stmt.AmountDue.Currency {
		t.Errorf("Currency: expected %s, got %s", stmt.AmountDue.Currency, mapped.Currency)
	}
	if mapped.RawStatus != string(stmt.Status) {
		t.Errorf("RawStatus: expected %s, got %s", string(stmt.Status), mapped.RawStatus)
	}
	if !mapped.HasPDF {
		t.Error("HasPDF: expected true when DocumentPath is non-empty")
	}
	if mapped.DocumentID != "" {
		t.Errorf("DocumentID: expected empty, got %s", mapped.DocumentID)
	}
}

func TestMapOwnerStatement_HasPDFFalseWhenNoDocumentPath(t *testing.T) {
	stmt := newTestOwnerStatement(ownerDomain.StatementStatusDraft)
	stmt.DocumentPath = ""

	mapped := mapOwnerStatement(stmt)
	if mapped.HasPDF {
		t.Error("expected HasPDF false when DocumentPath is empty")
	}
}

func TestNormalizeOwnerStatementStatus(t *testing.T) {
	cases := []struct {
		status ownerDomain.OwnerStatementStatus
		want   string
	}{
		{ownerDomain.OwnerStatementStatusDraft, statements.StatusDraft},
		{ownerDomain.OwnerStatementStatusPendingReview, statements.StatusDraft},
		{ownerDomain.OwnerStatementStatusReopened, statements.StatusDraft},
		{ownerDomain.StatementStatusIssued, statements.StatusIssued},
		{ownerDomain.OwnerStatementStatusFinalized, statements.StatusIssued},
		{ownerDomain.StatementStatusSent, statements.StatusSent},
		{ownerDomain.StatementStatusViewed, statements.StatusSent},
		{ownerDomain.StatementStatusPaid, statements.StatusSent},
		{ownerDomain.OwnerStatementStatusSuperseded, statements.StatusSuperseded},
		{ownerDomain.OwnerStatementStatusDiscarded, statements.StatusVoid},
		{ownerDomain.StatementStatusCancelled, statements.StatusVoid},
		{ownerDomain.StatementStatusDisputed, statements.StatusDraft}, // default
	}
	for _, tc := range cases {
		got := normalizeOwnerStatementStatus(tc.status)
		if got != tc.want {
			t.Errorf("normalizeOwnerStatementStatus(%q): expected %q, got %q", tc.status, tc.want, got)
		}
	}
}

func TestOwnerStatementSource_PartyType(t *testing.T) {
	src := NewOwnerStatementSource(&fakeFinancialRepository{})
	if src.PartyType() != statements.PartyOwner {
		t.Errorf("expected PartyOwner, got %s", src.PartyType())
	}
}

func TestOwnerStatementSource_List_WithPartyID_CallsGetStatementsByOwner(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	var capturedOwnerID sharedDomain.ID
	var capturedFilters ownerDomain.StatementFilters
	calledByTenant := false

	repo := &fakeFinancialRepository{
		getStatementsByOwner: func(_ context.Context, _, oID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			capturedOwnerID = oID
			capturedFilters = filters
			return &ownerDomain.PaginatedStatements{
				Statements: []ownerDomain.OwnerStatement{newTestOwnerStatement(ownerDomain.StatementStatusIssued)},
				Total:      1,
			}, nil
		},
		getStatementsByTenant: func(_ context.Context, _ sharedDomain.ID, _ ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			calledByTenant = true
			return &ownerDomain.PaginatedStatements{}, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	page, err := src.List(context.Background(), tenantID, statements.Filter{
		PartyID: &ownerID,
		Limit:   10,
		Offset:  20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calledByTenant {
		t.Error("expected GetStatementsByTenant NOT to be called when PartyID is set")
	}
	if capturedOwnerID != ownerID {
		t.Errorf("expected owner id %s, got %s", ownerID, capturedOwnerID)
	}
	if capturedFilters.Page != 3 { // offset/limit + 1 = 20/10 + 1 = 3
		t.Errorf("expected translated page 3, got %d", capturedFilters.Page)
	}
	if capturedFilters.Limit != 10 {
		t.Errorf("expected limit 10, got %d", capturedFilters.Limit)
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Errorf("unexpected page: %+v", page)
	}
}

func TestOwnerStatementSource_List_WithoutPartyID_CallsGetStatementsByTenant(t *testing.T) {
	tenantID := sharedDomain.NewID()
	calledByOwner := false

	repo := &fakeFinancialRepository{
		getStatementsByOwner: func(_ context.Context, _, _ sharedDomain.ID, _ ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			calledByOwner = true
			return &ownerDomain.PaginatedStatements{}, nil
		},
		getStatementsByTenant: func(_ context.Context, gotTenantID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			if gotTenantID != tenantID {
				t.Errorf("expected tenantID %s, got %s", tenantID, gotTenantID)
			}
			return &ownerDomain.PaginatedStatements{
				Statements: []ownerDomain.OwnerStatement{newTestOwnerStatement(ownerDomain.StatementStatusDraft)},
				Total:      1,
			}, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	page, err := src.List(context.Background(), tenantID, statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calledByOwner {
		t.Error("expected GetStatementsByOwner NOT to be called when PartyID is nil")
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Errorf("unexpected page: %+v", page)
	}
}

func TestOwnerStatementSource_List_ZeroLimit_DefaultsToPageOne(t *testing.T) {
	var capturedFilters ownerDomain.StatementFilters
	repo := &fakeFinancialRepository{
		getStatementsByTenant: func(_ context.Context, _ sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			capturedFilters = filters
			return &ownerDomain.PaginatedStatements{}, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	_, err := src.List(context.Background(), sharedDomain.NewID(), statements.Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedFilters.Page != 1 {
		t.Errorf("expected default page 1 when limit is 0, got %d", capturedFilters.Page)
	}
}

func newTestOwnerStatementWithName(status ownerDomain.OwnerStatementStatus, ownerName string) ownerDomain.OwnerStatement {
	stmt := newTestOwnerStatement(status)
	stmt.OwnerName = ownerName
	return stmt
}

// TestOwnerStatementSource_List_SearchFiltersByNameCaseInsensitive is the #1
// regression test for the owner side: Filter.Search narrows on PartyName
// (owner has no code), case-insensitively, and TotalCount reflects the
// filtered set.
func TestOwnerStatementSource_List_SearchFiltersByNameCaseInsensitive(t *testing.T) {
	tenantID := sharedDomain.NewID()
	all := []ownerDomain.OwnerStatement{
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Jean Dupont"),
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Awa Diallo"),
	}

	repo := &fakeFinancialRepository{
		getStatementsByTenant: func(_ context.Context, _ sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			// Search bulk-fetches via fetchAllStatements (page-size 100); a
			// single page covers this small fixture.
			if filters.Page != 1 {
				return &ownerDomain.PaginatedStatements{}, nil
			}
			return &ownerDomain.PaginatedStatements{Statements: all, Total: int64(len(all))}, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "diallo"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Fatalf("expected search to narrow to 1 statement, got total=%d len=%d", page.TotalCount, len(page.Statements))
	}
	if page.Statements[0].PartyName != "Awa Diallo" {
		t.Errorf("expected the matching owner, got %q", page.Statements[0].PartyName)
	}
}

// TestOwnerStatementSource_List_SearchThenPages verifies search narrows
// BEFORE paging for the owner source too.
func TestOwnerStatementSource_List_SearchThenPages(t *testing.T) {
	tenantID := sharedDomain.NewID()
	all := []ownerDomain.OwnerStatement{
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Jean Dupont"),
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Awa Diallo"),
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Aya Diallo"),
	}

	repo := &fakeFinancialRepository{
		getStatementsByTenant: func(_ context.Context, _ sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			if filters.Page != 1 {
				return &ownerDomain.PaginatedStatements{}, nil
			}
			return &ownerDomain.PaginatedStatements{Statements: all, Total: int64(len(all))}, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "Diallo", Limit: 1, Offset: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 2 {
		t.Fatalf("TotalCount should reflect the filtered (searched) set: expected 2, got %d", page.TotalCount)
	}
	if len(page.Statements) != 1 {
		t.Fatalf("expected 1 statement after paging the filtered set, got %d", len(page.Statements))
	}
}

// TestOwnerStatementSource_List_SearchBulkFetchesAcrossPages verifies
// fetchAllStatements loops past the repo's own 100-row page ceiling when
// collecting the full set to search over.
func TestOwnerStatementSource_List_SearchBulkFetchesAcrossPages(t *testing.T) {
	tenantID := sharedDomain.NewID()
	page1 := make([]ownerDomain.OwnerStatement, ownerStatementFetchPageSize)
	for i := range page1 {
		page1[i] = newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Jean Dupont")
	}
	page2 := []ownerDomain.OwnerStatement{
		newTestOwnerStatementWithName(ownerDomain.StatementStatusIssued, "Awa Diallo"),
	}
	total := int64(len(page1) + len(page2))

	var seenPages []int
	repo := &fakeFinancialRepository{
		getStatementsByTenant: func(_ context.Context, _ sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
			seenPages = append(seenPages, filters.Page)
			switch filters.Page {
			case 1:
				return &ownerDomain.PaginatedStatements{Statements: page1, Total: total}, nil
			case 2:
				return &ownerDomain.PaginatedStatements{Statements: page2, Total: total}, nil
			default:
				return &ownerDomain.PaginatedStatements{}, nil
			}
		},
	}
	src := NewOwnerStatementSource(repo)

	page, err := src.List(context.Background(), tenantID, statements.Filter{Search: "diallo"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(seenPages) != 2 {
		t.Fatalf("expected the bulk fetch to span 2 pages, got %v", seenPages)
	}
	if page.TotalCount != 1 || len(page.Statements) != 1 {
		t.Fatalf("expected the single match from page 2, got total=%d len=%d", page.TotalCount, len(page.Statements))
	}
}

func TestOwnerStatementSource_Get_Found(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statementID := sharedDomain.NewID()
	wantStmt := newTestOwnerStatement(ownerDomain.StatementStatusPaid)

	repo := &fakeFinancialRepository{
		getStatementByIDFn: func(_ context.Context, gotTenantID, gotID sharedDomain.ID) (*ownerDomain.OwnerStatement, error) {
			if gotTenantID != tenantID || gotID != statementID {
				t.Errorf("unexpected args tenantID=%s id=%s", gotTenantID, gotID)
			}
			return &wantStmt, nil
		},
	}
	src := NewOwnerStatementSource(repo)

	got, err := src.Get(context.Background(), tenantID, statementID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil statement")
	}
	if got.ID != wantStmt.ID.String() {
		t.Errorf("expected ID %s, got %s", wantStmt.ID.String(), got.ID)
	}
}

func TestOwnerStatementSource_Get_NotFound_ReturnsNilNil(t *testing.T) {
	repo := &fakeFinancialRepository{
		getStatementByIDFn: func(_ context.Context, _, _ sharedDomain.ID) (*ownerDomain.OwnerStatement, error) {
			return nil, sharedDomain.NewDomainError("statement_not_found", "Statement not found")
		},
	}
	src := NewOwnerStatementSource(repo)

	got, err := src.Get(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatalf("expected nil error for not-found, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil statement for not-found, got %+v", got)
	}
}

func TestOwnerStatementSource_Get_OtherError_Propagates(t *testing.T) {
	repo := &fakeFinancialRepository{
		getStatementByIDFn: func(_ context.Context, _, _ sharedDomain.ID) (*ownerDomain.OwnerStatement, error) {
			return nil, sharedDomain.NewDomainError("some_other_error", "boom")
		},
	}
	src := NewOwnerStatementSource(repo)

	_, err := src.Get(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected error to propagate for non-not-found errors")
	}
}
