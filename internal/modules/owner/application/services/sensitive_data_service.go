package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/owner/infrastructure/audit"
	ownerEncryption "maagi/internal/modules/owner/infrastructure/encryption"
	"maagi/internal/shared/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// SensitiveDataAccessLevel defines the level of access to sensitive data
type SensitiveDataAccessLevel string

const (
	// AccessLevelMasked - default, only masked data visible
	AccessLevelMasked SensitiveDataAccessLevel = "masked"
	// AccessLevelFull - full unmasked data visible (requires audit)
	AccessLevelFull SensitiveDataAccessLevel = "full"
)

// SensitiveDataService handles access to sensitive owner data with proper
// role-based filtering and audit logging
type SensitiveDataService struct {
	financialAccountRepo interfaces.BankAccountRepository
	encryptionService    *ownerEncryption.OwnerEncryptionService
	auditor              *audit.SensitiveDataAuditor
	logger               domain.Logger
}

// NewSensitiveDataService creates a new sensitive data service
func NewSensitiveDataService(
	financialAccountRepo interfaces.BankAccountRepository,
	encryptionService *ownerEncryption.OwnerEncryptionService,
	auditor *audit.SensitiveDataAuditor,
	logger domain.Logger,
) *SensitiveDataService {
	return &SensitiveDataService{
		financialAccountRepo: financialAccountRepo,
		encryptionService:    encryptionService,
		auditor:              auditor,
		logger:               logger,
	}
}

// SensitiveDataAccessContext contains the context for a sensitive data access request
type SensitiveDataAccessContext struct {
	TenantID      domain.ID
	UserID        domain.ID
	UserRoles     []string
	AccessLevel   SensitiveDataAccessLevel
	Justification string
}

// rolesAllowedFullAccess defines which roles can access full sensitive data
// Maps both role slugs and role names for compatibility
// NOTE: Platform/System administrators are EXCLUDED - they should not access tenant financial data
// per the system's tenant isolation design (see middleware/data_access.go)
var rolesAllowedFullAccess = map[string]bool{
	// Role slugs (agency-level roles only)
	"agency_admin":             true,
	"agency_administrator":     true,
	"finance_manager":          true,
	"agency_manager":           true,
	"agency_financial_manager": true,
	// Role names (as stored in JWT/context by auth middleware)
	"Agency Administrator":     true,
	"Agency Admin":             true,
	"Finance Manager":          true,
	"Financial Manager":        true,
	"Agency Financial Manager": true,
	"Agency Manager":           true,
}

// HasFullAccessPermission checks if the user has permission to view full sensitive data
func (s *SensitiveDataService) HasFullAccessPermission(ctx context.Context, accessCtx SensitiveDataAccessContext) bool {
	for _, role := range accessCtx.UserRoles {
		if rolesAllowedFullAccess[role] {
			return true
		}
	}
	return false
}

// GetFinancialAccountsMasked returns financial accounts with masked sensitive data
// This is the default method for API responses
func (s *SensitiveDataService) GetFinancialAccountsMasked(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	ownerID domain.ID,
) ([]*OwnerFinancialAccountResponse, error) {
	accounts, err := s.financialAccountRepo.FindByOwner(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get masked financial accounts: %w", err)
	}
	maskedData := make([]*ownerEncryption.MaskedFinancialAccountData, len(accounts))
	for i, account := range accounts {
		maskedData[i] = s.encryptionService.GetMaskedFinancialAccount(ctx, accessCtx.TenantID, accessCtx.UserID, account)
	}

	// Convert to response DTOs
	responses := make([]*OwnerFinancialAccountResponse, len(maskedData))
	for i, data := range maskedData {
		responses[i] = &OwnerFinancialAccountResponse{
			ID:                 data.ID,
			OwnerID:            data.OwnerID,
			AccountName:        data.AccountName,
			AccountType:        data.AccountType,
			BankName:           data.BankName,
			AccountNumberLast4: data.AccountNumberLast4,
			IBANLast4:          data.IBANLast4,
			SwiftCodePartial:   data.SwiftCodeFirst4,
			RoutingNumberLast4: data.RoutingNumberLast4,
			IsPrimary:          data.IsPrimary,
			IsActive:           data.IsActive,
			Currency:           data.Currency,
			IsEncrypted:        data.IsEncrypted,
			Label:              accounts[i].Label,
		}
	}

	return responses, nil
}

// GetFinancialAccountsFull returns financial accounts with full unmasked data
// Requires elevated permissions and logs the access
func (s *SensitiveDataService) GetFinancialAccountsFull(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	ownerID domain.ID,
) ([]*FullBankAccountResponse, error) {
	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		// Log denied access
		if s.auditor != nil {
			_ = s.auditor.LogBankAccountAccess(
				ctx,
				accessCtx.TenantID,
				accessCtx.UserID,
				ownerID.String(),
				[]string{"account_number", "iban", "swift_code", "routing_number"},
				audit.AccessLevelFull,
				audit.AccessActionView,
				false,
				"insufficient_permissions",
			)
		}
		return nil, sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to view full financial data")
	}

	// Get full data
	accounts, err := s.financialAccountRepo.FindByOwner(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial accounts: %w", err)
	}

	// Log the access
	if s.auditor != nil {
		for _, account := range accounts {
			fieldsAccessed := []string{}
			if account.AccountNumber != "" {
				fieldsAccessed = append(fieldsAccessed, "account_number")
			}
			if account.IBAN != "" {
				fieldsAccessed = append(fieldsAccessed, "iban")
			}
			if account.SwiftCode != "" {
				fieldsAccessed = append(fieldsAccessed, "swift_code")
			}
			if account.RoutingNumber != "" {
				fieldsAccessed = append(fieldsAccessed, "routing_number")
			}

			if len(fieldsAccessed) > 0 {
				_ = s.auditor.LogBankAccountAccess(
					ctx,
					accessCtx.TenantID,
					accessCtx.UserID,
					account.ID.String(),
					fieldsAccessed,
					audit.AccessLevelFull,
					audit.AccessActionView,
					true,
					"",
				)
			}
		}
	}

	// Convert to response DTOs
	responses := make([]*FullBankAccountResponse, len(accounts))
	for i, account := range accounts {
		responses[i] = convertToFullBankAccountResponse(account)
	}

	return responses, nil
}

