package services

import (
	"context"
	"fmt"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ListLeases lists leases with pagination
func (s *LeaseService) ListLeases(ctx context.Context, tenantID domain.ID, page, pageSize int) (*LeasesResponse, error) {
	return s.ListLeasesWithFilters(ctx, tenantID, nil, page, pageSize)
}

// ListLeasesWithFilters lists leases with pagination and optional filters
// Includes enriched property and renter information
func (s *LeaseService) ListLeasesWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, page, pageSize int) (*LeasesResponse, error) {
	offset := (page - 1) * pageSize

	leases, err := s.leaseRepo.ListWithFilters(ctx, tenantID, filters, offset, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list leases: %w", err)
	}

	total, err := s.leaseRepo.CountWithFilters(ctx, tenantID, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to count leases: %w", err)
	}

	return &LeasesResponse{
		Leases:   leases,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetActiveLeases retrieves all active leases
func (s *LeaseService) GetActiveLeases(ctx context.Context, tenantID domain.ID) (*LeasesResponse, error) {
	leases, err := s.leaseRepo.FindActiveLeases(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active leases: %w", err)
	}

	return &LeasesResponse{
		Leases: leases,
		Total:  int64(len(leases)),
	}, nil
}

// GetLeasesByUnit returns every lease attached to a unit, regardless of status.
// Used by the legacy-import dup check, which needs to see terminated/expired
// leases too (the operational overlap guard in CreateLease intentionally
// excludes terminal statuses so a unit can be re-leased after move-out).
func (s *LeaseService) GetLeasesByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return s.leaseRepo.FindByUnit(ctx, unitID, tenantID)
}

// GetLeaseStats returns tenant-wide lease KPI counts for GET /leases/stats.
// expiring_soon uses the same bounded 60-day window as the expiring_in_days
// and needs_attention list filters (see LeaseRepository.GetLeaseStats), so
// this count and those filtered lists always agree.
func (s *LeaseService) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	stats, err := s.leaseRepo.GetLeaseStats(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get lease stats: %w", err)
	}
	return stats, nil
}

// GetExpiringLeases retrieves leases expiring within specified days
func (s *LeaseService) GetExpiringLeases(ctx context.Context, tenantID domain.ID, withinDays int) (*LeasesResponse, error) {
	leases, err := s.leaseRepo.FindExpiringLeases(ctx, withinDays, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring leases: %w", err)
	}

	return &LeasesResponse{
		Leases: leases,
		Total:  int64(len(leases)),
	}, nil
}

// SearchLeases searches leases based on criteria
func (s *LeaseService) SearchLeases(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) (*LeasesResponse, error) {
	leases, err := s.leaseRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search leases: %w", err)
	}

	return &LeasesResponse{
		Leases: leases,
		Total:  int64(len(leases)),
	}, nil
}
