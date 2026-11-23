package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// CreateLease creates a new lease
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID, createdBy domain.ID) (*LeaseResponse, error) {
	// Get the renter ID (nil for draft leases without a renter)
	renterIDPtr := req.GetRenterID()

	// Lease creation rules based on renter status + verification status:
	//   - Non-draft lease: renter must be active (any verification status OK)
	//   - Draft lease: renter is optional; if provided, must exist and be active
	//   - Inactive/suspended/blacklisted/former renters cannot have new leases
	if renterIDPtr != nil && !renterIDPtr.IsZero() {
		renterProfile, err := s.renterRepo.GetByIDWithTenant(ctx, *renterIDPtr, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to get renter profile: %w", err)
		}

		if !renterProfile.IsActive() {
			return nil, fmt.Errorf("renter is %s and cannot be assigned to new leases", renterProfile.Status)
		}
	} else if !req.IsDraft() {
		// Non-draft lease requires a renter
		return nil, errors.New("renter is required for non-draft leases")
	}

	// Validate unit_id is provided (unit-centric model: leases are always tied to units)
	resolvedUnitID := req.UnitID
	resolvedPropertyID := req.PropertyID

	if resolvedUnitID == nil || resolvedUnitID.IsZero() {
		return nil, errors.New("unit_id is required: leases must be tied to a specific unit")
	}

	// Validate unit exists and derive/validate property_id
	if s.unitRepo == nil {
		return nil, errors.New("unit repository not configured")
	}

	unit, err := s.unitRepo.FindByID(ctx, *resolvedUnitID)
	if err != nil {
		return nil, fmt.Errorf("unit not found: %w", err)
	}

	// Validate unit/property consistency if both are provided
	if resolvedPropertyID != nil && !resolvedPropertyID.IsZero() {
		if unit.PropertyID != *resolvedPropertyID {
			return nil, errors.New("unit does not belong to the specified property")
		}
	} else {
		// Derive property_id from unit
		resolvedPropertyID = &unit.PropertyID
	}

	// Validate that a rental engagement exists for this property and that the
	// requested lease status is compatible with the engagement's current state.
	//
	// Decision table:
	//   no engagement found                      → reject (ErrNoRentalEngagement)
	//   active engagement + any lease status      → allow
	//   non-active engagement (closed/paused/…)
	//     + terminal lease status (terminated,
	//       expired, cancelled, renewed)          → allow  (historical import path)
	//   non-active engagement + live lease status
	//     (active, draft, pending, or "")         → reject (ErrCannotAttachLiveLeaseToClosedEngagement)
	if s.engagementChecker != nil {
		engStatus, found, err := s.engagementChecker.GetEngagementStatus(ctx, *resolvedPropertyID, tenantID, "rental")
		if err != nil {
			return nil, fmt.Errorf("failed to check engagement status: %w", err)
		}
		if !found {
			return nil, ErrNoRentalEngagement
		}
		// Allowed unconditionally when the mandate is active.
		// For any other state (closed, paused, draft, …) only terminal lease statuses
		// may be persisted — this blocks accidental creation of live leases on
		// properties whose mandate has already ended (e.g. a CSV import with the wrong
		// lease_status value).
		if engStatus != "active" {
			isLeaseTerminal := req.Status == rentalDomain.LeaseStatusTerminated ||
				req.Status == rentalDomain.LeaseStatusExpired ||
				req.Status == rentalDomain.LeaseStatusCancelled ||
				req.Status == rentalDomain.LeaseStatusRenewed
			if !isLeaseTerminal {
				return nil, ErrCannotAttachLiveLeaseToClosedEngagement
			}
		}
	}

	// Check if unit is available using date-based overlap detection
	// This allows pre-leasing (creating future leases) while current lease is still active
	existingLeases, err := s.leaseRepo.FindByUnit(ctx, *resolvedUnitID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing leases for unit: %w", err)
	}
	for _, lease := range existingLeases {
		// Skip cancelled, terminated, or expired leases - they don't block new leases
		if lease.Status == rentalDomain.LeaseStatusCancelled ||
			lease.Status == rentalDomain.LeaseStatusTerminated ||
			lease.Status == rentalDomain.LeaseStatusExpired {
			continue
		}
		// Check for date overlap with active, draft, pending, or renewed leases
		if lease.OverlapsWith(req.StartDate, req.EndDate) {
			return nil, fmt.Errorf("unit already has a lease (ID: %s, status: %s) that overlaps with the requested period %s to %s",
				lease.ID, lease.Status, req.StartDate.Format("2006-01-02"), req.EndDate.Format("2006-01-02"))
		}
	}

	// Set default lease terms if not provided
	leaseTerms := req.LeaseTerms
	if leaseTerms == nil {
		leaseTerms = &rentalDomain.LeaseTerms{
			PaymentDay:              1,
			GracePeriodDays:         5,
			LateFeePercentage:       5,
			RenewalNoticePeriodDays: 30,
			MaxOccupants:            4,
			AutoRenewal:             false,
			PetsAllowed:             false,
			SmokingAllowed:          false,
			UtilitiesIncluded:       []string{},
		}
	}

	// Resolve the active numbering scheme for this tenant (optional — nil falls back to default).
	var activeScheme *rentalDomain.LeaseNumberingScheme
	if s.numberingRepo != nil {
		activeScheme, _ = s.numberingRepo.GetActiveScheme(ctx, tenantID)
		// Ignore lookup errors; GenerateDefaultLeaseNumber will be used as fallback.
	}
	if activeScheme == nil {
		activeScheme = rentalDomain.DefaultLeaseNumberingScheme()
	}

	// Create the lease domain object.
	// Note: Landlord/Owner is derived from the property, not stored on the lease.
	lease, err := rentalDomain.NewLease(
		ctx,
		*resolvedPropertyID,
		renterIDPtr, // nil for draft leases without a renter
		tenantID,
		createdBy,
		req.MonthlyRent,
		req.SecurityDeposit,
		req.StartDate,
		req.EndDate,
		leaseTerms,
		s.numberGenerator,
		activeScheme,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create lease: %w", err)
	}

	// Apply requested status if not the default draft
	if req.Status != "" && req.Status != rentalDomain.LeaseStatusDraft {
		lease.Status = req.Status
	}

	// Deposit custody: honour an explicit request; otherwise NewLease already
	// derived it from the deposit amount (re-derived after any auto-resolution
	// below).
	if req.DepositCustody != "" {
		lease.DepositCustody = req.DepositCustody
	}

	// IF-9 — per-lease ledger-feeder exclusivity: pick the billing mode at
	// creation time. invoice_generation_enabled now defaults ON
	// (configs/features/feature_flags.json + feature_flags.go), so a new lease is
	// BillingModeInvoice by default (invoice-first is the go-forward flow). With
	// the flag explicitly OFF (e.g. a prod .env override) a lease gets
	// BillingModeSchedule and behaves like the legacy path. Once persisted, this
	// value never changes for the lease's lifetime — flipping the flag later only
	// affects leases created after the flip.
	if sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() {
		lease.BillingMode = rentalDomain.BillingModeInvoice
	} else {
		lease.BillingMode = rentalDomain.BillingModeSchedule
	}

	// Set rental conditions with fees if provided
	if req.RentalConditions != nil {
		lease.RentalConditions = *req.RentalConditions
	}

	// Set unit ID (resolved from property or explicitly provided)
	// This supports the "Everything is a Unit" model where all leases reference a unit
	if resolvedUnitID != nil {
		lease.UnitID = resolvedUnitID
	}

	// Set engagement ID if provided
	if req.EngagementID != nil && !req.EngagementID.IsZero() {
		lease.EngagementID = req.EngagementID
	}

	// Phase 2: persist any sparse per-lease cadence override the caller supplied
	// (typically from a CSV import column). Wave 1D's first-payment creation +
	// schedule generation read this via resolvePaymentProfile, so settings must
	// be on the lease BEFORE Create — otherwise the snapshot is built with
	// tenant defaults and the override only takes effect on subsequent reads.
	if req.Settings != nil {
		if err := validateLeaseSettings(req.Settings); err != nil {
			return nil, err
		}
		lease.Settings = req.Settings
	}

	// Create-lease inputs (Deliverable A): lease type + residential regulatory
	// track drive the first-invoice composition. Empty = keep the domain defaults
	// (residential, config-resolved).
	if req.LeaseType != "" {
		lease.LeaseType = req.LeaseType
	}
	if req.CompositionChoice != "" {
		lease.FirstPaymentCompositionChoice = req.CompositionChoice
	}

	// Stamp the grandfather marker for lease imports (legacy data that
	// can't have the full sign + first-payment artefact set). See F5.
	if req.ImportGrandfathered {
		now := time.Now()
		lease.ImportGrandfatheredAt = &now
	}

	// Save the lease + mirror its payment-profile override into the L3 entity store (C3.2) as ONE atomic
	// unit when a txManager is wired (C3.2b) — covers the import, which creates leases via this path, so a
	// failed override sync rolls the lease back rather than losing a cadence override once leases.settings
	// is gone. Only overriding leases write a row; column stays authoritative until C3.5.
	if err := s.persistLeaseWithOverrideSync(ctx, tenantID, lease, func(c context.Context) error {
		return s.leaseRepo.Create(c, lease)
	}); err != nil {
		return nil, fmt.Errorf("failed to save lease: %w", err)
	}

	// Per-lease commission override (Deliverable A) — write it as a lease-scope
	// commission rule now that the lease id is stable. Best-effort and outside the
	// lease tx: a commission_rules row is config (not a balance), so if the write
	// fails the lease still saves and simply inherits the engagement/owner rate
	// (the safe default), recoverable via the commission editor. Only written when
	// the wizard supplied an override (deviating from the engagement default).
	if req.CommissionOverride != nil && s.commissionWriter != nil {
		if err := s.commissionWriter.WriteLeaseCommissionOverride(
			ctx, tenantID, lease.ID, req.CommissionOverride.Type,
			req.CommissionOverride.RatePercent, req.CommissionOverride.Amount,
		); err != nil {
			log.Printf("WARN: failed to persist commission override for lease %s — inherits the engagement/owner rate: %v", lease.ID, err)
		}
	}

	// Update unit status based on the lease status:
	// - Active leases: unit becomes "rented" (occupied)
	// - Draft/pending leases: unit becomes "reserved"
	// - A lease created already ended (terminated, expired, cancelled, renewed —
	//   e.g. history from an import) leaves the unit as it is
	// These updates are critical for occupancy tracking — failures must not be silently swallowed
	if resolvedUnitID != nil && s.unitRepo != nil {
		unitEntity, err := s.unitRepo.FindByID(ctx, *resolvedUnitID)
		if err != nil {
			return nil, fmt.Errorf("failed to find unit %s for status update: %w", resolvedUnitID, err)
		}
		if unitEntity != nil {
			if lease.Status == rentalDomain.LeaseStatusActive {
				// Lease is already active (e.g. from import) - mark unit as occupied directly
				if err := unitEntity.MarkOccupied(lease.ID, createdBy); err != nil {
					return nil, fmt.Errorf("failed to mark unit as occupied: %w", err)
				}
				if err := s.unitRepo.Save(ctx, unitEntity); err != nil {
					return nil, fmt.Errorf("failed to save unit occupied status: %w", err)
				}
			} else if reservesUnit(lease.Status) && unitEntity.Status == propertyDomain.UnitStatusAvailable {
				// Draft/pending lease - reserve the unit
				if err := unitEntity.Reserve(lease.ID, createdBy); err != nil {
					return nil, fmt.Errorf("failed to reserve unit: %w", err)
				}
				if err := s.unitRepo.Save(ctx, unitEntity); err != nil {
					return nil, fmt.Errorf("failed to save unit reservation status: %w", err)
				}
			}
		}

		// Recalculate property status based on unit occupancy
		if s.propertyRepo != nil && resolvedPropertyID != nil {
			property, propErr := s.propertyRepo.FindByID(ctx, *resolvedPropertyID)
			if propErr == nil && property != nil {
				units, unitsErr := s.unitRepo.FindByPropertyID(ctx, *resolvedPropertyID)
				if unitsErr == nil {
					if changed, recalcErr := property.RecalculateStatusFromUnits(units); recalcErr == nil && changed {
						if saveErr := s.propertyRepo.Save(ctx, property); saveErr != nil {
							return nil, fmt.Errorf("failed to save property status: %w", saveErr)
						}
					}
				}
			}
		}
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackRenterCount(ctx, tenantID, &lease.PropertyID, "lease_created"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// TODO: Publish lease created event when event interface is properly implemented

	// Generate initial payment schedule (skipped when SuppressPaymentGeneration is set by importers)
	response := &LeaseResponse{Lease: lease}

	// Design A — create the first-payment row directly in rent_payments as a
	// tagged row (payment_kind='first_payment') with the composition breakdown
	// in line_items. Skipped silently when the resolver isn't wired (legacy
	// bootstrap path); for legacy leases, the activation gate's "no row = open"
	// fallback keeps activations working unchanged.
	//
	// IF-11 (G10): invoice-mode leases are billed by the invoice lifecycle — the
	// deposit/first-payment is an invoice line, not a rent_payments row. Skip the
	// shadow row so an invoice-mode lease keeps zero rent_payments (mirrors the
	// generatePaymentSchedule guard). billing_mode is the gate: with the flag OFF
	// every lease is schedule-mode and this never fires.
	if s.leaseSettingsResolver != nil && lease.BillingMode != rentalDomain.BillingModeInvoice {
		profile := s.resolvePaymentProfile(ctx, lease)
		locale := s.resolveTenantOrgLang(ctx, tenantID)
		if locale == "" {
			locale = "fr" // Ivorian default
		}

		// Auto-resolve security_deposit from the tenant policy when the
		// operator didn't supply one. deposit_months is a policy hint
		// ("recommend N months"); resolved to money once per lease.
		if lease.SecurityDeposit.Amount == 0 && profile.FirstPayment.DepositMonths > 0 {
			lease.SecurityDeposit = domain.Money{
				Amount:   lease.MonthlyRent.Amount * int64(profile.FirstPayment.DepositMonths),
				Currency: lease.MonthlyRent.Currency,
			}
			// A deposit was just auto-resolved from policy — unless the operator set
			// custody explicitly, re-derive it (0→>0 means the agency now holds it).
			if req.DepositCustody == "" {
				lease.DepositCustody = rentalDomain.DefaultDepositCustody(lease.SecurityDeposit.Amount)
			}
			if upErr := s.leaseRepo.Update(ctx, lease); upErr != nil {
				log.Printf("WARN: failed to persist auto-resolved security_deposit for lease %s: %v", lease.ID, upErr)
			}
		}

		// Build the line-items breakdown + total. Total = security_deposit +
		// prepaid_rent_months × monthly_rent + fees. TODO(wave-1e): resolve
		// real fee amounts via FeeCatalogReader port — stubs for now.
		//
		// Option A: prepaidMonths uses the SAME "nil → 0" rule as the schedule
		// generator (generatePaymentSchedule line ~1256). This prevents a
		// silent double-bill when neither tenant nor lease sets
		// prepaid_rent_months: previously the line-items builder would emit
		// `cadence-default` prepaid lines (3 for quarterly) while the
		// schedule generator started at lease.StartDate covering the same
		// months. Now both consumers agree: nil → no prepaid lines, no
		// schedule offset. Tenants who want the agency policy ("always 2
		// months prepaid") set prepaid_rent_months explicitly at the tenant
		// level; the resolver picks it up and both consumers honour it.
		prepaidMonths := 0
		if profile.FirstPayment.PrepaidRentMonths != nil {
			prepaidMonths = *profile.FirstPayment.PrepaidRentMonths
		}
		catalog := resolveFeeCatalogMap(ctx, s.feeCatalogReader, tenantID, profile.FirstPayment.FeeCodes)
		items := BuildFirstPaymentLineItems(profile, lease.MonthlyRent, lease.SecurityDeposit, prepaidMonths, locale, catalog)
		var total int64
		for _, it := range items {
			total += it.Amount
		}
		totalAmount := domain.Money{Amount: total, Currency: lease.MonthlyRent.Currency}

		fpRow, fpErr := rentalDomain.NewFirstPaymentRow(lease.ID, totalAmount, lease.StartDate, items, tenantID, createdBy)
		if fpErr != nil {
			log.Printf("ERROR: build first-payment row for lease %s: %v", lease.ID, fpErr)
			response.FirstPaymentStatus = fmt.Sprintf("failed: %v", fpErr)
		} else if fpErr := s.paymentRepo.Create(ctx, fpRow); fpErr != nil {
			log.Printf("ERROR: persist first-payment row for lease %s: %v", lease.ID, fpErr)
			response.FirstPaymentStatus = fmt.Sprintf("failed: %v", fpErr)
		} else {
			response.FirstPaymentStatus = "ok"
		}
	}
	if !req.SuppressPaymentGeneration {
		if err := s.generatePaymentSchedule(ctx, lease, tenantID, createdBy, req.GenerateScheduleFromDate, req.SuppressScheduleEvents); err != nil {
			// Log error but don't fail the lease creation
			fmt.Printf("Failed to generate payment schedule: %v\n", err)
			response.PaymentScheduleStatus = fmt.Sprintf("failed: %v", err)
		} else {
			response.PaymentScheduleStatus = "ok"
		}
	} else {
		response.PaymentScheduleStatus = "skipped"
	}

	// Generate lease PDF via Documents Module (asynchronously - don't fail lease creation if PDF fails)
	if s.documentService != nil {
		go func() {
			pdfCtx := context.Background() // Use background context for async operation
			if err := s.generateLeasePDF(pdfCtx, lease); err != nil {
				fmt.Printf("Failed to generate lease PDF: %v\n", err)
			}
		}()
	}

	return response, nil
}

// GetLease retrieves a lease by ID
func (s *LeaseService) GetLease(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Surface the computed pre-activation gate + obligation breakdown for the
	// detail view, mirroring activateLeaseWithGate's per-billing-mode source
	// (Phase 9/10 prep — lease-activation-flow design §9/§10): invoice-mode
	// reads the first invoice; schedule-mode reads the first-payment row.
	// Best-effort — a lookup failure leaves the coarse (unpaid) gate and omits
	// initial_obligation, never an error.
	firstPaymentPaid := false
	if lease.BillingMode == rentalDomain.BillingModeInvoice {
		if s.firstInvoiceStatusReader != nil {
			if found, settled, fiErr := s.firstInvoiceStatusReader.FirstInvoiceSettled(ctx, leaseID, tenantID); fiErr == nil {
				firstPaymentPaid = found && settled
			}
		}
		if s.initialObligationInvoiceReader != nil {
			if ob, found, obErr := s.initialObligationInvoiceReader.FirstInvoiceObligation(ctx, leaseID, tenantID); obErr == nil && found {
				lease.InitialObligationView = &ob
			}
		}
	} else if s.paymentRepo != nil {
		if fp, fpErr := s.paymentRepo.FindFirstPaymentByLease(ctx, leaseID, tenantID); fpErr == nil && fp != nil {
			firstPaymentPaid = fp.Status == rentalDomain.PaymentStatusPaid || fp.Status == rentalDomain.PaymentStatusOverpaid
			if ob, obErr := buildScheduleModeInitialObligation(fp); obErr == nil {
				lease.InitialObligationView = &ob
			}
		}
	}
	lease.SubStatus = lease.ComputeSubState(firstPaymentPaid)

	return &LeaseResponse{Lease: lease}, nil
}

// buildScheduleModeInitialObligation derives the InitialObligation breakdown
// from a schedule-mode lease's first-payment rent_payments row: its LineItems
// (Phase 7 resolved deposit/prepaid_rent/fee lines) classified by Kind, plus
// AmountDue/AmountPaid/Status for total/paid/outstanding/settled.
func buildScheduleModeInitialObligation(fp *rentalDomain.RentPayment) (rentalDomain.InitialObligation, error) {
	items, err := fp.DecodeLineItems()
	if err != nil {
		return rentalDomain.InitialObligation{}, err
	}

	currency := fp.AmountDue.Currency
	ob := rentalDomain.InitialObligation{
		Deposit:     domain.Money{Currency: currency},
		PrepaidRent: domain.Money{Currency: currency},
		Fees:        []rentalDomain.InitialObligationFee{},
		Total:       fp.AmountDue,
		Paid:        fp.AmountPaid,
		Outstanding: domain.Money{Amount: fp.AmountDue.Amount - fp.AmountPaid.Amount, Currency: currency},
		Settled:     fp.Status == rentalDomain.PaymentStatusPaid || fp.Status == rentalDomain.PaymentStatusOverpaid,
	}
	for _, it := range items {
		switch it.Kind {
		case "deposit":
			ob.Deposit.Amount += it.Amount
		case "prepaid_rent":
			ob.PrepaidRent.Amount += it.Amount
		case "fee":
			ob.Fees = append(ob.Fees, rentalDomain.InitialObligationFee{
				Code:   it.Code,
				Label:  it.Label,
				Amount: domain.Money{Amount: it.Amount, Currency: currency},
			})
		}
	}
	return ob, nil
}

// GetLeaseByNumber retrieves a lease by its human-readable lease number
func (s *LeaseService) GetLeaseByNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return s.leaseRepo.FindByLeaseNumber(ctx, leaseNumber, tenantID)
}

// UpdateLease updates lease details
func (s *LeaseService) UpdateLease(ctx context.Context, leaseID domain.ID, req UpdateLeaseRequest, tenantID, updatedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Update fields if provided
	if req.Status != nil {
		lease.Status = *req.Status
	}

	if req.LeaseTerms != nil {
		lease.LeaseTerms = *req.LeaseTerms
	}

	if req.RentalConditions != nil {
		lease.RentalConditions = *req.RentalConditions
	}

	if req.ContractURL != nil {
		lease.ContractURL = req.ContractURL
	}

	// Phase 3.2 — apply sparse per-lease cadence override. nil keeps the
	// existing override unchanged; a non-nil *LeaseSettings replaces it.
	if req.Settings != nil {
		if err := validateLeaseSettings(req.Settings); err != nil {
			return nil, err
		}
		carryFirstPaymentClear(lease.Settings, req.Settings)
		lease.Settings = req.Settings
	}

	lease.UpdatedBy = updatedBy
	lease.UpdatedAt = time.Now()

	// Save updates + atomic L3 override sync (C3.2 / C3.2b in-tx hardening).
	if err := s.persistLeaseWithOverrideSync(ctx, tenantID, lease, func(c context.Context) error {
		return s.leaseRepo.Update(c, lease)
	}); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}

	// If rental conditions changed, recalculate amount_due on all pending/overdue
	// payments that have not yet received any money. We re-read the lease so that
	// CalculateTotalMonthlyCharges uses the persisted state.
	if req.RentalConditions != nil {
		updatedLease, readErr := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if readErr == nil {
			newTotal := updatedLease.CalculateTotalMonthlyCharges()
			if updateErr := s.paymentRepo.UpdatePendingAmounts(ctx, updatedLease.ID, tenantID, newTotal); updateErr != nil {
				fmt.Printf("Warning: failed to update pending payment amounts after fee change on lease %s: %v\n", leaseID, updateErr)
			}
		}
	}

	return &LeaseResponse{Lease: lease}, nil
}

