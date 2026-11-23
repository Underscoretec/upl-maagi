package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// payment_provider_credential_handler.go — tenant-facing management of mobile-money
// gateway credentials (BYO keys). Mounted at /api/v1/tenants/current/payment-gateways.
// Write endpoints require payment_gateways:manage (agency_owner + agency_admin);
// reads require payment_gateways:read (+ finance_manager). Secrets are never returned
// in plaintext — reads mask them.

// PaymentProviderCredentialHandler serves the credential-management endpoints.
type PaymentProviderCredentialHandler struct {
	service    *services.PaymentProviderCredentialService
	tenantRepo tenantDomain.TenantRepository
}

// NewPaymentProviderCredentialHandler builds the handler. tenantRepo resolves the
// tenant's country for the platform "supported gateways" check (nil-safe).
func NewPaymentProviderCredentialHandler(
	service *services.PaymentProviderCredentialService,
	tenantRepo tenantDomain.TenantRepository,
) *PaymentProviderCredentialHandler {
	return &PaymentProviderCredentialHandler{service: service, tenantRepo: tenantRepo}
}

type saveProviderCredentialRequest struct {
	Environment   string `json:"environment"`
	MerchantID    string `json:"merchant_id"`
	BaseURL       string `json:"base_url"`
	APIKey        string `json:"api_key"`
	SecretKey     string `json:"secret_key"`
	WebhookSecret string `json:"webhook_secret"`
	// Provider-specific fields declared in the provider's field catalog (see
	// GET /available). settings replaces the stored settings when present;
	// an empty extra secret keeps the stored value; clear_extra_secrets removes.
	Settings          map[string]string `json:"settings,omitempty"`
	ExtraSecrets      map[string]string `json:"extra_secrets,omitempty"`
	ClearExtraSecrets []string          `json:"clear_extra_secrets,omitempty"`
	Enabled           bool              `json:"enabled"`
}

type patchProviderCredentialRequest struct {
	Action      string `json:"action"`      // "enable" | "disable" | "test_connection"
	Environment string `json:"environment"` // defaults to sandbox
}

