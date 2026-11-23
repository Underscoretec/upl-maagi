package http

import (
	"net/http"
	"regexp"
	"strings"

	"maagi/internal/modules/documents/application/commands"
	"maagi/internal/modules/documents/application/queries"
	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	sharedDomain "maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// TemplateHandler handles HTTP requests for templates
type TemplateHandler struct {
	createTemplateHandler        *commands.CreateTemplateHandler
	updateTemplateHandler        *commands.UpdateTemplateHandler
	publishTemplateHandler       *commands.PublishTemplateHandler
	createTemplateVersionHandler *commands.CreateTemplateVersionHandler
	setDefaultTemplateHandler    *commands.SetDefaultTemplateHandler
	cloneTemplateHandler         *commands.CloneTemplateHandler
	deleteTemplateHandler        *commands.DeleteTemplateHandler
	rollbackTemplateHandler      *commands.RollbackTemplateHandler
	setActiveVersionHandler      *commands.SetActiveVersionHandler
	getTemplateHandler           *queries.GetTemplateQueryHandler
	listTemplatesHandler         *queries.ListTemplatesQueryHandler
	getTemplateVersionHandler    *queries.GetTemplateVersionQueryHandler
	listTemplateVersionsHandler  *queries.ListTemplateVersionsQueryHandler
	previewTemplateHandler       *queries.PreviewTemplateQueryHandler
	getDefaultTemplateHandler    *queries.GetDefaultTemplateQueryHandler
	logger                       sharedDomain.Logger
}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler(
	createTemplateHandler *commands.CreateTemplateHandler,
	updateTemplateHandler *commands.UpdateTemplateHandler,
	publishTemplateHandler *commands.PublishTemplateHandler,
	createTemplateVersionHandler *commands.CreateTemplateVersionHandler,
	setDefaultTemplateHandler *commands.SetDefaultTemplateHandler,
	cloneTemplateHandler *commands.CloneTemplateHandler,
	deleteTemplateHandler *commands.DeleteTemplateHandler,
	getTemplateHandler *queries.GetTemplateQueryHandler,
	listTemplatesHandler *queries.ListTemplatesQueryHandler,
	getTemplateVersionHandler *queries.GetTemplateVersionQueryHandler,
	listTemplateVersionsHandler *queries.ListTemplateVersionsQueryHandler,
	previewTemplateHandler *queries.PreviewTemplateQueryHandler,
	getDefaultTemplateHandler *queries.GetDefaultTemplateQueryHandler,
	logger sharedDomain.Logger,
) *TemplateHandler {
	return &TemplateHandler{
		createTemplateHandler:        createTemplateHandler,
		updateTemplateHandler:        updateTemplateHandler,
		publishTemplateHandler:       publishTemplateHandler,
		createTemplateVersionHandler: createTemplateVersionHandler,
		setDefaultTemplateHandler:    setDefaultTemplateHandler,
		cloneTemplateHandler:         cloneTemplateHandler,
		deleteTemplateHandler:        deleteTemplateHandler,
		rollbackTemplateHandler:      nil, // Set via SetRollbackHandler to avoid breaking changes
		getTemplateHandler:           getTemplateHandler,
		listTemplatesHandler:         listTemplatesHandler,
		getTemplateVersionHandler:    getTemplateVersionHandler,
		listTemplateVersionsHandler:  listTemplateVersionsHandler,
		previewTemplateHandler:       previewTemplateHandler,
		getDefaultTemplateHandler:    getDefaultTemplateHandler,
		logger:                       logger,
	}
}

// SetRollbackHandler sets the rollback template handler (setter to avoid breaking constructor)
func (h *TemplateHandler) SetRollbackHandler(handler *commands.RollbackTemplateHandler) {
	h.rollbackTemplateHandler = handler
}

// SetSetActiveVersionHandler sets the set active version handler
func (h *TemplateHandler) SetSetActiveVersionHandler(handler *commands.SetActiveVersionHandler) {
	h.setActiveVersionHandler = handler
}

// CreateTemplateRequest represents the HTTP request for creating a template
type CreateTemplateRequest struct {
	Name               string   `json:"name" binding:"required"`
	DocumentType       string   `json:"document_type" binding:"required"`
	Description        string   `json:"description,omitempty"`
	Category           string   `json:"category,omitempty"`
	HTMLTemplate       string   `json:"html_template" binding:"required"`
	CSSContent         string   `json:"css_content,omitempty"`
	SupportedLanguages []string `json:"supported_languages,omitempty"`
	BasedOnTemplateID  *string  `json:"based_on_template_id,omitempty"`
}

// ListTemplatesResponse represents the HTTP response for listing templates
type ListTemplatesResponse struct {
	Templates   []*domain.Template `json:"templates"`
	Total       int64              `json:"total"`
	Page        int                `json:"page"`
	Limit       int                `json:"limit"`
	TotalPages  int                `json:"total_pages"`
	HasNext     bool               `json:"has_next"`
	HasPrevious bool               `json:"has_previous"`
}

// FieldMetadata describes a single data field referenced by a template
type FieldMetadata struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`  // string | number | array | object (best-effort)
	Group     string   `json:"group"` // "data"
	Label     string   `json:"label"`
	Props     []string `json:"props,omitempty"`
	ItemProps []string `json:"itemProps,omitempty"`
}

// ListTemplateVersionsResponse represents the HTTP response for listing template versions
type ListTemplateVersionsResponse struct {
	Versions []*domain.TemplateVersion `json:"versions"`
	Total    int                       `json:"total"`
}

// CreateTemplate handles POST /api/v1/templates
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Parse request
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Parse document type
	docType := domain.DocumentType(req.DocumentType)
	if !docType.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid document_type", nil)
		return
	}

	// Parse based on template ID if provided
	var basedOnTemplateID *sharedDomain.ID
	if req.BasedOnTemplateID != nil {
		id, err := sharedDomain.ParseID(*req.BasedOnTemplateID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid based_on_template_id", err)
			return
		}
		basedOnTemplateID = &id
	}

	// Create command
	cmd := commands.CreateTemplateCommand{
		TenantID:           tenantID,
		DocumentType:       docType,
		Name:               req.Name,
		Description:        req.Description,
		Category:           req.Category,
		HTMLTemplate:       req.HTMLTemplate,
		CSSContent:         req.CSSContent,
		SupportedLanguages: req.SupportedLanguages,
		BasedOnTemplateID:  basedOnTemplateID,
		CreatedBy:          userID,
	}

	// Execute command
	result, err := h.createTemplateHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to create template", err)
		return
	}

	response := gin.H{
		"template_id":    result.TemplateID.String(),
		"version_id":     result.VersionID.String(),
		"version_number": result.VersionNumber,
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Template created successfully", response)
}

// UpdateTemplateRequest represents the HTTP request for updating a template
type UpdateTemplateRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// UpdateTemplate handles PUT /api/v1/templates/:id
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID (required as updated_by)
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Parse request
	var req UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Create command
	cmd := commands.UpdateTemplateCommand{
		TemplateID:  templateID,
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		IsActive:    req.IsActive,
		UpdatedBy:   userID,
	}

	// Execute command
	if err := h.updateTemplateHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to update template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template updated successfully", nil)
}

// CreateTemplateVersionRequest represents the HTTP request for creating a template version
type CreateTemplateVersionRequest struct {
	HTMLTemplate string `json:"html_template" binding:"required"`
	CSSContent   string `json:"css_content,omitempty"`
	ChangeNotes  string `json:"change_notes,omitempty"`
}

// CloneTemplateRequest represents the HTTP request for cloning a template
type CloneTemplateRequest struct {
	NewName string `json:"new_name,omitempty"`
}

// CreateTemplateVersion handles POST /api/v1/templates/:id/versions
func (h *TemplateHandler) CreateTemplateVersion(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Parse request
	var req CreateTemplateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Create command
	cmd := commands.CreateTemplateVersionCommand{
		TemplateID:   templateID,
		TenantID:     tenantID,
		HTMLTemplate: req.HTMLTemplate,
		CSSContent:   req.CSSContent,
		CreatedBy:    userID,
	}

	// Execute command
	result, err := h.createTemplateVersionHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to create template version", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Template version created successfully", gin.H{
		"version_id":     result.VersionID.String(),
		"version_number": result.VersionNumber,
	})
}

// PublishTemplate handles POST /api/v1/templates/:id/versions/:versionId/publish
func (h *TemplateHandler) PublishTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path (not used in command but good to parse for validation)
	_ = c.Param("id")

	// Extract version ID from path
	versionIDStr := c.Param("versionId")
	versionID, err := sharedDomain.ParseID(versionIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid version_id", err)
		return
	}

	// Create command
	cmd := commands.PublishTemplateCommand{
		VersionID:   versionID,
		TenantID:    tenantID,
		PublishedBy: userID,
	}

	// Execute command
	if err := h.publishTemplateHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to publish template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template published successfully", nil)
}

// SetDefaultTemplate handles POST /api/v1/templates/:id/set-default
func (h *TemplateHandler) SetDefaultTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Create command
	cmd := commands.SetDefaultTemplateCommand{
		TemplateID: templateID,
		TenantID:   tenantID,
		UpdatedBy:  userID,
	}

	// Execute command
	if err := h.setDefaultTemplateHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to set default template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Default template set successfully", nil)
}

// CloneTemplate handles POST /api/v1/templates/:id/clone
func (h *TemplateHandler) CloneTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Optional new name from request body
	var cloneReq CloneTemplateRequest
	_ = c.ShouldBindJSON(&cloneReq) // ignore error; field is optional

	// Create command
	cmd := commands.CloneTemplateCommand{
		SourceTemplateID: templateID,
		TenantID:         tenantID,
		NewName:          cloneReq.NewName,
		CreatedBy:        userID,
	}

	// Execute command
	result, err := h.cloneTemplateHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to clone template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Template cloned successfully", gin.H{
		"template_id":    result.TemplateID.String(),
		"version_id":     result.VersionID.String(),
		"version_number": result.VersionNumber,
	})
}

// DeleteTemplate handles DELETE /api/v1/templates/:id
func (h *TemplateHandler) DeleteTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Create command
	cmd := commands.DeleteTemplateCommand{
		TemplateID: templateID,
		TenantID:   tenantID,
	}

	// Execute command
	if err := h.deleteTemplateHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to delete template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template deleted successfully", nil)
}

// RollbackTemplateRequest represents the HTTP request for rolling back a template
type RollbackTemplateRequest struct {
	TargetVersionID *string `json:"target_version_id,omitempty"`
}

// RollbackTemplate handles POST /api/v1/templates/:id/rollback
func (h *TemplateHandler) RollbackTemplate(c *gin.Context) {
	// Check if handler is set
	if h.rollbackTemplateHandler == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "rollback handler not configured", nil)
		return
	}

	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract user ID
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Parse request body (optional)
	var req RollbackTemplateRequest
	_ = c.ShouldBindJSON(&req) // Ignore error; body can be empty

	// Parse target version ID if provided
	var targetVersionID *sharedDomain.ID
	if req.TargetVersionID != nil && *req.TargetVersionID != "" {
		id, err := sharedDomain.ParseID(*req.TargetVersionID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid target_version_id", err)
			return
		}
		targetVersionID = &id
	}

	// Create command
	cmd := commands.RollbackTemplateCommand{
		TemplateID:      templateID,
		TenantID:        tenantID,
		TargetVersionID: targetVersionID,
		RolledBackBy:    userID,
	}

	// Execute command
	result, err := h.rollbackTemplateHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to rollback template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template rolled back successfully", gin.H{
		"version_id":     result.VersionID.String(),
		"version_number": result.VersionNumber,
	})
}

// GetTemplate handles GET /api/v1/templates/:id
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Create query
	query := queries.GetTemplateQuery{
		TemplateID: templateID,
		TenantID:   tenantID,
	}

	// Execute query
	template, err := h.getTemplateHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "template not found", err)
		return
	}

	// Derive fields metadata from the template's HTML for frontend form generation
	fields := deriveFieldsFromTemplateHTML(template.HTMLTemplate)

	presentation.SendSuccessResponse(c, http.StatusOK, "Template retrieved successfully", gin.H{
		"template": template,
		"fields":   fields,
	})
}

// ListTemplates handles GET /api/v1/templates
func (h *TemplateHandler) ListTemplates(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Parse query parameters
	var documentType *domain.DocumentType
	if docTypeStr := c.Query("document_type"); docTypeStr != "" {
		dt := domain.DocumentType(docTypeStr)
		if dt.IsValid() {
			documentType = &dt
		}
	}

	var category, searchQuery *string
	if cat := c.Query("category"); cat != "" {
		category = &cat
	}
	if sq := c.Query("search"); sq != "" {
		searchQuery = &sq
	}

	var isActive, isDefault *bool
	if c.Query("active_only") == "true" {
		val := true
		isActive = &val
	}
	if c.Query("default_only") == "true" {
		val := true
		isDefault = &val
	}

	limit := parseIntQueryParam(c.Query("limit"), 20)
	offset := parseIntQueryParam(c.Query("offset"), 0)
	sortBy := c.Query("sort_by")
	sortOrder := c.Query("sort_order")

	// Create query
	query := queries.ListTemplatesQuery{
		TenantID:     tenantID,
		DocumentType: documentType,
		Category:     category,
		IsActive:     isActive,
		IsDefault:    isDefault,
		SearchQuery:  searchQuery,
		Limit:        limit,
		Offset:       offset,
		SortBy:       sortBy,
		SortOrder:    sortOrder,
	}

	// Execute query
	result, err := h.listTemplatesHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to list templates", err)
		return
	}

	// Calculate pagination metadata
	page := (offset / limit) + 1
	totalPages := int((result.TotalCount + int64(limit) - 1) / int64(limit))
	hasNext := offset+limit < int(result.TotalCount)
	hasPrevious := offset > 0

	// Build response with proper pagination
	response := ListTemplatesResponse{
		Templates:   result.Templates,
		Total:       result.TotalCount,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Templates retrieved successfully", response)
}

// GetTemplateVersion handles GET /api/v1/templates/:id/versions/:versionId
func (h *TemplateHandler) GetTemplateVersion(c *gin.Context) {
	// Extract version ID from path
	versionIDStr := c.Param("versionId")
	versionID, err := sharedDomain.ParseID(versionIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid version_id", err)
		return
	}

	// Create query
	query := queries.GetTemplateVersionQuery{
		VersionID: versionID,
	}

	// Execute query
	version, err := h.getTemplateVersionHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "template version not found", err)
		return
	}

	// Derive fields metadata from version HTML
	fields := deriveFieldsFromTemplateHTML(version.HTMLTemplate)

	presentation.SendSuccessResponse(c, http.StatusOK, "Template version retrieved successfully", gin.H{
		"version": version,
		"fields":  fields,
	})
}

// ListTemplateVersions handles GET /api/v1/templates/:id/versions
func (h *TemplateHandler) ListTemplateVersions(c *gin.Context) {
	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Create query
	query := queries.ListTemplateVersionsQuery{
		TemplateID: templateID,
	}

	// Execute query
	versions, err := h.listTemplateVersionsHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to list template versions", err)
		return
	}

	// Build response
	response := ListTemplateVersionsResponse{
		Versions: versions,
		Total:    len(versions),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template versions retrieved successfully", response)
}

// PreviewTemplateRequest represents the HTTP request for previewing a template
type PreviewTemplateRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

// PreviewTemplate handles POST /api/v1/templates/:id/preview
func (h *TemplateHandler) PreviewTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract template ID from path
	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	// Parse request
	var req PreviewTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Get language from query param or default to "en"
	language := c.DefaultQuery("language", "en")

	// Create query
	query := queries.PreviewTemplateQuery{
		TemplateID: templateID,
		TenantID:   tenantID,
		SampleData: req.Data,
		Language:   language,
	}

	// Execute query
	result, err := h.previewTemplateHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to preview template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template preview generated successfully", result)
}

// GetDefaultTemplate handles GET /api/v1/templates/default/:documentType
func (h *TemplateHandler) GetDefaultTemplate(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	// Extract document type from path
	docTypeStr := c.Param("documentType")
	docType := domain.DocumentType(docTypeStr)
	if !docType.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid document_type", nil)
		return
	}

	// Create query
	query := queries.GetDefaultTemplateQuery{
		TenantID:     tenantID,
		DocumentType: docType,
	}

	// Execute query
	template, err := h.getDefaultTemplateHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "default template not found", err)
		return
	}

	fields := deriveFieldsFromTemplateHTML(template.HTMLTemplate)

	presentation.SendSuccessResponse(c, http.StatusOK, "Default template retrieved successfully", gin.H{
		"template": template,
		"fields":   fields,
	})
}

// SetActiveVersionRequest represents the HTTP request for setting active version
type SetActiveVersionRequest struct {
	VersionID string `json:"version_id" binding:"required"`
}

// SetActiveVersion handles PUT /api/v1/templates/:id/active-version
func (h *TemplateHandler) SetActiveVersion(c *gin.Context) {
	if h.setActiveVersionHandler == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "set active version handler not configured", nil)
		return
	}

	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "unauthorized", err)
		return
	}

	templateIDStr := c.Param("id")
	templateID, err := sharedDomain.ParseID(templateIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid template_id", err)
		return
	}

	var req SetActiveVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	versionID, err := sharedDomain.ParseID(req.VersionID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid version_id", err)
		return
	}

	cmd := commands.SetActiveVersionCommand{
		TemplateID: templateID,
		VersionID:  versionID,
		TenantID:   tenantID,
		SetBy:      userID,
	}

	if err := h.setActiveVersionHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to set active version", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Active version set successfully", nil)
}

// deriveFieldsFromTemplateHTML extracts data field names from HTML template and maps them to metadata
func deriveFieldsFromTemplateHTML(html string) []FieldMetadata {
	// Create a lightweight rendering service just for extraction
	// Create a default domain logger for extraction only (no PDF generation required)
	domainLogger := sharedLogger.NewDefaultDomainLogger()
	renderingSvc, err := rendering.NewRenderingService(domainLogger)
	if err != nil {
		// Fallback to empty if rendering service cannot init (e.g., chromedp issues); extractor does not require PDF
		return []FieldMetadata{}
	}

	names := renderingSvc.ExtractDataFieldNames(html)
	kinds := renderingSvc.ExtractFieldKinds(html)
	structured := renderingSvc.ExtractStructuredFields(html)
	out := make([]FieldMetadata, 0, len(names))
	for _, n := range names {
		// Prefer structural kind (array/object) if detected; else infer by name patterns
		t := kinds[n]
		if t == "" {
			t = inferType(n)
		}
		fm := FieldMetadata{
			Name:  n,
			Type:  t,
			Group: "data",
			Label: humanizeLabel(n),
		}
		if entry, ok := structured[n]; ok {
			if t == "array" {
				if v, ok := entry["itemProps"].([]string); ok && len(v) > 0 {
					fm.ItemProps = v
				}
			} else if t == "object" {
				if v, ok := entry["props"].([]string); ok && len(v) > 0 {
					fm.Props = v
				}
			}
		}
		out = append(out, fm)
	}
	return out
}

// inferType makes a best-effort guess of field type by name
func inferType(name string) string {
	switch strings.ToLower(name) {
	case "items", "lineitems", "charges":
		return "array"
	case "taxrate", "subtotalamount", "taxamount", "totalamount", "quantity", "unitpriceamount", "discountamount":
		return "number"
	default:
		return "string"
	}
}

// humanizeLabel converts a camelCase/PascalCase field to a readable label
func humanizeLabel(s string) string {
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	spaced := re.ReplaceAllString(s, "$1 $2")
	return strings.Title(spaced)
}
