package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// leaseNumberingConfirmationStore reads/writes the tenant-level
// lease_numbering_confirmed flag (a cross-schema tenant.organizations column).
// The concrete impl (repositories.LeaseNumberingConfirmationStore) owns the
// persistence driver, keeping this service driver-free. Nil is treated as
// "not configured".
type leaseNumberingConfirmationStore interface {
	IsConfirmed(ctx context.Context, tenantID domain.ID) (bool, error)
	SetConfirmed(ctx context.Context, tenantID domain.ID, confirmed bool) error
}

// LeaseNumberingService is the application service for managing tenant lease numbering schemes.
// It sits between the HTTP handler layer (Phase 4) and the domain / infrastructure layers.
//
// Responsibilities:
//   - Expose the active scheme with a safe fallback to DefaultLeaseNumberingScheme.
//   - Orchestrate scheme updates (archive old → save new → reset confirmed flag).
//   - Delegate scheme history queries to the repository.
//   - Generate preview samples and check for DB collisions.
//   - Confirm or query the confirmed flag stored on tenant.tenants.
type LeaseNumberingService struct {
	repo              rentalDomain.LeaseNumberingRepository
	generator         rentalDomain.LeaseNumberGenerator
	confirmationStore leaseNumberingConfirmationStore // tenant flag reads/writes (cross-schema)
}

// NewLeaseNumberingService creates a new service instance.
// confirmationStore backs the tenant lease_numbering_confirmed flag; it must be
// built over the root (non-RLS-scoped) handle because tenant flag updates cross
// module boundaries and do not carry per-request context keys for RLS.
func NewLeaseNumberingService(
	repo rentalDomain.LeaseNumberingRepository,
	generator rentalDomain.LeaseNumberGenerator,
	confirmationStore leaseNumberingConfirmationStore,
) *LeaseNumberingService {
	return &LeaseNumberingService{
		repo:              repo,
		generator:         generator,
		confirmationStore: confirmationStore,
	}
}

// GetActiveScheme returns the tenant's active numbering scheme.
// If no row exists in the database it returns DefaultLeaseNumberingScheme so callers
// always receive a usable value.
func (s *LeaseNumberingService) GetActiveScheme(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	scheme, err := s.repo.GetActiveScheme(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("lease numbering: failed to load active scheme: %w", err)
	}
	if scheme == nil {
		return rentalDomain.DefaultLeaseNumberingScheme(), nil
	}
	return scheme, nil
}

// UpdateScheme replaces the tenant's active numbering scheme.
// The old scheme (if any) is archived, the new one is persisted, the sequence
// counter is set to startingNumber for the current scope key, and the
// lease_numbering_confirmed flag is reset to false.
func (s *LeaseNumberingService) UpdateScheme(
	ctx context.Context,
	tenantID domain.ID,
	userID domain.ID,
	template string,
	prefix string,
	seqResetMode rentalDomain.SequenceResetMode,
	seqPadding int,
	startingNumber int64,
) (*rentalDomain.LeaseNumberingScheme, error) {
	// Build and validate the new scheme before touching the DB.
	newScheme := &rentalDomain.LeaseNumberingScheme{
		TenantID:      tenantID,
		Template:      template,
		Prefix:        prefix,
		SeqResetMode:  seqResetMode,
		SeqPadding:    seqPadding,
		EffectiveFrom: time.Now(),
		CreatedBy:     userID,
	}
	if err := newScheme.Validate(); err != nil {
		return nil, fmt.Errorf("lease numbering: invalid scheme: %w", err)
	}

	// Archive existing active scheme, if any.
	existing, err := s.repo.GetActiveScheme(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("lease numbering: failed to check existing scheme: %w", err)
	}
	if existing != nil {
		if err := s.repo.ArchiveScheme(ctx, existing.ID); err != nil {
			return nil, fmt.Errorf("lease numbering: failed to archive existing scheme: %w", err)
		}
	}

	// Persist the new scheme.
	if err := s.repo.SaveScheme(ctx, newScheme); err != nil {
		return nil, fmt.Errorf("lease numbering: failed to save new scheme: %w", err)
	}

	// Set the sequence counter to the requested starting number.
	if startingNumber > 0 {
		scopeKey := newScheme.ScopeKey(time.Now())
		if err := s.repo.SetSequenceValue(ctx, tenantID, scopeKey, startingNumber); err != nil {
			return nil, fmt.Errorf("lease numbering: failed to set starting sequence number: %w", err)
		}
	}

	// Reset the confirmation flag so the tenant must explicitly confirm the new scheme.
	if err := s.setLeaseNumberingConfirmed(ctx, tenantID, false); err != nil {
		// Non-fatal: log but do not roll back. The scheme is saved and usable.
		fmt.Printf("lease numbering: warning: failed to reset confirmation flag for tenant %s: %v\n", tenantID, err)
	}

	return newScheme, nil
}

// GetSchemeHistory returns all numbering schemes for the tenant, newest first.
func (s *LeaseNumberingService) GetSchemeHistory(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	schemes, err := s.repo.ListSchemeHistory(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("lease numbering: failed to list scheme history: %w", err)
	}
	return schemes, nil
}

