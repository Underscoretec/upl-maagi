package services

import (
	"context"
	"errors"
	"fmt"

	"maagi/internal/shared/domain"
)

// EntitlementService enforces per-plan subscription limits (plans/RBAC S3): count
// quotas (users/properties/owners/renters/vendors/custom_roles), per-plan module
// toggles, and storage (a tracked used_bytes counter with an atomic reserve).
//
// It holds the business rules (comparisons, error mapping) and is driver-free —
// all DB access goes through EntitlementStore (implemented in infrastructure).
type EntitlementService struct {
	store EntitlementStore
}

// EntitlementStore is the driver-free persistence port the service depends on.
// Limits come from config.plan_quotas / config.plan_modules keyed by the tenant's
// plan; a nil limit = unlimited; an absent module row = disabled.
type EntitlementStore interface {
	// ModuleEnabled reports whether module_code is enabled for the tenant's plan.
	ModuleEnabled(ctx context.Context, tenantID domain.ID, moduleCode string) (bool, error)
	// QuotaLimit returns the plan's cap for quota_key (nil = unlimited / not configured).
	QuotaLimit(ctx context.Context, tenantID domain.ID, quotaKey string) (*int64, error)
	// ReserveStorage atomically reserves n bytes; reserved=false means it would
	// exceed the cap (no change made). Implementations MUST be race-free.
	ReserveStorage(ctx context.Context, tenantID domain.ID, n int64) (reserved bool, err error)
	// ReleaseStorage returns n bytes to the counter (clamped at zero).
	ReleaseStorage(ctx context.Context, tenantID domain.ID, n int64) error
	// StorageUsed returns the tenant's current used bytes.
	StorageUsed(ctx context.Context, tenantID domain.ID) (int64, error)
	// ReconcileStorage recomputes the tenant's used_bytes from the authoritative
	// file rows (safety-net), truing up any drift.
	ReconcileStorage(ctx context.Context, tenantID domain.ID) error
}

// NewEntitlementService constructs the service over an EntitlementStore.
func NewEntitlementService(store EntitlementStore) *EntitlementService {
	return &EntitlementService{store: store}
}

// ErrQuotaExceeded is returned when a count quota (users/properties/...) is at its cap.
var ErrQuotaExceeded = errors.New("entitlement: quota exceeded")

// ErrStorageQuotaExceeded is returned when a storage reservation would exceed the cap.
var ErrStorageQuotaExceeded = errors.New("entitlement: storage quota exceeded")

// ModuleEnabled reports whether module_code is enabled for the tenant's plan.
func (s *EntitlementService) ModuleEnabled(ctx context.Context, tenantID domain.ID, moduleCode string) (bool, error) {
	return s.store.ModuleEnabled(ctx, tenantID, moduleCode)
}

// QuotaLimit returns the plan's limit for quota_key (nil = unlimited).
func (s *EntitlementService) QuotaLimit(ctx context.Context, tenantID domain.ID, quotaKey string) (*int64, error) {
	return s.store.QuotaLimit(ctx, tenantID, quotaKey)
}

// CheckQuota returns ErrQuotaExceeded when currentCount would meet or exceed the
// plan cap for quota_key. Unlimited caps always pass.
func (s *EntitlementService) CheckQuota(ctx context.Context, tenantID domain.ID, quotaKey string, currentCount int64) error {
	limit, err := s.store.QuotaLimit(ctx, tenantID, quotaKey)
	if err != nil {
		return err
	}
	if limit == nil {
		return nil
	}
	if currentCount >= *limit {
		return fmt.Errorf("%w: %s (%d/%d)", ErrQuotaExceeded, quotaKey, currentCount, *limit)
	}
	return nil
}

// ReserveStorage atomically reserves n bytes; returns ErrStorageQuotaExceeded if it
// would exceed the cap. No-op for n <= 0.
func (s *EntitlementService) ReserveStorage(ctx context.Context, tenantID domain.ID, n int64) error {
	if n <= 0 {
		return nil
	}
	reserved, err := s.store.ReserveStorage(ctx, tenantID, n)
	if err != nil {
		return err
	}
	if !reserved {
		return ErrStorageQuotaExceeded
	}
	return nil
}

// ReleaseStorage returns n bytes to the tenant's counter (clamped at zero).
func (s *EntitlementService) ReleaseStorage(ctx context.Context, tenantID domain.ID, n int64) error {
	if n <= 0 {
		return nil
	}
	return s.store.ReleaseStorage(ctx, tenantID, n)
}

// StorageUsage returns the tenant's used bytes and cap (nil cap = unlimited).
func (s *EntitlementService) StorageUsage(ctx context.Context, tenantID domain.ID) (used int64, limit *int64, err error) {
	used, err = s.store.StorageUsed(ctx, tenantID)
	if err != nil {
		return 0, nil, err
	}
	limit, err = s.store.QuotaLimit(ctx, tenantID, "storage_bytes")
	if err != nil {
		return 0, nil, err
	}
	return used, limit, nil
}

// ReconcileStorage recomputes the tenant's used_bytes from its authoritative file
// rows (safety-net for any lost reserve/release). Idempotent.
func (s *EntitlementService) ReconcileStorage(ctx context.Context, tenantID domain.ID) error {
	return s.store.ReconcileStorage(ctx, tenantID)
}

// CheckStorage is a NON-AUTHORITATIVE pre-flight for UIs. Enforcement must use
// ReserveStorage (atomic). Returns true if there is room for n more bytes.
func (s *EntitlementService) CheckStorage(ctx context.Context, tenantID domain.ID, n int64) (bool, error) {
	used, limit, err := s.StorageUsage(ctx, tenantID)
	if err != nil {
		return false, err
	}
	if limit == nil {
		return true, nil
	}
	return used+n <= *limit, nil
}
