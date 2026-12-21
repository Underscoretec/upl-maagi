package handlers_test

// F4 handler unit tests — owner portal statement list + live preview endpoints.
//
// Strategy: spin up a minimal gin router wired to the real OwnerPortalHandler and
// OwnerStatementService backed by in-memory stub repos. No database is required.
// Aggregator is stubbed via a capturing implementation to verify option propagation.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/owner/interfaces/http/handlers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ---------------------------------------------------------------------------
// Stub aggregator
// ---------------------------------------------------------------------------

// capturingAggregator records the last Aggregate call's options for assertion
// and returns a configurable snapshot.
type capturingAggregator struct {
	lastOpts aggregator.AggregateOptions
	snap     *aggregator.OwnerStatementSnapshot
	err      error
}

func (a *capturingAggregator) Aggregate(
	_ context.Context,
	_ domain.ID, _ domain.ID,
	period aggregator.Period,
	opts aggregator.AggregateOptions,
) (*aggregator.OwnerStatementSnapshot, error) {
	a.lastOpts = opts
	if a.err != nil {
		return nil, a.err
	}
	if a.snap != nil {
		a.snap.Period = period
		return a.snap, nil
	}
	// default: empty but well-shaped snapshot
	return &aggregator.OwnerStatementSnapshot{
		Currency:          "XOF",
		Period:            period,
		Properties:        []aggregator.PropertySnapshot{},
		Expenses:          []aggregator.ExpenseLine{},
		ScheduledRecovery: []aggregator.ScheduledRecoveryLine{},
	}, nil
}

// fixedAttributionModeProvider always returns the configured mode.
type fixedAttributionModeProvider struct {
	mode string
}

func (p *fixedAttributionModeProvider) GetOwnerStatementAttributionMode(_ context.Context, _ domain.ID) (string, error) {
	return p.mode, nil
}

// ---------------------------------------------------------------------------
// Stub financial repo for list tests
// ---------------------------------------------------------------------------

// listStubFinancialRepo returns a configurable list for GetStatementsByOwner.
type listStubFinancialRepo struct {
	alwaysNotFoundFinancialRepo // embed no-op stubs for all other methods
	rows                        []ownerDomain.OwnerStatement
	capturedFilters             ownerDomain.StatementFilters
}

func (r *listStubFinancialRepo) GetStatementsByOwner(
	_ context.Context, _, _ domain.ID,
	filters ownerDomain.StatementFilters,
) (*ownerDomain.PaginatedStatements, error) {
	r.capturedFilters = filters
	// Apply ExcludePaymentStatuses filter in-memory to mimic repo behaviour.
	excluded := make(map[string]bool, len(filters.ExcludePaymentStatuses))
	for _, s := range filters.ExcludePaymentStatuses {
		excluded[s] = true
	}
	var out []ownerDomain.OwnerStatement
	for _, stmt := range r.rows {
		if filters.PaymentStatus != "" && string(stmt.Status) != filters.PaymentStatus {
			continue
		}
		if excluded[string(stmt.Status)] {
			continue
		}
		out = append(out, stmt)
	}
	return &ownerDomain.PaginatedStatements{
		Statements: out,
		Total:      int64(len(out)),
		Page:       filters.Page,
		Limit:      filters.Limit,
	}, nil
}

// ---------------------------------------------------------------------------
// Stub owner repo — returns a fixed owner linked to the requesting user
// ---------------------------------------------------------------------------

type fixedOwnerRepo struct {
	noOpOwnerRepo
	ownerID domain.ID
}

