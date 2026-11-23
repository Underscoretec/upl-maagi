package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

var (
	ErrLeaseNotFound                     = errors.New("lease not found")
	ErrLeaseAlreadyExists                = errors.New("lease already exists for this property")
	ErrInvalidLeaseData                  = errors.New("invalid lease data")
	ErrUnauthorizedLeaseAccess           = errors.New("unauthorized access to lease")
	ErrLeaseCannotBeDeleted              = errors.New("lease cannot be deleted")
	ErrLeaseNotActive                    = errors.New("lease is not active")
	ErrLeaseAlreadySigned                = errors.New("lease is already signed")
	ErrLeaseAlreadyTerminated            = errors.New("lease is already terminated")
	ErrInvalidLeaseTransition            = errors.New("invalid lease status transition")
	ErrPropertyAlreadyLeased             = errors.New("property is already leased")
	ErrLeasePartyNotFound                = errors.New("lease party not found")
	ErrLeasePartyAlreadyExists           = errors.New("renter is already a party to this lease")
	ErrInvalidPartyRole                  = errors.New("invalid party role")
	ErrLeaseTransitionActionNotAvailable = errors.New("transition action not available for current lease status")

	// ErrNoActiveRentalEngagement is kept for backward compatibility; new code
	// should reference ErrNoRentalEngagement or ErrCannotAttachLiveLeaseToClosedEngagement.
	// Deprecated: no longer returned by CreateLease.
	ErrNoActiveRentalEngagement = errors.New("no active rental engagement for this property")

	// ErrNoRentalEngagement is returned by CreateLease when no engagement of any
	// status (active, closed, paused, etc.) is found for the property+tenant pair.
	ErrNoRentalEngagement = errors.New("no rental engagement for this property")

	// ErrCannotAttachLiveLeaseToClosedEngagement is returned when a caller attempts
	// to create a live (active/draft/pending) lease on a property whose rental
	// engagement is no longer active (closed/paused/draft). Only terminal lease
	// statuses (terminated, expired, cancelled, renewed) are permitted in that case.
	ErrCannotAttachLiveLeaseToClosedEngagement = errors.New("cannot attach a live (active/draft/pending) lease to a closed rental engagement")
)

// leaseStageToActionMap translates a workflow stage ID to the action name
// exposed on the API. Used when building the available-transitions list.
var leaseStageToActionMap = map[string]string{
	"pending":    "submit_for_approval",
	"active":     "activate",
	"expired":    "mark_expired",
	"terminated": "terminate",
	"renewed":    "renew",
}

// leaseActionToStageMap is the reverse of leaseStageToActionMap.
// Used in TransitionLease to determine the target status from an action name.
var leaseActionToStageMap = map[string]string{
	"submit_for_approval": "pending",
	"activate":            "active",
	"mark_expired":        "expired",
	"terminate":           "terminated",
	"renew":               "renewed",
}

type LeaseService struct {
	leaseRepo              rentalDomain.LeaseRepository
	paymentRepo            rentalDomain.RentPaymentRepository
	renterRepo             rentalDomain.RenterProfileRepository
	unitRepo               propertyDomain.UnitRepository                // For "Everything is a Unit" model
	propertyRepo           propertyDomain.PropertyRepository            // For property status recalculation
	documentService        *documentsServices.DocumentGenerationService // Documents Module integration
	eventPublisher         *events.EventPublisherService
	kpiTracker             *reportingServices.KPITrackerService
	maintenanceRequestRepo MaintenanceRequestPreviewRepository
	partyEventRepo         rentalDomain.LeasePartyHistoryEventRepository // Party change audit trail
	workflowService        *sharedServices.WorkflowConfigService
	engagementChecker      EngagementStatusChecker
	numberingRepo          rentalDomain.LeaseNumberingRepository // Optional: active numbering scheme lookup
	numberGenerator        rentalDomain.LeaseNumberGenerator     // Optional: generates lease numbers per scheme
	tenantRepo             tenantDomain.TenantRepository         // Optional: used to resolve tenant primary language
	countryPackProfiles    CountryPackProfileReader              // Optional: L1 country-pack payment profile (nil = no L1 contribution)

	// Wave 1D / Design A — payment-cadence resolver + first-payment row
	// creation. firstPaymentService and the standalone status-provider are gone
	// — Design A folded the first payment into rent_payments as a tagged row,
	// so the activation gate just queries the rent payment repo directly.
	leaseSettingsResolver *LeaseSettingsResolver                 // resolves effective PaymentProfile; nil = legacy fallback
	l0Provider            *customizations.PlatformConfigProvider // L0 payment-profile default from config.platform_configs; nil = Go constructor

	// feeCatalogReader resolves the tenant's effective fee catalog so
	// first-payment fee codes carry real amounts + locale-aware labels
	// (Phase 7 — lease-activation-flow design §9). Optional; nil = fee codes
	// fall back to the zero-amount stub (pre-Phase-7 behaviour).
	feeCatalogReader FeeCatalogReader

	// entityConfigWriter syncs a lease's payment-profile override to the centralized L3 entity store on
	// create/edit (config consolidation C3.2 — dual-write; lease.Settings stays authoritative until C3.5).
	// Only leases that actually override a default are written (no row for default-inheriting leases).
	// Optional; nil = no store sync (pre-C3 behaviour).
	entityConfigWriter customizations.EntityConfigWriter

	// txManager makes the lease persist + entityConfigWriter sync atomic (C3.2b in-tx hardening): both
	// enlist one tenant tx, so a failed override sync rolls the lease back instead of losing a cadence
	// override once leases.settings is dropped (C3.5). Optional; nil = sequential persist + best-effort
	// sync (pre-hardening behaviour).
	txManager leaseTxManager

	// invoiceAccountEnsurer ensures a financial renter_account when converting a
	// lease to invoice billing (IF-11 P3). Optional; wired in bootstrap. nil =
	// convert flips the lease only (no account ensure).
	invoiceAccountEnsurer InvoiceAccountEnsurer

	// openingBalanceSeeder seeds a carried-forward invoice for an inherited
	// renter's real arrears at convert time (IF-11 P4). Optional; wired in
	// bootstrap. nil = no opening balance is seeded.
	openingBalanceSeeder OpeningBalanceSeeder

	// firstInvoiceOnSign materializes the pre-activation First Invoice for
	// invoice-mode leases at sign time (Phase 8). Optional; wired in bootstrap
	// to financial's FirstInvoiceOnActivation.OnLeaseSigned. nil = invoice-mode
	// leases keep generating their First Invoice on activation only.
	firstInvoiceOnSign FirstInvoiceOnSign

	// firstInvoiceStatusReader backs the Phase 9 activation gate for
	// invoice-mode leases (is the first invoice settled?). Optional; wired in
	// bootstrap to the financial invoice repository. nil = the gate fails open
	// for invoice-mode leases (pre-Phase-9 behaviour).
	firstInvoiceStatusReader FirstInvoiceStatusReader

	// initialObligationInvoiceReader resolves the full obligation breakdown
	// for GetLease's `initial_obligation` field on invoice-mode leases.
	// Optional; wired in bootstrap. nil = `initial_obligation` is omitted for
	// invoice-mode leases.
	initialObligationInvoiceReader InitialObligationInvoiceReader

	// invoiceArrears (IF-11 G8) sources an invoice-mode lease's arrears (before a
	// billing month) from the invoice ledger for the monthly-invoice preview.
	// Optional; nil → the preview uses the rent_payments path (legacy).
	invoiceArrears LeaseInvoiceArrearsReader

	// invoiceFigures (IF-11 G6) sources an invoice-mode lease's per-period figures
	// (arrears / rent due / recovered / unpaid) from the invoice ledger for the
	// per-lease payment summary. Optional; nil → rent_payments path (legacy).
	invoiceFigures LeaseInvoiceFiguresReader

	// invoiceSummary (Alt A part 2) sources the fuller invoice-mode summary figure
	// set — arrears due now, receipt/overdue counts, collection rate on
	// billed-to-date. Preferred over invoiceFigures for invoice-mode leases when
	// wired. Optional; nil → invoiceFigures path.
	invoiceSummary LeaseInvoiceSummaryReader

	// Temporal pilot — outbox-backed event publishing. The store publishes
	// non-transactional schedule events (payment.scheduled) directly; the
	// txWriter persists ActivateLease's lease/unit/event writes atomically. Fall
	// back to eventPublisher when the writer is not wired.
	outboxStore *outbox.OutboxStore
	txWriter    leaseTxWriter

	// commissionWriter persists a per-lease agency-commission override as a
	// lease-scope commission rule after lease creation (Deliverable A). Optional;
	// nil = overrides are ignored (lease inherits the engagement/owner rate).
	// Its type + the WithLeaseCommissionWriter setter live in
	// lease_commission_override.go.
	commissionWriter LeaseCommissionOverrideWriter
}

