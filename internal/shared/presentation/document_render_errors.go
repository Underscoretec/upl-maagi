package presentation

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/documentrender"
)

// SendDocumentRenderUnavailable answers a PDF that can't be served yet: 503
// document_preparing (with Retry-After) while its job prepares it, 503
// document_renderer_busy when the renderer had no free slot. Reports whether it
// answered; other errors are left to the caller.
func SendDocumentRenderUnavailable(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, documentrender.ErrRenderPending):
		c.Header("Retry-After", "3")
		SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "document_preparing", "The PDF is being prepared", err)
	case errors.Is(err, documentrender.ErrRenderBusy):
		SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "document_renderer_busy", "The PDF service is busy, try again in a moment", err)
	default:
		return false
	}
	return true
}
