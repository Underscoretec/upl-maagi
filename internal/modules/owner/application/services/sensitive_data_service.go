package services

import (
	"context"
	"fmt"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/owner/infrastructure/audit"
	ownerEncryption "maagi/internal/modules/owner/infrastructure/encryption"
	"maagi/internal/modules/owner/infrastructure/repositories"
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
	financialAccountRepo *repositories.OwnerFinancialAccountRepository
	encryptionService    *ownerEncryption.OwnerEncryptionService
	auditor              *audit.SensitiveDataAuditor
	logger               domain.Logger
}

// NewSensitiveDataService creates a new sensitive data service
func NewSensitiveDataService(
	financialAccountRepo *repositories.OwnerFinancialAccountRepository,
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
	"Agency Administrator":         true,
	"Agency Admin":                 true,
	"Finance Manager":              true,
	"Financial Manager":            true,
	"Agency Financial Manager":     true,
	"Agency Manager":               true,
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
	maskedData, err := s.financialAccountRepo.FindByOwnerMasked(
		ctx,
		accessCtx.TenantID,
		accessCtx.UserID,
		ownerID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get masked financial accounts: %w", err)
	}

	// Convert to response DTOs
	responses := make([]*OwnerFinancialAccountResponse, len(maskedData))
	for i, data := range maskedData {
		responses[i] = &OwnerFinancialAccountResponse{
			ID:                  data.ID,
			OwnerID:             data.OwnerID,
			AccountName:         data.AccountName,
			AccountType:         data.AccountType,
			BankName:            data.BankName,
			AccountNumberLast4:  data.AccountNumberLast4,
			IBANLast4:           data.IBANLast4,
			SwiftCodePartial:    data.SwiftCodeFirst4,
			RoutingNumberLast4:  data.RoutingNumberLast4,
			IsPrimary:           data.IsPrimary,
			IsActive:            data.IsActive,
			Currency:            data.Currency,
			IsEncrypted:         data.IsEncrypted,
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

// GetSingleFinancialAccountMasked returns a single masked financial account
func (s *SensitiveDataService) GetSingleFinancialAccountMasked(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	accountID domain.ID,
) (*OwnerFinancialAccountResponse, error) {
	account, err := s.financialAccountRepo.FindByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial account: %w", err)
	}
	if account == nil {
		return nil, nil
	}

	masked := s.encryptionService.GetMaskedFinancialAccount(
		ctx,
		accessCtx.TenantID,
		accessCtx.UserID,
		account,
	)

	return &OwnerFinancialAccountResponse{
		ID:                  masked.ID,
		OwnerID:             masked.OwnerID,
		AccountName:         masked.AccountName,
		AccountType:         masked.AccountType,
		BankName:            masked.BankName,
		AccountNumberLast4:  masked.AccountNumberLast4,
		IBANLast4:           masked.IBANLast4,
		SwiftCodePartial:    masked.SwiftCodeFirst4,
		RoutingNumberLast4:  masked.RoutingNumberLast4,
		IsPrimary:           masked.IsPrimary,
		IsActive:            masked.IsActive,
		Currency:            masked.Currency,
		IsEncrypted:         masked.IsEncrypted,
	}, nil
}

// GetSingleFinancialAccountFull returns a single financial account with full data
func (s *SensitiveDataService) GetSingleFinancialAccountFull(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	accountID domain.ID,
) (*FullBankAccountResponse, error) {
	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		if s.auditor != nil {
			_ = s.auditor.LogBankAccountAccess(
				ctx,
				accessCtx.TenantID,
				accessCtx.UserID,
				accountID.String(),
				[]string{"account_number", "iban", "swift_code", "routing_number"},
				audit.AccessLevelFull,
				audit.AccessActionView,
				false,
				"insufficient_permissions",
			)
		}
		return nil, sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to view full financial data")
	}

	account, err := s.financialAccountRepo.FindByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial account: %w", err)
	}
	if account == nil {
		return nil, nil
	}

	// Log the access
	if s.auditor != nil {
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

	return convertToFullBankAccountResponse(account), nil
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
		CreatedAt:         account.CreatedAt,
		UpdatedAt:         account.UpdatedAt,
	}
}

// CreateFinancialAccount creates a new financial account with encryption
func (s *SensitiveDataService) CreateFinancialAccount(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	ownerID domain.ID,
	request *CreateBankAccountRequest,
) (*OwnerFinancialAccountResponse, error) {
	// Create the domain entity
	account := ownerDomain.NewOwnerFinancialAccount(
		ownerID,
		request.AccountHolderName,
		request.AccountType,
		request.BankName,
	)

	// Set sensitive fields (will be encrypted by repository)
	account.AccountNumber = request.AccountNumber
	account.IBAN = request.IBAN
	account.SwiftCode = request.SWIFT
	account.IsPrimary = request.IsPrimary
	account.Notes = request.Notes

	if request.Currency != "" {
		account.Currency = request.Currency
	}

	// Save with encryption
	if err := s.financialAccountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to create financial account: %w", err)
	}

	// Log the creation
	if s.auditor != nil {
		fieldsCreated := []string{"account_number"}
		if request.IBAN != "" {
			fieldsCreated = append(fieldsCreated, "iban")
		}
		if request.SWIFT != "" {
			fieldsCreated = append(fieldsCreated, "swift_code")
		}

		_ = s.auditor.LogBankAccountAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			account.ID.String(),
			fieldsCreated,
			audit.AccessLevelFull,
			audit.AccessActionModify,
			true,
			"",
		)
	}

	// Return masked response
	masked := s.encryptionService.GetMaskedFinancialAccount(
		ctx,
		accessCtx.TenantID,
		accessCtx.UserID,
		account,
	)

	return &OwnerFinancialAccountResponse{
		ID:                  masked.ID,
		OwnerID:             masked.OwnerID,
		AccountName:         masked.AccountName,
		AccountType:         masked.AccountType,
		BankName:            masked.BankName,
		AccountNumberLast4:  masked.AccountNumberLast4,
		IBANLast4:           masked.IBANLast4,
		SwiftCodePartial:    masked.SwiftCodeFirst4,
		RoutingNumberLast4:  masked.RoutingNumberLast4,
		IsPrimary:           masked.IsPrimary,
		IsActive:            masked.IsActive,
		Currency:            masked.Currency,
		IsEncrypted:         masked.IsEncrypted,
		CreatedAt:           account.CreatedAt,
		UpdatedAt:           account.UpdatedAt,
	}, nil
}

