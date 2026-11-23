package modules

import (
	"context"
	"errors"
	"fmt"

	financialDomain "maagi/internal/modules/financial/domain"
	maintenanceServices "maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// contractorVendorSyncAdapter implements maintenance's ContractorVendorSyncer port
// (WS F). It keeps a contractor's paired financial.vendors row in sync — creating,
// updating, and status-transitioning the vendor. This logic lives in the wiring layer
// (which may import financial/domain) so the maintenance package depends only on its
// own narrow port, not on financial/domain.
type contractorVendorSyncAdapter struct {
	vendorRepo financialDomain.VendorRepository
}

var _ maintenanceServices.ContractorVendorSyncer = (*contractorVendorSyncAdapter)(nil)

func newContractorVendorSyncAdapter(vendorRepo financialDomain.VendorRepository) *contractorVendorSyncAdapter {
	return &contractorVendorSyncAdapter{vendorRepo: vendorRepo}
}

// SyncVendorFromContractor dispatches to the create/update/status-change vendor sync.
func (a *contractorVendorSyncAdapter) SyncVendorFromContractor(ctx context.Context, c *maintenanceDomain.Contractor, operation string, tenantID, actorID domain.ID) error {
	switch operation {
	case "create":
		return a.syncVendorCreate(ctx, c, tenantID, actorID)
	case "update":
		return a.syncVendorUpdate(ctx, c, tenantID, actorID)
	case "status_change":
		return a.syncVendorStatusChange(ctx, c, tenantID, actorID)
	default:
		return fmt.Errorf("unknown sync operation: %s", operation)
	}
}

func (a *contractorVendorSyncAdapter) syncVendorCreate(ctx context.Context, c *maintenanceDomain.Contractor, tenantID, actorID domain.ID) error {
	vendor := &financialDomain.Vendor{
		AggregateRoot: domain.NewAggregateRoot(c.ID, tenantID, actorID),
		VendorKind:    financialDomain.VendorKindContractor,
		DisplayName:   c.CompanyName,
		LegalName:     c.CompanyName,
		BusinessType:  string(c.BusinessType),
		TaxID:         c.TaxID,
		Email:         c.Email,
		Phone:         c.Phone,
		Address:       contractorAddressToJSONMap(c.Address),
		PaymentTerms:  c.PaymentTerms,
		Status:        mapContractorStatus(c.Status),
		Notes:         c.Notes,
		Metadata:      make(domain.JSONMap),
	}
	return a.vendorRepo.Create(ctx, vendor)
}

func (a *contractorVendorSyncAdapter) syncVendorUpdate(ctx context.Context, c *maintenanceDomain.Contractor, tenantID, actorID domain.ID) error {
	vendor, err := a.vendorRepo.GetByID(ctx, c.ID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return a.syncVendorCreate(ctx, c, tenantID, actorID)
		}
		return fmt.Errorf("failed to load vendor for contractor %s: %w", c.ID, err)
	}

	if err := vendor.UpdateIdentity(
		c.CompanyName,
		c.CompanyName, // legal name
		string(c.BusinessType),
		c.TaxID,
		c.Email,
		c.Phone,
		c.PaymentTerms,
	); err != nil {
		return fmt.Errorf("failed to update vendor identity: %w", err)
	}

	vendor.Address = contractorAddressToJSONMap(c.Address)
	vendor.Notes = c.Notes
	vendor.UpdatedBy = actorID

	return a.vendorRepo.Update(ctx, vendor)
}

func (a *contractorVendorSyncAdapter) syncVendorStatusChange(ctx context.Context, c *maintenanceDomain.Contractor, tenantID, actorID domain.ID) error {
	vendor, err := a.vendorRepo.GetByID(ctx, c.ID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return a.syncVendorCreate(ctx, c, tenantID, actorID)
		}
		return fmt.Errorf("failed to load vendor for status change on contractor %s: %w", c.ID, err)
	}

	target := mapContractorStatus(c.Status)
	// Only transition if the status actually differs; skip no-op transitions that
	// the domain would reject (e.g. closed → closed).
	if vendor.Status == target {
		return nil
	}

	switch target {
	case financialDomain.VendorStatusActive:
		if err := vendor.Reactivate(); err != nil {
			return fmt.Errorf("failed to reactivate vendor: %w", err)
		}
	case financialDomain.VendorStatusSuspended:
		if err := vendor.Suspend("contractor status changed to " + string(c.Status)); err != nil {
			return fmt.Errorf("failed to suspend vendor: %w", err)
		}
	case financialDomain.VendorStatusClosed:
		if err := vendor.Close(); err != nil {
			return fmt.Errorf("failed to close vendor: %w", err)
		}
	}

	vendor.UpdatedBy = actorID
	return a.vendorRepo.Update(ctx, vendor)
}

// mapContractorStatus converts a maintenance ContractorStatus to the corresponding
// financial VendorStatus.
func mapContractorStatus(s maintenanceDomain.ContractorStatus) financialDomain.VendorStatus {
	switch s {
	case maintenanceDomain.ContractorStatusBlacklisted:
		return financialDomain.VendorStatusClosed
	case maintenanceDomain.ContractorStatusInactive,
		maintenanceDomain.ContractorStatusSuspended,
		maintenanceDomain.ContractorStatusPending,
		maintenanceDomain.ContractorStatusRejected:
		return financialDomain.VendorStatusSuspended
	default: // active
		return financialDomain.VendorStatusActive
	}
}

// contractorAddressToJSONMap converts a ContractorAddress pointer to a JSONMap.
func contractorAddressToJSONMap(addr *maintenanceDomain.ContractorAddress) domain.JSONMap {
	if addr == nil {
		return make(domain.JSONMap)
	}
	m := make(domain.JSONMap)
	m["street"] = addr.Street
	m["city"] = addr.City
	m["state"] = addr.State
	m["zip_code"] = addr.ZipCode
	m["country"] = addr.Country
	if addr.Latitude != nil {
		m["latitude"] = *addr.Latitude
	}
	if addr.Longitude != nil {
		m["longitude"] = *addr.Longitude
	}
	return m
}
