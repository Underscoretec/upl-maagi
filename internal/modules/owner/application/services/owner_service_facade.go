package services

import (
	"fmt"
	"context"
	"strings"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// OwnerEncryptionServiceInterface defines the encryption service operations needed by facade
type OwnerEncryptionServiceInterface interface {
	EncryptOwnerIdentity(ctx context.Context, identity *ownerDomain.OwnerIdentityData) error
	DecryptOwnerIdentity(ctx context.Context, tenantID, userID, ownerID domain.ID, identity *ownerDomain.OwnerIdentityData) error
}

// OwnerServiceFacade implements the handler interface using DTOs
type OwnerServiceFacade struct {
	ownerService      *OwnerService
	invitationService OwnerInvitationService          // Optional: for sending owner portal invitations
	encryptionService OwnerEncryptionServiceInterface // Optional: for encrypting identity data
	logger            domain.Logger
	// vocabulary resolves the agency's country vocabulary (categories, legal forms, labels); nil accepts
	// the platform codes only.
	vocabulary customizations.PartyVocabularyResolver
	// taxIdentity writes an owner's tax number to its tax profile, the owner's only tax identity.
	taxIdentity OwnerTaxIdentity
	// representatives keeps the owner's representatives in step with the form's manager fields.
	representatives *OwnerRepresentativesService
	// successions opens the case of an owner created as, or changed into, a succession.
	successions *OwnerSuccessionService
	// directory gives the owners list its cross-module filters (engagements, tax profiles, payout accounts).
	directory OwnerDirectoryLookups
}

// WithSuccessions wires the succession cases opened for succession owners.
func (f *OwnerServiceFacade) WithSuccessions(s *OwnerSuccessionService) *OwnerServiceFacade {
	f.successions = s
	return f
}

// WithRepresentatives wires the representatives the owner form's manager fields feed.
func (f *OwnerServiceFacade) WithRepresentatives(r *OwnerRepresentativesService) *OwnerServiceFacade {
	f.representatives = r
	return f
}

// OwnerTaxIdentity writes an owner's tax number (Côte d'Ivoire: the NCC) to the owner's tax profile in the
// agency's country, creating the profile when needed; an empty number clears it. Implemented over the tax
// module.
type OwnerTaxIdentity interface {
	SetOwnerTaxNumber(ctx context.Context, tenantID, userID, ownerID domain.ID, taxNumber string) error
	// SetOwnerTaxSubcategory sets the taxpayer subcategory of the owner's tax profile (Côte d'Ivoire: the
	// kind of SCI), checked by the country's tax rules; "" clears it. A refusal is a domain error carrying
	// the tax rule's code.
	SetOwnerTaxSubcategory(ctx context.Context, tenantID, userID, ownerID domain.ID, subcategory string) error
}

// WithTaxIdentity wires where an owner's tax number is kept.
func (f *OwnerServiceFacade) WithTaxIdentity(t OwnerTaxIdentity) *OwnerServiceFacade {
	f.taxIdentity = t
	return f
}

// setTaxNumber writes the owner's tax number to its tax profile. Without the tax module wired a tax number
// cannot be kept, which is an error rather than a silent loss.
func (f *OwnerServiceFacade) setTaxNumber(ctx context.Context, tenantID, userID, ownerID domain.ID, taxNumber string) error {
	if f.taxIdentity == nil {
		return domain.NewDomainError(customizations.ErrCodeInvalidTaxNumber, "tax numbers cannot be recorded (tax module not wired)")
	}
	return f.taxIdentity.SetOwnerTaxNumber(ctx, tenantID, userID, ownerID, taxNumber)
}

// setTaxSubcategory sets the owner's taxpayer subcategory on its tax profile.
func (f *OwnerServiceFacade) setTaxSubcategory(ctx context.Context, tenantID, userID, ownerID domain.ID, subcategory string) error {
	if f.taxIdentity == nil {
		return domain.NewDomainError(customizations.ErrCodeInvalidTaxNumber, "tax profiles cannot be recorded (tax module not wired)")
	}
	return f.taxIdentity.SetOwnerTaxSubcategory(ctx, tenantID, userID, ownerID, strings.TrimSpace(subcategory))
}

// parseTaxNumber checks a tax number against the country's format.
func parseTaxNumber(v customizations.PartyVocabulary, raw string) (string, error) {
	n, ok := v.TaxNumber(raw)
	if !ok {
		return "", domain.NewDomainError(customizations.ErrCodeInvalidTaxNumber, "the tax number does not match the country's format")
	}
	return n, nil
}

// WithPartyVocabulary wires the country vocabulary used to parse and check owner categories and legal forms.
func (f *OwnerServiceFacade) WithPartyVocabulary(r customizations.PartyVocabularyResolver) *OwnerServiceFacade {
	f.vocabulary = r
	return f
}

// parseOwnerCategory maps an input to an owner category the agency's country accepts; current (the
// stored category) is always kept, even one the country no longer offers.
func parseOwnerCategory(v customizations.PartyVocabulary, raw, current string) (string, error) {
	if current != "" && strings.TrimSpace(raw) == current {
		return current, nil
	}
	code, ok := v.OwnerCategory(raw)
	if !ok || code == "" {
		return "", domain.NewDomainError(domain.ErrCodeInvalidPartyCategory, "the owner type is not a category of the agency's country")
	}
	return code, nil
}

// applyOwnerSettings applies the tax management preference and default commission of an update,
// checked against the values the owner record accepts.
func applyOwnerSettings(owner *ownerDomain.Owner, req UpdateOwnerRequest) error {
	invalid := func(msg string) error { return fmt.Errorf("%w: %s", ownerDomain.ErrInvalidOwner, msg) }
	if req.TaxManagementPreference != nil {
		switch v := strings.TrimSpace(*req.TaxManagementPreference); v {
		case "owner", "agency", "exempt":
			owner.TaxManagementPreference = v
		default:
			return invalid("tax management preference must be owner, agency or exempt")
		}
	}
	if req.DefaultCommissionType != nil {
		switch v := strings.TrimSpace(*req.DefaultCommissionType); v {
		case "percentage", "fixed", "tiered":
			owner.DefaultCommissionType = v
		default:
			return invalid("default commission type must be percentage, fixed or tiered")
		}
	}
	if req.DefaultCommissionValue != nil {
		if *req.DefaultCommissionValue < 0 {
			return invalid("default commission value cannot be negative")
		}
		owner.DefaultCommissionValue = *req.DefaultCommissionValue
	}
	return nil
}

// nonEmpty is nil for an empty string (a create field left out), else its address.
func nonEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

// parsePostalAddress checks a postal address against the agency's country (nil for none).
func parsePostalAddress(v customizations.PartyVocabulary, in *domain.PostalAddress) (*domain.PostalAddress, error) {
	a, ok := v.PostalAddress(in)
	if !ok {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidPostalAddress, "the postal address does not match the agency's country")
	}
	return a, nil
}

