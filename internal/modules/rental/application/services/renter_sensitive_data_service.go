package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/audit"
	renterEncryption "maagi/internal/modules/rental/infrastructure/encryption"
	"maagi/internal/shared/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RenterSensitiveDataAccessLevel defines the level of access to sensitive data
type RenterSensitiveDataAccessLevel string

const (
	// RenterAccessLevelMasked - default, only masked data visible
	RenterAccessLevelMasked RenterSensitiveDataAccessLevel = "masked"
	// RenterAccessLevelFull - full unmasked data visible (requires audit)
	RenterAccessLevelFull RenterSensitiveDataAccessLevel = "full"
)

// RenterSensitiveDataService handles access to sensitive renter identity data
// with proper role-based filtering and audit logging
type RenterSensitiveDataService struct {
	encryptionService *renterEncryption.RenterEncryptionService
	auditor           *audit.RenterSensitiveDataAuditor
	logger            domain.Logger
}

// NewRenterSensitiveDataService creates a new renter sensitive data service
func NewRenterSensitiveDataService(
	encryptionService *renterEncryption.RenterEncryptionService,
	auditor *audit.RenterSensitiveDataAuditor,
	logger domain.Logger,
) *RenterSensitiveDataService {
	return &RenterSensitiveDataService{
		encryptionService: encryptionService,
		auditor:           auditor,
		logger:            logger,
	}
}

// RenterSensitiveDataAccessContext contains the context for a sensitive data access request
type RenterSensitiveDataAccessContext struct {
	TenantID      domain.ID
	UserID        domain.ID
	UserRoles     []string
	AccessLevel   RenterSensitiveDataAccessLevel
	Justification string
}

// rolesAllowedFullRenterAccess defines which roles can access full renter sensitive data
// Maps both role slugs and role names for compatibility
var rolesAllowedFullRenterAccess = map[string]bool{
	// Role slugs (agency-level roles only)
	"agency_admin":             true,
	"agency_administrator":     true,
	"agency_manager":           true,
	"property_manager":         true,
	"leasing_agent":            true,
	// Role names (as stored in JWT/context by auth middleware)
	"Agency Administrator":     true,
	"Agency Admin":             true,
	"Agency Manager":           true,
	"Property Manager":         true,
	"Leasing Agent":            true,
}

// HasFullAccessPermission checks if the user has permission to view full sensitive data
func (s *RenterSensitiveDataService) HasFullAccessPermission(ctx context.Context, accessCtx RenterSensitiveDataAccessContext) bool {
	for _, role := range accessCtx.UserRoles {
		if rolesAllowedFullRenterAccess[role] {
			return true
		}
	}
	return false
}

// GetRenterIdentityMasked returns renter identity data with masked sensitive fields
// This is the default method for API responses
func (s *RenterSensitiveDataService) GetRenterIdentityMasked(
	ctx context.Context,
	accessCtx RenterSensitiveDataAccessContext,
	profile *rentalDomain.RenterProfile,
) *rentalDomain.RenterIdentityMaskedResponse {
	return s.encryptionService.GetMaskedRenterIdentity(ctx, profile)
}

// GetRenterIdentityFull returns renter identity data with full unmasked data
// Requires elevated permissions and logs the access
func (s *RenterSensitiveDataService) GetRenterIdentityFull(
	ctx context.Context,
	accessCtx RenterSensitiveDataAccessContext,
	profile *rentalDomain.RenterProfile,
) (*rentalDomain.RenterIdentityFullResponse, error) {
	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		// Log denied access
		if s.auditor != nil {
			_ = s.auditor.LogRenterIdentityAccess(
				ctx,
				accessCtx.TenantID,
				accessCtx.UserID,
				profile.ID.String(),
				[]string{"passport_number", "national_id"},
				audit.AccessLevelFull,
				audit.AccessActionView,
				false,
				"insufficient_permissions",
			)
		}
		return nil, sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to view full renter identity data")
	}

	// Decrypt the identity data
	identityData, err := s.encryptionService.DecryptRenterIdentity(ctx, profile)
	if err != nil {
		s.logger.Error("Failed to decrypt renter identity",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "renter_id", Value: profile.ID.String()})
		return nil, fmt.Errorf("failed to decrypt identity data: %w", err)
	}

	// Log the access
	if s.auditor != nil {
		fieldsAccessed := []string{}
		if identityData.PassportNumber != "" {
			fieldsAccessed = append(fieldsAccessed, "passport_number")
		}
		if identityData.NationalID != "" {
			fieldsAccessed = append(fieldsAccessed, "national_id")
		}

		if len(fieldsAccessed) > 0 {
			_ = s.auditor.LogRenterIdentityAccess(
				ctx,
				accessCtx.TenantID,
				accessCtx.UserID,
				profile.ID.String(),
				fieldsAccessed,
				audit.AccessLevelFull,
				audit.AccessActionView,
				true,
				"",
			)
		}
	}

	return &rentalDomain.RenterIdentityFullResponse{
		IDType:               identityData.IDType,
		PassportNumber:       identityData.PassportNumber,
		NationalID:           identityData.NationalID,
		IDNumber:             getIDNumber(identityData),
		IDExpiryDate:         formatDatePtr(identityData.IDExpiryDate),
		IDIssueDate:          formatDatePtr(identityData.IDIssueDate),
		IDIssuingCountry:     identityData.IDIssuingCountry,
		IDVerificationStatus: identityData.IDVerificationStatus,
		IDVerifiedBy:         formatDomainIDPtr(identityData.IDVerifiedBy),
		IDVerifiedAt:         formatTimePtr(identityData.IDVerifiedAt),
		IsExpired:            identityData.IsIDExpired(),
		DataEncryptionStatus: identityData.DataEncryptionStatus,
	}, nil
}