func (r *fixedOwnerRepo) GetByUserID(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
	return &ownerDomain.Owner{
		ID: r.ownerID,
	}, nil
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func buildPortalDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

// noopTxManager runs fn(ctx) with no pgx tx in ctx; the service's SaveEventCtx
// then records into the in-memory outbox fake.
type noopTxManager struct{}

func (noopTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func newPortalService(t *testing.T) *services.OwnerPortalService {
	t.Helper()
	db := buildPortalDB(t)
	outboxStore := db
	repo := newMinimalPortalRepo()
	return services.NewOwnerPortalService(repo, &noOpEventBus{}, &noOpLogger{}, noopTxManager{}, nil, outboxStore)
}

// minimalPortalRepo is a no-op OwnerPortalRepository sufficient for preview tests.
type minimalPortalRepo struct{}

func newMinimalPortalRepo() *minimalPortalRepo { return &minimalPortalRepo{} }

func (r *minimalPortalRepo) CreatePaymentStatus(_ context.Context, _ *ownerDomain.RenterPaymentStatus) error {
	return nil
}
func (r *minimalPortalRepo) GetPaymentStatusByID(_ context.Context, _, _ domain.ID) (*ownerDomain.RenterPaymentStatus, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *minimalPortalRepo) GetPaymentStatusesByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.PaymentStatusFilters) (*ownerDomain.PaginatedPaymentStatuses, error) {
	return &ownerDomain.PaginatedPaymentStatuses{}, nil
}
func (r *minimalPortalRepo) UpdatePaymentStatus(_ context.Context, _ *ownerDomain.RenterPaymentStatus) error {
	return nil
}
func (r *minimalPortalRepo) DeletePaymentStatus(_ context.Context, _, _ domain.ID) error { return nil }
func (r *minimalPortalRepo) GetOverduePayments(_ context.Context, _, _ domain.ID) ([]ownerDomain.RenterPaymentStatus, error) {
	return nil, nil
}
func (r *minimalPortalRepo) CreateLegalDocument(_ context.Context, _ *ownerDomain.LegalDocument) error {
	return nil
}
func (r *minimalPortalRepo) GetLegalDocumentByID(_ context.Context, _, _ domain.ID) (*ownerDomain.LegalDocument, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *minimalPortalRepo) GetLegalDocumentsByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.LegalDocumentFilters) (*ownerDomain.PaginatedLegalDocuments, error) {
	return &ownerDomain.PaginatedLegalDocuments{}, nil
}
func (r *minimalPortalRepo) UpdateLegalDocument(_ context.Context, _ *ownerDomain.LegalDocument) error {
	return nil
}
func (r *minimalPortalRepo) DeleteLegalDocument(_ context.Context, _, _ domain.ID) error {
	return nil
}
func (r *minimalPortalRepo) SearchLegalDocuments(_ context.Context, _, _ domain.ID, _ string) ([]ownerDomain.LegalDocument, error) {
	return nil, nil
}
func (r *minimalPortalRepo) CreateMessage(_ context.Context, _ *ownerDomain.OwnerMessage) error {
	return nil
}
func (r *minimalPortalRepo) GetMessageByID(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerMessage, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *minimalPortalRepo) GetMessagesByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.MessageFilters) (*ownerDomain.PaginatedMessages, error) {
	return &ownerDomain.PaginatedMessages{}, nil
}
func (r *minimalPortalRepo) UpdateMessage(_ context.Context, _ *ownerDomain.OwnerMessage) error {
	return nil
}
func (r *minimalPortalRepo) DeleteMessage(_ context.Context, _, _ domain.ID) error     { return nil }
func (r *minimalPortalRepo) MarkMessageAsRead(_ context.Context, _, _ domain.ID) error { return nil }
func (r *minimalPortalRepo) GetUnreadMessageCount(_ context.Context, _, _ domain.ID) (int64, error) {
	return 0, nil
}
func (r *minimalPortalRepo) GetMessageThread(_ context.Context, _, _ domain.ID) ([]ownerDomain.OwnerMessage, error) {
	return nil, nil
}
func (r *minimalPortalRepo) CreateActivity(_ context.Context, _ *ownerDomain.OwnerActivity) error {
	return nil
}
func (r *minimalPortalRepo) GetActivityByID(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerActivity, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *minimalPortalRepo) GetActivitiesByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.ActivityFilters) (*ownerDomain.PaginatedActivities, error) {
	return &ownerDomain.PaginatedActivities{}, nil
}
func (r *minimalPortalRepo) DeleteActivity(_ context.Context, _, _ domain.ID) error { return nil }
func (r *minimalPortalRepo) GetRecentActivities(_ context.Context, _, _ domain.ID, _ int) ([]ownerDomain.OwnerActivity, error) {
	return nil, nil
}
func (r *minimalPortalRepo) GetUrgentActivities(_ context.Context, _, _ domain.ID) ([]ownerDomain.OwnerActivity, error) {
	return nil, nil
}
func (r *minimalPortalRepo) GetOwnerHomeDashboard(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerHomeDashboard, error) {
	return &ownerDomain.OwnerHomeDashboard{}, nil
}
func (r *minimalPortalRepo) GetOwnerProperties(_ context.Context, _, _ domain.ID, _ ownerDomain.PropertyFilters) (*ownerDomain.PaginatedProperties, error) {
	return &ownerDomain.PaginatedProperties{}, nil
}
func (r *minimalPortalRepo) GetOwnerFinancialBalance(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerFinancialBalance, error) {
	return &ownerDomain.OwnerFinancialBalance{}, nil
}
func (r *minimalPortalRepo) GetOwnerFinancialSummary(_ context.Context, _, _ domain.ID, _ ownerDomain.FinancialSummaryFilters) (*ownerDomain.OwnerFinancialSummary, error) {
	return &ownerDomain.OwnerFinancialSummary{}, nil
}
func (r *minimalPortalRepo) GetOwnerStatements(_ context.Context, _, _ domain.ID, _ ownerDomain.PortalStatementFilters) (*ownerDomain.PaginatedPortalStatements, error) {
	return &ownerDomain.PaginatedPortalStatements{}, nil
}
func (r *minimalPortalRepo) GetOwnerAgreements(_ context.Context, _, _ domain.ID, _ ownerDomain.PortalAgreementFilters) (*ownerDomain.PaginatedPortalAgreements, error) {
	return &ownerDomain.PaginatedPortalAgreements{}, nil
}
func (r *minimalPortalRepo) GetOwnerAgreementByID(_ context.Context, _, _, _ domain.ID) (*ownerDomain.OwnerAgreementDetail, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *minimalPortalRepo) GetEngagementsByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.OwnerEngagementFilter) ([]ownerDomain.OwnerEngagement, error) {
	return nil, nil
}
func (r *minimalPortalRepo) GetOwnerAnalytics(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerAnalytics, error) {
	return &ownerDomain.OwnerAnalytics{}, nil
}
func (r *minimalPortalRepo) GetMaintenanceByOwner(_ context.Context, _, _ domain.ID, _ *domain.ID) ([]ownerDomain.OwnerMaintenanceRequest, error) {
	return nil, nil
}
func (r *minimalPortalRepo) GetAnnualStatement(_ context.Context, _, _ domain.ID, _ int) (*ownerDomain.AnnualOwnerStatement, error) {
	return &ownerDomain.AnnualOwnerStatement{}, nil
}