// parseLegalForm maps an input to a legal form the agency's country offers ("" for none); current is
// always kept.
func parseLegalForm(v customizations.PartyVocabulary, raw, current string) (string, error) {
	if current != "" && strings.TrimSpace(raw) == current {
		return current, nil
	}
	code, ok := v.LegalForm(raw)
	if !ok {
		return "", domain.NewDomainError(domain.ErrCodeInvalidLegalForm, "the legal form is not one of the agency's country")
	}
	return code, nil
}

// NewOwnerServiceFacade creates a new owner service facade
func NewOwnerServiceFacade(ownerService *OwnerService) *OwnerServiceFacade {
	return &OwnerServiceFacade{
		ownerService: ownerService,
	}
}

// NewOwnerServiceFacadeWithInvitations creates a new owner service facade with invitation support
func NewOwnerServiceFacadeWithInvitations(
	ownerService *OwnerService,
	invitationService OwnerInvitationService,
	logger domain.Logger,
) *OwnerServiceFacade {
	return &OwnerServiceFacade{
		ownerService:      ownerService,
		invitationService: invitationService,
		logger:            logger,
	}
}

// NewOwnerServiceFacadeWithEncryption creates a new owner service facade with encryption and invitation support
func NewOwnerServiceFacadeWithEncryption(
	ownerService *OwnerService,
	invitationService OwnerInvitationService,
	encryptionService OwnerEncryptionServiceInterface,
	logger domain.Logger,
) *OwnerServiceFacade {
	return &OwnerServiceFacade{
		ownerService:      ownerService,
		invitationService: invitationService,
		encryptionService: encryptionService,
		logger:            logger,
	}
}

