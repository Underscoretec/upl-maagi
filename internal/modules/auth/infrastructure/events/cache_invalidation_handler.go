package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

// PermissionCache defines the interface for permission caching
// This is defined here to avoid import cycles with services package
type PermissionCache interface {
	Get(ctx context.Context, userID string) (interface{}, error)
	Set(ctx context.Context, userID, tenantID string, perms interface{}) error
	InvalidateUser(ctx context.Context, userID string) error
	InvalidateAll(ctx context.Context) error
	InvalidateTenant(ctx context.Context, tenantID string) error
}

// CacheInvalidationEvent represents an event that triggers cache invalidation
// This matches the payload structure from the PostgreSQL trigger
type CacheInvalidationEvent struct {
	Operation string  `json:"operation"` // INSERT, UPDATE, DELETE
	Table     string  `json:"table"`     // user_roles, role_permissions
	UserID    *string `json:"user_id"`   // Affected user ID (nil for role changes)
	RoleID    *string `json:"role_id"`   // Affected role ID
	Timestamp string  `json:"timestamp"` // When the change occurred
}

// UserRepository interface for looking up users by role
type UserRepository interface {
	FindUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error)
}

// CacheInvalidationHandler handles cache invalidation events from NATS
type CacheInvalidationHandler struct {
	cache    PermissionCache
	userRepo UserRepository
	logger   *slog.Logger
}

// NewCacheInvalidationHandler creates a new cache invalidation handler
func NewCacheInvalidationHandler(
	cache PermissionCache,
	userRepo UserRepository,
	logger *slog.Logger,
) *CacheInvalidationHandler {
	return &CacheInvalidationHandler{
		cache:    cache,
		userRepo: userRepo,
		logger:   logger,
	}
}

// HandleCacheInvalidation processes a cache invalidation event
func (h *CacheInvalidationHandler) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error {
	var event CacheInvalidationEvent
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		h.logError("failed to unmarshal event", err)
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	h.logInfo("processing cache invalidation",
		"operation", event.Operation,
		"table", event.Table,
		"user_id", event.UserID,
		"role_id", event.RoleID,
	)

	switch {
	case event.UserID != nil && *event.UserID != "":
		// Direct user invalidation - user was assigned/unassigned from a role
		return h.invalidateUser(ctx, *event.UserID)

	case event.RoleID != nil && *event.RoleID != "":
		// Role permissions changed - need to invalidate all users with this role
		return h.invalidateUsersWithRole(ctx, *event.RoleID)

	default:
		// Fallback: invalidate all (should rarely happen)
		h.logWarn("no user_id or role_id in event, invalidating all cache")
		return h.cache.InvalidateAll(ctx)
	}
}

// invalidateUser invalidates cache for a single user
func (h *CacheInvalidationHandler) invalidateUser(ctx context.Context, userID string) error {
	if err := h.cache.InvalidateUser(ctx, userID); err != nil {
		h.logError("failed to invalidate user cache", err, "user_id", userID)
		return fmt.Errorf("failed to invalidate user cache: %w", err)
	}

	h.logInfo("invalidated user cache", "user_id", userID)
	return nil
}

// invalidateUsersWithRole invalidates cache for all users with a specific role
func (h *CacheInvalidationHandler) invalidateUsersWithRole(ctx context.Context, roleID string) error {
	// If we don't have a user repository, we can't expand role to users
	if h.userRepo == nil {
		h.logWarn("no user repository available, cannot expand role to users")
		return nil
	}

	userIDs, err := h.userRepo.FindUserIDsByRoleID(ctx, roleID)
	if err != nil {
		h.logError("failed to find users for role", err, "role_id", roleID)
		return fmt.Errorf("failed to find users for role: %w", err)
	}

	h.logInfo("invalidating cache for users with role",
		"role_id", roleID,
		"user_count", len(userIDs),
	)

	var lastErr error
	invalidatedCount := 0
	for _, userID := range userIDs {
		if err := h.cache.InvalidateUser(ctx, userID); err != nil {
			h.logError("failed to invalidate user cache", err, "user_id", userID)
			lastErr = err
		} else {
			invalidatedCount++
		}
	}

	h.logInfo("completed role-based cache invalidation",
		"role_id", roleID,
		"invalidated_count", invalidatedCount,
		"total_users", len(userIDs),
	)

	return lastErr
}

// Helper logging methods
func (h *CacheInvalidationHandler) logInfo(msg string, keysAndValues ...interface{}) {
	if h.logger != nil {
		h.logger.Info(msg, keysAndValues...)
	}
}

func (h *CacheInvalidationHandler) logWarn(msg string, keysAndValues ...interface{}) {
	if h.logger != nil {
		h.logger.Warn(msg, keysAndValues...)
	}
}

func (h *CacheInvalidationHandler) logError(msg string, err error, keysAndValues ...interface{}) {
	if h.logger != nil {
		args := append([]interface{}{"error", err}, keysAndValues...)
		h.logger.Error(msg, args...)
	}
}

// NATSSubscriber provides methods to subscribe to NATS messages
type NATSSubscriber interface {
	Subscribe(subject string, handler func(ctx context.Context, msg *nats.Msg) error) error
}

// Register registers the handler with a NATS subscriber
// The subscriber should be the inbox consumer that processes events from messaging.event_inbox
func (h *CacheInvalidationHandler) Register(subscriber NATSSubscriber) error {
	return subscriber.Subscribe("authorization.cache.invalidate", h.HandleCacheInvalidation)
}