func newStatementService(t *testing.T, financialRepo ownerDomain.FinancialRepository) *services.OwnerStatementService {
	t.Helper()
	db := buildPortalDB(t)
	outboxStore := db
	return services.NewOwnerStatementService(financialRepo, &noOpOwnerRepo{}, &noOpEventBus{}, &noOpLogger{}, &mockStatementPersister{repo: financialRepo}, mockStatementReader{}, outboxStore, nil)
}

// contextMiddleware injects tenant_id and user_id into the Gin context.
func contextMiddleware(tenantID, userID domain.ID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("tenant_id", tenantID.String())
		c.Set("user_id", userID.String())
		c.Next()
	}
}

func setupStatementsRouter(
	h *handlers.OwnerPortalHandler,
	tenantID, userID domain.ID,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api/v1/owners/me")
	g.Use(contextMiddleware(tenantID, userID))
	g.GET("/statements", h.GetMyStatementList)
	g.GET("/statements/preview", h.GetMyStatementPreview)
	return r
}

func doGet(r *gin.Engine, url string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ---------------------------------------------------------------------------
// Phase 1 — GetMyStatementList tests
// ---------------------------------------------------------------------------

func TestGetMyStatements_Success(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	issued := ownerDomain.OwnerStatement{}
	issued.ID = domain.NewID()
	issued.Status = ownerDomain.StatementStatusIssued

	finRepo := &listStubFinancialRepo{rows: []ownerDomain.OwnerStatement{issued}}
	stmtSvc := newStatementService(t, finRepo)

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	h.SetStatementService(stmtSvc)

	r := setupStatementsRouter(h, tenantID, userID)
	w := doGet(r, "/api/v1/owners/me/statements")

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("missing data envelope: %s", w.Body.String())
	}
	stmts, ok := data["statements"].([]interface{})
	if !ok {
		t.Fatalf("missing statements array: %s", w.Body.String())
	}
	if len(stmts) != 1 {
		t.Errorf("expected 1 statement, got %d", len(stmts))
	}
}

