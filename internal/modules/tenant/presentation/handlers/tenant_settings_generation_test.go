package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/scheduling"
)

func dispatchGenerationPatch(t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	b, _ := json.Marshal(body)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/generation-schedules", bytes.NewReader(b))
	c.Request.Header.Set("Content-Type", "application/json")
	setupSettingsTestContext(c, tenantID)
	h.UpdateGenerationSchedules(c)
	return w
}

func TestUpdateGenerationSchedules_Happy_Renter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	repo.On("UpdateRenterGenerationSchedule", mock.Anything, tenantID, mock.MatchedBy(func(s *scheduling.GenerationSchedule) bool {
		return s != nil && s.Mode == scheduling.GenerationModeAbsolute && s.AbsoluteDay == 25
	})).Return(nil)
	// echo-back reads
	repo.On("GetRenterGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: 25}, nil)
	repo.On("GetOwnerGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: 28}, nil)

	w := dispatchGenerationPatch(t, h, tenantID, map[string]any{
		"renter_generation_schedule": map[string]any{"mode": "absolute", "absolute_day": 25},
	})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	repo.AssertExpectations(t)
}

func TestUpdateGenerationSchedules_Happy_RelativeOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	repo.On("UpdateOwnerGenerationSchedule", mock.Anything, tenantID, mock.MatchedBy(func(s *scheduling.GenerationSchedule) bool {
		return s != nil && s.Mode == scheduling.GenerationModeRelative && s.LeadDays == 10
	})).Return(nil)
	repo.On("GetRenterGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: 25}, nil)
	repo.On("GetOwnerGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeRelative, LeadDays: 10}, nil)

	w := dispatchGenerationPatch(t, h, tenantID, map[string]any{
		"owner_generation_schedule": map[string]any{"mode": "relative", "lead_days": 10},
	})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	repo.AssertExpectations(t)
}

func TestUpdateGenerationSchedules_InvalidDay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	w := dispatchGenerationPatch(t, h, tenantID, map[string]any{
		"owner_generation_schedule": map[string]any{"mode": "absolute", "absolute_day": 40},
	})
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Equal(t, "TENANT_INVALID_GENERATION_SCHEDULE", decodeErrorCode(t, w.Body.Bytes()))
	// No update should have been attempted.
	repo.AssertNotCalled(t, "UpdateOwnerGenerationSchedule", mock.Anything, mock.Anything, mock.Anything)
}

func TestUpdateGenerationSchedules_Empty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	w := dispatchGenerationPatch(t, h, tenantID, map[string]any{})
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Equal(t, "TENANT_GENERATION_SCHEDULE_EMPTY", decodeErrorCode(t, w.Body.Bytes()))
}

func TestGetGenerationSchedules(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	repo.On("GetRenterGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: 25}, nil)
	repo.On("GetOwnerGenerationSchedule", mock.Anything, tenantID).Return(scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: 28}, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current/generation-schedules", nil)
	setupSettingsTestContext(c, tenantID)
	h.GetGenerationSchedules(c)

	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "renter_generation_schedule")
	assert.Contains(t, w.Body.String(), "absolute")
	repo.AssertExpectations(t)
}
