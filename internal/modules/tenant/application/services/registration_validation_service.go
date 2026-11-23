package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	sharedRepos "maagi/internal/shared/repositories"
)

// TenantSlugReader is the narrow read port the validation service uses to check
// organization-slug availability, replacing the retired direct *gorm.DB query.
// Implemented by the sqlc tenant repository (ExistsBySlug).
type TenantSlugReader interface {
	ExistsBySlug(ctx context.Context, slug string) (bool, error)
}

// RegistrationValidationService validates registration requests
type RegistrationValidationService struct {
	tenantRepo tenantDomain.TenantRepository
	userRepo   sharedRepos.UserRepository
	slugReader TenantSlugReader
	logger     domain.Logger
}

// NewRegistrationValidationService creates a new registration validation service
func NewRegistrationValidationService(
	tenantRepo tenantDomain.TenantRepository,
	userRepo sharedRepos.UserRepository,
	slugReader TenantSlugReader,
	logger domain.Logger,
) *RegistrationValidationService {
	return &RegistrationValidationService{
		tenantRepo: tenantRepo,
		userRepo:   userRepo,
		slugReader: slugReader,
		logger:     logger,
	}
}

// ValidationResult represents the result of a validation check
type ValidationResult struct {
	Valid       bool     `json:"valid"`
	Available   bool     `json:"available"`
	Errors      []string `json:"errors,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
	Message     string   `json:"message,omitempty"`
}

// ValidateEmailRequest represents email validation request
type ValidateEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ValidateOrganizationRequest represents organization validation request
type ValidateOrganizationRequest struct {
	OrganizationName string `json:"organization_name" binding:"required,min=2,max=100"`
	OrganizationSlug string `json:"organization_slug" binding:"required,min=3,max=50"`
}

// ValidateEmail checks if an email is available for registration
func (s *RegistrationValidationService) ValidateEmail(ctx context.Context, req ValidateEmailRequest) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Available:   true,
		Errors:      []string{},
		Suggestions: []string{},
	}

	// Basic email format validation
	if !strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".") {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, "Invalid email format")
		result.Message = "Please provide a valid email address"
		return result, nil
	}

	// Create email domain object using NewEmail
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, "Invalid email format")
		result.Message = "Please provide a valid email address"
		return result, nil
	}

	// Check if email already exists (global check across all tenants)
	existingUser, err := s.userRepo.FindByEmailGlobal(ctx, email)
	if err == nil && existingUser != nil {
		result.Available = false
		result.Errors = append(result.Errors, "Email already registered")
		result.Message = "This email is already associated with an account. Please use a different email or try logging in."
		return result, nil
	}

	// Check for disposable email domains
	if s.isDisposableEmail(email.String()) {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, "Disposable email addresses are not allowed")
		result.Message = "Please use a business or personal email address"
		return result, nil
	}

	// Check for common typos in popular domains
	suggestions := s.suggestEmailCorrections(email.String())
	if len(suggestions) > 0 {
		result.Suggestions = suggestions
		result.Message = "Did you mean one of these email addresses?"
	} else {
		result.Message = "Email is available for registration"
	}

	s.logger.Info("Email validation completed",
		domain.Field{Key: "email", Value: email.String()},
		domain.Field{Key: "available", Value: result.Available})

	return result, nil
}

// ValidateOrganization checks if organization name and slug are available
func (s *RegistrationValidationService) ValidateOrganization(ctx context.Context, req ValidateOrganizationRequest) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Available:   true,
		Errors:      []string{},
		Suggestions: []string{},
	}

	// Validate organization name
	if len(req.OrganizationName) < 2 {
		result.Valid = false
		result.Errors = append(result.Errors, "Organization name must be at least 2 characters")
	}

	if len(req.OrganizationName) > 100 {
		result.Valid = false
		result.Errors = append(result.Errors, "Organization name must not exceed 100 characters")
	}

	// Validate slug format
	if !s.isValidSlug(req.OrganizationSlug) {
		result.Valid = false
		result.Errors = append(result.Errors, "Organization slug must contain only lowercase letters, numbers, and hyphens")
	}

	if len(req.OrganizationSlug) < 3 {
		result.Valid = false
		result.Errors = append(result.Errors, "Organization slug must be at least 3 characters")
	}

	if len(req.OrganizationSlug) > 50 {
		result.Valid = false
		result.Errors = append(result.Errors, "Organization slug must not exceed 50 characters")
	}

	// Check for reserved slugs
	if s.isReservedSlug(req.OrganizationSlug) {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, "This organization name is reserved")
		result.Message = "Please choose a different organization name"
		return result, nil
	}

	// Check if slug already exists
	slugAvailable, err := s.isSlugAvailable(ctx, req.OrganizationSlug)
	if err != nil {
		s.logger.Error("Failed to check slug availability",
			domain.Field{Key: "slug", Value: req.OrganizationSlug},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to validate organization slug: %w", err)
	}

	if !slugAvailable {
		result.Available = false
		result.Errors = append(result.Errors, "Organization slug is already taken")

		// Generate suggestions
		suggestions := s.generateSlugSuggestions(req.OrganizationSlug)
		result.Suggestions = suggestions
		result.Message = "This organization name is already taken. Here are some alternatives:"
	} else {
		result.Message = "Organization name is available"
	}

	s.logger.Info("Organization validation completed",
		domain.Field{Key: "organization_name", Value: req.OrganizationName},
		domain.Field{Key: "slug", Value: req.OrganizationSlug},
		domain.Field{Key: "available", Value: result.Available})

	return result, nil
}

// isValidSlug checks if a slug matches the required format
func (s *RegistrationValidationService) isValidSlug(slug string) bool {
	// Slug must be lowercase alphanumeric with hyphens
	slugRegex := regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	return slugRegex.MatchString(slug)
}

// isReservedSlug checks if a slug is reserved for system use
func (s *RegistrationValidationService) isReservedSlug(slug string) bool {
	reservedSlugs := []string{
		"admin", "api", "app", "assets", "auth", "blog", "cdn", "dashboard",
		"dev", "docs", "help", "home", "images", "login", "logout", "mail",
		"maagi", "maagi-system", "marketing", "media", "public", "root",
		"security", "signup", "static", "support", "system", "test", "www",
		"staging", "production", "beta", "alpha", "demo", "sandbox",
	}

	slugLower := strings.ToLower(slug)
	for _, reserved := range reservedSlugs {
		if slugLower == reserved {
			return true
		}
	}

	return false
}

// isSlugAvailable checks if a slug is available in the database
func (s *RegistrationValidationService) isSlugAvailable(ctx context.Context, slug string) (bool, error) {
	exists, err := s.slugReader.ExistsBySlug(ctx, slug)
	if err != nil {
		return false, err
	}
	return !exists, nil
}

// generateSlugSuggestions generates alternative slug suggestions
func (s *RegistrationValidationService) generateSlugSuggestions(slug string) []string {
	suggestions := []string{}

	// Add numeric suffixes
	for i := 1; i <= 3; i++ {
		suggestions = append(suggestions, fmt.Sprintf("%s-%d", slug, i))
	}

	// Add common suffixes
	suffixes := []string{"agency", "realty", "properties", "group"}
	for _, suffix := range suffixes {
		suggestions = append(suggestions, fmt.Sprintf("%s-%s", slug, suffix))
	}

	return suggestions[:5] // Return top 5 suggestions
}

// isDisposableEmail checks if email is from a disposable email provider
func (s *RegistrationValidationService) isDisposableEmail(email string) bool {
	// Common disposable email domains
	disposableDomains := []string{
		"tempmail.com", "10minutemail.com", "guerrillamail.com", "mailinator.com",
		"throwaway.email", "temp-mail.org", "fakeinbox.com", "trashmail.com",
		"yopmail.com", "getnada.com", "maildrop.cc", "sharklasers.com",
	}

	emailLower := strings.ToLower(email)
	for _, domain := range disposableDomains {
		if strings.Contains(emailLower, "@"+domain) {
			return true
		}
	}

	return false
}

// suggestEmailCorrections suggests corrections for common email typos
func (s *RegistrationValidationService) suggestEmailCorrections(email string) []string {
	suggestions := []string{}

	// Common typos for popular domains
	typoMap := map[string]string{
		"@gmial.com":    "@gmail.com",
		"@gmai.com":     "@gmail.com",
		"@gmil.com":     "@gmail.com",
		"@yahooo.com":   "@yahoo.com",
		"@yaho.com":     "@yahoo.com",
		"@hotmial.com":  "@hotmail.com",
		"@hotmai.com":   "@hotmail.com",
		"@outlok.com":   "@outlook.com",
		"@outloo.com":   "@outlook.com",
		"@iclou.com":    "@icloud.com",
		"@icloud.co":    "@icloud.com",
	}

	emailLower := strings.ToLower(email)
	for typo, correct := range typoMap {
		if strings.Contains(emailLower, typo) {
			corrected := strings.Replace(emailLower, typo, correct, 1)
			suggestions = append(suggestions, corrected)
		}
	}

	return suggestions
}

// RegistrationRequest represents a complete registration request (simplified version)
type RegistrationRequest struct {
	OrganizationName string
	OrganizationSlug string
	AdminEmail       string
	PlanType         string
	AgreeToTerms     bool
	AgreeToPrivacy   bool
}

// ValidateCompleteRegistration validates the complete registration request
func (s *RegistrationValidationService) ValidateCompleteRegistration(ctx context.Context, req *RegistrationRequest) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:       true,
		Available:   true,
		Errors:      []string{},
		Suggestions: []string{},
	}

	// Validate email
	emailResult, err := s.ValidateEmail(ctx, ValidateEmailRequest{Email: req.AdminEmail})
	if err != nil {
		return nil, err
	}

	if !emailResult.Available {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, emailResult.Errors...)
	}

	// Validate organization
	orgResult, err := s.ValidateOrganization(ctx, ValidateOrganizationRequest{
		OrganizationName: req.OrganizationName,
		OrganizationSlug: req.OrganizationSlug,
	})
	if err != nil {
		return nil, err
	}

	if !orgResult.Available || !orgResult.Valid {
		result.Valid = false
		result.Available = false
		result.Errors = append(result.Errors, orgResult.Errors...)
		result.Suggestions = append(result.Suggestions, orgResult.Suggestions...)
	}

	// Validate terms agreement
	if !req.AgreeToTerms {
		result.Valid = false
		result.Errors = append(result.Errors, "You must agree to the terms of service")
	}

	if !req.AgreeToPrivacy {
		result.Valid = false
		result.Errors = append(result.Errors, "You must agree to the privacy policy")
	}

	// Validate plan type
	validPlans := []string{"starter", "professional", "enterprise"}
	planValid := false
	for _, plan := range validPlans {
		if req.PlanType == plan {
			planValid = true
			break
		}
	}
	if !planValid {
		result.Valid = false
		result.Errors = append(result.Errors, "Invalid plan type selected")
	}

	if result.Valid && result.Available {
		result.Message = "Registration data is valid and ready to submit"
	} else {
		result.Message = "Please correct the errors below"
	}

	return result, nil
}