func TestGetMyStatements_HidesDraftsByDefault(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	draft := ownerDomain.OwnerStatement{}
	draft.ID = domain.NewID()
	draft.Status = ownerDomain.StatementStatusDraft

	issued := ownerDomain.OwnerStatement{}
	issued.ID = domain.NewID()
	issued.Status = ownerDomain.StatementStatusIssued

	finRepo := &listStubFinancialRepo{rows: []ownerDomain.OwnerStatement{draft, issued}}
	stmtSvc := newStatementService(t, finRepo)

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	h.SetStatementService(stmtSvc)

	r := setupStatementsRouter(h, tenantID, userID)

	// Default call — no payment_status param.
	w := doGet(r, "/api/v1/owners/me/statements")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	stmts := data["statements"].([]interface{})
	if len(stmts) != 1 {
		t.Errorf("expected 1 non-draft statement, got %d", len(stmts))
	}

	// Explicit request for drafts should surface the draft row.
	w2 := doGet(r, "/api/v1/owners/me/statements?payment_status=draft")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}
	var resp2 map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	data2 := resp2["data"].(map[string]interface{})
	stmts2 := data2["statements"].([]interface{})
	if len(stmts2) != 1 {
		t.Errorf("expected 1 draft statement, got %d", len(stmts2))
	}
}

func TestGetMyStatements_RejectsUnauthenticated(t *testing.T) {
	portalSvc := newPortalService(t)
	h := handlers.NewOwnerPortalHandler(portalSvc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	// No context middleware — simulates missing JWT claims.
	r.GET("/api/v1/owners/me/statements", h.GetMyStatementList)

	w := doGet(r, "/api/v1/owners/me/statements")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Phase 2 — GetMyStatementPreview tests
// ---------------------------------------------------------------------------

func TestGetMyStatementPreview_Success(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	expID := domain.NewID()
	propID := domain.NewID()

	snap := &aggregator.OwnerStatementSnapshot{
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propID,
				Name:       "Villa Cocody",
				Tenants: []aggregator.TenantSnapshot{
					{Name: "Jean Dupont", MonthlyRent: 150000, AmountRecovered: 150000, Arrears: 0},
				},
				TotalRecovered:  150000,
				TotalCommission: 15000,
			},
		},
		Expenses: []aggregator.ExpenseLine{
			{ID: expID, VendorName: "Ets Travaux", Description: "Réparations", Category: "maintenance", Date: "15/05/2026", Amount: 44000},
		},
		Totals: aggregator.SnapshotTotals{
			TotalRecovered:  150000,
			TotalCommission: 15000,
			TotalExpenses:   44000,
		},
	}

	agg := &capturingAggregator{snap: snap}

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)
	portalSvc.SetAggregator(agg)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	r := setupStatementsRouter(h, tenantID, userID)

	w := doGet(r, "/api/v1/owners/me/statements/preview?period=2026-05")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	data := resp["data"].(map[string]interface{})

	if data["is_preview"] != true {
		t.Errorf("expected is_preview=true, got %v", data["is_preview"])
	}
	if data["currency"] != "XOF" {
		t.Errorf("expected currency=XOF, got %v", data["currency"])
	}

	totals := data["totals"].(map[string]interface{})
	gri := totals["gross_rental_income"].(map[string]interface{})
	if int64(gri["amount"].(float64)) != 150000 {
		t.Errorf("gross_rental_income.amount: expected 150000, got %v", gri["amount"])
	}
	net := totals["net_amount"].(map[string]interface{})
	expectedNet := int64(150000 - 15000 - 44000)
	if int64(net["amount"].(float64)) != expectedNet {
		t.Errorf("net_amount.amount: expected %d, got %v", expectedNet, net["amount"])
	}

	props := data["properties"].([]interface{})
	if len(props) != 1 {
		t.Errorf("expected 1 property, got %d", len(props))
	}

	expenses := data["expenses"].([]interface{})
	if len(expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(expenses))
	}
	exp := expenses[0].(map[string]interface{})
	if exp["vendor_name"] != "Ets Travaux" {
		t.Errorf("unexpected vendor_name: %v", exp["vendor_name"])
	}
}