// leaseTxWriter runs the lease-activation unit of work (lease update + tx-scoped
// side effects + outbox event) in one transaction. The concrete impl
// (repositories.LeaseActivationTxWriter) owns the persistence driver, keeping
// this service driver-free. Nil selects the direct event-bus fallback path.
type leaseTxWriter interface {
	ActivateLeaseWithEvent(ctx context.Context, lease *rentalDomain.Lease, event domain.DomainEvent, withinTx func(ctx context.Context) error) error
}

// leaseTxManager runs a unit-of-work in the lease's tenant tx (persistence.TxManager shape; satisfied
// structurally by database.PgxTxManager). Used to make the lease persist + L3 store override sync atomic.
type leaseTxManager interface {
	WithinTenantTx(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error
}

// SetOutboxStore wires the outbox store (for non-transactional schedule events)
// and the transactional lease-activation writer. When the writer is provided,
// ActivateLease persists the LeaseActivatedEvent atomically with the lease/unit
// state update so the Workflow Starter Consumer (and existing fire-and-forget
// handlers) reliably observe activation.
func (s *LeaseService) SetOutboxStore(store *outbox.OutboxStore, txWriter leaseTxWriter) {
	s.outboxStore = store
	s.txWriter = txWriter
}

// SetTenantRepo wires the tenant repository for language resolution.
// This is an optional dependency — if not set, language defaults to "en".
func (s *LeaseService) SetTenantRepo(r tenantDomain.TenantRepository) {
	s.tenantRepo = r
}

// CountryPackProfileReader is the narrow port LeaseService uses to read the
// L1 country-pack payment profile for a tenant. Satisfied by the tenant
// module's country-pack reader (GetPaymentProfileForTenant). Optional — a nil
// reader, or a lookup that errors/returns nothing, contributes no L1 override
// so resolution falls through to L0 → L2 → L3 (the prior behaviour).
type CountryPackProfileReader interface {
	GetPaymentProfileForTenant(ctx context.Context, tenantID domain.ID) (*tenantDomain.PaymentProfileSnapshot, error)
}

// WithCountryPackProfiles wires the L1 country-pack payment-profile reader so
// resolvePaymentProfile consults the platform-admin country default before the
// tenant override. Nil-safe; returns the receiver for chaining.
func (s *LeaseService) WithCountryPackProfiles(r CountryPackProfileReader) *LeaseService {
	s.countryPackProfiles = r
	return s
}

// WithLeaseSettingsResolver wires the LeaseSettingsResolver used by the
// schedule generator and first-payment row creation (Wave 1D).
// When nil, generatePaymentSchedule falls back to the pre-Wave-1D monthly
// hard-coded logic so existing behaviour is preserved.
func (s *LeaseService) WithLeaseSettingsResolver(r *LeaseSettingsResolver) *LeaseService {
	s.leaseSettingsResolver = r
	return s
}

// SetL0Provider wires the DB-backed L0 provider (config consolidation CFG.1c) so the
// payment-profile platform default is read from config.platform_configs (admin-editable)
// rather than the Go constructor. Optional / nil-safe — unset keeps DefaultPaymentProfile().
func (s *LeaseService) SetL0Provider(p *customizations.PlatformConfigProvider) {
	s.l0Provider = p
}

// l0PaymentProfile returns the L0 payment-profile default: the config.platform_configs
// "billing.payment_schedule" override if present, else the Go constructor (the safe fallback).
func (s *LeaseService) l0PaymentProfile(ctx context.Context) rentalDomain.PaymentProfile {
	p, _ := customizations.ResolveL0(ctx, s.l0Provider, "billing.payment_schedule", rentalDomain.DefaultPaymentProfile())
	return p
}

// WithFeeCatalogReader wires the tenant fee-catalog reader used to resolve
// first-payment fee codes to real amounts (Phase 7). Nil-safe: leaving it
// unset keeps the pre-Phase-7 zero-amount stub behaviour.
func (s *LeaseService) WithFeeCatalogReader(r FeeCatalogReader) *LeaseService {
	s.feeCatalogReader = r
	return s
}

// WithEntityConfigWriter wires the L3 entity-config store so lease create/edit syncs a lease's
// payment-profile override to the store (C3.2). Nil-safe: unset = no store sync.
func (s *LeaseService) WithEntityConfigWriter(w customizations.EntityConfigWriter) *LeaseService {
	s.entityConfigWriter = w
	return s
}

// WithTxManager wires a tenant unit-of-work so the lease persist and the L3 store override sync run
// atomically (C3.2b in-tx hardening). Nil-safe: unset = sequential persist + best-effort sync (the
// pre-hardening behaviour, used by unit tests that don't need a real tx). Satisfied structurally by
// database.PgxTxManager.
func (s *LeaseService) WithTxManager(tm leaseTxManager) *LeaseService {
	s.txManager = tm
	return s
}

// persistLeaseWithOverrideSync runs the lease persist (persist) and the L3 store override sync as ONE
// atomic unit when a txManager is wired: both enlist the same tenant tx, so a failed override sync rolls
// the lease back rather than silently losing a cadence override once leases.settings is gone (the C3.5
// import-safety requirement). Without a txManager (unit tests), it falls back to sequential persist +
// best-effort sync — the pre-hardening behaviour.
func (s *LeaseService) persistLeaseWithOverrideSync(ctx context.Context, tenantID domain.ID, lease *rentalDomain.Lease, persist func(context.Context) error) error {
	if s.txManager == nil {
		if err := persist(ctx); err != nil {
			return err
		}
		s.syncLeaseOverridesToStore(ctx, lease, tenantID) // best-effort (column authoritative)
		return nil
	}
	return s.txManager.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := persist(txCtx); err != nil {
			return err
		}
		return s.writeLeaseOverridesToStore(txCtx, lease, tenantID) // error-propagating → atomic
	})
}