// PatchLease applies a partial update to a lease. Nil fields are left
// unchanged. Status transitions are NOT handled here — callers must use
// the per-action endpoints (sign/activate/terminate/cancel/renew) so the
// domain validations + events fire.
//
// Replaces the broken UpdateLease which silently dropped most fields the
// FE was sending (F6 in temporal-io-pilot/FOLLOW-UPS.md). UpdateLease
// stays live during the FE migration window with a Deprecation header.
func (s *LeaseService) PatchLease(ctx context.Context, leaseID domain.ID, req PatchLeaseRequest, tenantID, updatedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Track whether financial terms changed so we can recalc downstream
	// pending-payment amounts (mirrors UpdateLease's RentalConditions recalc).
	financialsChanged := false

	if req.PropertyID != nil {
		lease.PropertyID = *req.PropertyID
	}
	if req.UnitID != nil {
		lease.UnitID = req.UnitID
	}
	if req.RenterID != nil {
		lease.RenterID = req.RenterID
	}
	if req.MonthlyRent != nil {
		lease.MonthlyRent = *req.MonthlyRent
		financialsChanged = true
	}
	if req.SecurityDeposit != nil {
		lease.SecurityDeposit = *req.SecurityDeposit
	}
	if req.DepositCustody != nil {
		lease.DepositCustody = *req.DepositCustody
	}
	if req.StartDate != nil {
		lease.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		lease.EndDate = *req.EndDate
	}
	if req.MoveInDate != nil {
		lease.MoveInDate = req.MoveInDate
	}
	if req.LeaseType != nil {
		lease.LeaseType = *req.LeaseType
	}
	if req.CompositionChoice != nil {
		lease.FirstPaymentCompositionChoice = *req.CompositionChoice
	}
	if req.SendPortalInvite != nil {
		lease.SendPortalInvite = *req.SendPortalInvite
	}
	if req.ContractURL != nil {
		lease.ContractURL = req.ContractURL
	}
	if req.LeaseTerms != nil {
		lease.LeaseTerms = *req.LeaseTerms
	}
	if req.RentalConditions != nil {
		lease.RentalConditions = *req.RentalConditions
		financialsChanged = true
	}
	if req.Settings != nil {
		if err := validateLeaseSettings(req.Settings); err != nil {
			return nil, err
		}
		carryFirstPaymentClear(lease.Settings, req.Settings)
		lease.Settings = req.Settings
	}

	// Guard: end_date must be after start_date if either changed.
	if (req.StartDate != nil || req.EndDate != nil) && !lease.EndDate.After(lease.StartDate) {
		return nil, fmt.Errorf("end_date must be after start_date (got start=%s end=%s)",
			lease.StartDate.Format("2006-01-02"), lease.EndDate.Format("2006-01-02"))
	}

	lease.UpdatedBy = updatedBy
	lease.UpdatedAt = time.Now()

	if err := s.persistLeaseWithOverrideSync(ctx, tenantID, lease, func(c context.Context) error {
		return s.leaseRepo.Update(c, lease)
	}); err != nil {
		return nil, fmt.Errorf("failed to update lease: %w", err)
	}

	// Recalc amount_due on pending payments if financials changed — mirrors
	// the recalc at the bottom of UpdateLease so behaviour stays consistent
	// across the two endpoints during the migration window.
	if financialsChanged {
		updated, readErr := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if readErr == nil {
			newTotal := updated.CalculateTotalMonthlyCharges()
			if updateErr := s.paymentRepo.UpdatePendingAmounts(ctx, updated.ID, tenantID, newTotal); updateErr != nil {
				fmt.Printf("Warning: failed to update pending payment amounts after PatchLease on %s: %v\n", leaseID, updateErr)
			}
		}
	}

	return &LeaseResponse{Lease: lease}, nil
}