func TestGetMyStatementPreview_EmptyAggregator(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	agg := &capturingAggregator{} // returns empty snapshot

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)
	portalSvc.SetAggregator(agg)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	r := setupStatementsRouter(h, tenantID, userID)

	w := doGet(r, "/api/v1/owners/me/statements/preview?period=2026-05")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on empty data, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})

	totals := data["totals"].(map[string]interface{})
	gri := totals["gross_rental_income"].(map[string]interface{})
	if int64(gri["amount"].(float64)) != 0 {
		t.Errorf("expected 0 gross income on empty snapshot, got %v", gri["amount"])
	}

	props := data["properties"].([]interface{})
	if len(props) != 0 {
		t.Errorf("expected empty properties, got %d", len(props))
	}
}

func TestGetMyStatementPreview_InvalidPeriodFormat(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)
	portalSvc.SetAggregator(&capturingAggregator{})

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	r := setupStatementsRouter(h, tenantID, userID)

	for _, badPeriod := range []string{"2026-13", "26-05", "2026/05", "not-a-date"} {
		w := doGet(r, fmt.Sprintf("/api/v1/owners/me/statements/preview?period=%s", badPeriod))
		if w.Code != http.StatusBadRequest {
			t.Errorf("period=%q: expected 400, got %d — body: %s", badPeriod, w.Code, w.Body.String())
		}
	}
}

func TestGetMyStatementPreview_DefaultsToCurrentMonth(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	agg := &capturingAggregator{}

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)
	portalSvc.SetAggregator(agg)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	r := setupStatementsRouter(h, tenantID, userID)

	// No period param — should default to current month.
	w := doGet(r, "/api/v1/owners/me/statements/preview")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	now := time.Now().UTC()
	expectedStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	// The aggregator was called — period assertion via the response body below.
	_ = expectedStart
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	period := data["period"].(map[string]interface{})

	startStr := period["start"].(string)
	parsed, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		t.Fatalf("invalid period.start: %v", startStr)
	}
	if parsed.Month() != now.Month() || parsed.Year() != now.Year() {
		t.Errorf("expected current month %d/%d, got %d/%d", now.Month(), now.Year(), parsed.Month(), parsed.Year())
	}
}

func TestGetMyStatementPreview_PassesAttributionMode(t *testing.T) {
	ownerID := domain.NewID()
	userID := domain.NewID()
	tenantID := domain.NewID()

	agg := &capturingAggregator{}
	provider := &fixedAttributionModeProvider{mode: "deposit"}

	ownerRepo := &fixedOwnerRepo{ownerID: ownerID}
	portalSvc := newPortalService(t)
	portalSvc.SetAggregator(agg)
	portalSvc.SetAttributionModeProvider(provider)

	h := handlers.NewOwnerPortalHandlerWithRepo(portalSvc, ownerRepo)
	r := setupStatementsRouter(h, tenantID, userID)

	w := doGet(r, "/api/v1/owners/me/statements/preview?period=2026-05")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	if agg.lastOpts.AttributionMode != aggregator.AttributionModeDeposit {
		t.Errorf("expected deposit mode to be forwarded to aggregator, got %q", agg.lastOpts.AttributionMode)
	}
}

