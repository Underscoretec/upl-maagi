package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"context"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// ---- fakes (only the methods the renter-statement handler actually calls do
// real work; everything else on InvoiceServiceInterface is a stub since this
// handler never calls it) ----

type fakeRenterStatementRepo struct {
	byID           map[string]*domain.RenterStatement
	listStatements []*domain.RenterStatement
	listTotal      int64
	lastFilter     domain.RenterStatementFilter
	byPeriod       *domain.RenterStatement
}

func (f *fakeRenterStatementRepo) Create(ctx context.Context, statement *domain.RenterStatement) error {
	return nil
}
func (f *fakeRenterStatementRepo) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterStatement, error) {
	if f.byID == nil {
		return nil, nil
	}
	return f.byID[id.String()], nil
}
func (f *fakeRenterStatementRepo) FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.RenterStatement, error) {
	return nil, nil
}
func (f *fakeRenterStatementRepo) FindByLeasePeriod(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart time.Time) (*domain.RenterStatement, error) {
	if f.byPeriod != nil && f.byPeriod.LeaseID == leaseID {
		return f.byPeriod, nil
	}
	return nil, nil
}
func (f *fakeRenterStatementRepo) ListForTenant(ctx context.Context, tenantID sharedDomain.ID, filter domain.RenterStatementFilter, limit, offset int) ([]*domain.RenterStatement, int64, error) {
	f.lastFilter = filter
	return f.listStatements, f.listTotal, nil
}
func (f *fakeRenterStatementRepo) CountForPeriod(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (int64, error) {
	return 0, nil
}

type fakeInvoiceLookup struct {
	invoice *domain.Invoice
	err     error
}

func (f *fakeInvoiceLookup) FindRecurringInvoiceForLeasePeriod(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) (*domain.Invoice, error) {
	return f.invoice, f.err
}

type fakeDocumentURLResolver struct {
	url              string
	err              error
	calledDocumentID sharedDomain.ID
}

func (f *fakeDocumentURLResolver) GetDocumentPDFURL(ctx context.Context, documentID, tenantID sharedDomain.ID, expiresIn time.Duration) (string, error) {
	f.calledDocumentID = documentID
	return f.url, f.err
}

func (f *fakeDocumentURLResolver) GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error) {
	f.calledDocumentID = documentID
	if f.err != nil {
		return nil, f.err
	}
	return []byte("%PDF-1.4 test"), nil
}

type fakeInvoiceServiceForStatements struct {
	invoice              *domain.Invoice
	ensureErr            error
	ensureCalledWith     sharedDomain.ID
	regenerateRendering  bool
	regenerateCalledWith sharedDomain.ID
}

func (f *fakeInvoiceServiceForStatements) CreateInvoice(ctx context.Context, request services.CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) GetInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return f.invoice, nil
}
func (f *fakeInvoiceServiceForStatements) ListInvoices(ctx context.Context, tenantID sharedDomain.ID, filter services.InvoiceFilter, limit, offset int) ([]*domain.Invoice, int64, error) {
	return nil, 0, nil
}
func (f *fakeInvoiceServiceForStatements) UpdateInvoiceStatus(ctx context.Context, invoiceID sharedDomain.ID, status domain.InvoiceStatus, notes string, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) SendInvoice(ctx context.Context, invoiceID sharedDomain.ID, recipientEmail string, message string, sendCopy bool, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) MarkInvoicePaid(ctx context.Context, invoiceID sharedDomain.ID, paymentMethod string, paymentReference string, paymentDate time.Time, notes string, metadata sharedDomain.JSONMap, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) CancelInvoice(ctx context.Context, invoiceID sharedDomain.ID, tenantID, userID sharedDomain.ID) (*domain.Invoice, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) ProcessOverdueInvoices(ctx context.Context, tenantID, userID sharedDomain.ID) (*services.ProcessOverdueResult, error) {
	return nil, nil
}
func (f *fakeInvoiceServiceForStatements) PreviewInvoiceHTML(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (string, error) {
	return "", nil
}
func (f *fakeInvoiceServiceForStatements) PreviewInvoiceDraftHTML(ctx context.Context, request services.CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (string, error) {
	return "", nil
}
func (f *fakeInvoiceServiceForStatements) EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) error {
	f.ensureCalledWith = invoiceID
	return f.ensureErr
}
func (f *fakeInvoiceServiceForStatements) RegenerateInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (bool, error) {
	f.regenerateCalledWith = invoiceID
	return f.regenerateRendering, f.ensureErr
}

// ---- test helpers ----

func newStatementTestRouter(handler *RenterStatementHandler, tenantID sharedDomain.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", sharedDomain.NewID())
		c.Next()
	})
	router.GET("/api/v1/renter-statements", handler.ListRenterStatements)
	router.PATCH("/api/v1/renter-statements/:id", handler.PatchRenterStatement)
	router.GET("/api/v1/renter-statements/:id/document", handler.GetRenterStatementDocument)
	return router
}

