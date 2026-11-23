package services

import (
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreatePropertyTaxAccountRequest represents a request to create a property tax account
type CreatePropertyTaxAccountRequest struct {
	OwnerID               sharedDomain.ID       `json:"owner_id" validate:"required"`
	OwnerCode             *string               `json:"owner_code,omitempty" validate:"omitempty,max=20"`
	JurisdictionCode      string                `json:"jurisdiction_code" validate:"omitempty,max=10"`
	AccountNumber         *string               `json:"account_number,omitempty" validate:"omitempty,max=50"` // Will be encrypted
	RegistrationDate      *time.Time            `json:"registration_date,omitempty"`
	CurrentManagementType *domain.ManagementType `json:"current_management_type,omitempty"`
}

// UpdatePropertyTaxAccountRequest represents a request to update a property tax account
type UpdatePropertyTaxAccountRequest struct {
	JurisdictionCode      *string                `json:"jurisdiction_code,omitempty" validate:"omitempty,max=10"`
	RegistrationDate      *time.Time             `json:"registration_date,omitempty"`
	CurrentManagementType *domain.ManagementType `json:"current_management_type,omitempty"`
}

// SetAccountNumberRequest represents a request to set/update the account number
type SetAccountNumberRequest struct {
	AccountNumber string `json:"account_number" validate:"required,max=50"`
}

// LookupOrCreateRequest represents a request to lookup or create a property tax account
// Used by the import processor to get or create an account by owner code
type LookupOrCreateRequest struct {
	OwnerCode             string                 `json:"owner_code" validate:"required,max=20"`
	OwnerID               *sharedDomain.ID       `json:"owner_id,omitempty"` // Required if creating
	JurisdictionCode      string                 `json:"jurisdiction_code" validate:"omitempty,max=10"`
	CurrentManagementType *domain.ManagementType `json:"current_management_type,omitempty"` // Defaults to 'agency' if not specified
}

// PropertyTaxAccountResponse represents a masked property tax account response
// Account number is not included - use PropertyTaxAccountFullResponse for unmasked data
type PropertyTaxAccountResponse struct {
	ID                    sharedDomain.ID                  `json:"id"`
	TenantID              sharedDomain.ID                  `json:"tenant_id"`
	OwnerID               sharedDomain.ID                  `json:"owner_id"`
	OwnerCode             *string                          `json:"owner_code,omitempty"`
	HasAccountNumber      bool                             `json:"has_account_number"`
	AccountNumberLast4    string                           `json:"account_number_last4,omitempty"`
	JurisdictionCode      string                           `json:"jurisdiction_code"`
	JurisdictionName      string                           `json:"jurisdiction_name"`
	Status                domain.PropertyTaxAccountStatus  `json:"status"`
	CurrentManagementType domain.ManagementType            `json:"current_management_type"`
	RegistrationDate      *time.Time                       `json:"registration_date,omitempty"`
	CreatedAt             time.Time                        `json:"created_at"`
	UpdatedAt             time.Time                        `json:"updated_at"`
	CreatedBy             sharedDomain.ID                  `json:"created_by"`
	UpdatedBy             sharedDomain.ID                  `json:"updated_by"`
}

// PropertyTaxAccountFullResponse represents an unmasked property tax account response
// Only returned via /full endpoint, access should be audited
type PropertyTaxAccountFullResponse struct {
	ID                    sharedDomain.ID                  `json:"id"`
	TenantID              sharedDomain.ID                  `json:"tenant_id"`
	OwnerID               sharedDomain.ID                  `json:"owner_id"`
	OwnerCode             *string                          `json:"owner_code,omitempty"`
	AccountNumber         string                           `json:"account_number"` // Full unmasked value
	JurisdictionCode      string                           `json:"jurisdiction_code"`
	JurisdictionName      string                           `json:"jurisdiction_name"`
	Status                domain.PropertyTaxAccountStatus  `json:"status"`
	CurrentManagementType domain.ManagementType            `json:"current_management_type"`
	RegistrationDate      *time.Time                       `json:"registration_date,omitempty"`
	CreatedAt             time.Time                        `json:"created_at"`
	UpdatedAt             time.Time                        `json:"updated_at"`
	CreatedBy             sharedDomain.ID                  `json:"created_by"`
	UpdatedBy             sharedDomain.ID                  `json:"updated_by"`
}

// PropertyTaxAccountListResponse represents a paginated list of property tax accounts
type PropertyTaxAccountListResponse struct {
	Accounts   []*PropertyTaxAccountResponse `json:"accounts"`
	Total      int64                         `json:"total"`
	Offset     int                           `json:"offset"`
	Limit      int                           `json:"limit"`
	HasMore    bool                          `json:"has_more"`
}

// MapPropertyTaxAccountToResponse converts a domain entity to a masked response DTO
func MapPropertyTaxAccountToResponse(account *domain.PropertyTaxAccount) *PropertyTaxAccountResponse {
	if account == nil {
		return nil
	}

	return &PropertyTaxAccountResponse{
		ID:                    account.ID,
		TenantID:              account.TenantID,
		OwnerID:               account.OwnerID,
		OwnerCode:             account.OwnerCode,
		HasAccountNumber:      account.HasAccountNumber(),
		AccountNumberLast4:    account.GetAccountNumberLast4(),
		JurisdictionCode:      account.JurisdictionCode,
		JurisdictionName:      account.GetJurisdictionName(),
		Status:                account.Status,
		CurrentManagementType: account.CurrentManagementType,
		RegistrationDate:      account.RegistrationDate,
		CreatedAt:             account.CreatedAt,
		UpdatedAt:             account.UpdatedAt,
		CreatedBy:             account.CreatedBy,
		UpdatedBy:             account.UpdatedBy,
	}
}

// MapPropertyTaxAccountToFullResponse converts a domain entity to an unmasked response DTO
// Account number must be decrypted before calling this function
func MapPropertyTaxAccountToFullResponse(account *domain.PropertyTaxAccount) *PropertyTaxAccountFullResponse {
	if account == nil {
		return nil
	}

	return &PropertyTaxAccountFullResponse{
		ID:                    account.ID,
		TenantID:              account.TenantID,
		OwnerID:               account.OwnerID,
		OwnerCode:             account.OwnerCode,
		AccountNumber:         account.AccountNumber, // Full unmasked value
		JurisdictionCode:      account.JurisdictionCode,
		JurisdictionName:      account.GetJurisdictionName(),
		Status:                account.Status,
		CurrentManagementType: account.CurrentManagementType,
		RegistrationDate:      account.RegistrationDate,
		CreatedAt:             account.CreatedAt,
		UpdatedAt:             account.UpdatedAt,
		CreatedBy:             account.CreatedBy,
		UpdatedBy:             account.UpdatedBy,
	}
}

// MapPropertyTaxAccountsToResponse converts a slice of domain entities to response DTOs
func MapPropertyTaxAccountsToResponse(accounts []*domain.PropertyTaxAccount) []*PropertyTaxAccountResponse {
	if accounts == nil {
		return nil
	}

	responses := make([]*PropertyTaxAccountResponse, len(accounts))
	for i, account := range accounts {
		responses[i] = MapPropertyTaxAccountToResponse(account)
	}
	return responses
}
