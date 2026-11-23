package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// StorageTenantLister enumerates the tenants the storage reconcile must visit.
// Consumer-owned port; satisfied in bootstrap by an adapter over the existing
// cross-tenant SECURITY DEFINER enumeration (tenant.list_tenants_for_workflow_reconciler).
type StorageTenantLister interface {
	ListActiveTenantIDs(ctx context.Context) ([]domain.ID, error)
}

// storageReconciler is the per-tenant recompute the service drives. *EntitlementService satisfies it.
type storageReconciler interface {
	ReconcileStorage(ctx context.Context, tenantID domain.ID) error
}

// StorageReconcileService recomputes every tenant's tracked storage counter from
// its authoritative file rows — the safety-net for the transactional reserve/release
// counter (S3b.7). River-free: a worker calls ReconcileAll on a timer.
type StorageReconcileService struct {
	tenants    StorageTenantLister
	reconciler storageReconciler
	logger     domain.Logger
}

// NewStorageReconcileService wires the service.
func NewStorageReconcileService(tenants StorageTenantLister, reconciler storageReconciler, logger domain.Logger) *StorageReconcileService {
	return &StorageReconcileService{tenants: tenants, reconciler: reconciler, logger: logger}
}

// StorageReconcileResult summarizes one reconcile pass.
type StorageReconcileResult struct {
	TenantsReconciled int
	TenantsErrored    int
}

// ReconcileAll recomputes used_bytes for every active tenant. Per-tenant errors are
// logged and counted but never abort the pass (one tenant's failure must not stop the
// rest); the method returns nil unless enumeration itself fails.
func (s *StorageReconcileService) ReconcileAll(ctx context.Context) (StorageReconcileResult, error) {
	var res StorageReconcileResult
	ids, err := s.tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return res, err
	}
	for _, id := range ids {
		if rErr := s.reconciler.ReconcileStorage(ctx, id); rErr != nil {
			res.TenantsErrored++
			if s.logger != nil {
				s.logger.Error("storage reconcile failed for tenant",
					domain.Field{Key: "tenant_id", Value: id.String()},
					domain.Field{Key: "error", Value: rErr.Error()})
			}
			continue
		}
		res.TenantsReconciled++
	}
	return res, nil
}
