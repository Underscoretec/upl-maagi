package adapters

import (
	"context"
	"fmt"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentDomain "maagi/internal/modules/documents/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// LeaseAgreementGeneratorAdapter implements
// rental/application/interfaces.LeaseAgreementGenerator by calling the
// DocumentGenerationService. Wired synchronously into ProspectService's
// create_lease transition (see prospect_service.go) so the unsigned lease
// contract is produced for signature as soon as the draft lease + renter
// exist.
//
// Entity-driven: the "lease" entity_ref routes to LeaseContractAssembler,
// which is composed into LeaseReceiptAssembler (see
// lease_receipt_assembler.go WithContractAssembler — the AssemblerRegistry is
// keyed one-assembler-per-entity-type and "lease" already belongs to the
// receipt assembler) and does its own lease/property/owner/renter fetch. This
// adapter only resolves the lease number for a human-readable title.
type LeaseAgreementGeneratorAdapter struct {
	genService *documentsServices.DocumentGenerationService
	leaseRepo  rentalDomain.LeaseRepository
	logger     sharedDomain.Logger
}

// NewLeaseAgreementGeneratorAdapter creates a new adapter.
func NewLeaseAgreementGeneratorAdapter(
	genService *documentsServices.DocumentGenerationService,
	leaseRepo rentalDomain.LeaseRepository,
	logger sharedDomain.Logger,
) *LeaseAgreementGeneratorAdapter {
	return &LeaseAgreementGeneratorAdapter{
		genService: genService,
		leaseRepo:  leaseRepo,
		logger:     logger,
	}
}

// GenerateLeaseAgreement generates the unsigned lease contract document
// (document_type "lease") for leaseID. Returns an error on failure so the
// caller can log it — ProspectService.TransitionProspect treats this as
// best-effort and must not fail the create_lease transition on error.
func (a *LeaseAgreementGeneratorAdapter) GenerateLeaseAgreement(ctx context.Context, tenantID, leaseID, generatedBy sharedDomain.ID) error {
	leaseNumber := leaseID.String()
	if lease, err := a.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID); err != nil {
		a.logger.Warn("LeaseAgreementGeneratorAdapter: failed to fetch lease for title, falling back to lease id",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else if lease != nil && lease.LeaseNumber != "" {
		leaseNumber = lease.LeaseNumber
	}

	leaseEntityRef := fmt.Sprintf("lease:%s", leaseID.String())

	_, err := a.genService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		// Nobody waits: the PDF renders as a background job.
		RenderInBackground: true,
		TenantID:           tenantID,
		DocumentType:       documentDomain.TypeLease,
		Title:              fmt.Sprintf("Contrat de bail — %s", leaseNumber),
		Language:           "fr",
		EntityRef:          &leaseEntityRef,
		RelatedEntity:      leaseEntityRef,
		GeneratedBy:        generatedBy,
	})
	if err != nil {
		a.logger.Error("LeaseAgreementGeneratorAdapter: failed to generate lease agreement",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("lease agreement generation failed: %w", err)
	}

	a.logger.Info("LeaseAgreementGeneratorAdapter: lease agreement generated",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)
	return nil
}
