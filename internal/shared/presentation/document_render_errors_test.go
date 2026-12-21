package presentation

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/documentrender"
)

func TestSendDocumentRenderUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		err        error
		answered   bool
		code       string
		retryAfter string
	}{
		{fmt.Errorf("doc AV-1: %w", documentrender.ErrRenderPending), true, "document_preparing", "3"},
		{fmt.Errorf("render: %w", documentrender.ErrRenderBusy), true, "document_renderer_busy", ""},
		{errors.New("database down"), false, "", ""},
		{nil, false, "", ""},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		if got := SendDocumentRenderUnavailable(c, tc.err); got != tc.answered {
			t.Fatalf("%v: answered %v, want %v", tc.err, got, tc.answered)
		}
		if !tc.answered {
			continue
		}
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%v: status %d, want 503", tc.err, w.Code)
		}
		if !strings.Contains(w.Body.String(), tc.code) {
			t.Errorf("%v: body %s lacks %s", tc.err, w.Body.String(), tc.code)
		}
		if w.Header().Get("Retry-After") != tc.retryAfter {
			t.Errorf("%v: Retry-After %q, want %q", tc.err, w.Header().Get("Retry-After"), tc.retryAfter)
		}
	}
}
