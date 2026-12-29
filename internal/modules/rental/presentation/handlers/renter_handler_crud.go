package handlers

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/query"
)

// CreateRenterProfile creates a new renter profile
// @Summary Create a new renter profile
// @Description Create a new renter profile in the system
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param profile body services.CreateRenterProfileRequest true "Renter profile data"
// @Success 201 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters [post]
func (h *RenterProfileHandler) CreateRenterProfile(c *gin.Context) {
	var req services.CreateRenterProfileRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.CreateRenterProfile(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		if sendRenterInputError(c, err) {
			return
		}
		if errors.Is(err, rentalDomain.ErrRenterQuotaExceeded) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"entitlement.quota_exceeded", "Your plan's renter limit has been reached.", nil)
			return
		}

		statusCode := http.StatusInternalServerError
		message := "Failed to create renter profile"

		// errors.Is/As, not ==: the service wraps what it gets from the domain.
		var de *domain.DomainError
		switch {
		case errors.As(err, &de):
			// A rule the data broke (NAME_REQUIRED, INVALID_PHONE, ...): the caller's to fix.
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
			return
		case errors.Is(err, services.ErrDuplicateEmail):
			statusCode = http.StatusConflict
			message = "Email address already in use"
		case errors.Is(err, services.ErrDuplicatePhone):
			statusCode = http.StatusConflict
			message = "Phone number already in use"
		case errors.Is(err, services.ErrRenterProfileAlreadyExists):
			statusCode = http.StatusConflict
			message = "Renter profile already exists for this user"
		case errors.Is(err, services.ErrInvalidRenterProfileData):
			statusCode = http.StatusBadRequest
			message = "Invalid renter profile data"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Renter profile created successfully", response)
}

