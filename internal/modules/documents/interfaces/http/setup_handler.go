package http

import (
	"io"
	"net/http"
	"strings"

	"maagi/internal/modules/documents/application/commands"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// SetupHandler handles the simplified template setup endpoint
type SetupHandler struct {
	setupHandler *commands.SetupTemplateHandler
	logger       sharedDomain.Logger
}

// NewSetupHandler creates a new setup handler
func NewSetupHandler(handler *commands.SetupTemplateHandler, logger sharedDomain.Logger) *SetupHandler {
	return &SetupHandler{
		setupHandler: handler,
		logger:       logger,
	}
}

// SetupTemplateResponse represents the HTTP response for template setup
type SetupTemplateResponse struct {
	TemplateID    string `json:"template_id"`
	VersionID     string `json:"version_id"`
	VersionNumber int    `json:"version_number"`
}

// SetupTemplate handles POST /api/v1/documents/setup
// This endpoint accepts multipart/form-data with:
// - template (file, required): HTML template file
// - document_type (string, required): Type of document (invoice, lease, etc.)
// - name (string, required): Template name
// - description (string, optional): Template description
// - category (string, optional): Template category
// - supported_languages (string, optional): Comma-separated list (e.g., "en,fr")
// - branding (string, optional): JSON branding settings
// - set_default (string, optional): "true" or "false"
func (h *SetupHandler) SetupTemplate(c *gin.Context) {
	// Extract tenant ID from context (set by auth middleware)
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract user ID from context
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Parse multipart form (32MB max)
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to parse form data", err)
		return
	}

	// Read template file (required)
	templateFile, header, err := c.Request.FormFile("template")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Template file is required", err)
		return
	}
	defer templateFile.Close()

	// Read template content
	templateContent, err := io.ReadAll(templateFile)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to read template file", err)
		return
	}

	// Extract form fields
	documentType := c.Request.FormValue("document_type")
	name := c.Request.FormValue("name")
	description := c.Request.FormValue("description")
	category := c.Request.FormValue("category")
	supportedLanguagesStr := c.Request.FormValue("supported_languages")
	brandingJSON := c.Request.FormValue("branding")
	setDefaultStr := c.Request.FormValue("set_default")

	// Validate required fields
	if documentType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "document_type is required", nil)
		return
	}

	if name == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "name is required", nil)
		return
	}

	// Parse supported languages (comma-separated)
	var supportedLanguages []string
	if supportedLanguagesStr != "" {
		langs := strings.Split(supportedLanguagesStr, ",")
		for _, lang := range langs {
			trimmed := strings.TrimSpace(lang)
			if trimmed != "" {
				supportedLanguages = append(supportedLanguages, trimmed)
			}
		}
	}

	// Default to both languages if not specified
	if len(supportedLanguages) == 0 {
		supportedLanguages = []string{"en", "fr"}
	}

	// Parse set_default flag
	setDefault := false
	if setDefaultStr == "true" {
		setDefault = true
	}

	// Extract CSS content if provided separately (optional)
	// Note: For now, we assume CSS is embedded in the HTML template
	// or provided via a separate "css" form field
	cssContent := c.Request.FormValue("css")

	// Build command
	cmd := commands.SetupTemplateCommand{
		TenantID:           tenantID,
		DocumentType:       documentType,
		Name:               name,
		Description:        description,
		Category:           category,
		HTMLTemplate:       string(templateContent),
		CSSContent:         cssContent,
		SupportedLanguages: supportedLanguages,
		BrandingJSON:       brandingJSON,
		SetDefault:         setDefault,
		CreatedBy:          userID,
	}

	// Execute command
	result, err := h.setupHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		h.logger.Error("Failed to setup template",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "document_type", Value: documentType},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to setup template", err)
		return
	}

	// Build response
	response := SetupTemplateResponse{
		TemplateID:    result.TemplateID.String(),
		VersionID:     result.VersionID.String(),
		VersionNumber: result.VersionNumber,
	}

	h.logger.Info("Template setup complete",
		sharedDomain.Field{Key: "template_id", Value: result.TemplateID.String()},
		sharedDomain.Field{Key: "version_id", Value: result.VersionID.String()},
		sharedDomain.Field{Key: "filename", Value: header.Filename},
	)

	presentation.SendSuccessResponse(c, http.StatusCreated, "Template setup complete", response)
}
