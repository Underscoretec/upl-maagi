package http

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// fakeDocumentPDFReader is a small test double for DocumentPDFReader —
// GetDocumentContent's only dependency (see document_handler.go).
type fakeDocumentPDFReader struct {
	// byTenant maps "documentID|tenantID" -> pdf bytes, so a test can assert
	// cross-tenant document IDs 404 just like a real tenant-scoped FindByID.
	byTenant map[string][]byte
}

func (f *fakeDocumentPDFReader) GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error) {
	key := documentID.String() + "|" + tenantID.String()
	pdf, ok := f.byTenant[key]
	if !ok {
		return nil, errors.New("document not found")
	}
	return pdf, nil
}

func TestGetDocumentContent_StreamsInline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	docID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000010")
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")

	req := httptest.NewRequest("GET", "/api/v1/documents/"+docID.String()+"/content", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: docID.String()}}
	c.Set("tenant_id", tenantID)

	h := &DocumentHandler{
		logger: &noopLogger{},
		pdfReader: &fakeDocumentPDFReader{byTenant: map[string][]byte{
			docID.String() + "|" + tenantID.String(): []byte("%PDF-1.4 fake content"),
		}},
	}

	h.GetDocumentContent(c)

	require.Equal(t, 200, w.Code)
	require.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	require.Contains(t, w.Header().Get("Content-Disposition"), "inline")
	require.Equal(t, []byte("%PDF-1.4 fake content"), w.Body.Bytes())
}

// TestGetDocumentContent_CrossTenant_NotFound verifies tenant scoping: a
// document that exists for a DIFFERENT tenant must 404, not leak content —
// GetDocumentPDF's own FindByID(documentID, tenantID) enforces this, and the
// fake here mirrors that behavior.
func TestGetDocumentContent_CrossTenant_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	docID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000010")
	ownerTenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	otherTenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000099")

	req := httptest.NewRequest("GET", "/api/v1/documents/"+docID.String()+"/content", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: docID.String()}}
	c.Set("tenant_id", otherTenantID)

	h := &DocumentHandler{
		logger: &noopLogger{},
		pdfReader: &fakeDocumentPDFReader{byTenant: map[string][]byte{
			docID.String() + "|" + ownerTenantID.String(): []byte("%PDF-1.4 fake content"),
		}},
	}

	h.GetDocumentContent(c)

	require.Equal(t, 404, w.Code)
}

// TestGetDocumentContent_NoReaderWired_ServiceUnavailable verifies the
// graceful-degradation path when the PDF reader hasn't been wired (mirrors
// streamStatementDocument's own nil-dependency guard).
func TestGetDocumentContent_NoReaderWired_ServiceUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	docID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000010")
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")

	req := httptest.NewRequest("GET", "/api/v1/documents/"+docID.String()+"/content", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: docID.String()}}
	c.Set("tenant_id", tenantID)

	h := &DocumentHandler{logger: &noopLogger{}}

	h.GetDocumentContent(c)

	require.Equal(t, 503, w.Code)
}
