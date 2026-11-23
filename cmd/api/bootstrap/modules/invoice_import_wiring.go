package modules

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// openingCreditSeeder implements importProcessors.OpeningBalanceCreditSeeder: it
// seeds a renter's pre-window standing credit on the trust ledger (agency cash +
// agency renter_credit, via the un-flag-gated PostAgencyCashIn so a migration
// works regardless of the invoice-first flag) AND in the per-client detail
// (renter_credit_entries). Idempotent: the ledger legs dedup by (source_type,
// source_id), and the deterministic source id gates the side-table AddCredit so a
// re-import is a no-op. See renter-credit-lifecycle.md.
type openingCreditSeeder struct {
	ledger     *financialServices.LedgerService
	credit     financialDomain.RenterCreditRepository
	ledgerRepo financialDomain.LedgerRepository
}

// sourceType strings must match InvoiceLedgerPoster's overpayment-credit legs so
// the opening seed shares their idempotency/audit identity.
const (
	openingCreditCashSource   = "overpayment_cash_held"
	openingCreditLedgerSource = "renter_credit_created"
)

func (s openingCreditSeeder) SeedRenterOpeningCredit(ctx context.Context, tenantID, by, clientID domain.ID, amount domain.Money, occurredAt time.Time, sourceRef string) error {
	if amount.Amount <= 0 {
		return nil
	}
	srcID := deterministicOpeningCreditID(tenantID, sourceRef)

	// Idempotency: if the renter_credit leg already exists, the whole seed ran.
	if exists, err := s.ledgerRepo.ExistsBySource(ctx, openingCreditLedgerSource, srcID, tenantID); err == nil && exists {
		return nil
	}

	// Excess cash physically held in trust (+cash) — the opening overpayment.
	if err := s.ledger.PostAgencyCashIn(ctx, financialServices.PostAgencyCashInRequest{
		Amount: amount, Kind: financialDomain.AgencyAccountKindCash,
		Category: "overpayment_cash_held", Description: "Legacy opening credit — cash held in trust",
		OccurredAt: occurredAt, SourceType: openingCreditCashSource, SourceID: &srcID,
	}, tenantID, by); err != nil {
		return fmt.Errorf("seed opening-credit cash leg: %w", err)
	}
	// Standing credit liability owed back to the renter (+renter_credit).
	if err := s.ledger.PostAgencyCashIn(ctx, financialServices.PostAgencyCashInRequest{
		Amount: amount, Bucket: financialDomain.AgencyBucketRenterCredit,
		Category: "renter_credit_held", Description: "Legacy opening credit — owed to renter",
		OccurredAt: occurredAt, SourceType: openingCreditLedgerSource, SourceID: &srcID,
	}, tenantID, by); err != nil {
		return fmt.Errorf("seed opening-credit renter_credit leg: %w", err)
	}
	// Per-client detail (the balance Phase-3 consumption reads via BalanceByClient).
	return s.credit.AddCredit(ctx, tenantID, clientID, amount, "legacy opening credit (Dec 2025)", by)
}

// deterministicOpeningCreditID derives a stable source id from the tenant + the
// row's correlation ref, so a re-import produces the same id and no-ops.
func deterministicOpeningCreditID(tenantID domain.ID, ref string) domain.ID {
	ns := uuid.NewSHA1(uuid.Nil, []byte("maagi-renter-opening-credit"))
	u := uuid.NewSHA1(ns, []byte(tenantID.String()+"|"+ref))
	id, _ := domain.ParseID(u.String())
	return id
}

// invoiceClientResolver implements importProcessors.InvoiceClientResolver: it
// maps a legacy-invoice row's lease_id / renter_code to the invoice client (the
// renter's user id + name/email + lease uuid), using the rental repositories.
type invoiceClientResolver struct {
	leases  rentalDomain.LeaseRepository
	renters rentalDomain.RenterProfileRepository
}

func (r invoiceClientResolver) ResolveInvoiceClient(ctx context.Context, tenantID domain.ID, leaseIdentifier, renterCode string) (importProcessors.ResolvedInvoiceClient, error) {
	empty := importProcessors.ResolvedInvoiceClient{}
	var renter *rentalDomain.RenterProfile
	var leaseID *domain.ID

	// PREFER the precise lease link. The transform resolves each invoice to a
	// specific lease by renter+unit and emits lease_id (as a lease NUMBER, e.g.
	// "BAIL-…", or a UUID), alongside renter_code. renter_code alone is ambiguous
	// for multi-unit renters (several leases), so lease_id must win when present —
	// the earlier renter_code-first order silently ignored it and left multi-unit
	// renters' invoices client-only.
	if leaseIdentifier != "" {
		var lease *rentalDomain.Lease
		if id, perr := domain.ParseID(leaseIdentifier); perr == nil {
			lease, _ = r.leases.GetByIDWithTenant(ctx, id, tenantID)
		}
		if lease == nil {
			// The transform emits the human lease number, not a UUID.
			lease, _ = r.leases.FindByLeaseNumber(ctx, leaseIdentifier, tenantID)
		}
		if lease != nil && lease.RenterID != nil {
			lid := lease.ID
			leaseID = &lid
			renter, _ = r.renters.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		}
	}

	// Fallback: resolve by renter_code when the lease link is absent/unresolvable.
	if renter == nil {
		if renterCode == "" {
			return empty, fmt.Errorf("lease_id or renter_code is required")
		}
		rp, err := r.renters.GetByRenterCode(ctx, renterCode, tenantID)
		if err != nil {
			return empty, err
		}
		if rp == nil {
			return empty, fmt.Errorf("renter_code %q not found", renterCode)
		}
		renter = rp
		// Best-effort lease link from the renter alone: exactly one lease → use it
		// (any status — a terminated lease still owns its historical invoices);
		// several → prefer a single active one; otherwise leave it client-linked.
		if leaseID == nil {
			if leases, lerr := r.leases.Search(ctx, rentalDomain.LeaseSearchCriteria{TenantID: tenantID, RenterID: &rp.ID}); lerr == nil {
				switch {
				case len(leases) == 1:
					lid := leases[0].ID
					leaseID = &lid
				case len(leases) > 1:
					var active []*rentalDomain.Lease
					for _, l := range leases {
						if l.Status == rentalDomain.LeaseStatusActive {
							active = append(active, l)
						}
					}
					if len(active) == 1 {
						lid := active[0].ID
						leaseID = &lid
					}
				}
			}
		}
	}
	// The invoice client id is the RENTER aggregate id — matching the go-forward
	// runtime (renter_account / opening-balance / first-invoice all key the client
	// on RenterID, not the linked user id). Using the renter id keeps imported
	// invoices' client_id consistent with runtime-generated ones for the same
	// renter (so payment correlation + renter-portal reads line up) AND works for
	// combo-imported renters, which have no linked user account.
	return importProcessors.ResolvedInvoiceClient{
		ClientID:    renter.ID,
		ClientName:  renter.GetFullName(),
		ClientEmail: renter.Email,
		LeaseID:     leaseID,
	}, nil
}