// CreateOwner creates a new owner using DTOs
func (f *OwnerServiceFacade) CreateOwner(ctx context.Context, req CreateOwnerRequest, userID, tenantID domain.ID) (*OwnerResponse, error) {
	// The owner type and legal form are read with the agency's country vocabulary (codes, old codes,
	// the country's labels and aliases).
	vocabulary, err := customizations.ResolvePartyVocabulary(ctx, f.vocabulary, tenantID)
	if err != nil {
		return nil, err
	}
	ownerType, err := parseOwnerCategory(vocabulary, req.OwnerType, "")
	if err != nil {
		return nil, err
	}
	postalAddress, err := parsePostalAddress(vocabulary, req.PostalAddress)
	if err != nil {
		return nil, err
	}
	legalForm, err := parseLegalForm(vocabulary, req.LegalForm, "")
	if err != nil {
		return nil, err
	}
	taxNumber, err := parseTaxNumber(vocabulary, req.TaxID)
	if err != nil {
		return nil, err
	}

	// Create owner domain entity with appropriate fields based on owner type
	var owner *ownerDomain.Owner
	if domain.IsOrganizationCategory(ownerType) {
		owner = ownerDomain.NewOwner(tenantID, userID, "", "", req.Email, ownerType)
		owner.CompanyName = req.CompanyName
		owner.ManagerName = req.ManagerName
		owner.ManagerSalutation = req.ManagerSalutation
		owner.LegalForm = legalForm
	} else {
		owner = ownerDomain.NewOwner(tenantID, userID, req.FirstName, req.LastName, req.Email, ownerType)
		owner.Salutation = req.Salutation
		// A person's optional designated contact, who receives routine communications (the contact role).
		owner.ManagerName = req.ManagerName
		owner.ManagerSalutation = req.ManagerSalutation
	}

	// Set optional fields
	owner.PostalAddress = postalAddress
	owner.DisplayName = strings.Join(strings.Fields(req.DisplayName), " ")
	owner.Phone = req.Phone
	owner.SecondaryPhone = req.SecondaryPhone
	owner.Status = req.Status
	owner.OwnerCode = req.OwnerCode

	// Handle identity documents - encrypt if encryption service is available
	// Store plaintext temporarily for masking in response
	plaintextPassport := req.PassportNumber
	plaintextNationalID := req.NationalID
	plaintextTaxID := taxNumber

	// The tax number is not an identity document: it goes to the owner's tax profile once the owner exists.
	if req.PassportNumber != "" || req.NationalID != "" {
		// DEBUG: Log identity document processing
		if f.logger != nil {
			f.logger.Info("Processing identity documents for owner",
				domain.Field{Key: "has_encryption_service", Value: f.encryptionService != nil},
				domain.Field{Key: "passport_len", Value: len(req.PassportNumber)},
				domain.Field{Key: "national_id_len", Value: len(req.NationalID)},
			)
		}
		if f.encryptionService != nil {
			// Create identity data struct for encryption
			identityData := &ownerDomain.OwnerIdentityData{
				PassportNumber: req.PassportNumber,
				NationalID:     req.NationalID,
			}

			// Encrypt identity data
			if err := f.encryptionService.EncryptOwnerIdentity(ctx, identityData); err != nil {
				if f.logger != nil {
					f.logger.Error("failed to encrypt owner identity data",
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
				return nil, err
			}

			// Copy encrypted data to owner entity
			owner.PassportNumberEncrypted = identityData.PassportNumberEncrypted
			owner.NationalIDEncrypted = identityData.NationalIDEncrypted
			owner.TaxIDEncrypted = identityData.TaxIDEncrypted
			owner.IdentityKeyVersion = identityData.IdentityKeyVersion

			// IMPORTANT: Clear plaintext fields - only encrypted data should be persisted
			owner.PassportNumber = ""
			owner.NationalID = ""
			owner.TaxID = ""
		} else {
			// No encryption service - identity data cannot be stored
			// Database only supports encrypted columns for identity fields
			if f.logger != nil {
				f.logger.Warn("encryption service not available, identity data will not be stored",
					domain.Field{Key: "has_passport", Value: req.PassportNumber != ""},
					domain.Field{Key: "has_national_id", Value: req.NationalID != ""},
				)
			}
			// Clear plaintext fields - they cannot be persisted without encryption
			owner.PassportNumber = ""
			owner.NationalID = ""
			owner.TaxID = ""
		}
	}

	// Set address if provided
	if req.Address != nil {
		owner.AddressStreet = req.Address.Street
		owner.AddressCity = req.Address.City
		owner.AddressPostalCode = req.Address.PostalCode
		owner.AddressCountry = req.Address.Country
	}

	// Set tax info if provided - simplified for now
	// TODO: Add tax info fields if needed in domain

	// Set metadata
	if req.Metadata != nil {
		owner.Metadata = req.Metadata
	}

	// Set email tracking fields for bulk imports (synthetic email generation)
	if req.OriginalEmail != "" {
		owner.OriginalEmail = req.OriginalEmail
	}
	if req.EmailIsSynthetic {
		owner.EmailIsSynthetic = true
	}

	// Create owner through domain service
	if err := f.ownerService.CreateOwner(ctx, owner); err != nil {
		return nil, err
	}
	if taxNumber != "" {
		if err := f.setTaxNumber(ctx, tenantID, userID, owner.ID, taxNumber); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(req.TaxpayerSubcategory) != "" {
		if err := f.setTaxSubcategory(ctx, tenantID, userID, owner.ID, req.TaxpayerSubcategory); err != nil {
			return nil, err
		}
	}
	// The manager becomes the primary legal representative and contact (the contact of a natural person).
	if f.representatives != nil {
		if err := f.representatives.SyncFromManager(ctx, owner, userID, true, nonEmpty(req.ManagerCapacity)); err != nil {
			return nil, err
		}
	}
	if f.successions != nil {
		opening := SuccessionOpening{}
		if req.SuccessionImport != nil {
			opening = *req.SuccessionImport
		}
		if err := f.successions.EnsureCase(ctx, owner, userID, opening); err != nil {
			return nil, err
		}
		if opening.Verified && f.representatives != nil {
			if err := f.representatives.VerifyMirror(ctx, owner, userID); err != nil {
				return nil, err
			}
		}
	}

	// The portal invitation outcome, returned to the caller: "pending" when it
	// was sent, "failed" (with InvitationError) when it could not be, "" when
	// none was asked for. A failure never fails the create: the owner exists and
	// the invitation can be sent again.
	invitationStatus, invitationError := "", ""
	if req.SendInvitation && f.invitationService == nil {
		invitationStatus, invitationError = "failed", "invitation service not configured"
	}

	// Send invitation if requested and invitation service is available
	if req.SendInvitation {
		if f.invitationService == nil {
			if f.logger != nil {
				f.logger.Warn("invitation service not configured, skipping owner portal invitation",
					domain.Field{Key: "owner_id", Value: owner.ID.String()},
					domain.Field{Key: "email", Value: req.Email},
				)
			}
		}
	}
	if req.SendInvitation && f.invitationService != nil {
		if f.logger != nil {
			f.logger.Info("creating owner portal invitation",
				domain.Field{Key: "owner_id", Value: owner.ID.String()},
				domain.Field{Key: "email", Value: req.Email},
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
			)
		}

		inviteReq := CreateOwnerInvitationRequest{
			Email:     req.Email,
			OwnerID:   owner.ID,
			OwnerType: ownerType,
			InvitedBy: userID,
			TenantID:  tenantID,
		}

		_, err := f.invitationService.CreateOwnerInvitation(ctx, inviteReq)
		if err != nil {
			invitationStatus, invitationError = "failed", err.Error()
			// Log the error but don't fail the owner creation
			// The owner is created, invitation can be resent later
			if f.logger != nil {
				f.logger.Error("failed to send owner invitation",
					domain.Field{Key: "owner_id", Value: owner.ID.String()},
					domain.Field{Key: "email", Value: req.Email},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
		} else {
			if f.logger != nil {
				f.logger.Info("owner portal invitation created successfully",
					domain.Field{Key: "owner_id", Value: owner.ID.String()},
					domain.Field{Key: "email", Value: req.Email},
				)
			}
			invitationStatus = "pending"
			// Mark the owner as having a pending invitation
			owner.MarkInvitationPending()
			// Update the owner to persist the invitation status
			if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
				if f.logger != nil {
					f.logger.Error("failed to update owner invitation status",
						domain.Field{Key: "owner_id", Value: owner.ID.String()},
						domain.Field{Key: "error", Value: err.Error()},
					)
				}
			}
		}
	}

	// Restore plaintext values for response masking (they were cleared before persistence)
	// These are used by domainOwnerToResponse to generate masked fields
	owner.PassportNumber = plaintextPassport
	owner.NationalID = plaintextNationalID
	owner.TaxID = plaintextTaxID

	// Convert to response DTO
	resp := f.domainOwnerToResponse(owner)
	if invitationStatus != "" {
		// "failed" is never stored (the column only holds none/pending/accepted/
		// expired): the owner stays "none" until an invitation is sent.
		resp.InvitationStatus = invitationStatus
		resp.InvitationError = invitationError
	}
	return resp, nil
}

// GetOwner retrieves an owner by ID
func (f *OwnerServiceFacade) GetOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	// DEBUG: Log identity retrieval status
	if f.logger != nil {
		keyVersion := 0
		if owner.IdentityKeyVersion != nil {
			keyVersion = *owner.IdentityKeyVersion
		}
		f.logger.Info("GetOwner: checking identity data",
			domain.Field{Key: "owner_id", Value: ownerID.String()},
			domain.Field{Key: "has_encryption_service", Value: f.encryptionService != nil},
			domain.Field{Key: "has_encrypted_identity", Value: owner.HasEncryptedIdentity()},
			domain.Field{Key: "identity_key_version", Value: keyVersion},
			domain.Field{Key: "passport_encrypted_len", Value: len(owner.PassportNumberEncrypted)},
			domain.Field{Key: "national_id_encrypted_len", Value: len(owner.NationalIDEncrypted)},
			domain.Field{Key: "tax_id_encrypted_len", Value: len(owner.TaxIDEncrypted)},
		)
	}

	// If owner has encrypted identity data and encryption service is available, decrypt for masking
	if f.encryptionService != nil && owner.HasEncryptedIdentity() {
		if f.logger != nil {
			f.logger.Info("GetOwner: attempting decryption",
				domain.Field{Key: "owner_id", Value: ownerID.String()},
			)
		}
		identityData := &ownerDomain.OwnerIdentityData{
			PassportNumberEncrypted: owner.PassportNumberEncrypted,
			NationalIDEncrypted:     owner.NationalIDEncrypted,
			TaxIDEncrypted:          owner.TaxIDEncrypted,
			IdentityKeyVersion:      owner.IdentityKeyVersion,
		}

		// Decrypt identity data for masking in response
		if err := f.encryptionService.DecryptOwnerIdentity(ctx, tenantID, userID, ownerID, identityData); err != nil {
			if f.logger != nil {
				f.logger.Warn("failed to decrypt owner identity data for response",
					domain.Field{Key: "owner_id", Value: ownerID.String()},
					domain.Field{Key: "error", Value: err.Error()},
				)
			}
			// Don't fail the request - just return without identity data
		} else {
			// Copy decrypted values for masking
			owner.PassportNumber = identityData.PassportNumber
			owner.NationalID = identityData.NationalID
			owner.TaxID = identityData.TaxID
			if f.logger != nil {
				f.logger.Info("GetOwner: decryption successful",
					domain.Field{Key: "owner_id", Value: ownerID.String()},
					domain.Field{Key: "passport_len", Value: len(owner.PassportNumber)},
					domain.Field{Key: "national_id_len", Value: len(owner.NationalID)},
					domain.Field{Key: "tax_id_len", Value: len(owner.TaxID)},
				)
			}
		}
	}

	// DEBUG: Log what will be returned
	response := f.domainOwnerToResponse(owner)
	if f.logger != nil {
		f.logger.Info("GetOwner: response prepared",
			domain.Field{Key: "owner_id", Value: ownerID.String()},
			domain.Field{Key: "passport_masked", Value: response.PassportNumberMasked},
			domain.Field{Key: "national_id_masked", Value: response.NationalIDMasked},
			domain.Field{Key: "tax_id_masked", Value: response.TaxIDMasked},
			domain.Field{Key: "has_identity_docs", Value: response.HasIdentityDocs},
		)
	}
	return response, nil
}

// UpdateOwner updates an existing owner
func (f *OwnerServiceFacade) UpdateOwner(ctx context.Context, ownerID domain.ID, req UpdateOwnerRequest, userID, tenantID domain.ID) (*OwnerResponse, error) {
	// Get existing owner
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	
	// Update fields if provided
	if req.FirstName != nil {
		owner.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		owner.LastName = *req.LastName
	}
	if req.CompanyName != nil {
		owner.CompanyName = *req.CompanyName
	}
	if req.ManagerName != nil {
		owner.ManagerName = *req.ManagerName
	}
	if req.Salutation != nil {
		owner.Salutation = *req.Salutation
	}
	if req.ManagerSalutation != nil {
		owner.ManagerSalutation = *req.ManagerSalutation
	}
	if err := applyOwnerSettings(owner, req); err != nil {
		return nil, err
	}
	if req.DisplayName != nil {
		owner.DisplayName = strings.Join(strings.Fields(*req.DisplayName), " ")
	}
	var taxNumber *string
	if req.OwnerType != nil || req.LegalForm != nil || req.TaxID != nil || req.PostalAddress != nil {
		vocabulary, err := customizations.ResolvePartyVocabulary(ctx, f.vocabulary, tenantID)
		if err != nil {
			return nil, err
		}
		if req.OwnerType != nil {
			if owner.OwnerType, err = parseOwnerCategory(vocabulary, *req.OwnerType, owner.OwnerType); err != nil {
				return nil, err
			}
		}
		if req.LegalForm != nil {
			if owner.LegalForm, err = parseLegalForm(vocabulary, *req.LegalForm, owner.LegalForm); err != nil {
				return nil, err
			}
		}
		if req.PostalAddress != nil {
			if owner.PostalAddress, err = parsePostalAddress(vocabulary, req.PostalAddress); err != nil {
				return nil, err
			}
		}
		if req.TaxID != nil {
			n, err := parseTaxNumber(vocabulary, *req.TaxID)
			if err != nil {
				return nil, err
			}
			taxNumber = &n
		}
	}
	// A natural person has no legal form (it is cleared when the owner becomes one).
	if owner.IsPerson() {
		owner.LegalForm = ""
	}
	// Handle contact info updates
	if req.Email != nil || req.Phone != nil || req.SecondaryPhone != nil {
		email := owner.Email
		phone := owner.Phone
		secondaryPhone := owner.SecondaryPhone
		if req.Email != nil {
			email = *req.Email
		}
		if req.Phone != nil {
			phone = *req.Phone
		}
		if req.SecondaryPhone != nil {
			secondaryPhone = *req.SecondaryPhone
		}
		owner.UpdateContactInfo(email, phone, secondaryPhone, userID)
	}
	if req.Status != nil {
		if *req.Status == "active" {
			owner.Activate(userID)
		} else if *req.Status == "inactive" {
			owner.Deactivate(userID)
		}
	}
	
	// Update address if provided
	if req.Address != nil {
		owner.SetAddress(req.Address.Street, req.Address.City, req.Address.PostalCode, req.Address.Country, userID)
	}
	
	// Update tax info if provided - simplified for now
	// TODO: Add tax info fields if needed in domain
	
	// Update metadata
	if req.Metadata != nil {
		owner.Metadata = req.Metadata
	}
	
	// Update owner through domain service
	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		return nil, err
	}
	if taxNumber != nil {
		if err := f.setTaxNumber(ctx, tenantID, userID, owner.ID, *taxNumber); err != nil {
			return nil, err
		}
	}
	if req.TaxpayerSubcategory != nil {
		if err := f.setTaxSubcategory(ctx, tenantID, userID, owner.ID, *req.TaxpayerSubcategory); err != nil {
			return nil, err
		}
	}
	if f.representatives != nil && (req.ManagerName != nil || req.ManagerSalutation != nil || req.ManagerCapacity != nil) {
		if err := f.representatives.SyncFromManager(ctx, owner, userID, false, req.ManagerCapacity); err != nil {
			return nil, err
		}
	}
	if f.successions != nil {
		if err := f.successions.EnsureCase(ctx, owner, userID, SuccessionOpening{}); err != nil {
			return nil, err
		}
	}

	return f.domainOwnerToResponse(owner), nil
}

// DeleteOwner deletes an owner
func (f *OwnerServiceFacade) DeleteOwner(ctx context.Context, ownerID domain.ID, reason string, userID, tenantID domain.ID) error {
	return f.ownerService.DeleteOwner(ctx, tenantID, ownerID)
}

// ListOwners retrieves a paginated list of owners
func (f *OwnerServiceFacade) ListOwners(ctx context.Context, tenantID domain.ID, limit, offset int, search, status, verificationStatus, idVerificationStatus string) (*OwnersResponse, error) {
	return f.ListOwnersByType(ctx, tenantID, limit, offset, search, status, verificationStatus, idVerificationStatus, "")
}

// ListOwnersByType is ListOwners restricted to one owner type when ownerType is set.
func (f *OwnerServiceFacade) ListOwnersByType(ctx context.Context, tenantID domain.ID, limit, offset int, search, status, verificationStatus, idVerificationStatus, ownerType string) (*OwnersResponse, error) {
	filters := ownerDomain.OwnerFilters{
		OwnerType:            ownerDomain.OwnerType(ownerType),
		Page:                 (offset / limit) + 1,
		Limit:                limit,
		Search:               search,
		Status:               status,
		VerificationStatus:   verificationStatus,
		IDVerificationStatus: idVerificationStatus,
	}
	
	result, err := f.ownerService.ListOwners(ctx, tenantID, filters)
	if err != nil {
		return nil, err
	}
	
	// Convert to response DTOs
	owners := make([]OwnerResponse, len(result.Owners))
	for i, owner := range result.Owners {
		owners[i] = *f.domainOwnerToResponse(&owner)
	}
	
	return &OwnersResponse{
		Owners:   owners,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.Limit,
	}, nil
}

// VerifyOwner marks an owner's profile as verified
func (f *OwnerServiceFacade) VerifyOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	owner.Verify(userID)

	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		return nil, err
	}

	return f.domainOwnerToResponse(owner), nil
}

