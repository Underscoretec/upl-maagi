package presentation

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/numbering"
)

// SendNumberingTokenError writes the coded 400 (NUMBERING_TOKEN_NOT_AVAILABLE)
// when err reports a template token its document type does not provide, and
// returns true; otherwise it writes nothing and returns false. The frontend
// translates the code; details carry only the offending token and document type.
func SendNumberingTokenError(c *gin.Context, err error) bool {
	var tErr *numbering.TokenNotAvailableError
	if !errors.As(err, &tErr) {
		return false
	}
	SendErrorResponseWithDetails(c, http.StatusBadRequest, tErr.Code(),
		"Template uses a token that is not available for this document type",
		map[string]string{"token": tErr.Token, "document_type": string(tErr.DocumentType)})
	return true
}
