package interfaces

import (
	"context"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// WithholdingProofFilter narrows a list of proof requests (zero values: no filter).
type WithholdingProofFilter struct {
	Status    string
	LeaseID   *sharedDomain.ID
	OwnerID   *sharedDomain.ID
	DueBefore *time.Time
	Limit     int
	Offset    int
}

// WithholdingProofRepository persists renter withholding proof requests and their documents
// (property tax redesign §6.2 part 5).
type WithholdingProofRepository interface {
	// Upsert creates the proof request of its lease, owner and due date, or refreshes its amount and
	// periods; it returns the stored request (status and verification as stored).
	Upsert(ctx context.Context, p *domain.WithholdingProof) (*domain.WithholdingProof, error)
	Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.WithholdingProof, error)
	List(ctx context.Context, tenantID sharedDomain.ID, f WithholdingProofFilter) ([]*domain.WithholdingProof, int64, error)
	UpdateStatus(ctx context.Context, p *domain.WithholdingProof) error
	AddDocument(ctx context.Context, d *domain.WithholdingProofDocument) error
	RemoveDocument(ctx context.Context, tenantID, proofID, documentID sharedDomain.ID) (bool, error)
	// DeleteStale removes the expected proof requests without documents that are not in keep.
	DeleteStale(ctx context.Context, tenantID sharedDomain.ID, keep []sharedDomain.ID) (int64, error)
	// RecordRequest logs one message of an official request; ListRequests returns a proof's messages.
	RecordRequest(ctx context.Context, r *domain.WithholdingProofRequest) error
	ListRequests(ctx context.Context, tenantID, proofID sharedDomain.ID) ([]domain.WithholdingProofRequest, error)
}

// WithheldRentReader lists the rent invoices of a tenant on which the renter withheld (their
// rent_withholding lines), with the lease's property owner. Issued invoices only.
type WithheldRentReader interface {
	ListWithheldRent(ctx context.Context, tenantID sharedDomain.ID) ([]domain.WithheldRent, error)
}

// TaxCreditRepository persists credits on owners' tax (renter withholding).
type TaxCreditRepository interface {
	// Create stores a credit; a second credit for the same source and fiscal year is ignored.
	Create(ctx context.Context, c *domain.TaxCredit) error
	ListBySource(ctx context.Context, tenantID sharedDomain.ID, source string, sourceID sharedDomain.ID) ([]domain.TaxCredit, error)
	ListForDossier(ctx context.Context, tenantID, dossierID sharedDomain.ID) ([]domain.TaxCredit, error)
}