// validateLeaseSettings checks the per-lease first-payment inputs carried on a
// settings write. The payment-profile part is validated by its own resolver.
func validateLeaseSettings(s *rentalDomain.LeaseSettings) error {
	if s == nil {
		return nil
	}
	if err := s.FirstPayment.Validate(); err != nil {
		return domain.NewDomainError("INVALID_FIRST_PAYMENT_INPUTS", err.Error())
	}
	return nil
}

// carryFirstPaymentClear makes a settings replacement that drops overrides the lease had clear them in
// the store: per-lease first-payment inputs the new settings omit become an empty (non-nil)
// FirstPayment, and a stored payment-profile override the new settings omit becomes an empty profile
// flagged ClearStoredOverrides — both write their clears instead of leaving the old values in place.
func carryFirstPaymentClear(prev, next *rentalDomain.LeaseSettings) {
	if prev == nil || next == nil {
		return
	}
	if prev.FirstPayment != nil && next.FirstPayment == nil {
		next.FirstPayment = &rentalDomain.FirstPaymentInputs{}
	}
	if prev.PaymentProfile != nil && next.PaymentProfile == nil {
		next.PaymentProfile = &rentalDomain.PaymentProfile{}
		next.ClearStoredOverrides = true
	}
}

// ErrCodeDraftLeaseLocked is returned when draft-terms edits target a lease that is no longer a draft.
const ErrCodeDraftLeaseLocked = "DRAFT_LEASE_LOCKED"

