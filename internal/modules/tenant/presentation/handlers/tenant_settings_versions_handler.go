// Package handlers — tenant_settings_versions_handler.go
//
// Config schema & versioning Phase 2 (tenant layer, L2): history + rollback for
// a tenant's settings. The tenant-isolated analog of the country-pack
// history/rollback on RegulatoryProfileHandler. Self-scoped — the tenant is the
// JWT, never a parameter.
//
// Every settings write already appends an immutable version at the repo choke
// point (SqlcTenantRepository.mutateSettings → appendSettingsVersion); these
// endpoints expose that history and the one-click rollback over it.
package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// settingsVersionPort is the optional slice of the repo needed for tenant-settings
// versioning. Type-asserted from h.repo at call time (like PaymentMethodCatalogPort)
// so existing TenantSettingsRepository mocks don't have to implement it.
type settingsVersionPort interface {
	ListSettingsVersions(ctx context.Context, tenantID domain.ID) ([]tenantDomain.TenantSettingsVersion, error)
	RollbackSettings(ctx context.Context, tenantID domain.ID, toVersion int, changedBy *domain.ID, reason string) error
}

func (h *TenantSettingsHandler) settingsVersions() (settingsVersionPort, bool) {
	vp, ok := h.repo.(settingsVersionPort)
	return vp, ok
}

// GetSettingsHistory handles GET /api/v1/tenants/current/settings/history — the
// append-only version history (version/kind/reason/changed_by/when) for the
// calling tenant's settings. Self-scoped via JWT.
func (h *TenantSettingsHandler) GetSettingsHistory(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}
	vp, ok := h.settingsVersions()
	if !ok {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Settings versioning is not available", nil)
		return
	}
	versions, err := vp.ListSettingsVersions(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve settings history", err)
		return
	}
	// Coalesce nil → [] so the client never receives JSON null (repo convention).
	if versions == nil {
		versions = []tenantDomain.TenantSettingsVersion{}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Settings history retrieved successfully", versions)
}

// rollbackSettingsRequest is the body for a settings rollback.
type rollbackSettingsRequest struct {
	ToVersion int    `json:"to_version"`
	Reason    string `json:"reason,omitempty"`
}

// RollbackSettings handles POST /api/v1/tenants/current/settings/rollback —
// restores a prior settings version (overwrites current settings with the target
// snapshot AND appends a new 'rollback' version; never mutates history).
// Self-scoped via JWT; changed_by is the authenticated user.
func (h *TenantSettingsHandler) RollbackSettings(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}
	var req rollbackSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if req.ToVersion < 1 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "to_version is required (>= 1)", nil)
		return
	}
	vp, ok := h.settingsVersions()
	if !ok {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Settings versioning is not available", nil)
		return
	}

	var by *domain.ID
	if uid, uErr := presentation.GetUserID(c.Request.Context()); uErr == nil {
		b := domain.IDFromUUID(uid)
		by = &b
	}

	if err := vp.RollbackSettings(c.Request.Context(), tenantID, req.ToVersion, by, req.Reason); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Target settings version not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to roll back settings", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Settings rolled back successfully", gin.H{"to_version": req.ToVersion})
}
