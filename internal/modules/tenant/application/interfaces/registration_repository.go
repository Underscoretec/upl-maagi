package interfaces

import (
	"context"
	"time"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// RegistrationRepository handles persistence operations for self-service registrations
type RegistrationRepository interface {
	// Create creates a new registration record
	Create(ctx context.Context, registration *tenantDomain.Registration) error

	// FindByID retrieves a registration by its ID
	FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Registration, error)

	// UpdateStatus updates the status of a registration
	UpdateStatus(ctx context.Context, id domain.ID, status tenantDomain.RegistrationStatus, resultData map[string]interface{}) error

	// FindPendingExpired finds registrations that are pending and have expired
	FindPendingExpired(ctx context.Context) ([]*tenantDomain.Registration, error)

	// CountByIPAddress counts registrations from a specific IP address within a time window
	CountByIPAddress(ctx context.Context, ipAddress string, since time.Time) (int, error)

	// CountByEmail counts registrations for a specific email within a time window
	CountByEmail(ctx context.Context, email string, since time.Time) (int, error)
}