type providerCredentialResponse struct {
	ID                  string            `json:"id"`
	Provider            string            `json:"provider"`
	Environment         string            `json:"environment"`
	MerchantID          string            `json:"merchant_id"`
	BaseURL             string            `json:"base_url"`
	APIKeyMasked        string            `json:"api_key_masked"`
	SecretMasked        string            `json:"secret_masked"`
	WebhookSecretMasked string            `json:"webhook_secret_masked"`
	Settings            map[string]string `json:"settings"`
	ExtraSecretsMasked  map[string]string `json:"extra_secrets_masked"`
	Enabled             bool              `json:"enabled"`
	RotatedAt           *time.Time        `json:"rotated_at,omitempty"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

// ListAvailableGateways returns the gateways the platform supports for the tenant's
// country — what the tenant may configure. GET /available.
func (h *PaymentProviderCredentialHandler) ListAvailableGateways(c *gin.Context) {
	tenantID, _, ok := credentialContext(c)
	if !ok {
		return
	}
	country := h.tenantCountry(c, tenantID)
	providers := h.service.SupportedGateways(country)
	out := make([]string, 0, len(providers))
	fields := make(map[string][]domain.ProviderField, len(providers))
	for _, p := range providers {
		out = append(out, string(p))
		fields[string(p)] = domain.ProviderFields(p)
		if fields[string(p)] == nil {
			fields[string(p)] = []domain.ProviderField{}
		}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Supported payment gateways", gin.H{
		"country":   country,
		"providers": out,
		// Provider-specific fields beyond the five fixed ones, per provider; the
		// client localizes labels from each field key.
		"fields": fields,
	})
}

// ListEnabledGateways returns ONLY the provider names the tenant has actually
// enabled (intersected with the platform's supported gateways for the tenant's
// country) — no secrets, no ids, no credential rows. This is a renter-facing
// projection of the same data ListProviderCredentials exposes to agency admins,
// which is why it sits behind payments:read (renters hold that grant) rather
// than payment_gateways:read (agency owner/admin/finance-manager only): a
// renter choosing a payment method at checkout needs "which buttons to show",
// never the credential-management view.
// GET /tenants/current/payment-gateways/enabled
func (h *PaymentProviderCredentialHandler) ListEnabledGateways(c *gin.Context) {
	tenantID, _, ok := credentialContext(c)
	if !ok {
		return
	}
	country := h.tenantCountry(c, tenantID)
	providers, err := h.service.EnabledProviders(c.Request.Context(), tenantID, country)
	if err != nil {
		sendCredentialError(c, err)
		return
	}
	out := make([]string, 0, len(providers))
	for _, p := range providers {
		out = append(out, string(p))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Enabled payment gateways", gin.H{
		"providers": out,
	})
}

// SaveProviderCredential upserts credentials for a provider (PUT /:provider). Empty
// secret fields on an update are preserved.
func (h *PaymentProviderCredentialHandler) SaveProviderCredential(c *gin.Context) {
	tenantID, userID, ok := credentialContext(c)
	if !ok {
		return
	}
	provider := c.Param("provider")
	if !domain.IsValidPaymentProvider(provider) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Unknown payment gateway", nil)
		return
	}
	var req saveProviderCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	cred, err := h.service.Upsert(c.Request.Context(), tenantID, userID, h.tenantCountry(c, tenantID),
		services.UpsertProviderCredentialInput{
			Provider:          domain.PaymentProvider(provider),
			Environment:       domain.ProviderEnvironment(req.Environment),
			MerchantID:        req.MerchantID,
			BaseURL:           req.BaseURL,
			APIKey:            req.APIKey,
			SecretKey:         req.SecretKey,
			WebhookSecret:     req.WebhookSecret,
			Settings:          req.Settings,
			ExtraSecrets:      req.ExtraSecrets,
			ClearExtraSecrets: req.ClearExtraSecrets,
			Enabled:           req.Enabled,
		})
	if err != nil {
		sendCredentialError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment gateway credential saved", toCredentialResponse(cred))
}

// ListProviderCredentials returns the tenant's configured gateways with secrets masked.
func (h *PaymentProviderCredentialHandler) ListProviderCredentials(c *gin.Context) {
	tenantID, _, ok := credentialContext(c)
	if !ok {
		return
	}
	creds, err := h.service.List(c.Request.Context(), tenantID)
	if err != nil {
		sendCredentialError(c, err)
		return
	}
	out := make([]providerCredentialResponse, 0, len(creds))
	for _, cred := range creds {
		out = append(out, toCredentialResponse(cred))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment gateway credentials", out)
}

// PatchProviderCredential enables/disables a provider's credential (PATCH /:provider).
func (h *PaymentProviderCredentialHandler) PatchProviderCredential(c *gin.Context) {
	tenantID, userID, ok := credentialContext(c)
	if !ok {
		return
	}
	provider := c.Param("provider")
	if !domain.IsValidPaymentProvider(provider) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Unknown payment gateway", nil)
		return
	}
	var req patchProviderCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	var enabled bool
	switch req.Action {
	case "enable":
		enabled = true
	case "disable":
		enabled = false
	case "test_connection":
		// Read-only: proves the stored credential against the provider, step by
		// step; never changes the credential.
		result, err := h.service.TestConnection(c.Request.Context(), tenantID,
			domain.PaymentProvider(provider), domain.ProviderEnvironment(req.Environment))
		if err != nil {
			sendCredentialError(c, err)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Payment gateway connection tested", result)
		return
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "action must be 'enable', 'disable' or 'test_connection'", nil)
		return
	}

	cred, err := h.service.SetEnabled(c.Request.Context(), tenantID, userID,
		domain.PaymentProvider(provider), domain.ProviderEnvironment(req.Environment), enabled)
	if err != nil {
		sendCredentialError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment gateway credential updated", toCredentialResponse(cred))
}

// tenantCountry resolves the tenant's ISO country code for the supported-
// gateways check. Returns "" (→ all providers) when unavailable.
func (h *PaymentProviderCredentialHandler) tenantCountry(c *gin.Context, tenantID sharedDomain.ID) string {
	if h.tenantRepo == nil {
		return ""
	}
	// The tenant's ISO 3166-1 alpha-2 country (tenant.organizations.country), e.g.
	// "CI" — not the regional regulatory profile — so per-country gateway support
	// (PI-SPI is UEMOA-only) keys on the actual country.
	country, err := h.tenantRepo.GetCountry(c.Request.Context(), tenantID)
	if err != nil {
		return ""
	}
	return country
}

// credentialContext extracts + parses tenant/user from the gin context.
func credentialContext(c *gin.Context) (tenantID, userID sharedDomain.ID, ok bool) {
	tv, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	uv, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	t, err := parseContextID(tv, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant_id", err)
		return
	}
	u, err := parseContextID(uv, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user_id", err)
		return
	}
	return t, u, true
}

func sendCredentialError(c *gin.Context, err error) {
	if de, ok := err.(*sharedDomain.DomainError); ok {
		status := http.StatusBadRequest
		if de.Type == "provider_not_configured" {
			status = http.StatusNotFound
		}
		// The domain error type is the code the client localizes
		// (paymentGateways.errors.<code>).
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, err)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process credential", err)
}

func toCredentialResponse(cred *domain.PaymentProviderCredential) providerCredentialResponse {
	return providerCredentialResponse{
		ID:                  cred.ID.String(),
		Provider:            string(cred.Provider),
		Environment:         string(cred.Environment),
		MerchantID:          cred.MerchantID,
		BaseURL:             cred.BaseURL,
		APIKeyMasked:        maskSecret(cred.APIKey),
		SecretMasked:        maskSecret(cred.SecretKey),
		WebhookSecretMasked: maskSecret(cred.WebhookSecret),
		Settings:            settingsOrEmpty(cred.Settings),
		ExtraSecretsMasked:  maskSecrets(cred.ExtraSecrets),
		Enabled:             cred.Enabled,
		RotatedAt:           cred.RotatedAt,
		UpdatedAt:           cred.UpdatedAt,
	}
}

// maskSecret never reveals a stored secret: empty stays empty; otherwise a fixed
// bullet mask plus the last 4 characters (only when long enough to be non-revealing).
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "••••"
	}
	return "••••" + s[len(s)-4:]
}

// maskSecrets masks every value of a provider's extra secrets; never returns plaintext.
func maskSecrets(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = maskSecret(v)
	}
	return out
}

// settingsOrEmpty returns a non-nil map so the JSON is {} rather than null.
func settingsOrEmpty(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}