// MaskOwnerResponse converts an OwnerResponse to a RedactedOwnerResponse with masked sensitive data
func (s *SensitiveDataService) MaskOwnerResponse(owner *OwnerResponse) *RedactedOwnerResponse {
	if owner == nil {
		return nil
	}

	response := &RedactedOwnerResponse{
		ID:                      owner.ID,
		CreatedAt:               owner.CreatedAt,
		UpdatedAt:               owner.UpdatedAt,
		CreatedBy:               owner.CreatedBy,
		UpdatedBy:               owner.UpdatedBy,
		TenantID:                owner.TenantID,
		Version:                 owner.Version,
		FirstName:               owner.FirstName,
		LastName:                owner.LastName,
		CompanyName:             owner.CompanyName,
		ManagerName:             owner.ManagerName,
		Salutation:              owner.Salutation,
		ManagerSalutation:       owner.ManagerSalutation,
		LegalForm:               owner.LegalForm,
		PostalAddress:           owner.PostalAddress,
		DisplayName:             owner.DisplayName,
		TaxManagementPreference: owner.TaxManagementPreference,
		DefaultCommissionType:   owner.DefaultCommissionType,
		DefaultCommissionValue:  owner.DefaultCommissionValue,
		Email:                   owner.Email,
		Phone:                   owner.Phone,
		SecondaryPhone:          owner.SecondaryPhone,
		OwnerType:               owner.OwnerType,
		OwnerCode:               owner.OwnerCode,
		Status:                  owner.Status,
		VerificationStatus:      owner.VerificationStatus,
		IDVerificationStatus:    owner.IDVerificationStatus,
		InvitationStatus:        owner.InvitationStatus,
		HasLinkedUser:           owner.HasLinkedUser,
		PropertiesCount:         owner.PropertiesCount,
		Address:                 owner.Address,
		Metadata:                owner.Metadata,
		// Copy masked identity document fields
		PassportNumberMasked: owner.PassportNumberMasked,
		NationalIDMasked:     owner.NationalIDMasked,
		TaxIDMasked:          owner.TaxIDMasked,
		HasIdentityDocs:      owner.HasIdentityDocs,
	}

	// Mask tax info if present
	if owner.TaxInfo != nil {
		response.TaxInfo = &RedactedTaxInfoResponse{
			TaxIDLast4: maskLast4(owner.TaxInfo.TaxID),
			HasTaxID:   owner.TaxInfo.TaxID != "",
			TaxType:    owner.TaxInfo.TaxType,
			TaxRate:    owner.TaxInfo.TaxRate,
		}
	}

	return response
}

// GetOwnerMasked returns an owner profile with masked sensitive data
// This is the default method for API responses
func (s *SensitiveDataService) GetOwnerMasked(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	ownerResponse *OwnerResponse,
) *RedactedOwnerResponse {
	return s.MaskOwnerResponse(ownerResponse)
}

// GetOwnerFull returns full owner data if user has permission
// Logs the access and returns the original response
func (s *SensitiveDataService) GetOwnerFull(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	ownerResponse *OwnerResponse,
) (*OwnerResponse, error) {
	if ownerResponse == nil {
		return nil, nil
	}

	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		// Log denied access
		if s.auditor != nil {
			_ = s.auditor.LogOwnerProfileAccess(
				ctx,
				accessCtx.TenantID,
				accessCtx.UserID,
				ownerResponse.ID.String(),
				[]string{"tax_id"},
				audit.AccessLevelFull,
				audit.AccessActionView,
				false,
				"insufficient_permissions",
			)
		}
		return nil, sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to view full owner data")
	}

	// Log the access
	if s.auditor != nil && ownerResponse.TaxInfo != nil && ownerResponse.TaxInfo.TaxID != "" {
		_ = s.auditor.LogOwnerProfileAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			ownerResponse.ID.String(),
			[]string{"tax_id"},
			audit.AccessLevelFull,
			audit.AccessActionView,
			true,
			"",
		)
	}

	return ownerResponse, nil
}

// maskLast4 returns a masked string showing only the last 4 characters
func maskLast4(value string) string {
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "****"
	}
	masked := ""
	for i := 0; i < len(value)-4; i++ {
		masked += "*"
	}
	return masked + value[len(value)-4:]
}

// convertToFullBankAccountResponse converts a domain entity to a full response DTO
func convertToFullBankAccountResponse(account *ownerDomain.OwnerFinancialAccount) *FullBankAccountResponse {
	return &FullBankAccountResponse{
		ID:                account.ID,
		OwnerID:           account.OwnerID,
		BankName:          account.BankName,
		AccountNumber:     account.AccountNumber,
		AccountHolderName: account.AccountName,
		AccountType:       account.AccountType,
		IBAN:              account.IBAN,
		SwiftCode:         account.SwiftCode,
		RoutingNumber:     account.RoutingNumber,
		IsActive:          account.IsActive,
		IsPrimary:         account.IsPrimary,
		Currency:          account.Currency,
		Notes:             account.Notes,
		Label:             account.Label,
		CreatedAt:         account.CreatedAt,
		UpdatedAt:         account.UpdatedAt,
	}
}
