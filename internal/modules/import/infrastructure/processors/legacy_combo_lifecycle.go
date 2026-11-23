package processors

import (
	"context"
	"fmt"
	"strings"

	engagementDomain "maagi/internal/modules/engagement/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// getOwnerService returns the owner service facade
func (p *LegacyComboImportProcessor) getOwnerService() *ownerServices.OwnerServiceFacade {
	if p.ownerServiceProvider != nil {
		return p.ownerServiceProvider()
	}
	return p.ownerService
}

// getOwnerRepository returns the owner repository
func (p *LegacyComboImportProcessor) getOwnerRepository() ownerDomain.OwnerRepository {
	if p.ownerRepositoryProvider != nil {
		return p.ownerRepositoryProvider()
	}
	return nil
}

// PreProcess is called before processing starts
func (p *LegacyComboImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// Clear caches for fresh import
	p.cacheMutex.Lock()
	p.ownerCache = make(map[string]domain.ID)
	p.propertyCache = make(map[string]domain.ID)
	p.unitCache = make(map[string]domain.ID)
	p.renterCache = make(map[string]domain.ID)
	p.engagementCache = make(map[string]domain.ID)
	p.taxAccountCache = make(map[domain.ID]domain.ID)
	p.renterHasActiveLease = make(map[domain.ID]bool)
	p.engagementCommissions = make(map[domain.ID][]CommissionInput)
	p.cacheMutex.Unlock()

	// Self-heal: ensure both agency account kinds (commission_revenue + cash) exist
	// before processing rows. This is idempotent — existing rows are left unchanged.
	// Failure is non-fatal: a warning is logged and the import proceeds.
	if p.agencyAccountService != nil && job != nil {
		if err := p.agencyAccountService.EnsureAccountsProvisioned(ctx, job.TenantID, job.CreatedBy, "XOF"); err != nil {
			fmt.Printf("[LegacyComboImport] Warning: failed to ensure agency accounts for tenant %s: %v\n", job.TenantID, err)
		}
	}

	return nil
}

// PostProcess is called after processing completes
func (p *LegacyComboImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// Generate summary statistics
	ownerCount := len(p.ownerCache)
	propertyCount := len(p.propertyCache)
	unitCount := len(p.unitCache)
	renterCount := len(p.renterCache)

	// Log summary (would be stored in job metadata in production)
	_ = fmt.Sprintf("Import completed: %d owners, %d properties, %d units, %d renters",
		ownerCount, propertyCount, unitCount, renterCount)

	// Mark renters with no active leases as "former"
	fmt.Printf("[LegacyComboImport] PostProcess: renterHasActiveLease map has %d entries, renterService=%v\n",
		len(p.renterHasActiveLease), p.renterService != nil)
	if p.renterService != nil {
		formerCount := 0
		for renterID, hasActive := range p.renterHasActiveLease {
			if hasActive {
				continue
			}
			profile, err := p.renterService.GetRenterProfileEntity(ctx, renterID, job.TenantID)
			if err != nil {
				fmt.Printf("[LegacyComboImport] Warning: could not fetch renter %s for status update: %v\n", renterID, err)
				continue
			}
			if profile.Status != rentalDomain.RenterStatusActive {
				continue
			}
			if err := profile.ChangeStatus(rentalDomain.RenterStatusFormer, "No active lease after import", job.CreatedBy, nil); err != nil {
				fmt.Printf("[LegacyComboImport] Warning: could not change renter %s status to former: %v\n", renterID, err)
				continue
			}
			if err := p.renterService.SaveRenterProfileEntity(ctx, profile, job.TenantID); err != nil {
				fmt.Printf("[LegacyComboImport] Warning: could not save renter %s status: %v\n", renterID, err)
				continue
			}
			formerCount++
		}
		if formerCount > 0 {
			fmt.Printf("[LegacyComboImport] Marked %d renters as 'former' (no active leases)\n", formerCount)
		}
	}

	// Reconcile owner account statuses against final engagement state.
	// This corrects accounts that were opened as "closed" because the first row
	// for that owner had a terminated property, but later rows added active
	// engagements. It also closes accounts that were opened as "active" but have
	// no active engagements at the end of the import.
	p.reconcileOwnerAccountStatuses(ctx, job)

	// Sync the owner RECORD status to engagement reality (Portfolio "active
	// owners" count). Runs on the import's own tx so it sees this run's
	// uncommitted owners/engagements.
	p.reconcileOwnerRecordStatuses(ctx, job)

	// Engagement commission defaults: only where all of an engagement's rows agree.
	if mixed := p.authorUniformEngagementCommissions(ctx, job.TenantID, job.CreatedBy); len(mixed) > 0 {
		ids := make([]string, len(mixed))
		for i, id := range mixed {
			ids[i] = id.String()
		}
		fmt.Printf("[LegacyComboImport] %d engagements have leases with different commission rates and no default; set it on the engagement page: %s\n",
			len(mixed), strings.Join(ids, ", "))
	}

	return nil
}

// reconcileOwnerAccountStatuses sweeps every owner that was created or touched
// during this import job and aligns their account status with the final
// engagement state:
//
//   - closed account + ≥1 active engagement → Reopen (active)
//   - active account + 0 active engagements → close
//   - in-flight states (pending_payout, payout_processing, overpaid, suspended) → skip
//   - no-op when current == target
//
// The sweep is safe to re-run (idempotent) because no-op entries produce zero
// transitions on subsequent calls. It touches only owners in p.ownerCache —
// never the full tenant roster.
func (p *LegacyComboImportProcessor) reconcileOwnerAccountStatuses(ctx context.Context, job *importDomain.ImportJob) {
	if p.ownerAccountService == nil {
		fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: ownerAccountService is nil, skipping sweep\n")
		return
	}
	if p.engagementRepo == nil {
		fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: engagementRepo is nil, skipping sweep\n")
		return
	}

	p.cacheMutex.RLock()
	// Snapshot the ownerCache values so we can release the lock before doing I/O.
	ownerIDs := make([]domain.ID, 0, len(p.ownerCache))
	for _, ownerID := range p.ownerCache {
		ownerIDs = append(ownerIDs, ownerID)
	}
	p.cacheMutex.RUnlock()

	if len(ownerIDs) == 0 {
		return
	}

	// in-flight states that must not be touched by the importer
	inFlight := map[financialDomain.OwnerAccountStatus]bool{
		financialDomain.OwnerAccountStatusPendingPayout:    true,
		financialDomain.OwnerAccountStatusPayoutProcessing: true,
		financialDomain.OwnerAccountStatusOverpaid:         true,
		financialDomain.OwnerAccountStatusSuspended:        true,
	}

	var reopened, closed, skipped int

	for _, ownerID := range ownerIDs {
		resp, err := p.ownerAccountService.GetAccountByOwner(ctx, ownerID, job.TenantID)
		if err != nil || resp == nil || resp.Account == nil {
			// Defensive: account may not have been created (e.g. OpenAccount failed).
			skipped++
			continue
		}
		account := resp.Account

		if inFlight[account.Status] {
			skipped++
			continue
		}

		// Count active engagements for this owner.
		engagements, engErr := p.engagementRepo.FindByOwnerID(ctx, ownerID, job.TenantID)
		if engErr != nil {
			fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: failed to load engagements for owner %s: %v (skipping)\n", ownerID, engErr)
			skipped++
			continue
		}
		activeCount := 0
		for _, eng := range engagements {
			if eng.Status == engagementDomain.EngagementStatusActive {
				activeCount++
			}
		}

		switch {
		case account.Status == financialDomain.OwnerAccountStatusClosed && activeCount > 0:
			// Account was prematurely closed — reopen it.
			reason := fmt.Sprintf("Legacy import reconciliation: %d active engagement(s) detected", activeCount)
			if err := p.ownerAccountService.ReopenAccount(ctx, account.GetID(), job.TenantID, reason); err != nil {
				fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: failed to reopen account %s for owner %s: %v\n",
					account.GetID(), ownerID, err)
				skipped++
				continue
			}
			reopened++
			fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: reopened account %s for owner %s (%d active engagement(s))\n",
				account.GetID(), ownerID, activeCount)

		case account.Status == financialDomain.OwnerAccountStatusActive && activeCount == 0:
			// Owner has no active engagements — transition to closed.
			reason := "Legacy import reconciliation: zero active engagements detected"
			if err := p.ownerAccountService.UpdateAccountStatus(ctx, account.GetID(), job.TenantID, job.CreatedBy,
				financialDomain.OwnerAccountStatusClosed, reason); err != nil {
				fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: failed to close account %s for owner %s: %v\n",
					account.GetID(), ownerID, err)
				skipped++
				continue
			}
			closed++
			fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: closed account %s for owner %s (zero active engagements)\n",
				account.GetID(), ownerID)

		default:
			// current == target; nothing to do
		}
	}

	fmt.Printf("[LegacyComboImport] reconcileOwnerAccountStatuses: sweep complete — reopened=%d closed=%d skipped=%d (of %d owners)\n",
		reopened, closed, skipped, len(ownerIDs))
}

