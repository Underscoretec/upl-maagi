// Package handlers — customizations_config_write_handler.go
//
// Generic registry-driven config write (config-endpoints consolidation, Phase 3)
// and its batch form (one transaction, one version).
//
// PATCH /config accepts either a single knob ({key, value, reason}) or a batch
// ({reason, items:[{key,value},...]}). This handler VALIDATES each value against
// its ConfigDef (type / enum / range, plus business validation for composite
// JSON knobs) and delegates the actual settings mutation to the repository
// (ApplyConfigKnobs) — which owns the key→field mapping so resolver-managed
// fields are only touched in the domain/repository layers (see
// internal/architecture/config_resolver_contract_test.go). The repo applies the
// whole batch in ONE versioned transaction, attributed with changed_by + reason.
//
// Typed sub-resources that are genuinely richer than {key,value} — the fee
// catalog (a collection), numbering (preview/confirm), payment gateways
// (secrets) — intentionally stay on their own endpoints (see
// docs/proposals/api-simplification/config-endpoints-consolidation.md §4).
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/scheduling"
)

// configMutationPort is the optional slice of the repo needed for the generic
// write: apply validated knob changes in one versioned tx. Type-asserted from
// h.repo (like settingsVersionPort) so existing mocks don't have to implement it.
type configMutationPort interface {
	ApplyConfigKnobs(ctx context.Context, tenantID domain.ID, label string, items []tenantDomain.ConfigKnobWrite) error
}

// configItem is one {key, value} pair in a batch write.
type configItem struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

// patchConfigRequest is the generic write body. Single form sets Key+Value;
// batch form sets Items (each {key,value}). Reason is shared and recorded on the
// (single) resulting version.
type patchConfigRequest struct {
	Key    string          `json:"key,omitempty"`
	Value  json.RawMessage `json:"value,omitempty"`
	Items  []configItem    `json:"items,omitempty"`
	Reason string          `json:"reason,omitempty"`
}

// PatchConfig handles PATCH /api/v1/config — the generic, registry-validated,
// versioned L2 write (single knob or batch). Self-scoped via JWT.
func (h *TenantSettingsHandler) PatchConfig(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	var req patchConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Invalid request payload", err)
		return
	}

	// Normalize single vs batch into one item list.
	items := req.Items
	if len(items) == 0 {
		if req.Key == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Provide either {key,value} or a non-empty items[]", nil)
			return
		}
		items = []configItem{{Key: req.Key, Value: req.Value}}
	}

	port, ok := h.repo.(configMutationPort)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Config write is not available", nil)
		return
	}

	// Validate every item up front (atomic: reject the whole batch on any error),
	// then hand the validated raw values to the repo. Duplicate keys are rejected
	// to avoid ambiguous last-writer-wins within one request.
	seen := make(map[string]bool, len(items))
	writes := make([]tenantDomain.ConfigKnobWrite, 0, len(items))
	keys := make([]string, 0, len(items))
	for _, it := range items {
		if it.Key == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "each item requires a key", nil)
			return
		}
		if seen[it.Key] {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_DUPLICATE_KEY", fmt.Sprintf("duplicate key %q in request", it.Key), nil)
			return
		}
		seen[it.Key] = true

		def, found := customizations.Def(it.Key)
		if !found {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_UNKNOWN_KEY", fmt.Sprintf("Unknown config key %q", it.Key), nil)
			return
		}
		// Composite knobs (fee catalog, payment methods, move-inspection template,
		// control-center close) are cataloged in the registry but managed by dedicated
		// typed endpoints with their own business validation — reject them here so the
		// generic write can't bypass that validation (CFG.3b).
		if def.Composite {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COMPOSITE_KEY", fmt.Sprintf("Config key %q is managed by its dedicated endpoint, not PATCH /config", it.Key), nil)
			return
		}
		if def.EffectiveMinRole() == customizations.RolePlatformAdmin {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "CONFIG_REQUIRES_PLATFORM_ADMIN", fmt.Sprintf("Config key %q requires platform-admin", it.Key), nil)
			return
		}
		// Scope gate (C2.5): a tenant may only set keys the override-scope model marks L2-overridable.
		// Closes the gap where the L2 write validated everything except scope (e.g. limits.users.max_count
		// is plan-derived / L0-only — gap #12).
		if err := customizations.AssertLayerAllowed(it.Key, customizations.LayerTenant, ""); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "CONFIG_LAYER_NOT_ALLOWED", err.Error(), nil)
			return
		}
		if err := customizations.ValidateJSON(it.Key, it.Value); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_VALUE", err.Error(), nil)
			return
		}
		// Business validation beyond the registry's structural checks: a
		// generation schedule (KnobJSON) must be internally consistent.
		if werr := validateKnobValue(def, it.Value); werr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, werr.code, werr.message, nil)
			return
		}

		writes = append(writes, tenantDomain.ConfigKnobWrite{Key: it.Key, Value: it.Value})
		keys = append(keys, it.Key)
	}

	// Enrich ctx so the versioning choke point attributes changed_by + reason.
	ctx := c.Request.Context()
	if uid := actingUserID(c); uid != nil {
		ctx = database.ContextWithUserID(ctx, uid.String())
	}
	if req.Reason != "" {
		ctx = database.ContextWithChangeReason(ctx, req.Reason)
	}

	if err := port.ApplyConfigKnobs(ctx, tenantID, configLabel(keys), writes); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to apply config", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Config updated", gin.H{"keys": keys})
}

// configWriteError carries an API error-code + message for value-validation
// failures the handler maps to a 400.
type configWriteError struct {
	code    string
	message string
}

// validateKnobValue runs value checks beyond customizations.ValidateJSON's
// structural ones. Does NOT touch any settings field (decodes into local value
// types only). Returns nil when valid.
func validateKnobValue(def customizations.ConfigDef, raw json.RawMessage) *configWriteError {
	switch def.Key {
	case "statements.renter.generation_schedule", "statements.owner.generation_schedule":
		var s scheduling.GenerationSchedule
		if err := json.Unmarshal(raw, &s); err != nil {
			return &configWriteError{code: "CONFIG_INVALID_VALUE", message: "value is not a valid generation schedule"}
		}
		if err := s.Valid(); err != nil {
			return &configWriteError{code: "CONFIG_INVALID_VALUE", message: err.Error()}
		}
	}
	return nil
}

// configLabel is the default version reason (used when the request carries no
// explicit reason): the single key, or a batch summary.
func configLabel(keys []string) string {
	if len(keys) == 1 {
		return keys[0]
	}
	return fmt.Sprintf("config batch (%d knobs)", len(keys))
}