// GetRenterProfile retrieves a renter profile by ID
// @Summary Get renter profile by ID
// @Description Get a specific renter profile by its ID
// @Tags Renter Profiles
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id} [get]
func (h *RenterProfileHandler) GetRenterProfile(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.GetRenterProfile(c.Request.Context(), profileID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if errors.Is(err, services.ErrRenterProfileNotFound) {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetRenterProfileByUserID retrieves a renter profile by tenant user ID
// @Summary Get renter profile by user ID
// @Description Get a renter profile by tenant user ID
// @Tags Renter Profiles
// @Produce json
// @Param user_id path string true "Tenant User ID"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/by-user/{user_id} [get]
func (h *RenterProfileHandler) GetRenterProfileByUserID(c *gin.Context) {
	tenantUserID, err := domain.ParseID(c.Param("user_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant user ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.GetRenterProfileByUserID(c.Request.Context(), tenantUserID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if errors.Is(err, services.ErrRenterProfileNotFound) {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateRenterProfile updates a renter profile
// @Summary Update renter profile
// @Description Update basic renter profile information
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param profile body services.UpdateRenterProfileRequest true "Updated profile data"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id} [put]
// PatchRenterProfile is the canonical PATCH /renters/:id entrypoint (API item 6).
// The body's optional "action" selects a verification transition; absent/empty
// falls through to a partial profile update. Sub-handlers re-read the cached body
// via ShouldBindBodyWith, so the dispatcher's action peek doesn't consume it.
func (h *RenterProfileHandler) PatchRenterProfile(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	switch peek.Action {
	case "":
		h.UpdateRenterProfile(c)
	case "verify":
		h.VerifyTenant(c)
	case "reject":
		h.RejectTenant(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected verify or reject", nil)
	}
}

func (h *RenterProfileHandler) UpdateRenterProfile(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.UpdateRenterProfileRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.UpdateRenterProfile(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		if sendRenterInputError(c, err) {
			return
		}
		statusCode := http.StatusInternalServerError
		message := "Failed to update renter profile"

		var de *domain.DomainError
		switch {
		case errors.As(err, &de):
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
			return
		case errors.Is(err, services.ErrRenterProfileNotFound):
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		case errors.Is(err, services.ErrDuplicateEmail):
			statusCode = http.StatusConflict
			message = "Email address already in use"
		case errors.Is(err, services.ErrDuplicatePhone):
			statusCode = http.StatusConflict
			message = "Phone number already in use"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListRenterProfiles lists renter profiles with pagination and filtering.
// @Summary List renter profiles
// @Description Get paginated renter profiles (shared generic query framework).
// @Tags Renter Profiles
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by renter type (individual, company, association, government)"
// @Param verification_status query string false "Filter by verification status"
// @Param id_verification_status query string false "Filter by ID verification status"
// @Param q query string false "Free-text search across name, company, email, phone, renter code"
// @Success 200 {object} services.EnrichedRenterProfilesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters [get]
func (h *RenterProfileHandler) ListRenterProfiles(c *gin.Context) {
	q, err := query.Parse(c, renterFilterConfig)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_QUERY", err.Error(), nil)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	filters := renterFiltersFromQuery(q)

	response, err := h.renterProfileService.ListRenterProfilesEnriched(c.Request.Context(), tenantID, q.Pagination.Page, q.Pagination.PageSize, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list renter profiles", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter profiles retrieved successfully", response)
}

// SearchRenterProfiles searches renter profiles based on criteria
// @Summary Search renter profiles
// @Description Search renter profiles using various criteria
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param criteria body rentalDomain.RenterSearchCriteria true "Search criteria"
// @Success 200 {object} services.RenterProfilesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/search [post]
func (h *RenterProfileHandler) SearchRenterProfiles(c *gin.Context) {
	var criteria rentalDomain.RenterSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	response, err := h.renterProfileService.SearchRenterProfiles(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search renter profiles", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// DeleteRenterProfile deletes a renter profile
// @Summary Delete renter profile
// @Description Delete a renter profile (soft delete)
// @Tags Renter Profiles
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id} [delete]
func (h *RenterProfileHandler) DeleteRenterProfile(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	err = h.renterProfileService.DeleteRenterProfile(c.Request.Context(), profileID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to delete renter profile"

		switch err {
		case services.ErrRenterProfileNotFound:
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		case services.ErrRenterProfileCannotBeDeleted:
			statusCode = http.StatusConflict
			message = "Renter profile cannot be deleted"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ExportRentersCSV exports all renters as a CSV file
// @Summary Export renters to CSV
// @Description Export all renters as a CSV file with comprehensive fields for reporting and lease import
// @Tags Renter Profiles
// @Produce text/csv
// @Success 200 {file} file "CSV file download"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/export [get]
func (h *RenterProfileHandler) ExportRentersCSV(c *gin.Context) {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	// Get all renters (use a large page size to get all)
	response, err := h.renterProfileService.ListRenterProfiles(c.Request.Context(), tenantID, 1, 10000)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list renter profiles", err)
		return
	}

	// Build CSV using encoding/csv for proper escaping
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header row
	headers := []string{
		"renter_id", "renter_code", "renter_type", "status",
		"display_name", "first_name", "last_name",
		"company_name", "registration_number", "contact_person_name",
		"email", "phone", "secondary_phone",
		"id_type", "id_number",
		"employer_name", "job_title",
		"verification_status", "invitation_status",
		"created_at",
	}
	_ = w.Write(headers)

	// Data rows
	for _, renter := range response.RenterProfiles {
		row := []string{
			renter.ID.String(),
			derefStr(renter.RenterCode),
			string(renter.RenterType),
			string(renter.Status),
			renter.DisplayName(),
			derefStr(renter.FirstName),
			derefStr(renter.LastName),
			derefStr(renter.CompanyName),
			derefStr(renter.RegistrationNumber),
			derefStr(renter.ContactPersonName),
			renter.Email,
			renter.Phone,
			renter.SecondaryPhone,
			renter.GovernmentIDType,
			renter.GovernmentID,
			renter.EmployerName,
			renter.JobTitle,
			string(renter.VerificationStatus),
			renter.InvitationStatus,
			renter.CreatedAt.Format("2006-01-02"),
		}
		_ = w.Write(row)
	}
	w.Flush()

	// Set headers for file download
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=renters_export_%s.csv", time.Now().Format("2006-01-02")))
	c.Data(http.StatusOK, "text/csv", buf.Bytes())
}

// FindRenterByCode finds a renter profile by its renter code
// @Summary Find renter by code
// @Description Retrieves renter profile details using a renter code (e.g. R-ABCDE)
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param code path string true "Renter code"
// @Success 200 {object} rentalDomain.RenterProfile
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/codes/{code} [get]
func (h *RenterProfileHandler) FindRenterByCode(c *gin.Context) {
	renterCode := c.Param("code")
	if renterCode == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter code is required", nil)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context not found", err)
		return
	}

	profile, err := h.renterProfileService.GetRenterByCode(c.Request.Context(), tenantID, renterCode)
	if err != nil {
		if errors.Is(err, services.ErrRenterProfileNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Renter not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find renter by code", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter found", profile)
}

// sendRenterInputError answers a category or legal form the agency's country does not have with a coded
// 400. Reports whether it responded.
func sendRenterInputError(c *gin.Context, err error) bool {
	var de *domain.DomainError
	if errors.As(err, &de) && (de.Type == domain.ErrCodeInvalidPartyCategory || de.Type == domain.ErrCodeInvalidLegalForm || de.Type == domain.ErrCodeInvalidPostalAddress || de.Type == customizations.ErrCodeInvalidTaxNumber) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
		return true
	}
	return false
}
