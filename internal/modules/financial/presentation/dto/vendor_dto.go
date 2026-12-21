package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
)

// VendorBankDetailsDTO carries banking information. In responses account_number,
// iban and routing_code are masked to their last 4 characters ("••••0008").
type VendorBankDetailsDTO struct {
	BankName      string `json:"bank_name,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
	AccountHolder string `json:"account_holder,omitempty"`
	SwiftCode     string `json:"swift_code,omitempty"`
	IBAN          string `json:"iban,omitempty"`
	RoutingCode   string `json:"routing_code,omitempty"`
}

// CreateVendorRequest is the request body for POST /vendors.
// Note: vendor_kind "contractor" is explicitly rejected — contractors must be
// created via the maintenance/contractors endpoint.
type CreateVendorRequest struct {
	VendorKind   string                 `json:"vendor_kind" binding:"required,oneof=utility insurer tax_authority software professional_services landlord hoa other"`
	DisplayName  string                 `json:"display_name" binding:"required,min=1,max=255"`
	LegalName    string                 `json:"legal_name,omitempty"`
	BusinessType string                 `json:"business_type,omitempty"`
	TaxID        string                 `json:"tax_id,omitempty"`
	Email        string                 `json:"email,omitempty" binding:"omitempty,email"`
	Phone        string                 `json:"phone,omitempty"`
	Address      map[string]interface{} `json:"address,omitempty"`
	BankDetails  *VendorBankDetailsDTO  `json:"bank_details,omitempty"`
	PaymentTerms string                 `json:"payment_terms,omitempty"`
	Notes        string                 `json:"notes,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Currency     string                 `json:"currency,omitempty"` // defaults to XOF
}

// UpdateVendorRequest is the request body for PATCH /vendors/:id.
type UpdateVendorRequest struct {
	DisplayName  *string                `json:"display_name,omitempty"`
	LegalName    *string                `json:"legal_name,omitempty"`
	BusinessType *string                `json:"business_type,omitempty"`
	TaxID        *string                `json:"tax_id,omitempty"`
	Email        *string                `json:"email,omitempty" binding:"omitempty,email"`
	Phone        *string                `json:"phone,omitempty"`
	Address      map[string]interface{} `json:"address,omitempty"`
	BankDetails  *VendorBankDetailsDTO  `json:"bank_details,omitempty"`
	PaymentTerms *string                `json:"payment_terms,omitempty"`
	Notes        *string                `json:"notes,omitempty"`
}

// VendorResponse is the canonical response shape for a single vendor.
type VendorResponse struct {
	ID           string                 `json:"id"`
	TenantID     string                 `json:"tenant_id"`
	VendorKind   string                 `json:"vendor_kind"`
	DisplayName  string                 `json:"display_name"`
	LegalName    string                 `json:"legal_name,omitempty"`
	BusinessType string                 `json:"business_type,omitempty"`
	TaxID        string                 `json:"tax_id,omitempty"`
	Email        string                 `json:"email,omitempty"`
	Phone        string                 `json:"phone,omitempty"`
	Address      map[string]interface{} `json:"address,omitempty"`
	BankDetails  *VendorBankDetailsDTO  `json:"bank_details,omitempty"`
	PaymentTerms string                 `json:"payment_terms,omitempty"`
	Status       string                 `json:"status"`
	Notes        string                 `json:"notes,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    string                 `json:"created_at"`
	UpdatedAt    string                 `json:"updated_at"`
	CreatedBy    string                 `json:"created_by"`
	Version      int                    `json:"version"`
}

// VendorAccountResponse is the response shape for GET /vendors/:id/account.
type VendorAccountResponse struct {
	ID        string           `json:"id"`
	TenantID  string           `json:"tenant_id"`
	VendorID  string           `json:"vendor_id"`
	Balance   MoneyResponseDTO `json:"balance"`
	Currency  string           `json:"currency"`
	Status    string           `json:"status"`
	CreatedAt string           `json:"created_at"`
	UpdatedAt string           `json:"updated_at"`
}

// VendorToResponse converts a domain Vendor to its HTTP response representation.
func VendorToResponse(v *domain.Vendor) *VendorResponse {
	resp := &VendorResponse{
		ID:           v.ID.String(),
		TenantID:     v.TenantID.String(),
		VendorKind:   string(v.VendorKind),
		DisplayName:  v.DisplayName,
		LegalName:    v.LegalName,
		BusinessType: v.BusinessType,
		TaxID:        v.TaxID,
		Email:        v.Email,
		Phone:        v.Phone,
		PaymentTerms: v.PaymentTerms,
		Status:       string(v.Status),
		Notes:        v.Notes,
		CreatedAt:    v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    v.UpdatedAt.UTC().Format(time.RFC3339),
		CreatedBy:    v.CreatedBy.String(),
		Version:      v.Version,
	}
	if v.Address != nil {
		resp.Address = v.Address
	}
	if v.BankDetails != nil {
		resp.BankDetails = &VendorBankDetailsDTO{
			BankName:      v.BankDetails.BankName,
			AccountNumber: maskNumber(v.BankDetails.AccountNumber),
			AccountHolder: v.BankDetails.AccountHolder,
			SwiftCode:     v.BankDetails.SwiftCode,
			IBAN:          maskNumber(v.BankDetails.IBAN),
			RoutingCode:   maskNumber(v.BankDetails.RoutingCode),
		}
	}
	if v.Metadata != nil {
		resp.Metadata = v.Metadata
	}
	return resp
}

// VendorAccountToResponse converts a domain VendorAccount to its HTTP response.
func VendorAccountToResponse(a *domain.VendorAccount) *VendorAccountResponse {
	return &VendorAccountResponse{
		ID:        a.ID.String(),
		TenantID:  a.TenantID.String(),
		VendorID:  a.VendorID.String(),
		Balance:   moneyToResponseDTO(a.Balance),
		Currency:  a.Currency,
		Status:    string(a.Status),
		CreatedAt: a.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: a.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// maskNumber shows a bank number's last four characters ("••••0008"), as
// payment destinations do (domain.MaskedDetailKeys); "" stays "". The full
// numbers are GET /payment-destinations/{id}/details, a recorded read. A
// masked value sent back on update keeps the stored number.
func maskNumber(v string) string {
	if v == "" {
		return ""
	}
	return domain.MaskTail(v)
}