// RejectOwner marks an owner's profile verification as rejected
func (f *OwnerServiceFacade) RejectOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	owner.Reject(userID)

	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		return nil, err
	}

	return f.domainOwnerToResponse(owner), nil
}

// VerifyOwnerIdentity marks an owner's government ID as verified
func (f *OwnerServiceFacade) VerifyOwnerIdentity(ctx context.Context, ownerID, userID, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	owner.VerifyIdentity(userID)

	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		return nil, err
	}

	return f.domainOwnerToResponse(owner), nil
}

// RejectOwnerIdentity marks an owner's government ID as rejected
func (f *OwnerServiceFacade) RejectOwnerIdentity(ctx context.Context, ownerID, userID, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}

	owner.RejectIdentity(userID)

	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		return nil, err
	}

	return f.domainOwnerToResponse(owner), nil
}

// BulkUpdateStatus updates the status of multiple owners
func (f *OwnerServiceFacade) BulkUpdateStatus(ctx context.Context, req BulkStatusUpdateRequest, userID, tenantID domain.ID) (*BulkStatusUpdateResponse, error) {
	results := make([]BulkStatusUpdateResult, 0, len(req.OwnerIDs))
	processed := 0
	failed := 0

	for _, ownerIDStr := range req.OwnerIDs {
		ownerID, err := domain.ParseID(ownerIDStr)
		if err != nil {
			results = append(results, BulkStatusUpdateResult{
				OwnerID: ownerIDStr,
				Status:  "failed",
				Error:   "invalid owner ID format",
			})
			failed++
			continue
		}

		// Get existing owner
		owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
		if err != nil {
			results = append(results, BulkStatusUpdateResult{
				OwnerID: ownerIDStr,
				Status:  "failed",
				Error:   "owner not found",
			})
			failed++
			continue
		}

		// Update status based on request
		if req.Status == "active" {
			owner.Activate(userID)
		} else if req.Status == "inactive" {
			owner.Deactivate(userID)
		}

		// Save the owner
		if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
			results = append(results, BulkStatusUpdateResult{
				OwnerID: ownerIDStr,
				Status:  "failed",
				Error:   err.Error(),
			})
			failed++
			continue
		}

		results = append(results, BulkStatusUpdateResult{
			OwnerID: ownerIDStr,
			Status:  "success",
		})
		processed++
	}

	return &BulkStatusUpdateResponse{
		Processed: processed,
		Failed:    failed,
		Results:   results,
	}, nil
}

