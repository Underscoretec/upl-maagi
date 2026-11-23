package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ProformaTenantLister enumerates the operational tenants the expiry sweep visits.
type ProformaTenantLister interface {
	ListActiveTenantIDs(ctx context.Context) ([]domain.ID, error)
}

// ProformaExpirer expires one tenant's overdue proformas (ProspectService.ExpireOverdueProformas).
type ProformaExpirer interface {
	ExpireOverdueProformas(ctx context.Context, tenantID domain.ID, now time.Time) (ProformaExpiryResult, error)
}

// ProformaExpirySweepResult counts one sweep across all tenants.
type ProformaExpirySweepResult struct {
	TenantsSwept   int
	Expired        int
	Failed         int
	TenantsErrored int
}

// ProformaExpirySweepService expires proformas whose validity ended and releases their units, tenant by
// tenant. River-free: the job worker only calls SweepAllTenants.
type ProformaExpirySweepService struct {
	tenants ProformaTenantLister
	expirer ProformaExpirer
	clock   func() time.Time
}

// NewProformaExpirySweepService wires the sweep.
func NewProformaExpirySweepService(tenants ProformaTenantLister, expirer ProformaExpirer) *ProformaExpirySweepService {
	return &ProformaExpirySweepService{tenants: tenants, expirer: expirer, clock: time.Now}
}

// SweepAllTenants runs one pass. A tenant that fails is counted and logged; the others still run.
func (s *ProformaExpirySweepService) SweepAllTenants(ctx context.Context) (ProformaExpirySweepResult, error) {
	var res ProformaExpirySweepResult
	if s.tenants == nil || s.expirer == nil {
		return res, nil
	}
	ids, err := s.tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return res, fmt.Errorf("list active tenants: %w", err)
	}
	now := s.clock().UTC()
	for _, tenantID := range ids {
		tctx := database.ContextWithTenant(ctx, tenantID.String())
		r, tErr := s.expirer.ExpireOverdueProformas(tctx, tenantID, now)
		res.TenantsSwept++
		res.Expired += r.Expired
		res.Failed += r.Failed
		if tErr != nil {
			res.TenantsErrored++
			log.Printf("WARN: proforma expiry sweep failed for tenant %s: %v", tenantID, tErr)
		}
	}
	return res, nil
}