func newTestStatement(tenantID, leaseID, clientID sharedDomain.ID, periodStart time.Time) *domain.RenterStatement {
	return &domain.RenterStatement{
		BaseEntity:      sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		StatementNumber: "AV-2026-0001",
		LeaseID:         leaseID,
		ClientID:        clientID,
		AsOfDate:        periodStart,
		PeriodStart:     &periodStart,
		CurrentCharge:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		ArrearsTotal:    sharedDomain.Money{Amount: 25000, Currency: "XOF"},
		TotalDue:        sharedDomain.Money{Amount: 125000, Currency: "XOF"},
	}
}

func decodeSuccessData(t *testing.T, body []byte) map[string]interface{} {
	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &response))
	require.True(t, response["success"].(bool), "expected success response, got: %s", string(body))
	data, ok := response["data"].(map[string]interface{})
	require.True(t, ok, "expected data object in response: %s", string(body))
	return data
}

// ---- PatchRenterStatement (action=generate) ----

func TestRenterStatementHandler_PatchGenerate_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	periodStart := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	statement := newTestStatement(tenantID, leaseID, clientID, periodStart)
	invoiceID := sharedDomain.NewID()
	documentID := sharedDomain.NewID()
	metadata, _ := json.Marshal(map[string]interface{}{
		"pdf_path":    "tenants/x/statements/foo.pdf",
		"document_id": documentID.String(),
	})
	invoice := &domain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(invoiceID, tenantID, sharedDomain.NewID()),
		ClientName:    "Jane Renter",
		Metadata:      sharedDomain.JSONRaw(metadata),
	}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	lookup := &fakeInvoiceLookup{invoice: invoice}
	invoiceSvc := &fakeInvoiceServiceForStatements{invoice: invoice}

	handler := NewRenterStatementHandler(repo, lookup, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"generate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, invoiceID, invoiceSvc.ensureCalledWith, "EnsureInvoicePDF should be called with the period invoice's ID")

	data := decodeSuccessData(t, recorder.Body.Bytes())
	assert.Equal(t, invoiceID.String(), data["invoice_id"])
	assert.Equal(t, documentID.String(), data["document_id"])
	assert.Equal(t, true, data["has_pdf"])
	assert.Equal(t, "Jane Renter", data["client_name"])
	assert.Equal(t, float64(125000), data["total_due"])
	assert.Equal(t, "XOF", data["currency"])
}

func TestRenterStatementHandler_PatchGenerate_NoPeriodInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, leaseID, clientID, time.Now().UTC())

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	lookup := &fakeInvoiceLookup{invoice: nil} // no matching period invoice
	invoiceSvc := &fakeInvoiceServiceForStatements{}

	handler := NewRenterStatementHandler(repo, lookup, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"generate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.True(t, invoiceSvc.ensureCalledWith.IsEmpty(), "EnsureInvoicePDF must not be called when no period invoice was resolved")
}