// UpdateDraftLeaseTerms re-applies a full set of negotiated terms (the create-lease payload) to an
// existing DRAFT lease — the proforma editor saving its terms. Only a draft can change this way; the
// unit is not changed here (the caller replaces the draft lease to move units, so overlap checks and
// the unit reservation follow the create path).
func (s *LeaseService) UpdateDraftLeaseTerms(ctx context.Context, leaseID domain.ID, req CreateLeaseRequest, tenantID, updatedBy domain.ID) (*LeaseResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	if lease.Status != rentalDomain.LeaseStatusDraft {
		return nil, domain.NewDomainError(ErrCodeDraftLeaseLocked, "only a draft lease's terms can be edited")
	}
	patch := PatchLeaseRequest{
		LeaseTerms:       req.LeaseTerms,
		RentalConditions: req.RentalConditions,
		Settings:         req.Settings,
	}
	if req.MonthlyRent.Amount > 0 {
		rent := req.MonthlyRent
		patch.MonthlyRent = &rent
	}
	if req.SecurityDeposit.Currency != "" {
		dep := req.SecurityDeposit
		patch.SecurityDeposit = &dep
	}
	if req.DepositCustody != "" {
		custody := req.DepositCustody
		patch.DepositCustody = &custody
	}
	if !req.StartDate.IsZero() {
		start := req.StartDate
		patch.StartDate = &start
	}
	if !req.EndDate.IsZero() {
		end := req.EndDate
		patch.EndDate = &end
	}
	if req.LeaseType != "" {
		lt := req.LeaseType
		patch.LeaseType = &lt
	}
	if req.CompositionChoice != "" {
		cc := req.CompositionChoice
		patch.CompositionChoice = &cc
	}
	resp, err := s.PatchLease(ctx, leaseID, patch, tenantID, updatedBy)
	if err != nil {
		return nil, err
	}
	if req.CommissionOverride != nil && s.commissionWriter != nil {
		if wErr := s.commissionWriter.WriteLeaseCommissionOverride(ctx, tenantID, leaseID, req.CommissionOverride.Type,
			req.CommissionOverride.RatePercent, req.CommissionOverride.Amount); wErr != nil {
			log.Printf("WARN: failed to persist commission override for draft lease %s: %v", leaseID, wErr)
		}
	}
	return resp, nil
}

// reservesUnit reports whether a newly created lease in this status holds its
// unit for the renter: only one that is still to start (draft or pending). A
// lease created already ended, as an import does for past tenancies, must not:
// it would leave the unit reserved with no lease to release it.
func reservesUnit(status rentalDomain.LeaseStatus) bool {
	return status == rentalDomain.LeaseStatusDraft || status == rentalDomain.LeaseStatusPending
}