// UpdateFinancialAccount updates an existing financial account
func (s *SensitiveDataService) UpdateFinancialAccount(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	accountID domain.ID,
	request *UpdateBankAccountRequest,
) (*OwnerFinancialAccountResponse, error) {
	// Get existing account
	account, err := s.financialAccountRepo.FindByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial account: %w", err)
	}
	if account == nil {
		return nil, sharedDomain.NewDomainError("NOT_FOUND", "financial account not found")
	}

	// Track modified fields for audit
	modifiedFields := []string{}

	// Apply updates
	if request.AccountHolderName != nil {
		account.AccountName = *request.AccountHolderName
	}
	if request.BankName != nil {
		account.BankName = *request.BankName
	}
	if request.AccountNumber != nil {
		account.AccountNumber = *request.AccountNumber
		modifiedFields = append(modifiedFields, "account_number")
	}
	if request.IBAN != nil {
		account.IBAN = *request.IBAN
		modifiedFields = append(modifiedFields, "iban")
	}
	if request.SWIFT != nil {
		account.SwiftCode = *request.SWIFT
		modifiedFields = append(modifiedFields, "swift_code")
	}
	if request.AccountType != nil {
		account.AccountType = *request.AccountType
	}
	if request.Currency != nil {
		account.Currency = *request.Currency
	}
	if request.IsPrimary != nil {
		account.IsPrimary = *request.IsPrimary
	}
	if request.Notes != nil {
		account.Notes = *request.Notes
	}

	// Save with encryption
	if err := s.financialAccountRepo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to update financial account: %w", err)
	}

	// Log the modification
	if s.auditor != nil && len(modifiedFields) > 0 {
		_ = s.auditor.LogBankAccountAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			account.ID.String(),
			modifiedFields,
			audit.AccessLevelFull,
			audit.AccessActionModify,
			true,
			"",
		)
	}

	// Return masked response
	masked := s.encryptionService.GetMaskedFinancialAccount(
		ctx,
		accessCtx.TenantID,
		accessCtx.UserID,
		account,
	)

	return &OwnerFinancialAccountResponse{
		ID:                  masked.ID,
		OwnerID:             masked.OwnerID,
		AccountName:         masked.AccountName,
		AccountType:         masked.AccountType,
		BankName:            masked.BankName,
		AccountNumberLast4:  masked.AccountNumberLast4,
		IBANLast4:           masked.IBANLast4,
		SwiftCodePartial:    masked.SwiftCodeFirst4,
		RoutingNumberLast4:  masked.RoutingNumberLast4,
		IsPrimary:           masked.IsPrimary,
		IsActive:            masked.IsActive,
		Currency:            masked.Currency,
		IsEncrypted:         masked.IsEncrypted,
		CreatedAt:           account.CreatedAt,
		UpdatedAt:           account.UpdatedAt,
	}, nil
}

// DeleteFinancialAccount soft deletes a financial account
func (s *SensitiveDataService) DeleteFinancialAccount(
	ctx context.Context,
	accessCtx SensitiveDataAccessContext,
	accountID domain.ID,
) error {
	if err := s.financialAccountRepo.Delete(ctx, accountID); err != nil {
		return fmt.Errorf("failed to delete financial account: %w", err)
	}

	// Log the deletion
	if s.auditor != nil {
		_ = s.auditor.LogBankAccountAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			accountID.String(),
			[]string{},
			audit.AccessLevelFull,
			audit.AccessActionDelete,
			true,
			"",
		)
	}

	return nil
}

// MaskOwnerResponse converts an OwnerResponse to a RedactedOwnerResponse with masked sensitive data
func (s *SensitiveDataService) MaskOwnerResponse(owner *OwnerResponse) *RedactedOwnerResponse {
	if owner == nil {
		return nil
	}

	response := &RedactedOwnerResponse{
		ID:                 owner.ID,
		CreatedAt:          owner.CreatedAt,
		UpdatedAt:          owner.UpdatedAt,
		CreatedBy:          owner.CreatedBy,
		UpdatedBy:          owner.UpdatedBy,
		TenantID:           owner.TenantID,
		Version:            owner.Version,
		FirstName:          owner.FirstName,
		LastName:           owner.LastName,
		CompanyName:        owner.CompanyName,
		ManagerName:        owner.ManagerName,
		Email:              owner.Email,
		Phone:              owner.Phone,
		SecondaryPhone:     owner.SecondaryPhone,
		OwnerType:          owner.OwnerType,
		OwnerCode:          owner.OwnerCode,
		Status:             owner.Status,
		VerificationStatus: owner.VerificationStatus,
		InvitationStatus:   owner.InvitationStatus,
		HasLinkedUser:      owner.HasLinkedUser,
		PropertiesCount:    owner.PropertiesCount,
		Address:            owner.Address,
		Metadata:           owner.Metadata,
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
