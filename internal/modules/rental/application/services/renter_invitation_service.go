package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterInvitationService defines the interface for managing renter portal invitations
// This allows renters (especially those from bulk imports) to receive portal access
type RenterInvitationService interface {
	// SendInvitation sends a portal access invitation to a renter
	SendInvitation(ctx context.Context, req SendRenterInvitationRequest) (*RenterInvitationResult, error)

	// ValidateInvitation validates an invitation token and returns renter details
	ValidateInvitation(ctx context.Context, token string) (*RenterInvitationDetails, error)

	// AcceptInvitation processes invitation acceptance and links a user account
	AcceptInvitation(ctx context.Context, req AcceptRenterInvitationRequest) error

	// CancelInvitation cancels a pending invitation
	CancelInvitation(ctx context.Context, renterID, tenantID domain.ID) error

	// ResendInvitation resends an invitation to a renter (generates new token)
	ResendInvitation(ctx context.Context, renterID, tenantID, sentBy domain.ID) (*RenterInvitationResult, error)

	// ListInvitations lists renters that have (or had) a portal invitation —
	// i.e. InvitationStatus != "none" — for the unified invitation read surface
	// (GET /api/v1/invitations). status, when non-empty, filters by the
	// renter's invitation_status (pending|accepted|expired|cancelled).
	ListInvitations(ctx context.Context, tenantID domain.ID, status string) ([]RenterInvitationSummary, error)
}

// RenterInvitationSummary is one renter-party invitation row for the unified
// invitation read surface.
type RenterInvitationSummary struct {
	RenterID  domain.ID
	Email     string
	Name      string
	Status    string
	SentAt    *time.Time
	ExpiresAt *time.Time
}

// SendRenterInvitationRequest represents the request to send a renter invitation
type SendRenterInvitationRequest struct {
	RenterID domain.ID `json:"renter_id"`
	TenantID domain.ID `json:"-"` // Set from authenticated context
	SentBy   domain.ID `json:"-"` // Set from authenticated context
}

// AcceptRenterInvitationRequest represents the request to accept a renter invitation
type AcceptRenterInvitationRequest struct {
	Token    string    `json:"token" binding:"required"`
	UserID   domain.ID `json:"user_id"` // The user account to link
	TenantID domain.ID `json:"-"`       // Set from context or looked up from token
}