// writeLeaseOverridesToStore mirrors a lease's payment-profile override into the centralized L3 entity
// store as a DELTA against the lease's inherited default (config consolidation A), returning any error so
// the caller can make it atomic with the lease persist. Only fields that genuinely DIFFER from the
// resolved L0→L1→L2 default are stored; a lease whose profile matches the inherited default in every
// field gets NO row (so the store never fills with rows that merely duplicate the default — the common
// bulk-import case). The matching-field CLEARs make an UPDATE drop a field that has reverted to default.
func (s *LeaseService) writeLeaseOverridesToStore(ctx context.Context, lease *rentalDomain.Lease, tenantID domain.ID) error {
	if s.entityConfigWriter == nil || lease == nil || lease.Settings == nil {
		return nil
	}
	var writes []customizations.ConfigKnobWrite
	if lease.Settings.PaymentProfile != nil {
		def := s.resolveInheritedProfile(ctx, lease)
		writes = rentalDomain.PaymentProfileDeltaWrites(*lease.Settings.PaymentProfile, def)
	}
	// Per-lease first-payment inputs (fee quantity/amount overrides, direct-lease skip) are lease-only:
	// written as-is in the same row, set-or-clear.
	writes = append(writes, rentalDomain.FirstPaymentInputsWrites(lease.Settings.FirstPayment)...)
	// A non-nil FirstPayment (even empty) is an explicit write: its clears must reach an existing row.
	differs := lease.Settings.FirstPayment != nil || lease.Settings.ClearStoredOverrides
	for _, w := range writes {
		if w.Value != nil { // at least one field differs from the inherited default
			differs = true
			break
		}
	}
	if !differs {
		return nil // lease matches the inherited default — no entity row
	}
	ref := customizations.EntityRef{TenantID: tenantID, Type: customizations.EntityKindLease, ID: lease.GetID()}
	return s.entityConfigWriter.ApplyEntityOverrides(ctx, ref, nil, "lease write sync", writes)
}

// syncLeaseOverridesToStore is the best-effort wrapper around writeLeaseOverridesToStore for the
// no-txManager path: a store-sync failure is logged, never fails the lease op (lease.Settings stays
// authoritative until C3.5).
func (s *LeaseService) syncLeaseOverridesToStore(ctx context.Context, lease *rentalDomain.Lease, tenantID domain.ID) {
	if err := s.writeLeaseOverridesToStore(ctx, lease, tenantID); err != nil {
		log.Printf("WARN: C3.2 entity-config store sync failed for lease %s: %v", lease.GetID(), err)
	}
}

// Design A removed WithFirstPaymentService and WithFirstPaymentStatusProvider.
// The first-payment row is now created inline in CreateLease via the rent
// payment repository, and the activation gate queries the same repo directly
// (see activateLeaseWithGate below). Builder pattern preserved for the
// remaining LeaseSettingsResolver dependency only.

// activateLeaseWithGate is the Design A activation gate, extended by Phase 9
// (lease-activation-flow design §9) to cover both billing modes:
//   - schedule mode: the lease's first-payment rent_payments row
//     (payment_kind='first_payment') must be paid/overpaid, OR no row exists
//     at all (legacy leases pre-Design A) → gate open.
//   - invoice mode: the lease's first invoice (materialized at sign — Phase 8)
//     must be paid/overpaid. Unlike schedule mode, "no invoice at all" does
//     NOT open the gate for a go-forward lease — BillingModeInvoice only
//     exists for leases created under IF-9 (after Design A), so an absent
//     first invoice means the obligation hasn't been materialized/collected
//     yet, never "this predates the gate".
//
// Grandfathered leases bypass both checks. Wraps Lease.Activate.
func (s *LeaseService) activateLeaseWithGate(ctx context.Context, lease *rentalDomain.Lease, activatedBy domain.ID) error {
	// Grandfathered leases (legacy imports + pre-fix bulk bypass) skip the
	// initial-obligation gate entirely, in both billing modes. Operators can't
	// reconstruct payment history for leases imported with "this is already
	// active and renter is paying" — see F5 in FOLLOW-UPS.md. The date-window
	// check inside Activate() still applies.
	if lease.ImportGrandfatheredAt != nil {
		return lease.Activate(activatedBy)
	}

	if lease.BillingMode == rentalDomain.BillingModeInvoice {
		if s.firstInvoiceStatusReader != nil {
			found, settled, err := s.firstInvoiceStatusReader.FirstInvoiceSettled(ctx, lease.ID, lease.TenantID)
			if err != nil {
				return fmt.Errorf("checking first-invoice status: %w", err)
			}
			if !found || !settled {
				return rentalDomain.ErrLeaseFirstPaymentNotCollected
			}
		}
		return lease.Activate(activatedBy)
	}

	if s.paymentRepo != nil {
		fp, err := s.paymentRepo.FindFirstPaymentByLease(ctx, lease.ID, lease.TenantID)
		if err != nil {
			return fmt.Errorf("checking first-payment status: %w", err)
		}
		// nil = legacy lease (no first-payment row at all) → gate open.
		// Non-nil = check status. Paid / Overpaid satisfy the gate.
		if fp != nil && fp.Status != rentalDomain.PaymentStatusPaid && fp.Status != rentalDomain.PaymentStatusOverpaid {
			return rentalDomain.ErrLeaseFirstPaymentNotCollected
		}
	}
	return lease.Activate(activatedBy)
}

// resolveTenantOrgLang returns the tenant organization's (agency's) primary language, or "" if unavailable.
// Note: "tenant" here refers to the organization/agency, NOT the renter/locataire.
func (s *LeaseService) resolveTenantOrgLang(ctx context.Context, tenantID domain.ID) string {
	if s.tenantRepo == nil {
		return ""
	}
	lang, err := s.tenantRepo.GetPrimaryLanguage(ctx, tenantID)
	if err != nil {
		return ""
	}
	return lang
}

// MaintenanceRequestPreviewRepository provides access to completed maintenance requests
// for computing tenant-billable maintenance charges in invoice previews.
type MaintenanceRequestPreviewRepository interface {
	FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error)
}

