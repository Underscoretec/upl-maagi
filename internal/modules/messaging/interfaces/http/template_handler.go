package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/messaging/application/services"
	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TemplateHandler handles HTTP requests for message templates
type TemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *TemplateHandler {
	return &TemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// ListTemplates lists message templates
// @Summary List templates
// @Description Retrieves a paginated list of message templates
// @Tags Templates
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param category query string false "Filter by category"
// @Param active_only query bool false "Only return active templates"
// @Param tag query string false "Filter by tag"
// @Success 200 {object} presentation.SuccessResponse{data=ListTemplatesResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates [get]
func (h *TemplateHandler) ListTemplates(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	page, pageSize := getPagination(c)

	// Build filters
	filters := domain.TemplateFilters{
		Page:  page,
		Limit: pageSize,
	}

	if category := c.Query("category"); category != "" {
		cat := domain.TemplateCategory(category)
		filters.Category = &cat
	}

	if activeOnly := c.Query("active_only"); activeOnly == "true" {
		active := true
		filters.IsActive = &active
	}

	if tag := c.Query("tag"); tag != "" {
		filters.Tags = []string{tag}
	}

	templates, total, err := h.templateService.ListTemplates(c.Request.Context(), tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list templates", err)
		return
	}

	// Convert to response DTOs
	tplResponses := make([]TemplateResponse, len(templates))
	for i, tpl := range templates {
		tplResponses[i] = ToTemplateResponse(&tpl)
	}

	response := ListTemplatesResponse{
		Templates:  tplResponses,
		Pagination: buildPaginationResponse(page, pageSize, total),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Templates retrieved successfully", response)
}

// CreateTemplate creates a new template
// @Summary Create a template
// @Description Creates a new message template
// @Tags Templates
// @Accept json
// @Produce json
// @Param request body CreateTemplateRequest true "Template creation request"
// @Success 201 {object} presentation.SuccessResponse{data=TemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates [post]
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate category
	category := domain.TemplateCategory(req.Category)
	if !category.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid category", nil)
		return
	}

	// Convert content type
	contentType := domain.TemplateContentTypeText
	if req.ContentType != "" {
		contentType = domain.TemplateContentType(req.ContentType)
	}

	// Convert variables
	variables := make([]domain.TemplateVariable, len(req.Variables))
	for i, v := range req.Variables {
		variables[i] = domain.TemplateVariable{
			Name:        v.Name,
			Description: v.Description,
			Default:     v.Default,
			Required:    v.Required,
		}
	}

	input := services.CreateTemplateInput{
		TenantID:    tenantID,
		CreatedBy:   userID,
		Name:        req.Name,
		Category:    category,
		Content:     req.Content,
		Subject:     req.Subject,
		Description: req.Description,
		ContentType: contentType,
		Tags:        req.Tags,
		Variables:   variables,
	}

	tpl, err := h.templateService.CreateTemplate(c.Request.Context(), input)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "slug_exists" {
			presentation.SendErrorResponse(c, http.StatusConflict, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create template", err)
		return
	}

	response := ToTemplateResponse(tpl)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Template created successfully", response)
}

// GetTemplate retrieves a template by ID
// @Summary Get a template
// @Description Retrieves a template by its ID
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} presentation.SuccessResponse{data=TemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id} [get]
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	tpl, err := h.templateService.GetTemplate(c.Request.Context(), templateID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Template not found", err)
		return
	}

	response := ToTemplateResponse(tpl)
	presentation.SendSuccessResponse(c, http.StatusOK, "Template retrieved successfully", response)
}

// UpdateTemplate updates a template
// @Summary Update a template
// @Description Updates an existing template (system templates cannot be modified)
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param request body UpdateTemplateRequest true "Template update request"
// @Success 200 {object} presentation.SuccessResponse{data=TemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id} [put]
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Convert content type if provided
	var contentType *domain.TemplateContentType
	if req.ContentType != nil {
		ct := domain.TemplateContentType(*req.ContentType)
		contentType = &ct
	}

	// Convert variables
	var variables []domain.TemplateVariable
	if req.Variables != nil {
		variables = make([]domain.TemplateVariable, len(req.Variables))
		for i, v := range req.Variables {
			variables[i] = domain.TemplateVariable{
				Name:        v.Name,
				Description: v.Description,
				Default:     v.Default,
				Required:    v.Required,
			}
		}
	}

	input := services.UpdateTemplateInput{
		ID:          templateID,
		TenantID:    tenantID,
		UpdatedBy:   userID,
		Name:        req.Name,
		Content:     req.Content,
		Subject:     req.Subject,
		Description: req.Description,
		ContentType: contentType,
		Tags:        req.Tags,
		Variables:   variables,
	}

	tpl, err := h.templateService.UpdateTemplate(c.Request.Context(), input)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			switch domainErr.Type {
			case "cannot_modify_system":
				presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
				return
			case "slug_exists":
				presentation.SendErrorResponse(c, http.StatusConflict, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update template", err)
		return
	}

	response := ToTemplateResponse(tpl)
	presentation.SendSuccessResponse(c, http.StatusOK, "Template updated successfully", response)
}