// Helper method to convert domain owner to response DTO
func (f *OwnerServiceFacade) domainOwnerToResponse(owner *ownerDomain.Owner) *OwnerResponse {
	response := &OwnerResponse{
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
		Salutation:         domain.SalutationPtr(owner.Salutation),
		ManagerSalutation:  domain.SalutationPtr(owner.ManagerSalutation),
		LegalForm:          owner.LegalForm,
		PostalAddress:      owner.PostalAddress,
		DisplayName:        owner.DisplayName,
		TaxManagementPreference: owner.TaxManagementPreference,
		DefaultCommissionType:   owner.DefaultCommissionType,
		DefaultCommissionValue:  owner.DefaultCommissionValue,
		Email:              owner.Email,
		Phone:              owner.Phone,
		SecondaryPhone:     owner.SecondaryPhone,
		OwnerType:          owner.OwnerType,
		OwnerCode:            owner.OwnerCode,
		Status:               owner.Status,
		VerificationStatus:   owner.VerificationStatus,
		IDVerificationStatus: owner.IDVerificationStatus,
		InvitationStatus:     owner.InvitationStatus,
		HasLinkedUser:        owner.HasLinkedUser(),
		PropertiesCount:      owner.PropertiesCount,
		PrimaryContact:       owner.PrimaryContact,
		// Identity documents - full values (for /full endpoint)
		PassportNumber:  owner.PassportNumber,
		NationalID:      owner.NationalID,
		TaxID:           owner.TaxID,
		HasIdentityDocs: owner.HasIdentityDocuments(),
		// Masked versions (for regular endpoint via RedactedOwnerResponse)
		PassportNumberMasked: owner.GetPassportNumberMasked(),
		NationalIDMasked:     owner.GetNationalIDMasked(),
		TaxIDMasked:          owner.GetTaxIDMasked(),
	}

	// Convert address if any part of it is set
	response.Address = addressResponseOf(owner)

	// Set metadata
	if owner.Metadata != nil {
		response.Metadata = owner.Metadata
	}

	return response
}