// RenterInvitationResult represents the result of sending an invitation
type RenterInvitationResult struct {
	RenterID  domain.ID `json:"renter_id"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	SentAt    time.Time `json:"sent_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// RenterInvitationDetails represents invitation details for validation
type RenterInvitationDetails struct {
	RenterID   domain.ID `json:"renter_id"`
	TenantID   domain.ID `json:"tenant_id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	Phone      string    `json:"phone"`
	RenterType string    `json:"renter_type"`
	ExpiresAt  time.Time `json:"expires_at"`
	IsExpired  bool      `json:"is_expired"`
}

// RenterInvitationEventPublisher publishes domain events for renter invitation lifecycle
type RenterInvitationEventPublisher interface {
	PublishInvitationSent(ctx context.Context, renter *rentalDomain.RenterProfile, sentBy domain.ID, isResend bool)
	PublishInvitationAccepted(ctx context.Context, renter *rentalDomain.RenterProfile, userID domain.ID)
	PublishInvitationCancelled(ctx context.Context, renter *rentalDomain.RenterProfile, cancelledBy domain.ID)
}

// DefaultRenterInvitationService is the default implementation of RenterInvitationService
// It stores invitation tokens directly in the renter entity
type DefaultRenterInvitationService struct {
	renterRepo      rentalDomain.RenterProfileRepository
	emailService    RenterInvitationEmailService
	tenantLookup    RenterTenantLookup
	eventPublisher  RenterInvitationEventPublisher
	logger          domain.Logger
	baseURL         string
	tokenExpiration time.Duration
}

// RenterInvitationEmailService defines the interface for sending renter invitation emails
type RenterInvitationEmailService interface {
	SendRenterInvitationEmail(ctx context.Context, email, invitationURL, renterName, agencyName, locale string) error
}

// RenterTenantLookup resolves tenant metadata (language, name) without importing the tenant module
type RenterTenantLookup interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)
	GetTenantName(ctx context.Context, tenantID domain.ID) (string, error)
}

// NewDefaultRenterInvitationService creates a new default renter invitation service
func NewDefaultRenterInvitationService(
	renterRepo rentalDomain.RenterProfileRepository,
	emailService RenterInvitationEmailService,
	logger domain.Logger,
	baseURL string,
	opts ...func(*DefaultRenterInvitationService),
) *DefaultRenterInvitationService {
	s := &DefaultRenterInvitationService{
		renterRepo:      renterRepo,
		emailService:    emailService,
		logger:          logger,
		baseURL:         baseURL,
		tokenExpiration: 7 * 24 * time.Hour, // 7 days default expiration
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// WithRenterTenantLookup sets the tenant lookup for resolving agency name and language
func WithRenterTenantLookup(lookup RenterTenantLookup) func(*DefaultRenterInvitationService) {
	return func(s *DefaultRenterInvitationService) {
		s.tenantLookup = lookup
	}
}

// WithRenterEventPublisher sets the event publisher for invitation lifecycle events
func WithRenterEventPublisher(pub RenterInvitationEventPublisher) func(*DefaultRenterInvitationService) {
	return func(s *DefaultRenterInvitationService) {
		s.eventPublisher = pub
	}
}

// resolveTenantLocale returns the tenant's primary language, defaulting to "en"
func (s *DefaultRenterInvitationService) resolveTenantLocale(ctx context.Context, tenantID domain.ID) string {
	if s.tenantLookup != nil && !tenantID.IsEmpty() {
		if lang, err := s.tenantLookup.GetPrimaryLanguage(ctx, tenantID); err == nil && lang != "" {
			return lang
		}
	}
	return "en"
}

// resolveTenantName returns the tenant's display name
func (s *DefaultRenterInvitationService) resolveTenantName(ctx context.Context, tenantID domain.ID) string {
	if s.tenantLookup != nil && !tenantID.IsEmpty() {
		if name, err := s.tenantLookup.GetTenantName(ctx, tenantID); err == nil && name != "" {
			return name
		}
	}
	return ""
}

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate secure token: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

// SendInvitation sends a portal access invitation to a renter
func (s *DefaultRenterInvitationService) SendInvitation(ctx context.Context, req SendRenterInvitationRequest) (*RenterInvitationResult, error) {
	s.logger.Info("Sending renter invitation",
		domain.Field{Key: "renter_id", Value: req.RenterID.String()},
		domain.Field{Key: "tenant_id", Value: req.TenantID.String()})

	// Get the renter
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, req.RenterID, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("renter not found: %w", err)
	}

	// Check if renter can receive invitation
	if !renter.CanReceiveInvitation() {
		if renter.HasLinkedUser() {
			return nil, fmt.Errorf("renter already has a linked user account")
		}
		if renter.InvitationStatus == "pending" {
			return nil, fmt.Errorf("renter already has a pending invitation")
		}
		return nil, fmt.Errorf("renter cannot receive invitation in current state")
	}

	// Generate secure token
	token, err := generateSecureToken()
	if err != nil {
		return nil, err
	}

	// Calculate expiration
	expiresAt := time.Now().Add(s.tokenExpiration)

	// Update renter with invitation details
	if err := renter.SendInvitation(token, expiresAt, req.SentBy); err != nil {
		return nil, fmt.Errorf("failed to set invitation on renter: %w", err)
	}

	// Save the renter
	if err := s.renterRepo.Update(ctx, renter); err != nil {
		return nil, fmt.Errorf("failed to save renter invitation: %w", err)
	}

	// Resolve tenant locale and name for localized email
	locale := s.resolveTenantLocale(ctx, req.TenantID)
	agencyName := s.resolveTenantName(ctx, req.TenantID)

	// Send invitation email
	invitationURL := fmt.Sprintf("%s/invitations/accept?token=%s&lang=%s", s.baseURL, token, locale)
	if s.emailService != nil {
		if err := s.emailService.SendRenterInvitationEmail(ctx, renter.Email, invitationURL, renter.AddressedAs(locale, domain.PartyTitlesShown(ctx, req.TenantID)), agencyName, locale); err != nil {
			s.logger.Warn("Failed to send invitation email, invitation still valid",
				domain.Field{Key: "renter_id", Value: req.RenterID.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Publish domain event (fire-and-forget, don't block on failure)
	if s.eventPublisher != nil {
		s.eventPublisher.PublishInvitationSent(ctx, renter, req.SentBy, false)
	}

	return &RenterInvitationResult{
		RenterID:  renter.ID,
		Email:     renter.Email,
		Status:    renter.InvitationStatus,
		SentAt:    *renter.InvitationSentAt,
		ExpiresAt: *renter.InvitationExpiresAt,
	}, nil
}

// ValidateInvitation validates an invitation token and returns renter details
func (s *DefaultRenterInvitationService) ValidateInvitation(ctx context.Context, token string) (*RenterInvitationDetails, error) {
	s.logger.Info("Validating renter invitation token")

	// Find renter by invitation token
	renter, err := s.renterRepo.GetByInvitationToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid invitation token")
	}

	// Check if invitation is still valid
	if renter.InvitationStatus != "pending" {
		return nil, fmt.Errorf("invitation is no longer valid")
	}

	isExpired := renter.IsInvitationExpired()
	if isExpired {
		// Mark as expired
		renter.ExpireInvitation()
		_ = s.renterRepo.Update(ctx, renter) // Best effort
		return nil, fmt.Errorf("invitation has expired")
	}

	return &RenterInvitationDetails{
		RenterID:   renter.ID,
		TenantID:   renter.TenantID,
		Email:      renter.Email,
		FullName:   renter.FullName,
		Phone:      renter.Phone,
		RenterType: string(renter.RenterType),
		ExpiresAt:  *renter.InvitationExpiresAt,
		IsExpired:  false,
	}, nil
}

// AcceptInvitation processes invitation acceptance and links a user account
func (s *DefaultRenterInvitationService) AcceptInvitation(ctx context.Context, req AcceptRenterInvitationRequest) error {
	s.logger.Info("Accepting renter invitation",
		domain.Field{Key: "user_id", Value: req.UserID.String()})

	// Find renter by invitation token
	renter, err := s.renterRepo.GetByInvitationToken(ctx, req.Token)
	if err != nil {
		return fmt.Errorf("invalid invitation token")
	}

	// Check if invitation is still valid
	if renter.InvitationStatus != "pending" {
		return fmt.Errorf("invitation is no longer valid")
	}

	if renter.IsInvitationExpired() {
		renter.ExpireInvitation()
		_ = s.renterRepo.Update(ctx, renter)
		return fmt.Errorf("invitation has expired")
	}

	// Link the user account
	if err := renter.LinkUserAccount(req.UserID); err != nil {
		return fmt.Errorf("failed to link user account: %w", err)
	}

	// Clear the invitation token for security
	renter.InvitationToken = ""

	// Save the renter
	if err := s.renterRepo.Update(ctx, renter); err != nil {
		return fmt.Errorf("failed to save renter: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		s.eventPublisher.PublishInvitationAccepted(ctx, renter, req.UserID)
	}

	s.logger.Info("Renter invitation accepted successfully",
		domain.Field{Key: "renter_id", Value: renter.ID.String()},
		domain.Field{Key: "user_id", Value: req.UserID.String()})

	return nil
}

// ListInvitations lists renters that have (or had) a portal invitation, for
// the unified invitation read surface. It pages through ListWithFilters with a
// generous limit rather than exposing a dedicated repository query, mirroring
// how small the renter-invitation surface is expected to stay.
func (s *DefaultRenterInvitationService) ListInvitations(ctx context.Context, tenantID domain.ID, status string) ([]RenterInvitationSummary, error) {
	const listLimit = 500

	renters, err := s.renterRepo.ListWithFilters(ctx, tenantID, &rentalDomain.RenterListFilters{}, 0, listLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to list renters: %w", err)
	}

	summaries := make([]RenterInvitationSummary, 0, len(renters))
	for _, renter := range renters {
		if renter.InvitationStatus == "" || renter.InvitationStatus == "none" {
			continue
		}
		if status != "" && renter.InvitationStatus != status {
			continue
		}
		summaries = append(summaries, RenterInvitationSummary{
			RenterID:  renter.ID,
			Email:     renter.Email,
			Name:      strings.TrimSpace(renter.DisplayName()),
			Status:    renter.InvitationStatus,
			SentAt:    renter.InvitationSentAt,
			ExpiresAt: renter.InvitationExpiresAt,
		})
	}

	return summaries, nil
}

// CancelInvitation cancels a pending invitation
func (s *DefaultRenterInvitationService) CancelInvitation(ctx context.Context, renterID, tenantID domain.ID) error {
	s.logger.Info("Cancelling renter invitation",
		domain.Field{Key: "renter_id", Value: renterID.String()})

	// Get the renter
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return fmt.Errorf("renter not found: %w", err)
	}

	// Cancel the invitation
	if err := renter.CancelInvitation(); err != nil {
		return err
	}

	// Save the renter
	if err := s.renterRepo.Update(ctx, renter); err != nil {
		return fmt.Errorf("failed to save renter: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		s.eventPublisher.PublishInvitationCancelled(ctx, renter, tenantID)
	}

	return nil
}

// ResendInvitation resends an invitation to a renter (generates new token)
func (s *DefaultRenterInvitationService) ResendInvitation(ctx context.Context, renterID, tenantID, sentBy domain.ID) (*RenterInvitationResult, error) {
	s.logger.Info("Resending renter invitation",
		domain.Field{Key: "renter_id", Value: renterID.String()})

	// Get the renter
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("renter not found: %w", err)
	}

	// Cannot resend if already linked to a user account
	if renter.HasLinkedUser() {
		return nil, fmt.Errorf("renter already has a linked user account")
	}

	// Generate new token (replaces any existing pending invitation)
	token, err := generateSecureToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(s.tokenExpiration)

	// Reset status before calling SendInvitation, since resend is explicitly
	// allowed for pending invitations but the domain method guards against it
	if renter.InvitationStatus == "pending" {
		renter.InvitationStatus = "none"
	}
	if err := renter.SendInvitation(token, expiresAt, sentBy); err != nil {
		return nil, fmt.Errorf("failed to set invitation on renter: %w", err)
	}

	// Save the renter
	if err := s.renterRepo.Update(ctx, renter); err != nil {
		return nil, fmt.Errorf("failed to save renter invitation: %w", err)
	}

	// Resolve tenant locale and name for localized email
	locale := s.resolveTenantLocale(ctx, tenantID)
	agencyName := s.resolveTenantName(ctx, tenantID)

	// Send invitation email
	invitationURL := fmt.Sprintf("%s/invitations/accept?token=%s&lang=%s", s.baseURL, token, locale)
	if s.emailService != nil {
		if err := s.emailService.SendRenterInvitationEmail(ctx, renter.Email, invitationURL, renter.AddressedAs(locale, domain.PartyTitlesShown(ctx, tenantID)), agencyName, locale); err != nil {
			s.logger.Warn("Failed to send invitation email, invitation still valid",
				domain.Field{Key: "renter_id", Value: renterID.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Publish domain event (resend)
	if s.eventPublisher != nil {
		s.eventPublisher.PublishInvitationSent(ctx, renter, sentBy, true)
	}

	return &RenterInvitationResult{
		RenterID:  renter.ID,
		Email:     renter.Email,
		Status:    renter.InvitationStatus,
		SentAt:    *renter.InvitationSentAt,
		ExpiresAt: *renter.InvitationExpiresAt,
	}, nil
}
