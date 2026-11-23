package interfaces

import (
	"context"

	authDomain "maagi/internal/modules/auth/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Simple repository interfaces for the application layer.
// Repository implementations use database.GetDB(ctx, r.db) to automatically
// pick up transactions from context when called within RunInTransaction.
type UserRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error)
	FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
	FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error)
	FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error)
	Create(ctx context.Context, user *userDomain.User) error
	Update(ctx context.Context, user *userDomain.User) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*userDomain.User, error)
	Count(ctx context.Context) (int64, error)
	FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error)
	UpdateLastLoginAt(ctx context.Context, userID domain.ID) error
}

// AuthUserRepository is an alias for UserRepository for backward compatibility
type AuthUserRepository = UserRepository

type RoleRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error)
	FindByName(ctx context.Context, name string) (*userDomain.Role, error)
	FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error)
	Create(ctx context.Context, role *userDomain.Role) error
	Update(ctx context.Context, role *userDomain.Role) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error)
	AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error
	// AttachPermissionByID inserts a row into role_permissions directly,
	// bypassing GORM many2many UPSERT side effects. See Bug #461.
	AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error
	// ListAttachedPermissionIDs reads from role_permissions (no RLS) so it
	// works in any tenant context.
	ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error)
	RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error
	FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error)
}

type SessionRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*authDomain.Session, error)
	FindByToken(ctx context.Context, token string) (*authDomain.Session, error)
	FindByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.Session, error)
	Create(ctx context.Context, session *authDomain.Session) error
	Update(ctx context.Context, session *authDomain.Session) error
	Delete(ctx context.Context, id domain.ID) error
	DeleteByUserID(ctx context.Context, userID domain.ID) error
	DeleteExpired(ctx context.Context) error
	FindActiveSessions(ctx context.Context, userID domain.ID) ([]*authDomain.Session, error)
	Count(ctx context.Context) (int64, error)
	CountByUserID(ctx context.Context, userID domain.ID) (int64, error)
}

type PolicyRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*userDomain.Policy, error)
	FindByResource(ctx context.Context, resource string) ([]*userDomain.Policy, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Policy, error)
	Create(ctx context.Context, policy *userDomain.Policy) error
	Update(ctx context.Context, policy *userDomain.Policy) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*userDomain.Policy, error)
	FindGlobalPolicies(ctx context.Context) ([]*userDomain.Policy, error)
	FindByEffect(ctx context.Context, effect userDomain.PolicyEffect) ([]*userDomain.Policy, error)
}

// TenantRepository provides basic tenant lookup functionality for auth service
type TenantRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error)
}

// PasskeyCredentialRepository manages WebAuthn/Passkey credential persistence
type PasskeyCredentialRepository interface {
	// FindByID retrieves a credential by its ID
	FindByID(ctx context.Context, id domain.ID) (*authDomain.PasskeyCredential, error)

	// FindByCredentialID retrieves a credential by its WebAuthn credential ID (raw bytes)
	FindByCredentialID(ctx context.Context, credentialID []byte) (*authDomain.PasskeyCredential, error)

	// FindByUserID retrieves all credentials for a user
	FindByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.PasskeyCredential, error)

	// FindActiveByUserID retrieves only active credentials for a user
	FindActiveByUserID(ctx context.Context, userID domain.ID) ([]*authDomain.PasskeyCredential, error)

	// FindByUserAndTenant retrieves credentials for a user within a specific tenant
	FindByUserAndTenant(ctx context.Context, userID domain.ID, tenantID domain.ID) ([]*authDomain.PasskeyCredential, error)

	// Create persists a new credential
	Create(ctx context.Context, credential *authDomain.PasskeyCredential) error

	// Update saves changes to an existing credential
	Update(ctx context.Context, credential *authDomain.PasskeyCredential) error

	// Delete removes a credential by ID (hard delete)
	Delete(ctx context.Context, id domain.ID) error

	// Deactivate marks a credential as inactive (soft delete)
	Deactivate(ctx context.Context, id domain.ID) error

	// CountByUserID returns the number of credentials for a user
	CountByUserID(ctx context.Context, userID domain.ID) (int64, error)

	// CountActiveByUserID returns the number of active credentials for a user
	CountActiveByUserID(ctx context.Context, userID domain.ID) (int64, error)
}