// addressResponseOf is the owner's address, or nil when no field is set. Any
// field counts (an owner with only a postal code or a country still has an
// address): returning nil for those made the next update erase them.
func addressResponseOf(owner *ownerDomain.Owner) *AddressResponse {
	if owner.AddressStreet == "" && owner.AddressCity == "" && owner.AddressPostalCode == "" && owner.AddressCountry == "" {
		return nil
	}
	return &AddressResponse{
		Street:     owner.AddressStreet,
		City:       owner.AddressCity,
		PostalCode: owner.AddressPostalCode,
		Country:    owner.AddressCountry,
	}
}

// FindOwnerByCode retrieves an owner by their owner code within a tenant
func (f *OwnerServiceFacade) FindOwnerByCode(ctx context.Context, ownerCode string, tenantID domain.ID) (*OwnerResponse, error) {
	owner, err := f.ownerService.GetOwnerByCode(ctx, tenantID, ownerCode)
	if err != nil {
		return nil, err
	}

	if owner == nil {
		return nil, nil
	}

	return f.domainOwnerToResponse(owner), nil
}

// SendOwnerInvitation sends a portal invitation to an existing owner
func (f *OwnerServiceFacade) SendOwnerInvitation(ctx context.Context, ownerID, userID, tenantID domain.ID) error {
	// Get existing owner
	owner, err := f.ownerService.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return err
	}

	// Check if owner already has linked user
	if owner.HasLinkedUser() {
		return domain.NewValidationError("owner_id", "owner already has portal access")
	}

	// Check if invitation service is available
	if f.invitationService == nil {
		return domain.NewValidationError("invitation_service", "invitation service not configured")
	}

	if f.logger != nil {
		f.logger.Info("sending owner portal invitation",
			domain.Field{Key: "owner_id", Value: owner.ID.String()},
			domain.Field{Key: "email", Value: owner.Email},
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
		)
	}

	inviteReq := CreateOwnerInvitationRequest{
		Email:     owner.Email,
		OwnerID:   owner.ID,
		OwnerType: owner.OwnerType,
		InvitedBy: userID,
		TenantID:  tenantID,
	}

	_, err = f.invitationService.CreateOwnerInvitation(ctx, inviteReq)
	if err != nil {
		if f.logger != nil {
			f.logger.Error("failed to send owner invitation",
				domain.Field{Key: "owner_id", Value: owner.ID.String()},
				domain.Field{Key: "email", Value: owner.Email},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
		return err
	}

	if f.logger != nil {
		f.logger.Info("owner portal invitation sent successfully",
			domain.Field{Key: "owner_id", Value: owner.ID.String()},
			domain.Field{Key: "email", Value: owner.Email},
		)
	}

	// Mark the owner as having a pending invitation
	owner.MarkInvitationPending()
	// Update the owner to persist the invitation status
	if err := f.ownerService.UpdateOwner(ctx, owner); err != nil {
		if f.logger != nil {
			f.logger.Error("failed to update owner invitation status",
				domain.Field{Key: "owner_id", Value: owner.ID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
		// Don't return error - invitation was sent successfully
	}

	return nil
}

// OwnerToResponse converts a domain owner to response DTO (standalone function for use by other modules)
func OwnerToResponse(owner *ownerDomain.Owner) *OwnerResponse {
	response := &OwnerResponse{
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
		Salutation:         domain.SalutationPtr(owner.Salutation),
		ManagerSalutation:  domain.SalutationPtr(owner.ManagerSalutation),
		LegalForm:          owner.LegalForm,
		PostalAddress:      owner.PostalAddress,
		DisplayName:        owner.DisplayName,
		TaxManagementPreference: owner.TaxManagementPreference,
		DefaultCommissionType:   owner.DefaultCommissionType,
		DefaultCommissionValue:  owner.DefaultCommissionValue,
		Email:              owner.Email,
		Phone:              owner.Phone,
		SecondaryPhone:     owner.SecondaryPhone,
		OwnerType:          owner.OwnerType,
		OwnerCode:            owner.OwnerCode,
		Status:               owner.Status,
		VerificationStatus:   owner.VerificationStatus,
		IDVerificationStatus: owner.IDVerificationStatus,
		InvitationStatus:     owner.InvitationStatus,
		HasLinkedUser:        owner.HasLinkedUser(),
		PropertiesCount:      owner.PropertiesCount,
		PrimaryContact:       owner.PrimaryContact,
		// Identity documents - full values (for /full endpoint)
		PassportNumber:  owner.PassportNumber,
		NationalID:      owner.NationalID,
		TaxID:           owner.TaxID,
		HasIdentityDocs: owner.HasIdentityDocuments(),
		// Masked versions (for regular endpoint via RedactedOwnerResponse)
		PassportNumberMasked: owner.GetPassportNumberMasked(),
		NationalIDMasked:     owner.GetNationalIDMasked(),
		TaxIDMasked:          owner.GetTaxIDMasked(),
	}

	// Convert address if any part of it is set
	response.Address = addressResponseOf(owner)

	// Set metadata
	if owner.Metadata != nil {
		response.Metadata = owner.Metadata
	}

	return response
}