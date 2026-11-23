package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// VendorHandler handles HTTP requests for the Vendor resource.
type VendorHandler struct {
	vendorService services.VendorServiceInterface
	validator     *validator.Validate
}

// NewVendorHandler creates a new VendorHandler.
func NewVendorHandler(vendorService services.VendorServiceInterface) *VendorHandler {
	return &VendorHandler{vendorService: vendorService, validator: validator.New()}
}

func handleVendorDomainError(c *gin.Context, err error, notFoundMsg string) bool {
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		if domainErr.Type == "vendor_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, notFoundMsg, err)
			return true
		}
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
		return true
	}
	return false
}

// CreateVendor creates a new vendor.
// @Summary Create a new vendor
// @Description Create a new vendor. Contractor kind must use /maintenance/contractors.
// @Tags Vendors
// @Accept json
// @Produce json
// @Param vendor body dto.CreateVendorRequest true "Vendor data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.VendorResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors [post]
func (h *VendorHandler) CreateVendor(c *gin.Context) {
	var req dto.CreateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.CreateVendorRequest{
		VendorKind:   domain.VendorKind(req.VendorKind),
		DisplayName:  req.DisplayName,
		LegalName:    req.LegalName,
		BusinessType: req.BusinessType,
		TaxID:        req.TaxID,
		Email:        req.Email,
		Phone:        req.Phone,
		Address:      req.Address,
		PaymentTerms: req.PaymentTerms,
		Notes:        req.Notes,
		Metadata:     req.Metadata,
		Currency:     req.Currency,
	}
	if req.BankDetails != nil {
		svcReq.BankDetails = &domain.VendorBankDetails{
			BankName:      req.BankDetails.BankName,
			AccountNumber: req.BankDetails.AccountNumber,
			AccountHolder: req.BankDetails.AccountHolder,
			SwiftCode:     req.BankDetails.SwiftCode,
			IBAN:          req.BankDetails.IBAN,
			RoutingCode:   req.BankDetails.RoutingCode,
		}
	}
	vendor, err := h.vendorService.Create(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		if err == domain.ErrVendorQuotaExceeded {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"entitlement.quota_exceeded", "Your plan's vendor limit has been reached.", nil)
			return
		}
		if !handleVendorDomainError(c, err, "Vendor not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create vendor", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Vendor created successfully", dto.VendorToResponse(vendor))
}

// GetVendor retrieves a vendor by ID.
// @Summary Get vendor by ID
// @Description Retrieve a specific vendor by its ID
// @Tags Vendors
// @Produce json
// @Param id path string true "Vendor ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.VendorResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors/{id} [get]
func (h *VendorHandler) GetVendor(c *gin.Context) {
	vendorID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid vendor ID", err)
		return
	}
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	vendor, err := h.vendorService.GetByID(c.Request.Context(), vendorID, tenantID)
	if err != nil {
		if !handleVendorDomainError(c, err, "Vendor not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve vendor", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Vendor retrieved successfully", dto.VendorToResponse(vendor))
}

// ListVendors lists vendors with filtering and pagination.
// @Summary List vendors
// @Description List vendors with optional filtering and pagination
// @Tags Vendors
// @Produce json
// @Param kind query string false "Filter by vendor kind"
// @Param status query string false "Filter by status"
// @Param search query string false "Free-text search"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 20)"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors [get]
func (h *VendorHandler) ListVendors(c *gin.Context) {
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	filter := domain.VendorFilter{Search: c.Query("search")}
	if v := c.Query("kind"); v != "" {
		k := domain.VendorKind(v)
		filter.Kind = &k
	}
	if v := c.Query("status"); v != "" {
		s := domain.VendorStatus(v)
		filter.Status = &s
	}
	vendors, total, err := h.vendorService.List(c.Request.Context(), tenantID, filter, pp.Page, pp.PageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list vendors", err)
		return
	}
	responses := make([]*dto.VendorResponse, len(vendors))
	for i, v := range vendors {
		responses[i] = dto.VendorToResponse(v)
	}
	presentation.SendPaginatedResponse(c, "Vendors retrieved successfully", responses, total, pp.Page, pp.PageSize)
}

// UpdateVendor updates an existing vendor.
// @Summary Update vendor
// @Description Update a vendor's fields
// @Tags Vendors
// @Accept json
// @Produce json
// @Param id path string true "Vendor ID"
// @Param vendor body dto.UpdateVendorRequest true "Fields to update"
// @Success 200 {object} presentation.SuccessResponse{data=dto.VendorResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors/{id} [patch]
func (h *VendorHandler) UpdateVendor(c *gin.Context) {
	vendorID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid vendor ID", err)
		return
	}
	var req dto.UpdateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	svcReq := services.UpdateVendorRequest{
		DisplayName:  req.DisplayName,
		LegalName:    req.LegalName,
		BusinessType: req.BusinessType,
		TaxID:        req.TaxID,
		Email:        req.Email,
		Phone:        req.Phone,
		Address:      req.Address,
		PaymentTerms: req.PaymentTerms,
		Notes:        req.Notes,
	}
	if req.BankDetails != nil {
		svcReq.BankDetails = &domain.VendorBankDetails{
			BankName:      req.BankDetails.BankName,
			AccountNumber: req.BankDetails.AccountNumber,
			AccountHolder: req.BankDetails.AccountHolder,
			SwiftCode:     req.BankDetails.SwiftCode,
			IBAN:          req.BankDetails.IBAN,
			RoutingCode:   req.BankDetails.RoutingCode,
		}
	}
	vendor, err := h.vendorService.Update(c.Request.Context(), vendorID, svcReq, tenantID, userID)
	if err != nil {
		if !handleVendorDomainError(c, err, "Vendor not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update vendor", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Vendor updated successfully", dto.VendorToResponse(vendor))
}

// GetVendorAccount retrieves the account balance for a vendor.
// @Summary Get vendor account
// @Description Retrieve the accounts-payable account for a vendor
// @Tags Vendors
// @Produce json
// @Param id path string true "Vendor ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.VendorAccountResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors/{id}/account [get]
func (h *VendorHandler) GetVendorAccount(c *gin.Context) {
	vendorID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid vendor ID", err)
		return
	}
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	account, err := h.vendorService.GetAccount(c.Request.Context(), vendorID, tenantID)
	if err != nil {
		if !handleVendorDomainError(c, err, "Vendor account not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve vendor account", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Vendor account retrieved successfully", dto.VendorAccountToResponse(account))
}

// GetVendorExpenses returns paginated expenses for a vendor.
// @Summary Get vendor expenses
// @Description Retrieve paginated expenses associated with a vendor
// @Tags Vendors
// @Produce json
// @Param id path string true "Vendor ID"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 20)"
// @Success 200 {object} presentation.SuccessResponse{data=presentation.PaginatedData}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /vendors/{id}/expenses [get]
func (h *VendorHandler) GetVendorExpenses(c *gin.Context) {
	vendorID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid vendor ID", err)
		return
	}
	rawT, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(rawT, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	expenses, total, err := h.vendorService.GetExpenses(c.Request.Context(), vendorID, tenantID, pp.Page, pp.PageSize)
	if err != nil {
		if !handleVendorDomainError(c, err, "Vendor not found") {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve vendor expenses", err)
		}
		return
	}
	responses := make([]*dto.ExpenseResponse, len(expenses))
	for i, e := range expenses {
		responses[i] = dto.ExpenseToResponse(e)
	}
	presentation.SendPaginatedResponse(c, "Vendor expenses retrieved successfully", responses, total, pp.Page, pp.PageSize)
}