// PasskeySessionRepository manages temporary WebAuthn session data (challenges)
type PasskeySessionRepository interface {
	// FindByID retrieves a session by its ID
	FindByID(ctx context.Context, id domain.ID) (*authDomain.PasskeySession, error)

	// FindByChallenge retrieves a session by its challenge string
	FindByChallenge(ctx context.Context, challenge string) (*authDomain.PasskeySession, error)

	// FindByInvitationToken retrieves a session by invitation token (for registration flow)
	FindByInvitationToken(ctx context.Context, token string) (*authDomain.PasskeySession, error)

	// FindByEmail retrieves sessions for an email address (for registration flow)
	FindByEmail(ctx context.Context, email string) ([]*authDomain.PasskeySession, error)

	// Create persists a new session
	Create(ctx context.Context, session *authDomain.PasskeySession) error

	// Delete removes a session by ID
	Delete(ctx context.Context, id domain.ID) error

	// DeleteByChallenge removes a session by its challenge
	DeleteByChallenge(ctx context.Context, challenge string) error

	// DeleteExpired removes all expired sessions
	DeleteExpired(ctx context.Context) (int64, error)

	// DeleteByInvitationToken removes sessions associated with an invitation token
	DeleteByInvitationToken(ctx context.Context, token string) error
}

// OTPRepository manages OTP code persistence for SMS-based authentication
type OTPRepository interface {
	// Create persists a new OTP code
	Create(ctx context.Context, otp *authDomain.OTP) error

	// FindBySessionID retrieves an OTP by its session ID
	FindBySessionID(ctx context.Context, sessionID string) (*authDomain.OTP, error)

	// FindByPhoneAndCode retrieves an OTP by phone number and code (for validation)
	FindByPhoneAndCode(ctx context.Context, phoneNumber, code string) (*authDomain.OTP, error)

	// FindLatestByPhone retrieves the most recent OTP for a phone number
	FindLatestByPhone(ctx context.Context, phoneNumber string) (*authDomain.OTP, error)

	// Update saves changes to an existing OTP (e.g., increment attempts, mark used)
	Update(ctx context.Context, otp *authDomain.OTP) error

	// CountByPhoneInLastHour returns the number of OTPs sent to a phone in the last hour
	CountByPhoneInLastHour(ctx context.Context, phoneNumber string) (int64, error)

	// DeleteExpired removes all expired and used OTPs (cleanup)
	DeleteExpired(ctx context.Context) (int64, error)
}

// PasswordResetTokenRepository manages password reset token persistence
type PasswordResetTokenRepository interface {
	// Create persists a new password reset token
	Create(ctx context.Context, token *authDomain.PasswordResetToken) error

	// FindByID retrieves a token by its ID
	FindByID(ctx context.Context, id domain.ID) (*authDomain.PasswordResetToken, error)

	// FindByTokenHash retrieves a token by its bcrypt hash
	// Note: The service layer hashes the plain token before calling this method
	FindByTokenHash(ctx context.Context, tokenHash string) (*authDomain.PasswordResetToken, error)

	// FindActiveByUserID retrieves the most recent active (unused, unexpired) token for a user
	FindActiveByUserID(ctx context.Context, userID domain.ID) (*authDomain.PasswordResetToken, error)

	// FindRecentUnusedTokens retrieves recent unused tokens for validation
	// This is needed because bcrypt hashes can't be queried directly - we need to fetch
	// candidates and verify against them
	FindRecentUnusedTokens(ctx context.Context, limit int) ([]*authDomain.PasswordResetToken, error)

	// Update saves changes to an existing token (e.g., increment attempts, mark used)
	Update(ctx context.Context, token *authDomain.PasswordResetToken) error

	// MarkUsed marks a token as used by setting UsedAt timestamp
	MarkUsed(ctx context.Context, id domain.ID) error

	// InvalidateAllForUser marks all active tokens for a user as used (invalidates them)
	// Called when a new reset is requested or when password is changed
	InvalidateAllForUser(ctx context.Context, userID domain.ID) error

	// CountByEmailInLastHour returns the number of reset tokens created for an email in the last hour
	// Used for rate limiting
	CountByEmailInLastHour(ctx context.Context, email string) (int64, error)

	// DeleteExpired removes all expired tokens (cleanup job)
	DeleteExpired(ctx context.Context) (int64, error)
}