// EngagementStatusChecker validates that an active engagement exists for a property.
// This decouples the rental module from the engagement domain while enforcing
// the business rule that leases require an active rental mandate.
type EngagementStatusChecker interface {
	// HasActiveEngagement returns true when the engagement for the given property+type
	// is in active status. Retained for MaintenanceRequestService compatibility.
	HasActiveEngagement(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error)

	// GetEngagementStatus returns the engagement's current status string and whether
	// an engagement was found at all. The status is returned as a plain string (e.g.
	// "active", "closed", "paused", "draft") so the rental module does not need to
	// import engagement domain types directly.
	GetEngagementStatus(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (status string, found bool, err error)
}

// Request/Response DTOs
type CreateLeaseRequest struct {
	PropertyID   *domain.ID `json:"property_id,omitempty"`   // Optional: can be derived from unit_id
	UnitID       *domain.ID `json:"unit_id,omitempty"`       // Preferred: leases are tied to units
	EngagementID *domain.ID `json:"engagement_id,omitempty"` // Links lease to a rental engagement
	RenterID     *domain.ID `json:"renter_id,omitempty"`     // existing-renter context
	// New Lease orchestration — supply the renter party one of three ways
	// (mutually exclusive with each other and RenterID), resolved by the handler
	// before CreateLease: NewRenter creates an inline party (any renter type);
	// ProspectID converts an approved prospect (reusing the prospect's draft lease).
	NewRenter                 *CreateRenterProfileRequest    `json:"new_renter,omitempty"`
	ProspectID                *domain.ID                     `json:"prospect_id,omitempty"`
	MonthlyRent               domain.Money                   `json:"monthly_rent" binding:"required"`
	SecurityDeposit           domain.Money                   `json:"security_deposit" binding:"required"`
	DepositCustody            rentalDomain.DepositCustody    `json:"deposit_custody,omitempty"` // Optional: who holds the deposit; defaults from amount
	StartDate                 time.Time                      `json:"start_date" binding:"required"`
	EndDate                   time.Time                      `json:"end_date" binding:"required"`
	LeaseTerms                *rentalDomain.LeaseTerms       `json:"lease_terms"`
	RentalConditions          *rentalDomain.RentalConditions `json:"rental_conditions,omitempty"` // Includes fees
	Status                    rentalDomain.LeaseStatus       `json:"status,omitempty"`            // Optional: defaults to draft if no renter
	SkipVerification          bool                           `json:"-"`                           // Internal: skip renter verification (for imports)
	SuppressPaymentGeneration bool                           `json:"-"`                           // Internal: import-time flag — skip auto payment schedule
	GenerateScheduleFromDate  *time.Time                     `json:"-"`                           // Internal: import-time flag — lower bound for generated payment due dates
	SuppressScheduleEvents    bool                           `json:"-"`                           // Internal: bulk-import flag — skip the per-payment rental.payment.scheduled outbox event (a 68k-row backfill would otherwise flood NATS/WS). The rows are still created; only the per-row workflow trigger is suppressed.
	ImportGrandfathered       bool                           `json:"-"`                           // Internal: stamp ImportGrandfatheredAt — gate skips signed_at + first-payment checks (see F5)

	// Phase 2 (lease-cadence import support). When non-nil, persisted into
	// lease.Settings as a sparse override of the tenant lease_defaults. The
	// LeaseSettingsResolver merges platform → tenant → this override at read
	// time for cadence (basis/frequency/due_day/overflow) and first-payment
	// (deposit_months/prepaid_rent_months/fee_codes). Imports populate this
	// from the new CSV columns via ParseCadenceOverride; the JSON API can
	// also pass it directly when needed for a one-off override.
	Settings *rentalDomain.LeaseSettings `json:"settings,omitempty"`

	// Create-lease inputs (Deliverable A). Optional; empty = today's defaults
	// (residential, config-resolved composition). LeaseType drives the first-
	// invoice composition (residential vs commercial); CompositionChoice selects
	// the residential regulatory track (enregistrement | legalisation).
	LeaseType         string `json:"lease_type,omitempty"`
	CompositionChoice string `json:"composition_choice,omitempty"`

	// CommissionOverride, when set, records a per-lease agency-commission override
	// (the wizard's commission field deviating from the engagement default). After
	// the lease is created it is written as a lease-scope financial.commission_rules
	// row (via the LeaseCommissionOverrideWriter port), so the resolver applies it
	// to this lease's future rent. nil = inherit the engagement/owner-account rate.
	CommissionOverride *LeaseCommissionOverride `json:"commission_override,omitempty"`
}

// GetRenterID returns the renter ID or nil if not specified (valid for draft leases)
func (r *CreateLeaseRequest) GetRenterID() *domain.ID {
	if r.RenterID != nil && !r.RenterID.IsZero() {
		return r.RenterID
	}
	return nil
}

// IsDraft returns true if this is a draft lease request
func (r *CreateLeaseRequest) IsDraft() bool {
	return r.Status == rentalDomain.LeaseStatusDraft || r.Status == ""
}

type UpdateLeaseRequest struct {
	Status           *rentalDomain.LeaseStatus      `json:"status,omitempty"`
	LeaseTerms       *rentalDomain.LeaseTerms       `json:"lease_terms,omitempty"`
	RentalConditions *rentalDomain.RentalConditions `json:"rental_conditions,omitempty"`
	ContractURL      *string                        `json:"contract_url,omitempty"`

	// Phase 3.2 — per-lease cadence + first-payment override. When non-nil,
	// replaces lease.Settings. Sending an explicit empty object {} (or nil
	// for individual fields inside) is the way to clear the override.
	// Note: changing Settings does NOT regenerate the recurring schedule
	// in v1 — that's a future endpoint. The change takes effect on the
	// NEXT schedule regeneration / first-payment snapshot rebuild.
	Settings *rentalDomain.LeaseSettings `json:"settings,omitempty"`
}

// PatchLeaseRequest is the partial-update body for PATCH /api/v1/rental/leases/:id.
//
// Two modes:
//
//  1. Field update — `action` is nil. Any non-nil field is applied (partial
//     update semantics). Replaces the broken PUT (F6).
//
//  2. State transition — `action` is set ("sign" | "activate" | "terminate" |
//     "cancel" | "renew"). The corresponding action payload fields are
//     consumed; field-update fields MUST be absent (rejected with
//     LEASE_BODY_MIXES_TRANSITION_AND_EDIT). Replaces the per-action POSTs
//     (F7).
//
// JSON tags are snake_case per CLAUDE-API-GUIDELINES.
type PatchLeaseRequest struct {
	// Action signals a state transition. When non-nil, only action-specific
	// payload fields are consumed and field-update fields must be absent.
	Action *string `json:"action,omitempty"`

	// ── Action payload fields (consumed only when Action is set) ────────

	// sign: required URL pointing at the signed-contract PDF in storage.
	SignedContractURL *string `json:"signed_contract_url,omitempty"`

	// terminate / cancel: required human-readable explanation.
	Reason *string `json:"reason,omitempty"`

	// terminate: effective termination date (required) + optional notice days.
	TerminationDate *time.Time `json:"termination_date,omitempty"`
	NoticeDays      *int       `json:"notice_days,omitempty"`

	// renew: new end date (required), optional new rent + updated terms.
	NewEndDate     *time.Time               `json:"new_end_date,omitempty"`
	NewMonthlyRent *domain.Money            `json:"new_monthly_rent,omitempty"`
	UpdatedTerms   *rentalDomain.LeaseTerms `json:"updated_terms,omitempty"`

	// convert_to_invoice_billing (IF-11): optional billing anchor (the first
	// period MAAGI bills). Omitted → defaults to now (bill from the current
	// period forward; pre-onboarding periods are not back-billed).
	BillingAnchorDate *time.Time `json:"billing_anchor_date,omitempty"`

	// convert_to_invoice_billing (IF-11 P4): optional carried-forward arrears to
	// seed as a single opening-balance invoice, so the ledger + invoice sides
	// open in agreement. Omitted / non-positive → the account opens at 0.
	OpeningBalance *domain.Money `json:"opening_balance,omitempty"`

	// ── Field-update fields (consumed only when Action is nil) ──────────

	// Identity edits — typically only valid before activation
	PropertyID *domain.ID `json:"property_id,omitempty"`
	UnitID     *domain.ID `json:"unit_id,omitempty"`
	RenterID   *domain.ID `json:"renter_id,omitempty"`

	// Financial terms
	MonthlyRent     *domain.Money                `json:"monthly_rent,omitempty"`
	SecurityDeposit *domain.Money                `json:"security_deposit,omitempty"`
	DepositCustody  *rentalDomain.DepositCustody `json:"deposit_custody,omitempty"`

	// Dates
	StartDate  *time.Time `json:"start_date,omitempty"`
	EndDate    *time.Time `json:"end_date,omitempty"`
	MoveInDate *time.Time `json:"move_in_date,omitempty"`

	// Classification + portal
	LeaseType *string `json:"lease_type,omitempty"`
	// CompositionChoice is the residential regulatory track (enregistrement | legalisation).
	CompositionChoice *string `json:"composition_choice,omitempty"`
	SendPortalInvite  *bool   `json:"send_portal_invite,omitempty"`

	// Document references (signed contract is set via action=sign; this is
	// the unsigned draft URL)
	ContractURL *string `json:"contract_url,omitempty"`

	// Complex sub-objects
	LeaseTerms       *rentalDomain.LeaseTerms       `json:"lease_terms,omitempty"`
	RentalConditions *rentalDomain.RentalConditions `json:"rental_conditions,omitempty"`
	Settings         *rentalDomain.LeaseSettings    `json:"settings,omitempty"`
}

// HasFieldEdits returns true if the request carries any field-update field.
// Used to enforce the "transition XOR edit" rule in the handler.
func (r *PatchLeaseRequest) HasFieldEdits() bool {
	return r.PropertyID != nil ||
		r.UnitID != nil ||
		r.RenterID != nil ||
		r.MonthlyRent != nil ||
		r.SecurityDeposit != nil ||
		r.DepositCustody != nil ||
		r.StartDate != nil ||
		r.EndDate != nil ||
		r.MoveInDate != nil ||
		r.LeaseType != nil ||
		r.SendPortalInvite != nil ||
		r.ContractURL != nil ||
		r.LeaseTerms != nil ||
		r.RentalConditions != nil ||
		r.Settings != nil
}

type SignLeaseRequest struct {
	SignedContractURL string `json:"signed_contract_url" binding:"required"`
}

type TerminateLeaseRequest struct {
	Reason          string    `json:"reason" binding:"required"`
	TerminationDate time.Time `json:"termination_date" binding:"required"`
	NoticeDays      int       `json:"notice_days"`
}

type RenewLeaseRequest struct {
	NewEndDate     time.Time                `json:"new_end_date" binding:"required"`
	NewMonthlyRent *domain.Money            `json:"new_monthly_rent,omitempty"`
	UpdatedTerms   *rentalDomain.LeaseTerms `json:"updated_terms,omitempty"`
}

type LeaseResponse struct {
	Lease                 *rentalDomain.Lease `json:"lease"`
	PaymentScheduleStatus string              `json:"payment_schedule_status,omitempty"`
	FirstPaymentStatus    string              `json:"first_payment_status,omitempty"`
}

type LeasesResponse struct {
	Leases   []*rentalDomain.Lease `json:"leases"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

type LeaseStatisticsResponse struct {
	Statistics *rentalDomain.LeaseStatistics `json:"statistics"`
}

// LeaseParty DTOs
type AddLeasePartyRequest struct {
	RenterID         domain.ID              `json:"renter_id" binding:"required"`
	Role             rentalDomain.PartyRole `json:"role" binding:"required"`
	ResponsibleShare *int                   `json:"responsible_share,omitempty"` // Percentage (0-100)
	Notes            string                 `json:"notes,omitempty"`
}

type UpdateLeasePartyRequest struct {
	Role             *rentalDomain.PartyRole `json:"role,omitempty"`
	ResponsibleShare *int                    `json:"responsible_share,omitempty"`
	Notes            *string                 `json:"notes,omitempty"`
	HasSigned        *bool                   `json:"has_signed,omitempty"`
	SignatureURL     *string                 `json:"signature_url,omitempty"`
}

type LeasePartyResponse struct {
	Party *rentalDomain.LeaseParty `json:"party"`
}

type LeasePartiesResponse struct {
	Parties []rentalDomain.LeaseParty `json:"parties"`
	Total   int                       `json:"total"`
}

type LeaseValidationResponse struct {
	IsValid     bool                                `json:"is_valid"`
	CanActivate bool                                `json:"can_activate"`
	Errors      []rentalDomain.LeaseValidationError `json:"errors,omitempty"`
	Warnings    []rentalDomain.LeaseValidationError `json:"warnings,omitempty"`
}

// BulkUpdateStatusRequest is the request to update status for multiple leases.
// Reason is required when target Status is Cancelled or Terminated (matches
// the per-lease CancelLease / TerminateLease request shapes). TerminationDate
// defaults to now() when omitted on a Terminated bulk request.
//
// Supported target statuses: Active, Cancelled, Terminated. Other statuses
// (Draft, Pending, Expired, Renewed) return an error pointing the caller to
// the appropriate per-lease endpoint — bulk operations on those don't have a
// well-defined semantic (e.g. you can't "bulk renew" without per-lease new
// end dates).
type BulkUpdateStatusRequest struct {
	LeaseIDs        []domain.ID              `json:"lease_ids" binding:"required,min=1"`
	Status          rentalDomain.LeaseStatus `json:"status" binding:"required"`
	Reason          string                   `json:"reason,omitempty"`           // required for Cancelled + Terminated
	TerminationDate *time.Time               `json:"termination_date,omitempty"` // optional; defaults to now() when Status=Terminated
	NoticeDays      int                      `json:"notice_days,omitempty"`      // optional; only used when Status=Terminated
}

// BulkUpdateStatusResult represents the result for a single lease in bulk operation
type BulkUpdateStatusResult struct {
	LeaseID domain.ID `json:"lease_id"`
	Success bool      `json:"success"`
	Error   string    `json:"error,omitempty"`
}

// BulkUpdateStatusResponse is the response for bulk status update
type BulkUpdateStatusResponse struct {
	Results      []BulkUpdateStatusResult `json:"results"`
	SuccessCount int                      `json:"success_count"`
	FailureCount int                      `json:"failure_count"`
}

func NewLeaseService(
	leaseRepo rentalDomain.LeaseRepository,
	paymentRepo rentalDomain.RentPaymentRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	documentService *documentsServices.DocumentGenerationService, // Documents Module
	eventPublisher *events.EventPublisherService,
	kpiTracker *reportingServices.KPITrackerService,
) *LeaseService {
	return &LeaseService{
		leaseRepo:       leaseRepo,
		paymentRepo:     paymentRepo,
		renterRepo:      renterRepo,
		documentService: documentService,
		eventPublisher:  eventPublisher,
		kpiTracker:      kpiTracker,
	}
}

// WithMaintenanceRequestRepository optionally wires a maintenance request repository.
// If not set, maintenance charges are omitted from invoice previews.
func (s *LeaseService) WithMaintenanceRequestRepository(repo MaintenanceRequestPreviewRepository) *LeaseService {
	s.maintenanceRequestRepo = repo
	return s
}

// WithPropertyRepository optionally wires a property repository for property status recalculation.
// When set, creating an active lease will recalculate the parent property's status.
func (s *LeaseService) WithPropertyRepository(repo propertyDomain.PropertyRepository) *LeaseService {
	s.propertyRepo = repo
	return s
}

// WithPartyEventRepository optionally wires a party event repository for party change audit trail.
func (s *LeaseService) WithPartyEventRepository(repo rentalDomain.LeasePartyHistoryEventRepository) *LeaseService {
	s.partyEventRepo = repo
	return s
}

// WithWorkflowConfigService optionally wires the workflow configuration service.
// When set, GetAvailableTransitions and TransitionLease will consult the
// effective per-tenant workflow definition to determine allowed actions.
func (s *LeaseService) WithWorkflowConfigService(svc *sharedServices.WorkflowConfigService) *LeaseService {
	s.workflowService = svc
	return s
}

// WithEngagementChecker optionally wires an engagement status checker.
// When set, CreateLease validates that an active rental engagement exists for the property.
func (s *LeaseService) WithEngagementChecker(checker EngagementStatusChecker) *LeaseService {
	s.engagementChecker = checker
	return s
}

// WithLeaseNumbering wires the lease numbering repository and generator into the service.
// When set, CreateLease will look up the tenant's active numbering scheme and use it to
// produce lease numbers. Falls back to the default random format when not set or when
// no scheme row exists in the database.
func (s *LeaseService) WithLeaseNumbering(repo rentalDomain.LeaseNumberingRepository, generator rentalDomain.LeaseNumberGenerator) *LeaseService {
	s.numberingRepo = repo
	s.numberGenerator = generator
	return s
}

// NewLeaseServiceFull creates a lease service with all dependencies including unit repository
// This enables the "Everything is a Unit" model where leases are always linked to units
func NewLeaseServiceFull(
	leaseRepo rentalDomain.LeaseRepository,
	paymentRepo rentalDomain.RentPaymentRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	unitRepo propertyDomain.UnitRepository,
	documentService *documentsServices.DocumentGenerationService,
	eventPublisher *events.EventPublisherService,
	kpiTracker *reportingServices.KPITrackerService,
) *LeaseService {
	return &LeaseService{
		leaseRepo:       leaseRepo,
		paymentRepo:     paymentRepo,
		renterRepo:      renterRepo,
		unitRepo:        unitRepo,
		documentService: documentService,
		eventPublisher:  eventPublisher,
		kpiTracker:      kpiTracker,
	}
}

// markUnitOccupied flips the unit from Reserved/Available to Rented when
// the lease activates. Extracted to share the logic between the
// transactional and fallback paths in ActivateLease.
func (s *LeaseService) markUnitOccupied(ctx context.Context, lease *rentalDomain.Lease, activatedBy domain.ID) error {
	if lease.UnitID == nil || s.unitRepo == nil {
		return nil
	}
	unitEntity, err := s.unitRepo.FindByID(ctx, *lease.UnitID)
	if err != nil {
		return fmt.Errorf("failed to find unit %s for status update: %w", lease.UnitID, err)
	}
	if unitEntity == nil {
		return nil
	}
	if err := unitEntity.MarkOccupied(lease.ID, activatedBy); err != nil {
		return fmt.Errorf("failed to mark unit as occupied: %w", err)
	}
	if err := s.unitRepo.Save(ctx, unitEntity); err != nil {
		return fmt.Errorf("failed to save unit occupied status: %w", err)
	}
	return nil
}

// buildLeaseActivatedEvent constructs the domain event from a freshly
// activated lease. Pulled out so it can be reused in tests and is the
// single source of truth for the event payload shape.
func buildLeaseActivatedEvent(lease *rentalDomain.Lease, activatedBy domain.ID) *rentalDomain.LeaseActivatedEvent {
	// Multi-party lease: collect all RenterIDs from Parties. Single-renter
	// leases fall back to the legacy single RenterID field on Lease.
	var renterIDs []domain.ID
	if len(lease.Parties) > 0 {
		renterIDs = make([]domain.ID, 0, len(lease.Parties))
		for _, p := range lease.Parties {
			renterIDs = append(renterIDs, p.RenterID)
		}
	} else if lease.Renter != nil {
		renterIDs = []domain.ID{lease.Renter.ID}
	} else if lease.RenterID != nil && !lease.RenterID.IsZero() {
		// The lease as read by the activation path carries the renter id only (Renter not hydrated).
		renterIDs = []domain.ID{*lease.RenterID}
	}
	return &rentalDomain.LeaseActivatedEvent{
		LeaseID:          lease.ID,
		PropertyID:       lease.PropertyID,
		TenantID:         lease.TenantID,
		ActivatedBy:      activatedBy,
		ActivatedAt:      time.Now().UTC(),
		UnitID:           lease.UnitID,
		RenterIDs:        renterIDs,
		SendPortalInvite: true,
	}
}

// CancelLeaseRequest is the request to cancel a draft or pending lease
type CancelLeaseRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// PaymentSchedulePreview describes what generatePaymentSchedule WOULD create for
// a given lease without persisting anything. All fields use explicit json tags
// (snake_case) per CLAUDE-API-GUIDELINES because this struct reaches API responses
// via the dry-run preview report.
//
// See: PreviewPaymentSchedule — the pure companion to generatePaymentSchedule.
type PaymentSchedulePreview struct {
	Count           int          `json:"count"`
	EarliestDueDate time.Time    `json:"earliest_due_date"`
	LatestDueDate   time.Time    `json:"latest_due_date"`
	TotalAmountDue  domain.Money `json:"total_amount_due"`
	// Suppressed is true when the caller indicated that payment schedule
	// generation would be skipped (SkipPaymentSchedule / SuppressPaymentGeneration).
	Suppressed bool `json:"suppressed"`
}

// resolvePaymentProfile resolves the effective PaymentProfile for a lease.
// When no LeaseSettingsResolver is wired, falls back to the platform default
// (monthly, advance, due_day=1) using LeaseTerms.PaymentDay as the due-day so
// the legacy schedule loop works identically to the pre-Wave-1D behaviour.
func (s *LeaseService) resolvePaymentProfile(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile {
	if s.leaseSettingsResolver == nil {
		// Legacy path — no resolver wired; use platform defaults with legacy PaymentDay.
		p := s.l0PaymentProfile(ctx)
		if lease.LeaseTerms.PaymentDay > 0 {
			p.DueDay = lease.LeaseTerms.PaymentDay
		}
		return p
	}

	// Four-tier resolution: L0 platform < L1 country pack < L2 tenant < L3 lease.
	platformDefault, countryOverride, tenantOverride := s.inheritedProfileLayers(ctx, lease)

	// Tier 3: per-lease settings override.
	var leaseOverride *rentalDomain.PaymentProfile
	if lease.Settings != nil && lease.Settings.PaymentProfile != nil {
		p := *lease.Settings.PaymentProfile
		leaseOverride = &p
	}

	return s.leaseSettingsResolver.Resolve(platformDefault, countryOverride, tenantOverride, leaseOverride)
}

// inheritedProfileLayers assembles the L0 (platform) default plus the L1 (country pack) and L2 (tenant)
// override layers for a lease — everything EXCEPT the per-lease (L3) override. Shared by
// resolvePaymentProfile (which adds L3) and resolveInheritedProfile (which stops here).
func (s *LeaseService) inheritedProfileLayers(ctx context.Context, lease *rentalDomain.Lease) (platformDefault rentalDomain.PaymentProfile, countryOverride, tenantOverride *rentalDomain.PaymentProfile) {
	platformDefault = s.l0PaymentProfile(ctx)

	// Tier 1: country-pack override via the L1 reader (platform-admin default
	// per country). Nil-safe: no reader / no country / no pack profile → no L1.
	if s.countryPackProfiles != nil {
		if snap, err := s.countryPackProfiles.GetPaymentProfileForTenant(ctx, lease.TenantID); err == nil && snap != nil {
			cp := SnapshotToPaymentProfile(*snap)
			countryOverride = &cp
		}
	}

	// Tier 2: tenant override via TenantRepository.GetLeaseDefaults.
	if s.tenantRepo != nil {
		if defaults, err := s.tenantRepo.GetLeaseDefaults(ctx, lease.TenantID); err == nil {
			if defaults.PaymentProfile != nil {
				pp := SnapshotToPaymentProfile(*defaults.PaymentProfile)
				tenantOverride = &pp
			}
		}
	}
	return platformDefault, countryOverride, tenantOverride
}

// resolveInheritedProfile resolves the effective default a lease would get with NO per-lease override —
// L0 (platform) → L1 (country) → L2 (tenant). This is the baseline the delta-write logic compares the
// lease's actual PaymentProfile against, so only genuinely-different fields are stored in the L3 override
// store (config consolidation A).
func (s *LeaseService) resolveInheritedProfile(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile {
	if s.leaseSettingsResolver == nil {
		return s.l0PaymentProfile(ctx)
	}
	platformDefault, countryOverride, tenantOverride := s.inheritedProfileLayers(ctx, lease)
	return s.leaseSettingsResolver.Resolve(platformDefault, countryOverride, tenantOverride, nil)
}

// SnapshotToPaymentProfile converts a tenant-side PaymentProfileSnapshot
// (avoiding the circular-import mirror type) to a rentalDomain.PaymentProfile.
// Lives here (application layer) as the module boundary adapter — exported so
// other bootstrap-level adapters (e.g. the go-forward First Invoice
// composition resolver, cmd/api/bootstrap/modules/first_invoice_wiring.go)
// can reuse the exact same conversion for the country-pack (L1) payment
// profile instead of duplicating the field-by-field mapping (IF-12).
func SnapshotToPaymentProfile(s tenantDomain.PaymentProfileSnapshot) rentalDomain.PaymentProfile {
	p := rentalDomain.DefaultPaymentProfile()
	if s.Basis != "" {
		p.Basis = rentalDomain.BillingBasis(s.Basis)
	}
	if s.Frequency != "" {
		p.Frequency = rentalDomain.PaymentFrequency(s.Frequency)
	}
	if s.DueDay != 0 {
		p.DueDay = s.DueDay
	}
	if s.DueDayOverflow != "" {
		p.DueDayOverflow = rentalDomain.DueDayOverflow(s.DueDayOverflow)
	}
	// FirstPayment
	if s.FirstPayment.DepositMonths > 0 {
		p.FirstPayment.DepositMonths = s.FirstPayment.DepositMonths
	}
	if s.FirstPayment.PrepaidRentMonths != nil {
		v := *s.FirstPayment.PrepaidRentMonths
		p.FirstPayment.PrepaidRentMonths = &v
	}
	if len(s.FirstPayment.FeeCodes) > 0 {
		p.FirstPayment.FeeCodes = append([]string(nil), s.FirstPayment.FeeCodes...)
	}
	if s.LeadTimeDays != nil {
		v := *s.LeadTimeDays
		p.LeadTimeDays = &v
	}
	return p
}

// generatePaymentSchedule creates rent payment records for the lease duration.
// fromDate, when non-nil, bounds the lower edge of generated due dates; periods before
// fromDate are silently skipped. This is used by the legacy combo importer to avoid
// producing historical pending payments for already-terminated leases. Renewals always
// pass nil so they start from the renewal lease's own StartDate.
//
// Cross-reference: PreviewPaymentSchedule above is the pure/read-only twin of this
// function and must be kept in sync whenever the loop logic changes.
func (s *LeaseService) generatePaymentSchedule(ctx context.Context, lease *rentalDomain.Lease, tenantID, createdBy domain.ID, fromDate *time.Time, suppressEvents bool) error {
	// IF-10 cutover — invoice-mode leases are billed by the invoice lifecycle
	// (first-invoice-on-activation + rolling generator), not the schedule feeder.
	// Skip schedule generation entirely so no redundant rent_payments rows are
	// written. The deposit/prepaid first-payment row is a separate block in
	// CreateLease and is unaffected. billing_mode is the gate: with the flag OFF
	// every lease is schedule-mode and this never fires (no-op in prod).
	if lease.BillingMode == rentalDomain.BillingModeInvoice {
		log.Printf("INFO: skipping schedule generation for lease %s — invoice-mode (fed by the invoice lifecycle)", lease.ID)
		return nil
	}

	profile := s.resolvePaymentProfile(ctx, lease)
	es := rentalDomain.EffectiveSchedule{Profile: profile}
	periodMonths := profile.Frequency.MonthsPerPeriod()
	monthAmt := lease.CalculateTotalMonthlyCharges()
	// Per-period amount = monthly charges × months per period.
	// For non-monthly cadences this correctly scales the row amount.
	periodAmt := domain.Money{
		Amount:   monthAmt.Amount * int64(periodMonths),
		Currency: monthAmt.Currency,
	}

	// Prepaid offset: the recurring schedule only starts after the explicitly
	// configured prepaid months. When PrepaidRentMonths is nil or 0, or when the
	// first-payment service is not wired (legacy path), no offset is applied.
	prepaidMonths := 0
	if s.leaseSettingsResolver != nil && profile.FirstPayment.PrepaidRentMonths != nil {
		prepaidMonths = *profile.FirstPayment.PrepaidRentMonths
	}

	// Iterate over canonical period anchors so that DueDayOverflow=next_month
	// pushing a due date into the following month does not misalign subsequent
	// periods. See EffectiveSchedule.DueDateForPeriod and AdvanceCanonicalMonth.
	anchorYear, anchorMonth := es.FirstCanonicalMonth(lease.StartDate, prepaidMonths)
	currentDue := es.DueDateForPeriod(anchorYear, anchorMonth)

	// Guard: never start before the lease's own start date.
	if currentDue.Before(lease.StartDate) {
		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
		currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
	}

	// Apply the fromDate lower-bound (import dedup path).
	// Advance canonical anchors while currentDue is strictly before fromDate
	// (stop as soon as currentDue >= fromDate so the fromDate period is included).
	if fromDate != nil {
		for currentDue.Before(*fromDate) {
			anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
			currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
		}
	}

	for !currentDue.After(lease.EndDate) {
		// Import dedup: skip if a payment already exists for this (lease_id, due_date).
		existing, _ := s.paymentRepo.FindByLeaseAndDueDate(ctx, lease.ID, currentDue, tenantID)
		if existing != nil {
			anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
			currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
			continue
		}

		payment, err := rentalDomain.NewRentPayment(
			lease.ID,
			periodAmt,
			currentDue,
			tenantID,
			createdBy,
		)
		if err != nil {
			return fmt.Errorf("failed to create payment: %w", err)
		}

		// Phase 1 — stamp the lease-relative period_index so the FE Period
		// column + the matcher's per-period lookup work for newly generated
		// schedules. The migration's backfill only filled rows that existed
		// at migration time; this loop owns every row created after.
		idx := rentalDomain.DerivePeriodIndex(currentDue, lease.StartDate, profile.Frequency, profile.Basis)
		payment.PeriodIndex = &idx

		if err := s.paymentRepo.Create(ctx, payment); err != nil {
			return fmt.Errorf("failed to save payment: %w", err)
		}

		// Publish rental.payment.scheduled via outbox so PaymentCycleWorkflow
		// can spawn a per-payment workflow (architecture doc §6.1 + §8).
		// Best-effort: if the outbox isn't wired we keep the row but log
		// — the workflow won't fire for this lease's schedule until
		// either a re-import or a manual nudge.
		// Bulk-import backfill (suppressEvents) skips the per-payment event: a
		// 68k-row schedule would otherwise write 68k outbox rows + broadcast 68k
		// WebSocket messages, stalling the import for many minutes. The rows are
		// still created; only the per-payment workflow trigger is suppressed.
		if s.outboxStore != nil && !suppressEvents {
			schedEvt := rentalDomain.PaymentScheduledEvent{
				PaymentID: payment.ID,
				LeaseID:   lease.ID,
				TenantID:  tenantID,
				AmountDue: periodAmt,
				DueDate:   payment.DueDate,
				CreatedAt: time.Now().UTC(),
				CreatedBy: createdBy,
			}
			if err := s.outboxStore.SaveEventCtx(ctx, schedEvt); err != nil {
				// Log + continue. Same fail-open policy as elsewhere in
				// the schedule generator — a single missed event must
				// not kill the whole lease activation.
				log.Printf("WARNING: failed to write payment.scheduled outbox event for payment %s: %v", payment.ID, err)
			}
		}

		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
		currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
	}

	return nil
}

// generateLeasePDF generates a PDF for the lease using the Documents Module
func (s *LeaseService) generateLeasePDF(ctx context.Context, lease *rentalDomain.Lease) error {
	if s.documentService == nil {
		return fmt.Errorf("document service not initialized")
	}

	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, lease.TenantID))

	// Build template data from lease
	templateData := s.buildLeaseTemplateData(lease, lang)

	// Call Documents Module to generate PDF
	_, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:      lease.TenantID,
		DocumentType:  documentsDomain.TypeLease,
		TemplateID:    nil, // Use default lease template
		Title:         i18n.T(lang, "LeaseAgreementTitle", map[string]interface{}{"ID": lease.PropertyID.String()}),
		Description:   i18n.T(lang, "LeaseAgreementDateRange", map[string]interface{}{"Start": lease.StartDate.Format("2006-01-02"), "End": lease.EndDate.Format("2006-01-02")}),
		Language:      lang,
		Data:          templateData,
		RelatedEntity: fmt.Sprintf("lease:%s", lease.ID.String()),
		GeneratedBy:   lease.CreatedBy,
	})

	if err != nil {
		return fmt.Errorf("failed to generate lease PDF: %w", err)
	}

	return nil
}

// buildLeaseTemplateData builds the data structure for lease template rendering
func (s *LeaseService) buildLeaseTemplateData(lease *rentalDomain.Lease, lang string) map[string]interface{} {
	data := map[string]interface{}{
		"lease_id":         lease.ID.String(),
		"property_id":      lease.PropertyID.String(),
		"renter_id":        lease.RenterID.String(),
		"tenant_user_id":   lease.RenterID.String(), // Backward compatibility alias
		"monthly_rent":     lease.MonthlyRent.String(),
		"security_deposit": lease.SecurityDeposit.String(),
		"start_date":       i18n.FormatDate(lease.StartDate, lang),
		"end_date":         i18n.FormatDate(lease.EndDate, lang),
		"status":           string(lease.Status),
		"created_at":       i18n.FormatDate(lease.CreatedAt, lang),
	}

	// Add lease terms
	data["payment_due_day"] = lease.LeaseTerms.PaymentDay
	data["late_fee_percentage"] = lease.LeaseTerms.LateFeePercentage
	data["grace_period_days"] = lease.LeaseTerms.GracePeriodDays
	data["payment_frequency"] = string(lease.LeaseTerms.PaymentFrequency)
	data["utilities_included"] = lease.LeaseTerms.UtilitiesIncluded
	data["tenant_responsibilities"] = lease.LeaseTerms.TenantResponsibilities
	data["special_conditions"] = lease.LeaseTerms.SpecialConditions
	data["pets_allowed"] = lease.LeaseTerms.PetsAllowed
	data["smoking_allowed"] = lease.LeaseTerms.SmokingAllowed
	data["max_occupants"] = lease.LeaseTerms.MaxOccupants
	data["renewable"] = lease.LeaseTerms.Renewable
	data["auto_renewal"] = lease.LeaseTerms.AutoRenewal

	// Add rental conditions
	data["parking_included"] = lease.RentalConditions.ParkingIncluded
	data["parking_spaces"] = lease.RentalConditions.ParkingSpaces
	data["storage_included"] = lease.RentalConditions.StorageIncluded
	data["utilities"] = lease.RentalConditions.UtilitiesIncluded
	data["gym_access"] = lease.RentalConditions.GymAccess
	data["pool_access"] = lease.RentalConditions.PoolAccess
	data["quiet_hours"] = lease.RentalConditions.QuietHours
	data["guest_policy"] = lease.RentalConditions.GuestPolicy
	data["emergency_contact"] = lease.RentalConditions.EmergencyContact
	data["maintenance_hours"] = lease.RentalConditions.MaintenanceHours

	return data
}

// =====================================
// LeaseParty Management Methods
// =====================================

// TransitionLeaseRequest holds the data required for a workflow-driven lease
// status transition. The Action field is mandatory; the remaining fields are
// only required by specific actions (e.g. terminate requires TerminationDate
// and Reason, renew requires NewEndDate).
type TransitionLeaseRequest struct {
	// Action is the transition action to perform (e.g. "activate", "terminate",
	// "renew", "cancel"). The set of allowed actions for a given lease is
	// returned by GetAvailableTransitions.
	Action string `json:"action" binding:"required"`

	// Reason is an optional human-readable explanation for the transition.
	// Required by the "terminate" and "cancel" domain methods.
	Reason string `json:"reason,omitempty"`

	// TerminationDate is the effective termination date, required when
	// Action is "terminate".
	TerminationDate *time.Time `json:"termination_date,omitempty"`

	// NoticeDays is the number of notice days provided, used when
	// Action is "terminate".
	NoticeDays int `json:"notice_days,omitempty"`

	// NewEndDate is the new end date for the renewed lease, required when
	// Action is "renew".
	NewEndDate *time.Time `json:"new_end_date,omitempty"`
}