func TestRenterStatementHandler_PatchGenerate_UnknownStatement(t *testing.T) {
	tenantID := sharedDomain.NewID()
	repo := &fakeRenterStatementRepo{}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{}, &fakeInvoiceServiceForStatements{}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+sharedDomain.NewID().String(),
		strings.NewReader(`{"action":"generate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
}

func TestRenterStatementHandler_PatchGenerate_InvalidAction(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, sharedDomain.NewID(), sharedDomain.NewID(), time.Now().UTC())
	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{}, &fakeInvoiceServiceForStatements{}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"bogus"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
}

// ---- GetRenterStatementDocument ----

func TestRenterStatementHandler_GetDocument_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	periodStart := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	statement := newTestStatement(tenantID, leaseID, clientID, periodStart)

	documentID := sharedDomain.NewID()
	metadata, _ := json.Marshal(map[string]interface{}{
		"pdf_path":    "tenants/x/statements/foo.pdf",
		"document_id": documentID.String(),
	})
	invoice := &domain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		Metadata:      sharedDomain.JSONRaw(metadata),
	}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	lookup := &fakeInvoiceLookup{invoice: invoice}
	resolver := &fakeDocumentURLResolver{url: "https://example.com/signed-url"}

	handler := NewRenterStatementHandler(repo, lookup, &fakeInvoiceServiceForStatements{}, resolver, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements/"+statement.ID.String()+"/document", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	data := decodeSuccessData(t, recorder.Body.Bytes())
	assert.Equal(t, "https://example.com/signed-url", data["download_url"])
	assert.Equal(t, documentID, resolver.calledDocumentID)
}

func TestRenterStatementHandler_GetDocument_NotGeneratedYet(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	periodStart := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	statement := newTestStatement(tenantID, leaseID, clientID, periodStart)

	invoice := &domain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		// no metadata -> no pdf yet
	}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	lookup := &fakeInvoiceLookup{invoice: invoice}
	resolver := &fakeDocumentURLResolver{}

	handler := NewRenterStatementHandler(repo, lookup, &fakeInvoiceServiceForStatements{}, resolver, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements/"+statement.ID.String()+"/document", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
}

// ---- ListRenterStatements ----

func TestRenterStatementHandler_List_DefaultsToLatestPerLease(t *testing.T) {
	tenantID := sharedDomain.NewID()
	repo := &fakeRenterStatementRepo{listStatements: nil, listTotal: 0}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{}, &fakeInvoiceServiceForStatements{}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.True(t, repo.lastFilter.LatestPerLease, "default list view should collapse to one row per lease")
}

func TestRenterStatementHandler_List_LatestPerLeaseFalse(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	repo := &fakeRenterStatementRepo{}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{}, &fakeInvoiceServiceForStatements{}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements?latest_per_lease=false&lease_id="+leaseID.String(), nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.False(t, repo.lastFilter.LatestPerLease)
	require.NotNil(t, repo.lastFilter.LeaseID)
	assert.Equal(t, leaseID, *repo.lastFilter.LeaseID)
}

func TestRenterStatementHandler_List_ReturnsEnrichedRows(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	periodStart := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	statement := newTestStatement(tenantID, leaseID, clientID, periodStart)

	invoice := &domain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		ClientName:    "Jane Renter",
	}

	repo := &fakeRenterStatementRepo{listStatements: []*domain.RenterStatement{statement}, listTotal: 1}
	lookup := &fakeInvoiceLookup{invoice: invoice}
	handler := NewRenterStatementHandler(repo, lookup, &fakeInvoiceServiceForStatements{}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	data := decodeSuccessData(t, recorder.Body.Bytes())
	rows, ok := data["items"].([]interface{})
	require.True(t, ok, "expected items array in response: %v", data)
	require.Len(t, rows, 1)
	row := rows[0].(map[string]interface{})
	assert.Equal(t, "Jane Renter", row["client_name"])
	assert.Equal(t, statement.ID.String(), row["id"])
	assert.Equal(t, false, row["has_pdf"])
}

func TestRenterStatementHandler_PatchRegenerate_RendersAgain(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, sharedDomain.NewID(), sharedDomain.NewID(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	invoice := &domain.Invoice{AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID())}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	invoiceSvc := &fakeInvoiceServiceForStatements{invoice: invoice}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{invoice: invoice}, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"regenerate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, invoice.ID, invoiceSvc.regenerateCalledWith)
	assert.True(t, invoiceSvc.ensureCalledWith.IsEmpty(), "regenerate renders again rather than keeping the existing PDF")
}

func TestRenterStatementHandler_PatchRegenerate_StillRendering_Accepted(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, sharedDomain.NewID(), sharedDomain.NewID(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	invoice := &domain.Invoice{AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID())}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	invoiceSvc := &fakeInvoiceServiceForStatements{invoice: invoice, regenerateRendering: true}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{invoice: invoice}, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"regenerate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), `"pdf_status":"rendering"`)
}

func TestRenterStatementHandler_PatchGenerate_RendererBusy_ServiceUnavailable(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, sharedDomain.NewID(), sharedDomain.NewID(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	invoice := &domain.Invoice{AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID())}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	invoiceSvc := &fakeInvoiceServiceForStatements{invoice: invoice, ensureErr: fmt.Errorf("failed to generate document: %w", documentrender.ErrRenderBusy)}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{invoice: invoice}, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"generate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), "document_renderer_busy")
}

func TestRenterStatementHandler_PatchGenerate_FirstPDFBeingPrepared_Accepted(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statement := newTestStatement(tenantID, sharedDomain.NewID(), sharedDomain.NewID(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	invoice := &domain.Invoice{AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID())}

	repo := &fakeRenterStatementRepo{byID: map[string]*domain.RenterStatement{statement.ID.String(): statement}}
	invoiceSvc := &fakeInvoiceServiceForStatements{invoice: invoice, ensureErr: fmt.Errorf("invoice INV-1: %w", documentrender.ErrRenderPending)}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{invoice: invoice}, invoiceSvc, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/renter-statements/"+statement.ID.String(),
		strings.NewReader(`{"action":"generate"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), `"pdf_status":"rendering"`)
}

func TestRenterStatementHandler_List_ByInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	periodStart := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	statement := newTestStatement(tenantID, leaseID, sharedDomain.NewID(), periodStart)
	invoice := &domain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		ContractID:    &leaseID,
		PeriodStart:   &periodStart,
	}

	repo := &fakeRenterStatementRepo{byPeriod: statement}
	handler := NewRenterStatementHandler(repo, &fakeInvoiceLookup{}, &fakeInvoiceServiceForStatements{invoice: invoice}, nil, nil, nil)
	router := newStatementTestRouter(handler, tenantID)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements?invoice_id="+invoice.ID.String(), nil))
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), statement.ID.String())

	// An invoice with no lease period has no notice: an empty list, not an error.
	invoice.PeriodStart = nil
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/renter-statements?invoice_id="+invoice.ID.String(), nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	assert.NotContains(t, recorder.Body.String(), statement.ID.String())
}
