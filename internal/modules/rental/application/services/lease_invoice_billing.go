package services

import (
	"context"
	"fmt"
	"log"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// InvoiceAccountEnsurer ensures a financial renter_account exists for a lease
// (IF-11 P3). Wired in bootstrap to the financial RenterAccountService so this
// module stays free of a financial import.
type InvoiceAccountEnsurer interface {
	EnsureRenterAccountForLease(ctx context.Context, p RenterAccountEnsureParams) error
}

// RenterAccountEnsureParams carries the resolved fields the account-ensure needs.
type RenterAccountEnsureParams struct {
	TenantID        domain.ID
	By              domain.ID
	LeaseID         domain.ID
	RenterID        domain.ID
	PropertyID      domain.ID
	OwnerID         domain.ID
	UnitID          *domain.ID
	EngagementID    *domain.ID
	SecurityDeposit domain.Money
	Currency        string
	RenterName      string
	RenterEmail     string
	RenterPhone     string
}

// SetInvoiceAccountEnsurer wires the optional IF-11 account ensurer.
func (s *LeaseService) SetInvoiceAccountEnsurer(e InvoiceAccountEnsurer) {
	s.invoiceAccountEnsurer = e
}

// OpeningBalanceSeeder seeds a single carried-forward (opening-balance) invoice
// for an inherited renter's real arrears (IF-11 P4). Wired in bootstrap to the
// financial OpeningBalanceGenerator so this module stays free of a financial
// import.
type OpeningBalanceSeeder interface {
	SeedOpeningBalance(ctx context.Context, p OpeningBalanceParams) error
}

// OpeningBalanceParams carries the resolved fields the opening-balance seed needs.
type OpeningBalanceParams struct {
	TenantID    domain.ID
	By          domain.ID
	LeaseID     domain.ID
	RenterID    domain.ID
	PropertyID  domain.ID
	RenterName  string
	RenterEmail string
	LeaseType   string
	Amount      domain.Money
	AsOf        time.Time
}

// SetOpeningBalanceSeeder wires the optional IF-11 P4 opening-balance seeder.
func (s *LeaseService) SetOpeningBalanceSeeder(e OpeningBalanceSeeder) {
	s.openingBalanceSeeder = e
}

// FirstInvoiceOnSign materializes the pre-activation initial-obligation
// payable (the First Invoice) for an invoice-mode lease at SIGN time (Phase 8
// — lease-activation-flow design §9: "move invoice-mode off on-activation").
// Wired in bootstrap to financial's *FirstInvoiceOnActivation (its
// OnLeaseSigned method — same resolve+ensure-account+generate orchestration,
// reused unchanged so the composition math is never duplicated). No-op for
// schedule-mode leases (the resolver's BillingMode gate) and flag-gated
// (IsInvoiceGenerationEnabled) exactly like the activation-time path.
//
// Idempotent: the underlying generator probes (lease, first, period_start)
// before inserting, so calling this twice (e.g. SignLease called again, or a
// lease that is later re-activated) never double-generates. For the same
// reason it remains safe for the pre-existing on-activation trigger
// (rental.lease.activated → FirstInvoiceOnActivation) to also stay wired as a
// redundant safety net — it will simply observe the invoice already exists.
type FirstInvoiceOnSign interface {
	OnLeaseSigned(ctx context.Context, leaseID, tenantID, signedBy domain.ID) error
}

// WithFirstInvoiceOnSign wires the optional Phase 8 sign-time First Invoice
// materializer. Nil-safe: leaving it unset means invoice-mode leases keep the
// pre-Phase-8 behaviour of generating their First Invoice only on activation.
func (s *LeaseService) WithFirstInvoiceOnSign(f FirstInvoiceOnSign) *LeaseService {
	s.firstInvoiceOnSign = f
	return s
}

// triggerFirstInvoiceOnSign calls the optional Phase 8 hook, best-effort: a
// failure is logged but never blocks the sign action — this mirrors how the
// equivalent on-activation path (FirstInvoiceOnActivation) is wired as a
// fire-and-forget event handler elsewhere, and keeps the First Invoice
// materialization from becoming a reason the operator can't sign a lease.
func (s *LeaseService) triggerFirstInvoiceOnSign(ctx context.Context, lease *rentalDomain.Lease, signedBy domain.ID) {
	if s.firstInvoiceOnSign == nil {
		return
	}
	if err := s.firstInvoiceOnSign.OnLeaseSigned(ctx, lease.ID, lease.TenantID, signedBy); err != nil {
		log.Printf("WARN: first-invoice-on-sign for lease %s: %v", lease.ID, err)
	}
}

// FirstInvoiceStatusReader resolves whether an invoice-mode lease's first
// invoice (the pre-activation initial-obligation payable materialized at sign
// — Phase 8) exists and is settled. Backs the Phase 9 activation gate
// (lease-activation-flow design §9) for BillingModeInvoice leases, mirroring
// what paymentRepo.FindFirstPaymentByLease does for schedule-mode. Wired in
// bootstrap to the financial invoice repository so this module stays free of a
// financial import.
type FirstInvoiceStatusReader interface {
	// FirstInvoiceSettled reports whether a (billing_role=first) invoice has
	// been materialized for the lease (found) and, if so, whether it is fully
	// paid/overpaid (settled). found=false means no first invoice exists yet
	// — unlike the schedule-mode "no row = legacy = gate open" fallback, this
	// must NOT be treated as "nothing to collect" for a go-forward
	// invoice-mode lease (see activateLeaseWithGate).
	FirstInvoiceSettled(ctx context.Context, leaseID, tenantID domain.ID) (found bool, settled bool, err error)
}

// InitialObligationInvoiceReader resolves the full obligation breakdown
// (deposit + prepaid rent + fees, total/paid/outstanding/settled) from an
// invoice-mode lease's first invoice, for GetLease's `initial_obligation`
// field (Phase 9/10 prep — lease-activation-flow design §9/§10). found=false
// means no first invoice has been materialized yet. Wired in bootstrap to the
// financial invoice repository so this module stays free of a financial
// import. Distinct from FirstInvoiceStatusReader (the narrow, hot-path
// activation-gate check) to keep that port cheap.
type InitialObligationInvoiceReader interface {
	FirstInvoiceObligation(ctx context.Context, leaseID, tenantID domain.ID) (ob rentalDomain.InitialObligation, found bool, err error)
}

// WithInitialObligationInvoiceReader wires the optional invoice-mode
// obligation-breakdown reader. Nil-safe: an invoice-mode lease's GetLease
// response simply omits `initial_obligation` when unset.
func (s *LeaseService) WithInitialObligationInvoiceReader(r InitialObligationInvoiceReader) *LeaseService {
	s.initialObligationInvoiceReader = r
	return s
}

// WithFirstInvoiceStatusReader wires the optional Phase 9 invoice-mode
// activation-gate reader. Nil-safe: leaving it unset means an invoice-mode
// lease's activation gate fails OPEN (pre-Phase-9 behaviour — only the
// schedule-mode rent_payments check applies) — a bootstrap wiring gap, not an
// expected production configuration.
func (s *LeaseService) WithFirstInvoiceStatusReader(r FirstInvoiceStatusReader) *LeaseService {
	s.firstInvoiceStatusReader = r
	return s
}

// ConvertToInvoiceBilling onboards an existing (mid-lease) renter onto
// invoice-first billing (IF-11): flips the lease to billing_mode=invoice, sets
// the billing anchor (the first period MAAGI bills — pre-onboarding periods,
// already paid under the prior system, are never back-billed), and ensures the
// renter_account so recurring charges post + reconcile. It issues NO first
// invoice (deposit/prepaid were not collected by MAAGI).
//
// Idempotent + retry-safe: re-converting an invoice-mode lease just refreshes
// the anchor; the account ensure is get-or-create. The lease flip and the
// (cross-module) account ensure are not one transaction, but both are
// idempotent so a retry converges.
func (s *LeaseService) ConvertToInvoiceBilling(ctx context.Context, leaseID, tenantID, by domain.ID, anchor *time.Time, openingBalance *domain.Money) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}

	lease.BillingMode = rentalDomain.BillingModeInvoice
	if anchor != nil {
		lease.BillingAnchorDate = anchor
	} else if lease.BillingAnchorDate == nil {
		// Default anchor = now: MAAGI bills from the current period forward.
		now := time.Now().UTC()
		lease.BillingAnchorDate = &now
	}
	lease.UpdatedBy = by
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("convert lease %s to invoice billing: %w", leaseID, err)
	}

	seedArrears := s.openingBalanceSeeder != nil && openingBalance != nil && openingBalance.Amount > 0

	// Ensure the renter_account, then optionally seed the carried-forward
	// invoice (both cross-module, idempotent, no first invoice). Retry-safe.
	if s.invoiceAccountEnsurer != nil || seedArrears {
		if lease.RenterID == nil || lease.RenterID.IsEmpty() {
			return nil, fmt.Errorf("convert lease %s: cannot onboard — lease has no renter", leaseID)
		}
		renter, rErr := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if rErr != nil {
			return nil, fmt.Errorf("convert lease %s: resolve renter: %w", leaseID, rErr)
		}
		var ownerID domain.ID
		if s.propertyRepo != nil {
			if prop, pErr := s.propertyRepo.FindByID(ctx, lease.PropertyID); pErr == nil && prop != nil {
				ownerID = prop.OwnerID
			}
		}

		if s.invoiceAccountEnsurer != nil {
			if err := s.invoiceAccountEnsurer.EnsureRenterAccountForLease(ctx, RenterAccountEnsureParams{
				TenantID:        tenantID,
				By:              by,
				LeaseID:         leaseID,
				RenterID:        renter.GetID(),
				PropertyID:      lease.PropertyID,
				OwnerID:         ownerID,
				UnitID:          lease.UnitID,
				EngagementID:    lease.EngagementID,
				SecurityDeposit: lease.SecurityDeposit,
				Currency:        lease.MonthlyRent.Currency,
				RenterName:      renter.GetFullName(),
				RenterEmail:     renter.Email,
				RenterPhone:     renter.Phone,
			}); err != nil {
				return nil, fmt.Errorf("convert lease %s: ensure renter account: %w", leaseID, err)
			}
		}

		// P4 — seed AFTER the account is invoice-mode so the opening-balance
		// charge posts against it (delta-0). Dated at the anchor (the onboarding
		// snapshot). Idempotent per lease on the financial side.
		if seedArrears {
			if err := s.openingBalanceSeeder.SeedOpeningBalance(ctx, OpeningBalanceParams{
				TenantID:    tenantID,
				By:          by,
				LeaseID:     leaseID,
				RenterID:    renter.GetID(),
				PropertyID:  lease.PropertyID,
				RenterName:  renter.GetFullName(),
				RenterEmail: renter.Email,
				LeaseType:   lease.LeaseType,
				Amount:      *openingBalance,
				AsOf:        *lease.BillingAnchorDate,
			}); err != nil {
				return nil, fmt.Errorf("convert lease %s: seed opening balance: %w", leaseID, err)
			}
		}
	}

	return &LeaseResponse{Lease: lease}, nil
}
