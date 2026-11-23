// Package handlers — customizations_entity_write_handler.go
//
// The L3 (entity) config write: PATCH /api/v1/config?entity_type=&entity_id= (config consolidation C2.7).
// Mirrors the L2 PatchConfig (registry-validated, business-validated, scope-gated) but targets the
// centralized entity-config store via the EntityConfigWriter, keyed by (tenant, entity_type, entity_id).
// Routed by the /config PATCH dispatcher when entity params are present (see config_routes.go).
package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type entityConfigItem struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"` // raw JSON; nil/`null` clears the override
}

type patchEntityConfigRequest struct {
	Key    string             `json:"key"`
	Value  json.RawMessage    `json:"value"`
	Items  []entityConfigItem `json:"items"`
	Reason string             `json:"reason"`
}

// PatchEntityConfig handles PATCH /api/v1/config?entity_type=&entity_id= — the scope-gated, versioned L3
// write. Self-scoped: the entity must belong to the caller's tenant (ownership check).
func (h *CustomizationsHandler) PatchEntityConfig(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required", nil)
		return
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "AUTH_INVALID_TENANT", "Invalid tenant context", nil)
		return
	}

	entityType := c.Query("entity_type")
	entityIDRaw := c.Query("entity_id")
	if entityType == "" || entityIDRaw == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_PARAMS", "entity_type and entity_id are required", nil)
		return
	}
	if !customizations.KnownEntityKind(entityType) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_KIND", "unknown entity_type "+entityType, nil)
		return
	}
	entityID, err := domain.ParseID(entityIDRaw)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_ID", "entity_id is not a valid id", err)
		return
	}
	if h.entityWriter == nil || h.ownership == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Entity-scoped config write is not available", nil)
		return
	}

	ctx := c.Request.Context()
	existsEntity, known, err := h.ownership.Exists(ctx, entityType, tenantID, entityID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CONFIG_ENTITY_READ_FAILED", "Failed to authorize entity", err)
		return
	}
	if !known {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "entity_type "+entityType+" is not yet supported", nil)
		return
	}
	if !existsEntity {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_ENTITY_NOT_FOUND", "no "+entityType+" "+entityIDRaw+" in this tenant", nil)
		return
	}

	var req patchEntityConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Invalid request payload", err)
		return
	}
	items := req.Items
	if len(items) == 0 {
		if req.Key == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Provide either {key,value} or a non-empty items[]", nil)
			return
		}
		items = []entityConfigItem{{Key: req.Key, Value: req.Value}}
	}

	// Validate every item up front (atomic); then hand the validated writes to the store.
	seen := make(map[string]bool, len(items))
	writes := make([]customizations.ConfigKnobWrite, 0, len(items))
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
		if def.EffectiveMinRole() == customizations.RolePlatformAdmin {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "CONFIG_REQUIRES_PLATFORM_ADMIN", fmt.Sprintf("Config key %q requires platform-admin", it.Key), nil)
			return
		}
		// Scope gate — the key must be overridable at the entity layer for THIS entity kind (C2.5).
		if err := customizations.AssertLayerAllowed(it.Key, customizations.LayerEntity, entityType); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "CONFIG_LAYER_NOT_ALLOWED", err.Error(), nil)
			return
		}
		// A null value clears the override (inherit); any other value is registry-validated.
		if !isJSONNullBytes(it.Value) {
			if err := customizations.ValidateJSON(it.Key, it.Value); err != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_VALUE", err.Error(), nil)
				return
			}
			if werr := validateKnobValue(def, it.Value); werr != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, werr.code, werr.message, nil)
				return
			}
		}
		writes = append(writes, customizations.ConfigKnobWrite{Key: it.Key, Value: it.Value})
	}

	var actor *domain.ID
	if uid, ok := extractOptionalUserID(c); ok {
		actor = &uid
	}
	ref := customizations.EntityRef{TenantID: tenantID, Type: entityType, ID: entityID}
	if err := h.entityWriter.ApplyEntityOverrides(ctx, ref, actor, req.Reason, writes); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CONFIG_ENTITY_WRITE_FAILED", "Failed to apply entity config", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Entity configuration updated", gin.H{
		"entity_type": entityType, "entity_id": entityIDRaw, "applied": len(writes),
	})
}

// isJSONNullBytes reports whether the raw value is empty or JSON null (→ clear the override).
func isJSONNullBytes(v []byte) bool {
	s := string(v)
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	return s == "" || s == "null"
}

// extractOptionalUserID reads the actor user id from context (best-effort).
func extractOptionalUserID(c *gin.Context) (domain.ID, bool) {
	v, ok := c.Get("user_id")
	if !ok {
		return domain.ID{}, false
	}
	switch id := v.(type) {
	case domain.ID:
		return id, true
	case string:
		parsed, err := domain.ParseID(id)
		if err != nil {
			return domain.ID{}, false
		}
		return parsed, true
	}
	return domain.ID{}, false
}