// PreviewScheme generates three sample lease numbers for the proposed configuration
// without persisting any data. It also checks for collisions against existing lease
// numbers in the database. Returns the samples and any conflicting numbers found.
func (s *LeaseNumberingService) PreviewScheme(
	ctx context.Context,
	tenantID domain.ID,
	template string,
	prefix string,
	seqResetMode rentalDomain.SequenceResetMode,
	seqPadding int,
	startingNumber int64,
) (samples []string, conflicts []string, err error) {
	previewScheme := &rentalDomain.LeaseNumberingScheme{
		TenantID:     tenantID,
		Template:     template,
		Prefix:       prefix,
		SeqResetMode: seqResetMode,
		SeqPadding:   seqPadding,
	}
	if err = previewScheme.Validate(); err != nil {
		return nil, nil, fmt.Errorf("lease numbering: invalid preview scheme: %w", err)
	}

	// Use an in-memory counter so preview calls do not touch the sequence table.
	counter := startingNumber
	if counter <= 0 {
		counter = 1
	}
	previewRepo := &previewSequenceRepo{counter: counter}
	previewGen := rentalDomain.NewTemplateLeaseNumberGenerator(previewRepo)

	// Realistic samples for the context tokens; the agency code is the real one.
	sampleCtx := rentalDomain.LeaseNumberContext{
		PropertyCode: "Y5CW4-2PR5N-J", UnitCode: "A12", OwnerCode: "P-XXXXX",
	}
	if r, ok := s.repo.(rentalDomain.LeaseNumberContextResolver); ok {
		if real, rErr := r.ResolveLeaseNumberContext(ctx, tenantID, domain.ID{}); rErr == nil {
			sampleCtx.TenantCode = real.TenantCode
		}
	}

	const sampleCount = 3
	for i := 0; i < sampleCount; i++ {
		sample, genErr := previewGen.GenerateWithContext(ctx, previewScheme, tenantID, sampleCtx)
		if genErr != nil {
			return nil, nil, fmt.Errorf("lease numbering: failed to generate preview sample %d: %w", i+1, genErr)
		}
		samples = append(samples, sample)
		previewRepo.counter++
	}

	// Collision detection against real lease numbers for this tenant.
	conflicts, err = s.repo.FindLeaseNumberConflicts(ctx, tenantID, samples)
	if err != nil {
		return nil, nil, fmt.Errorf("lease numbering: failed to check conflicts: %w", err)
	}

	return samples, conflicts, nil
}

// ConfirmScheme sets the lease_numbering_confirmed flag to true for the tenant.
// This must be called by the user after reviewing the PreviewScheme output.
func (s *LeaseNumberingService) ConfirmScheme(ctx context.Context, tenantID domain.ID) error {
	if err := s.setLeaseNumberingConfirmed(ctx, tenantID, true); err != nil {
		return fmt.Errorf("lease numbering: failed to confirm scheme: %w", err)
	}
	return nil
}

// IsSchemeConfirmed returns true if the tenant has confirmed their current numbering scheme.
func (s *LeaseNumberingService) IsSchemeConfirmed(ctx context.Context, tenantID domain.ID) (bool, error) {
	if s.confirmationStore == nil {
		return false, fmt.Errorf("lease numbering: db is not configured")
	}
	return s.confirmationStore.IsConfirmed(ctx, tenantID)
}

// setLeaseNumberingConfirmed updates the lease_numbering_confirmed boolean column on
// tenant.organizations for the given tenant, via the confirmation store. It is a
// targeted cross-schema operation because the tenant domain lives in a separate
// module and we intentionally avoid importing it here.
func (s *LeaseNumberingService) setLeaseNumberingConfirmed(ctx context.Context, tenantID domain.ID, confirmed bool) error {
	if s.confirmationStore == nil {
		return fmt.Errorf("lease numbering: db is not configured")
	}
	return s.confirmationStore.SetConfirmed(ctx, tenantID, confirmed)
}

// previewSequenceRepo is an in-memory implementation of the sequence-counter portion of
// LeaseNumberingRepository used exclusively for preview calls. All other methods panic
// (they must never be called during a preview).
type previewSequenceRepo struct {
	counter int64
}

func (r *previewSequenceRepo) GetActiveScheme(_ context.Context, _ domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	panic("previewSequenceRepo: GetActiveScheme should not be called during preview")
}
func (r *previewSequenceRepo) SaveScheme(_ context.Context, _ *rentalDomain.LeaseNumberingScheme) error {
	panic("previewSequenceRepo: SaveScheme should not be called during preview")
}
func (r *previewSequenceRepo) ArchiveScheme(_ context.Context, _ domain.ID) error {
	panic("previewSequenceRepo: ArchiveScheme should not be called during preview")
}
func (r *previewSequenceRepo) ListSchemeHistory(_ context.Context, _ domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	panic("previewSequenceRepo: ListSchemeHistory should not be called during preview")
}
func (r *previewSequenceRepo) NextSequenceValue(_ context.Context, _ domain.ID, _ string) (int64, error) {
	// Return the current counter; the caller increments it between samples.
	return r.counter, nil
}
func (r *previewSequenceRepo) SetSequenceValue(_ context.Context, _ domain.ID, _ string, _ int64) error {
	panic("previewSequenceRepo: SetSequenceValue should not be called during preview")
}
func (r *previewSequenceRepo) FindLeaseNumberConflicts(_ context.Context, _ domain.ID, _ []string) ([]string, error) {
	panic("previewSequenceRepo: FindLeaseNumberConflicts should not be called during preview")
}
