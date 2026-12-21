package presentation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/numbering"
)

func TestSendNumberingTokenError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	wrapped := fmt.Errorf("lease numbering: invalid scheme: %w",
		&numbering.TokenNotAvailableError{Token: "RENTER_CODE", DocumentType: numbering.DocumentTypeEngagement})
	require.True(t, SendNumberingTokenError(c, wrapped))
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var body struct {
		Code    string            `json:"code"`
		Details map[string]string `json:"details"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "NUMBERING_TOKEN_NOT_AVAILABLE", body.Code)
	assert.Equal(t, "RENTER_CODE", body.Details["token"])
	assert.Equal(t, "engagement", body.Details["document_type"])

	// Other errors are left to the caller.
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	assert.False(t, SendNumberingTokenError(c2, errors.New("boom")))
	assert.Equal(t, 200, w2.Code)
	assert.Empty(t, w2.Body.String())
}
