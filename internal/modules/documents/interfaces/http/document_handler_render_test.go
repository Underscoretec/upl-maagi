package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/commands"
	"maagi/internal/modules/documents/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// Generate and regenerate answer 202 while the PDF is still being prepared,
// and translate render errors into codes the frontend can show.

func TestSendRenderResult_StillRendering_Accepted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	h := &DocumentHandler{logger: &noopLogger{}}

	h.sendRenderResult(c, sharedDomain.NewID(), &commands.GenerateDocumentResult{
		DocumentID: sharedDomain.NewID(), DocumentNumber: "AVIS-0007", Revision: 2, Rendering: true,
	}, http.StatusCreated, "Document generated successfully")

	require.Equal(t, http.StatusAccepted, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"rendering"`)
	assert.Contains(t, w.Body.String(), `"revision":2`)
	assert.NotContains(t, w.Body.String(), "download_url", "no link before the PDF exists")
}

func TestSendRenderError_Codes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{fmt.Errorf("failed: %w", documentrender.ErrRenderBusy), http.StatusServiceUnavailable, "document_renderer_busy"},
		{fmt.Errorf("failed: %w: render_template_error", domain.ErrRenderFailed), http.StatusUnprocessableEntity, "document_render_failed"},
		{fmt.Errorf("failed: %w", domain.ErrRegenerateNeedsInput), http.StatusConflict, "document_regenerate_unavailable"},
		{fmt.Errorf("failed: %w", domain.ErrRentNoticeUnnumbered), http.StatusUnprocessableEntity, "rent_notice_unnumbered"},
		{fmt.Errorf("database down"), http.StatusInternalServerError, ""},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		sendRenderError(c, "Failed to generate document", tc.err)
		assert.Equal(t, tc.status, w.Code, tc.err.Error())
		if tc.code != "" {
			assert.Contains(t, w.Body.String(), tc.code)
		}
	}
}

type fakeRevisionLister struct{ revs []*domain.DocumentRevision }

func (f fakeRevisionLister) DocumentRevisions(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.DocumentRevision, error) {
	return f.revs, nil
}

func TestListDocumentRevisions_NewestFirstWithoutRenderInput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	docID := sharedDomain.NewID()
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+docID.String()+"/revisions", nil)
	c.Params = gin.Params{{Key: "id", Value: docID.String()}}
	c.Set("tenant_id", sharedDomain.NewID())

	h := &DocumentHandler{logger: &noopLogger{}, revisions: fakeRevisionLister{revs: []*domain.DocumentRevision{
		{Revision: 2, Status: domain.RevisionFailed, Reason: domain.RevisionRegenerate, FailureCode: "render_timeout",
			RenderInput: []byte(`{"data":{"secret":"x"}}`), CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Revision: 1, Status: domain.RevisionReady, Reason: domain.RevisionFirstIssue, PDFSHA256: "ab",
			CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}}}
	h.ListDocumentRevisions(c)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	body := w.Body.String()
	assert.Contains(t, body, `"failure_code":"render_timeout"`)
	assert.Less(t, strings.Index(body, `"revision":2`), strings.Index(body, `"revision":1`))
	assert.NotContains(t, body, "secret", "the render input stays server-side")
}