// ---------------------------------------------------------------------------
// Service unit test — preview projection mapping
// ---------------------------------------------------------------------------

func TestGetMyStatementPreview_ServiceProjection(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()
	propID := domain.NewID()
	expID := domain.NewID()

	snap := &aggregator.OwnerStatementSnapshot{
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propID,
				Name:       "Résidence Plateau",
				Tenants: []aggregator.TenantSnapshot{
					{Name: "Alice Martin", MonthlyRent: 200000, AmountRecovered: 200000, Arrears: 10000},
				},
				TotalRecovered:  200000,
				TotalCommission: 20000,
			},
		},
		Expenses: []aggregator.ExpenseLine{
			{ID: expID, VendorName: "Plomberie Pro", Description: "Fuite robinet", Category: "plomberie", Date: "02/05/2026", Amount: 25000},
		},
		ScheduledRecovery: []aggregator.ScheduledRecoveryLine{
			{TenantName: "Alice Martin", Amount: 200000, Currency: "XOF", PaymentMethod: "cheque"},
		},
		Totals: aggregator.SnapshotTotals{
			TotalRecovered:  200000,
			TotalCommission: 20000,
			TotalExpenses:   25000,
		},
	}

	agg := &capturingAggregator{snap: snap}
	db := buildPortalDB(t)
	outboxStore := db
	repo := newMinimalPortalRepo()
	svc := services.NewOwnerPortalService(repo, &noOpEventBus{}, &noOpLogger{}, noopTxManager{}, nil, outboxStore)
	svc.SetAggregator(agg)

	preview, err := svc.GetMyStatementPreview(context.Background(), tenantID, ownerID, "2026-05")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !preview.IsPreview {
		t.Error("IsPreview should be true")
	}
	if preview.Currency != "XOF" {
		t.Errorf("currency: expected XOF, got %s", preview.Currency)
	}
	if preview.Totals.GrossRentalIncome.Amount != 200000 {
		t.Errorf("gross: expected 200000, got %d", preview.Totals.GrossRentalIncome.Amount)
	}
	expectedNet := int64(200000 - 20000 - 25000)
	if preview.Totals.NetAmount.Amount != expectedNet {
		t.Errorf("net: expected %d, got %d", expectedNet, preview.Totals.NetAmount.Amount)
	}
	if len(preview.Properties) != 1 {
		t.Errorf("expected 1 property, got %d", len(preview.Properties))
	}
	if preview.Properties[0].PropertyID != propID.String() {
		t.Errorf("property_id mismatch")
	}
	if len(preview.Properties[0].Tenants) != 1 {
		t.Errorf("expected 1 tenant, got %d", len(preview.Properties[0].Tenants))
	}
	tenant := preview.Properties[0].Tenants[0]
	if tenant.Name != "Alice Martin" {
		t.Errorf("tenant name: expected Alice Martin, got %s", tenant.Name)
	}
	if tenant.Arrears.Amount != 10000 {
		t.Errorf("arrears: expected 10000, got %d", tenant.Arrears.Amount)
	}

	if len(preview.Expenses) != 1 {
		t.Errorf("expected 1 expense, got %d", len(preview.Expenses))
	}
	if preview.Expenses[0].VendorName != "Plomberie Pro" {
		t.Errorf("vendor_name: expected Plomberie Pro, got %s", preview.Expenses[0].VendorName)
	}
	if preview.Expenses[0].Amount.Amount != 25000 {
		t.Errorf("expense amount: expected 25000, got %d", preview.Expenses[0].Amount.Amount)
	}

	if len(preview.ScheduledRecovery) != 1 {
		t.Errorf("expected 1 scheduled recovery, got %d", len(preview.ScheduledRecovery))
	}
}