// UpdateRenterIdentity updates and encrypts renter identity data
func (s *RenterSensitiveDataService) UpdateRenterIdentity(
	ctx context.Context,
	accessCtx RenterSensitiveDataAccessContext,
	profile *rentalDomain.RenterProfile,
	request *UpdateRenterIdentityRequest,
) error {
	// Track modified fields for audit
	modifiedFields := []string{}

	// Encrypt and update passport number if provided
	if request.PassportNumber != nil && *request.PassportNumber != "" {
		modifiedFields = append(modifiedFields, "passport_number")
	}

	// Encrypt and update national ID if provided
	if request.NationalID != nil && *request.NationalID != "" {
		modifiedFields = append(modifiedFields, "national_id")
	}

	// Perform encryption
	passportNumber := ""
	if request.PassportNumber != nil {
		passportNumber = *request.PassportNumber
	}
	nationalID := ""
	if request.NationalID != nil {
		nationalID = *request.NationalID
	}

	if passportNumber != "" || nationalID != "" {
		if err := s.encryptionService.EncryptRenterIdentity(ctx, profile, passportNumber, nationalID); err != nil {
			return fmt.Errorf("failed to encrypt identity data: %w", err)
		}
	}

	// Update non-encrypted identity fields
	if request.IDType != nil {
		profile.GovernmentIDType = *request.IDType
	}
	if request.IDExpiryDate != nil {
		profile.IDExpiryDate = request.IDExpiryDate
	}
	if request.IDIssueDate != nil {
		profile.IDIssueDate = request.IDIssueDate
	}
	if request.IDIssuingCountry != nil {
		profile.IDIssuingCountry = *request.IDIssuingCountry
	}

	profile.UpdatedBy = accessCtx.UserID
	profile.UpdatedAt = time.Now()

	// Log the modification
	if s.auditor != nil && len(modifiedFields) > 0 {
		_ = s.auditor.LogRenterIdentityAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			profile.ID.String(),
			modifiedFields,
			audit.AccessLevelFull,
			audit.AccessActionModify,
			true,
			"",
		)
	}

	return nil
}

// VerifyRenterIdentity verifies a renter's identity document
func (s *RenterSensitiveDataService) VerifyRenterIdentity(
	ctx context.Context,
	accessCtx RenterSensitiveDataAccessContext,
	profile *rentalDomain.RenterProfile,
) error {
	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		return sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to verify renter identity")
	}

	if err := profile.VerifyIdentity(accessCtx.UserID); err != nil {
		return err
	}

	// Log the verification
	if s.auditor != nil {
		_ = s.auditor.LogRenterIdentityAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			profile.ID.String(),
			[]string{"id_verification_status"},
			audit.AccessLevelFull,
			audit.AccessActionModify,
			true,
			"",
		)
	}

	return nil
}

// RejectRenterIdentity rejects a renter's identity document
func (s *RenterSensitiveDataService) RejectRenterIdentity(
	ctx context.Context,
	accessCtx RenterSensitiveDataAccessContext,
	profile *rentalDomain.RenterProfile,
	reason string,
) error {
	// Check permission
	if !s.HasFullAccessPermission(ctx, accessCtx) {
		return sharedDomain.NewDomainError("ACCESS_DENIED", "insufficient permissions to reject renter identity")
	}

	if err := profile.RejectIdentity(accessCtx.UserID, reason); err != nil {
		return err
	}

	// Log the rejection
	if s.auditor != nil {
		_ = s.auditor.LogRenterIdentityAccess(
			ctx,
			accessCtx.TenantID,
			accessCtx.UserID,
			profile.ID.String(),
			[]string{"id_verification_status"},
			audit.AccessLevelFull,
			audit.AccessActionModify,
			true,
			"",
		)
	}

	return nil
}

// UpdateRenterIdentityRequest represents a request to update renter identity data
type UpdateRenterIdentityRequest struct {
	PassportNumber   *string    `json:"passport_number,omitempty"`
	NationalID       *string    `json:"national_id,omitempty"`
	IDType           *string    `json:"id_type,omitempty"`
	IDExpiryDate     *time.Time `json:"id_expiry_date,omitempty"`
	IDIssueDate      *time.Time `json:"id_issue_date,omitempty"`
	IDIssuingCountry *string    `json:"id_issuing_country,omitempty"`
}

// RenterIdentityVerificationRequest represents a request to verify renter identity
type RenterIdentityVerificationRequest struct {
	Action string `json:"action" binding:"required,oneof=verify reject"` // "verify" or "reject"
	Reason string `json:"reason,omitempty"`                               // Required for rejection
}

// Helper functions

func getIDNumber(data *rentalDomain.RenterIdentityData) string {
	if data.PassportNumber != "" {
		return data.PassportNumber
	}
	return data.NationalID
}

func formatDatePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

func formatDomainIDPtr(id *domain.ID) string {
	if id == nil {
		return ""
	}
	return id.String()
}
