// Package handlers — config_country_write_handler.go
//
// Platform-admin L1 (country) write path (CFG.6-country) — the country analog of the L0 PATCH on
// config_layer_handlers.go. L1 config lives in config.country_profiles.config as top-level sub-trees
// (defaults / workflows / ui_schemas / tax) read per-composite, not a flat key map, so the write is
// section-grained: replace or clear one whole section for a country's own row. Every write appends a
// whole-row version snapshot (so history/rollback restore the complete profile state), exposed here as
// GET .../history and POST .../rollback.
//
//	PATCH /api/v1/admin/config/countries/:code    {"section":"tax","value":{...},"reason":"..."}  → set
//	                                              {"section":"tax"}  (value absent or null)         → clear
//	GET   /api/v1/admin/config/countries/:code/history
//	POST  /api/v1/admin/config/countries/:code/rollback   {"to_version":3,"reason":"..."}
//
// All SystemAdminOnly (the /admin/config group). nil writer → 501.
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PatchConfigCountry sets or clears one top-level L1 config section for a country's own profile row.
//
// Route: PATCH /api/v1/admin/config/countries/:code
func (h *CustomizationsHandler) PatchConfigCountry(c *gin.Context) {
	if h.countryWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country config write is not available", nil)
		return
	}
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}

	var req struct {
		Section string          `json:"section"`
		Value   json.RawMessage `json:"value,omitempty"`
		Reason  string          `json:"reason,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Invalid request payload", err)
		return
	}
	if !customizations.CountryEditableSection(req.Section) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_SECTION",
			"section must be one of "+strings.Join(customizations.CountryEditableSections(), ", "), nil)
		return
	}
	// A set value must be a JSON object (the sections are all objects); a clear is value absent / null.
	clearing := len(req.Value) == 0 || string(req.Value) == "null"
	if !clearing {
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(req.Value, &probe); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_VALUE", "value must be a JSON object", nil)
			return
		}
		// Regulatory L1 cutover: the retired /regulatory-profiles/:id/payment-profile endpoint validated
		// the L1 country payment-profile against the typed knob registry. Preserve that here — when the
		// defaults section carries a payment_profile, reject a bad country default at the door.
		if req.Section == "defaults" {
			if pp, ok := probe["payment_profile"]; ok && len(pp) > 0 && string(pp) != "null" {
				if vErr := customizations.ValidatePaymentProfileJSON(pp); vErr != nil {
					presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_PAYMENT_PROFILE", vErr.Error(), vErr)
					return
				}
			}
		}
	}

	newVersion, err := h.countryWriter.UpdateCountrySection(c.Request.Context(), code, req.Section, req.Value, actingUserID(c), changeReason(c, req.Reason))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_COUNTRY_NOT_FOUND", "no country-scoped profile row for "+code, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to write country config", err)
		return
	}
	msg := "Country config section set"
	if clearing {
		msg = "Country config section cleared"
	}
	presentation.SendSuccessResponse(c, http.StatusOK, msg, gin.H{
		"country": code, "section": req.Section, "cleared": clearing, "version": newVersion,
	})
}

// GetConfigCountryRaw returns a country's OWN profile row raw (config sub-trees + jurisdictional columns +
// current version) — the editable surface the control-plane country editor binds to (it edits each section's
// raw JSON and PATCHes it back). Distinct from GetConfigCountry, which returns the merged, per-composite
// layer VIEW for inspection.
//
// Route: GET /api/v1/admin/config/countries/:code/raw
func (h *CustomizationsHandler) GetConfigCountryRaw(c *gin.Context) {
	if h.countryWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country config read is not available", nil)
		return
	}
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}
	raw, err := h.countryWriter.GetCountryProfileRaw(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_COUNTRY_NOT_FOUND", "no country-scoped profile row for "+code, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read country config", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Country config (raw)", raw)
}

// GetConfigCountryHistory returns a country profile's whole-row version history, newest first.
//
// Route: GET /api/v1/admin/config/countries/:code/history
func (h *CustomizationsHandler) GetConfigCountryHistory(c *gin.Context) {
	if h.countryWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country config history is not available", nil)
		return
	}
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}
	versions, err := h.countryWriter.ListCountryConfigVersions(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_COUNTRY_NOT_FOUND", "no country-scoped profile row for "+code, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list country config history", err)
		return
	}
	// Coalesce nil → [] so the client never receives JSON null (repo convention).
	if versions == nil {
		versions = []customizations.CountryConfigVersion{}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Country config history", gin.H{
		"country": code, "count": len(versions), "versions": versions,
	})
}

// PostConfigCountryRollback restores a country profile to a prior version (overwrites the live row + appends
// a new 'rollback' version; never mutates history).
//
// Route: POST /api/v1/admin/config/countries/:code/rollback
func (h *CustomizationsHandler) PostConfigCountryRollback(c *gin.Context) {
	if h.countryWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country config rollback is not available", nil)
		return
	}
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}
	var req struct {
		ToVersion int    `json:"to_version"`
		Reason    string `json:"reason,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Invalid request payload", err)
		return
	}
	if req.ToVersion < 1 {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "to_version is required (>= 1)", nil)
		return
	}
	newVersion, err := h.countryWriter.RollbackCountryConfig(c.Request.Context(), code, req.ToVersion, actingUserID(c), changeReason(c, req.Reason))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_COUNTRY_NOT_FOUND", "no country-scoped profile row for "+code, nil)
		case errors.Is(err, customizations.ErrConfigVersionNotFound):
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_VERSION_NOT_FOUND", "target version not found", nil)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to roll back country config", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Country config rolled back", gin.H{
		"country": code, "to_version": req.ToVersion, "version": newVersion,
	})
}
