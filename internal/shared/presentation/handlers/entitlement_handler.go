package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/presentation"
)

// countQuotaKeys are the per-plan count quotas surfaced by the usage endpoint
// (storage is reported separately). Keys match config.plan_quotas.
var countQuotaKeys = []string{"users", "properties", "owners", "renters", "vendors", "custom_roles"}

// EntitlementHandler serves the current tenant's subscription-plan entitlements
// (storage usage + plan caps) for the UI. Live counts against the count quotas
// land with the per-resource gates (S3b.3); until then only the caps are exposed.
type EntitlementHandler struct {
	svc *services.EntitlementService
}

// NewEntitlementHandler creates a new EntitlementHandler.
func NewEntitlementHandler(svc *services.EntitlementService) *EntitlementHandler {
	return &EntitlementHandler{svc: svc}
}

type quotaLimitDTO struct {
	Limit     *int64 `json:"limit"`     // null = unlimited
	Unlimited bool   `json:"unlimited"`
}

type storageUsageDTO struct {
	UsedBytes   int64   `json:"used_bytes"`
	LimitBytes  *int64  `json:"limit_bytes"` // null = unlimited
	Unlimited   bool    `json:"unlimited"`
	PercentUsed float64 `json:"percent_used"` // 0 when unlimited
}

// GetUsage handles GET /api/v1/entitlements/usage — the current tenant's storage
// usage and the plan's count-quota caps.
func (h *EntitlementHandler) GetUsage(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized,
			"entitlement.tenant_context_missing", "Tenant context is required.", nil)
		return
	}
	ctx := c.Request.Context()

	used, limit, err := h.svc.StorageUsage(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
			"entitlement.usage_failed", "Could not read storage usage.", err)
		return
	}
	storage := storageUsageDTO{UsedBytes: used, LimitBytes: limit, Unlimited: limit == nil}
	if limit != nil && *limit > 0 {
		storage.PercentUsed = float64(used) / float64(*limit) * 100
	}

	quotas := make(map[string]quotaLimitDTO, len(countQuotaKeys))
	for _, key := range countQuotaKeys {
		lim, qErr := h.svc.QuotaLimit(ctx, tenantID, key)
		if qErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
				"entitlement.usage_failed", "Could not read plan quotas.", qErr)
			return
		}
		quotas[key] = quotaLimitDTO{Limit: lim, Unlimited: lim == nil}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Entitlement usage", gin.H{
		"storage": storage,
		"quotas":  quotas,
	})
}
