package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type seen struct {
	reason, user, body string
	called             bool
}

func reasonRouter(t *testing.T, s *seen, userID *domain.ID) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != nil {
			c.Set("user_id", *userID)
		}
	})
	r.Use(RequireChangeReason())
	h := func(c *gin.Context) {
		s.called = true
		b, _ := io.ReadAll(c.Request.Body)
		s.body = string(b)
		s.reason = database.ChangeReasonFromContext(c.Request.Context())
		s.user = database.UserIDFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	}
	r.PATCH("/cfg", h)
	r.GET("/cfg", h)
	return r
}

func do(r *gin.Engine, method, body string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/cfg", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequireChangeReason_MissingReason_Rejected(t *testing.T) {
	for _, body := range []string{`{"key":"x","value":1}`, `{"reason":"   "}`, ``, `not json`} {
		s := &seen{}
		w := do(reasonRouter(t, s, nil), http.MethodPatch, body, nil)
		require.Equal(t, http.StatusBadRequest, w.Code, "body %q", body)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, ErrCodeChangeReasonRequired, resp["code"])
		assert.False(t, s.called, "handler must not run")
	}
}

func TestRequireChangeReason_BodyReason_AttributedAndBodyPreserved(t *testing.T) {
	uid := domain.NewID()
	s := &seen{}
	body := `{"key":"billing.x","value":2,"reason":"  Agency decided 2 months  "}`
	w := do(reasonRouter(t, s, &uid), http.MethodPatch, body, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Agency decided 2 months", s.reason)
	assert.Equal(t, uid.String(), s.user)
	assert.Equal(t, body, s.body, "the handler still binds the full body")
}

func TestRequireChangeReason_HeaderReason(t *testing.T) {
	s := &seen{}
	w := do(reasonRouter(t, s, nil), http.MethodPatch, `{"fees":[]}`, map[string]string{ChangeReasonHeader: "Reset to country defaults"})
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Reset to country defaults", s.reason)
}

func TestRequireChangeReason_ReadsPassThrough(t *testing.T) {
	s := &seen{}
	w := do(reasonRouter(t, s, nil), http.MethodGet, ``, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.True(t, s.called)
}
