package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/maintenance/application/services"
)

func TestSendRenterMaintenanceError_StatusAndCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{services.ErrNotYourUnit, http.StatusForbidden, CodeMaintenanceNotYourUnit},
		{services.ErrUnitRequired, http.StatusBadRequest, CodeMaintenanceUnitRequired},
		{services.ErrMaintenanceRequestNotFound, http.StatusNotFound, CodeMaintenanceRequestNotFound},
		{fmt.Errorf("wrap: %w", services.ErrInvalidMaintenanceRequestTransition), http.StatusConflict, CodeMaintenanceNotCancellable},
		{services.ErrRatingNotAllowed, http.StatusConflict, CodeMaintenanceRatingNotAllowed},
		{services.ErrRenterNotLinked, http.StatusNotFound, CodeMaintenanceRenterNotLinked},
		{fmt.Errorf("boom"), http.StatusInternalServerError, codeMaintenanceInternal},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		sendRenterMaintenanceError(c, tc.err)
		assert.Equal(t, tc.status, w.Code, tc.err.Error())
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		assert.Equal(t, tc.code, body["code"], tc.err.Error())
	}
}

func TestPatchMyMaintenance_UnknownAction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/x", nil)
	c.Request.Body = http.NoBody
	// no auth context -> 401 before anything else (identity only from auth context)
	NewRenterMaintenanceHandler(nil, nil).PatchMyMaintenanceRequest(c)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