// DeleteTemplate deletes a template
// @Summary Delete a template
// @Description Soft-deletes a template (system templates cannot be deleted)
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id} [delete]
func (h *TemplateHandler) DeleteTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	if err := h.templateService.DeleteTemplate(c.Request.Context(), templateID, tenantID); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "cannot_delete_system" {
			presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template deleted successfully", nil)
}

// RenderTemplate renders a template with variables
// @Summary Render a template
// @Description Renders a template by substituting variables
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param request body RenderTemplateRequest true "Render request with variables"
// @Success 200 {object} presentation.SuccessResponse{data=RenderTemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id}/render [post]
func (h *TemplateHandler) RenderTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req RenderTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	input := services.RenderTemplateInput{
		TemplateID: templateID,
		TenantID:   tenantID,
		Variables:  req.Variables,
	}

	output, err := h.templateService.RenderTemplate(c.Request.Context(), input)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to render template", err)
		return
	}

	response := RenderTemplateResponse{
		Subject: output.Subject,
		Content: output.Content,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template rendered successfully", response)
}

// ValidateTemplate validates template variables
// @Summary Validate template variables
// @Description Validates that all required variables are provided
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param request body RenderTemplateRequest true "Variables to validate"
// @Success 200 {object} presentation.SuccessResponse{data=ValidateTemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id}/validate [post]
func (h *TemplateHandler) ValidateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req RenderTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	missing, err := h.templateService.ValidateTemplateVariables(c.Request.Context(), templateID, tenantID, req.Variables)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Template not found", err)
		return
	}

	response := ValidateTemplateResponse{
		Valid:            len(missing) == 0,
		MissingVariables: missing,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Validation complete", response)
}

// DuplicateTemplate duplicates a template
// @Summary Duplicate a template
// @Description Creates a copy of an existing template with a new name
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID to duplicate"
// @Param request body DuplicateTemplateRequest true "New template name"
// @Success 201 {object} presentation.SuccessResponse{data=TemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id}/duplicate [post]
func (h *TemplateHandler) DuplicateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	var req DuplicateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	tpl, err := h.templateService.DuplicateTemplate(c.Request.Context(), templateID, tenantID, userID, req.NewName)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "slug_exists" {
			presentation.SendErrorResponse(c, http.StatusConflict, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to duplicate template", err)
		return
	}

	response := ToTemplateResponse(tpl)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Template duplicated successfully", response)
}

// ActivateTemplate activates a template
// @Summary Activate a template
// @Description Activates a template, making it available for use
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id}/activate [post]
func (h *TemplateHandler) ActivateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	if err := h.templateService.ActivateTemplate(c.Request.Context(), templateID, tenantID, userID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to activate template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template activated successfully", nil)
}

// DeactivateTemplate deactivates a template
// @Summary Deactivate a template
// @Description Deactivates a template, making it unavailable for use (system templates cannot be deactivated)
// @Tags Templates
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/{id}/deactivate [post]
func (h *TemplateHandler) DeactivateTemplate(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	templateID, err := parseIDParam(c, "id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
		return
	}

	if err := h.templateService.DeactivateTemplate(c.Request.Context(), templateID, tenantID, userID); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "cannot_deactivate_system" {
			presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to deactivate template", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Template deactivated successfully", nil)
}

// GetTemplateBySlug retrieves a template by slug
// @Summary Get template by slug
// @Description Retrieves a template by its slug
// @Tags Templates
// @Accept json
// @Produce json
// @Param slug path string true "Template slug"
// @Success 200 {object} presentation.SuccessResponse{data=TemplateResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Router /api/v1/message-templates/by-slug/{slug} [get]
func (h *TemplateHandler) GetTemplateBySlug(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	slug := c.Param("slug")
	if slug == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Slug is required", nil)
		return
	}

	tpl, err := h.templateService.GetTemplateBySlug(c.Request.Context(), slug, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Template not found", err)
		return
	}

	response := ToTemplateResponse(tpl)
	presentation.SendSuccessResponse(c, http.StatusOK, "Template retrieved successfully", response)
}