// reconcileOwnerRecordStatuses syncs owner.owners.status to engagement reality
// (active iff ≥1 active engagement, else inactive) so the Portfolio "active
// owners" count matches the Owner Trust Ledgers and the dashboard (the 92-vs-91
// drift). A draft/onboarding owner (no engagement) maps to inactive in this
// binary record flag.
//
// This MUST run on the import's own transaction (PgxTxFromContext): the whole
// import is one RunInBackgroundRLS tx, so the owners/engagements created by this
// run are uncommitted — the owner service opens a SEPARATE tx (RunInTenantTx)
// that cannot see them in PostProcess (why the service-based reconcile silently
// no-ops). A single UPDATE on the in-flight tx sees them and commits atomically.
func (p *LegacyComboImportProcessor) reconcileOwnerRecordStatuses(ctx context.Context, job *importDomain.ImportJob) {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		fmt.Printf("[LegacyComboImport] reconcileOwnerRecordStatuses: no import tx in context, skipping\n")
		return
	}
	const derive = `CASE WHEN EXISTS (
			SELECT 1 FROM engagement.engagements e
			WHERE e.owner_id = o.id AND e.tenant_id = o.tenant_id AND e.status = 'active'
		) THEN 'active' ELSE 'inactive' END`
	ct, err := tx.Exec(ctx, `
		UPDATE owner.owners o
		SET status = `+derive+`, updated_at = now()
		WHERE o.tenant_id = $1 AND o.status <> 'deleted' AND o.status <> `+derive,
		job.TenantID.String())
	if err != nil {
		fmt.Printf("[LegacyComboImport] reconcileOwnerRecordStatuses: UPDATE failed: %v\n", err)
		return
	}
	fmt.Printf("[LegacyComboImport] reconcileOwnerRecordStatuses: %d owner record(s) reconciled to engagement reality\n", ct.RowsAffected())
}

// SupportsOperation returns true if the processor supports the given operation
func (p *LegacyComboImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// ClearCaches clears all internal caches (useful for testing)
func (p *LegacyComboImportProcessor) ClearCaches() {
	p.cacheMutex.Lock()
	defer p.cacheMutex.Unlock()

	p.ownerCache = make(map[string]domain.ID)
	p.propertyCache = make(map[string]domain.ID)
	p.unitCache = make(map[string]domain.ID)
	p.renterCache = make(map[string]domain.ID)
}

// GetCacheStats returns cache statistics (for testing/monitoring)
func (p *LegacyComboImportProcessor) GetCacheStats() map[string]int {
	p.cacheMutex.RLock()
	defer p.cacheMutex.RUnlock()

	return map[string]int{
		"owners":     len(p.ownerCache),
		"properties": len(p.propertyCache),
		"units":      len(p.unitCache),
		"renters":    len(p.renterCache),
	}
}
