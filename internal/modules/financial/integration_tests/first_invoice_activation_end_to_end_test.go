//go:build integration

package integration_tests

// IF-12 / IF-13 — end-to-end proof against real Postgres, replacing the
// manual-seeding parity style with the REAL go-forward activation flow: a
// normally-created invoice-mode lease (renter + property + owner, but no
// pre-seeded renter_account and no pre-seeded invoice) driven through
// FirstInvoiceOnActivation.OnLeaseActivated with the flag ON.
//
// Proves, against a real migrated Postgres testcontainer:
//   - IF-12: the tenant's L1 country-pack payment profile
//     (tenant.regulatory_profiles, read via the real, DB-backed
//     PostgresCountryPackReader) is actually consulted — deposit/prepaid come
//     from the pack, not just the platform default (which alone would give
//     prepaid=1 for monthly, not 2).
//   - IF-13: a financial.renter_accounts row (billing_mode=invoice) is
//     created before the invoice generates, so the charge-on-issue leg has
//     something to post to.
//   - End to end: the invoice.created charge posts to that account, and
//     InvoiceLedgerReconciliationService.Reconcile reports match / delta=0
//     for the lease — the live-smoke gap this branch closes.
//   - Safe-by-default: flag OFF, and a schedule-mode lease even with the flag
//     ON, see ZERO activity — no account, no invoice, no profile resolution
//     side effects.
//
// cmd/api/bootstrap/modules (where the real leaseCompositionAdapter lives)
// cannot be imported from here — application code must not depend on the
// cmd/ bootstrap layer. So, like every other wiring helper in this test
// package (buildInvoiceLedgerPoster, buildFirstInvoiceGenerator,
// buildPaymentReceivedHandler), e2eLeaseCompositionResolver below
// reconstructs the exact same resolution using the exact same production
// components: the real LeaseRepository/RenterProfileRepository, the real
// LeaseSettingsResolver, the real DB-backed PostgresCountryPackReader, the
// real PropertyRepository, and the real SnapshotToPaymentProfile conversion.
//
// docs/BACKLOG.md §A IF-12, IF-13.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run FirstInvoiceActivationEndToEnd -v

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	propertyDomain "maagi/internal/modules/property/domain"
	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sharedRepos "maagi/internal/shared/infrastructure/repositories"
)

// ---------------------------------------------------------------------------
// e2eLeaseCompositionResolver — test-local mirror of
// cmd/api/bootstrap/modules.leaseCompositionAdapter (see file doc comment).
// ---------------------------------------------------------------------------

type e2eLeaseCompositionResolver struct {
	leases      rentalDomain.LeaseRepository
	renters     rentalDomain.RenterProfileRepository
	settings    *rentalServices.LeaseSettingsResolver
	countryPack *tenantResolvers.PostgresCountryPackReader
	properties  *propertyRepos.PropertyRepository
}

func (a *e2eLeaseCompositionResolver) ResolveFirstInvoice(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) (financialSvc.GenerateFirstInvoiceInput, bool, error) {
	var empty financialSvc.GenerateFirstInvoiceInput

	lease, err := a.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return empty, false, err
	}
	// IF-9 gate — mirrors the production adapter exactly.
	if lease.BillingMode != rentalDomain.BillingModeInvoice {
		return empty, false, nil
	}
	if lease.RenterID == nil || lease.RenterID.IsEmpty() {
		return empty, false, nil
	}
	renter, err := a.renters.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil {
		return empty, false, err
	}
	if renter.UserID == nil || renter.UserID.IsEmpty() {
		return empty, false, nil
	}

	var countryProfile *rentalDomain.PaymentProfile
	if a.countryPack != nil {
		if snap, cpErr := a.countryPack.GetPaymentProfileForTenant(ctx, tenantID); cpErr == nil && snap != nil {
			p := rentalServices.SnapshotToPaymentProfile(*snap)
			countryProfile = &p
		}
	}
	var leaseOverride *rentalDomain.PaymentProfile
	if lease.Settings != nil {
		leaseOverride = lease.Settings.PaymentProfile
	}
	profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), countryProfile, nil, leaseOverride)

	depositMonths := profile.FirstPayment.DepositMonths
	prepaidMonths := profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency)
	if depositMonths == 0 && prepaidMonths == 0 {
		return empty, false, nil
	}

	var ownerID sharedDomain.ID
	if a.properties != nil {
		if prop, pErr := a.properties.FindByID(ctx, lease.PropertyID); pErr == nil && prop != nil {
			ownerID = prop.OwnerID
		}
	}

	in := financialSvc.GenerateFirstInvoiceInput{
		TenantID:        tenantID,
		By:              activatedBy,
		LeaseID:         leaseID,
		ClientID:        renter.GetID(), // canonical billing party = renter-profile id
		ClientName:      renter.GetFullName(),
		ClientEmail:     renter.Email,
		Currency:        lease.MonthlyRent.Currency,
		Country:         "CI",
		LeaseType:       lease.LeaseType,
		MonthlyRent:     lease.MonthlyRent,
		DepositMonths:   depositMonths,
		PrepaidMonths:   prepaidMonths,
		PeriodStart:     lease.StartDate,
		DueDate:         lease.StartDate,
		RenterID:        renter.GetID(),
		RenterPhone:     renter.Phone,
		PropertyID:      lease.PropertyID,
		OwnerID:         ownerID,
		UnitID:          lease.UnitID,
		EngagementID:    lease.EngagementID,
		SecurityDeposit: lease.SecurityDeposit,
	}
	return in, true, nil
}

// inlineRunner mirrors production's rlsRunner (cmd/api/bootstrap/modules) by
// seeding the tenant into ctx before the unit of work. The shared testcontainer
// runs as the postgres superuser (bypasses RLS, per main_test.go), so no SET
// LOCAL role is needed — but ctx-aware pgx repos (e.g. the migrated property
// reader's database.TenantFromContext + RunInTenantTx) require the tenant on the
// context to open their tenant-scoped tx, exactly as production's
// RunInBackgroundRLSContext supplies it.
type inlineRunner struct{}

func (inlineRunner) RunInTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(context.Context) error) error {
	return fn(database.ContextWithTenant(ctx, tenantID.String()))
}

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

// seedCountryPack inserts a config.country_profiles COUNTRY-scoped row carrying a first_payment
// payment profile, mirroring the real CIV seed (20261030181435_config_country_profiles.sql, which
// seeds CI from the regulatory pack) but under a test-private country so it can't collide with the
// real seeded rows. Regulatory L1 cutover: the legacy tenant.regulatory_profiles table is gone; the
// L1 reader (CountryProfileRepository.ResolveCountry) resolves a country row by country_code.
// packID is retained for call-site compatibility (config.country_profiles keys by country_code, not slug).
func seedCountryPack(t *testing.T, db *sql.DB, _ /* packID */, country string, depositMonths, prepaidMonths int) {
	t.Helper()
	config := fmt.Sprintf(`{"defaults": {"payment_profile": {
		"basis": "advance", "frequency": "monthly", "due_day": 1, "due_day_overflow": "clamp",
		"first_payment": {"deposit_months": %d, "prepaid_rent_months": %d, "fee_codes": ["agency_fee"]}
	}}}`, depositMonths, prepaidMonths)
	// DELETE-then-INSERT (the country unique index is partial on scope_level='country').
	dbExec(db, `DELETE FROM config.country_profiles WHERE scope_level = 'country' AND country_code = ?`, country)
	require.NoError(t, dbExec(db, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, config, is_active)
		VALUES ('country', 'test_region', ?, ?::jsonb, true)`,
		country, config,
	).Error, "seed config.country_profiles")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM config.country_profiles WHERE scope_level = 'country' AND country_code = ?", country)
	})
}

// setTenantCountry sets tenant.organizations.country (2-letter, CHECK-
// constrained) so PostgresCountryPackReader's tenant->country->pack lookup
// chain resolves. Must be called after ensureTenantOrg.
func setTenantCountry(t *testing.T, db *sql.DB, tenantID sharedDomain.ID, country string) {
	t.Helper()
	require.NoError(t, dbExec(db, `UPDATE tenant.organizations SET country = ? WHERE id = ?`, country, tenantID.String()).Error)
}

// seedProperty persists a real property.properties row owned by ownerID.
func seedProperty(t *testing.T, db *sql.DB, repo *propertyRepos.PropertyRepository, tenantID, ownerID, createdBy sharedDomain.ID) *propertyDomain.Property {
	t.Helper()
	addr, err := sharedDomain.NewAddress("12 Rue Test", "Abidjan", "CI")
	require.NoError(t, err)
	prop, err := propertyDomain.NewProperty("Test Property", "A test property", propertyDomain.PropertyTypeApartment, addr, ownerID, createdBy, tenantID)
	require.NoError(t, err)
	require.NoError(t, repo.Save(context.Background(), prop))
	t.Cleanup(func() { dbExec(db, "DELETE FROM property.properties WHERE id = ?", prop.ID) })
	return prop
}

// seedLease persists a real rental.leases row via the real LeaseRepository.
func seedLease(t *testing.T, db *sql.DB, repo rentalDomain.LeaseRepository, tenantID, propertyID, renterID, createdBy sharedDomain.ID, billingMode rentalDomain.BillingMode) *rentalDomain.Lease {
	t.Helper()
	rent := sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF")
	deposit := sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF")
	lease, err := rentalDomain.NewLease(
		context.Background(), propertyID, &renterID, tenantID, createdBy,
		rent, deposit,
		time.Now().UTC().AddDate(0, 0, -1), time.Now().UTC().AddDate(1, 0, 0),
		nil, nil, nil,
	)
	require.NoError(t, err)
	lease.BillingMode = billingMode
	require.NoError(t, repo.Create(context.Background(), lease))
	t.Cleanup(func() { dbExec(db, "DELETE FROM rental.leases WHERE id = ?", lease.ID) })
	return lease
}

// seedRenterWithPortalUser persists a real rental.renters row linked to a real
// identity.users row. Even with a portal user present, the invoice's
// client_id is the renter-profile id (the FK to users was dropped in 20260808051128);
// this helper exercises exactly the has-a-login case to prove ClientID stays the
// profile id.
func seedRenterWithPortalUser(t *testing.T, db *sql.DB, repo rentalDomain.RenterProfileRepository, tenantID, createdBy sharedDomain.ID) *rentalDomain.Renter {
	t.Helper()
	userID := sharedDomain.NewID()
	ensureUser(t, tenantID, userID)
	renter, err := rentalDomain.NewRenter(&userID, "Jean", "Dupont", fmt.Sprintf("renter-%s@test.local", userID.String()), "+2250708837777", tenantID, createdBy)
	require.NoError(t, err)
	require.NoError(t, repo.Create(context.Background(), renter))
	t.Cleanup(func() { dbExec(db, "DELETE FROM rental.renters WHERE id = ?", renter.ID) })
	return renter
}

// buildE2EOnActivation wires the full go-forward stack from real, DB-backed
// components (see file doc comment) with the given global-flag stand-in.
func buildE2EOnActivation(t *testing.T, db *sql.DB, enabled bool) (
	*financialSvc.FirstInvoiceOnActivation,
	rentalDomain.LeaseRepository,
	rentalDomain.RenterProfileRepository,
	*propertyRepos.PropertyRepository,
) {
	t.Helper()
	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()

	tenantRepo := tenantRepos.NewSqlcTenantRepository(sharedPilotPool)
	regProfileRepo := sharedRepos.NewCountryProfileRepository(sharedPilotPool)
	countryPack := tenantResolvers.NewPostgresCountryPackReader(tenantRepo, regProfileRepo)

	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	resolver := &e2eLeaseCompositionResolver{
		leases: leases, renters: renters,
		settings:    rentalServices.NewLeaseSettingsResolver(),
		countryPack: countryPack,
		properties:  propertyRepo,
	}

	invoiceRepo := financialRepos.NewInvoiceRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	generator := financialSvc.NewFirstInvoiceGenerator(invoiceRepo).
		WithNumberer(financialSvc.NewInvoiceNumberer()).
		WithSQLCPilot(database.NewPgxTxManager(sharedPilotPool), invoiceRepo.(financialSvc.FirstInvoicePgxWriter)).
		WithOutbox(outboxStore)

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	renterAcctSvc := financialSvc.NewRenterAccountService(renterAcctRepo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outboxStore)
	// pgx cluster: CreateRenterAccount / EnsureRenterAccount now write on the pgx
	// TxManager, so wire the pilot-pool-backed ctx-only writer + cross-schema
	// readers. The read repo above stays on the GORM path (nil pool) so this
	// file's bare-context reads keep working.
	renterWriter := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	renterAcctSvc.
		WithRenterAccountPgxWriter(renterWriter.(*financialRepos.RenterAccountRepository)).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithLeaseBillingModeReader(financialRepos.NewLeaseBillingModeReader(sharedPilotPool)).
		WithRenterLanguageReader(financialRepos.NewRenterLanguageReader(sharedPilotPool))

	onActivation := financialSvc.NewFirstInvoiceOnActivation(
		resolver, generator, inlineRunner{}, func() bool { return enabled }, &noopLogger{},
	).WithRenterAccountEnsurer(renterAcctSvc)

	return onActivation, leases, renters, propertyRepo
}

func cleanupE2EFixtures(t *testing.T, db *sql.DB, tenantID, leaseID sharedDomain.ID) {
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.ledger_entries WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.payment_allocations USING financial.invoices
			WHERE payment_allocations.invoice_id = invoices.id AND invoices.lease_id = ?`, leaseID)
		dbExec(db, `DELETE FROM messaging.event_outbox WHERE payload->>'lease_id' = ?`, leaseID.String())
		// Phase B: the charge now drives the Alt-B pgx pipeline, which writes a
		// financial.transactions row + a transaction.created outbox event (keyed by
		// the transaction id, not the lease id). Drain them by tenant so leftover
		// pending events don't pollute the shared messaging.event_outbox scanned by
		// global processors (e.g. the DLQ test's drain).
		dbExec(db, `DELETE FROM messaging.event_outbox WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.transactions WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.invoices WHERE lease_id = ?`, leaseID)
		dbExec(db, `DELETE FROM financial.renter_accounts WHERE lease_id = ?`, leaseID)
	})
}

// ---------------------------------------------------------------------------
// End-to-end: the live smoke, made deterministic
// ---------------------------------------------------------------------------

// TestFirstInvoiceActivationEndToEnd_InvoiceModeLease_ProducesBillableLedgerPostingInvoice
// is the primary proof: activating a normally-created invoice-mode lease,
// with a CIV-like country pack and NO pre-seeded renter_account/invoice,
// produces a renter_account, a first invoice with the country-pack-driven
// deposit/prepaid amounts, a posted renter-AR charge, and a clean
// reconciliation (match, delta=0).
func TestFirstInvoiceActivationEndToEnd_InvoiceModeLease_ProducesBillableLedgerPostingInvoice(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedCountryPack(t, db, "test_pack_"+tenantID.String(), "ZZ", 2, 2) // CIV-like: deposit=2, prepaid=2
	setTenantCountry(t, db, tenantID, "ZZ")

	onActivation, leases, renters, properties := buildE2EOnActivation(t, db, true /* flag ON */)

	property := seedProperty(t, db, properties, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)
	cleanupE2EFixtures(t, db, tenantID, lease.ID)

	// Pre-condition: exactly what the live smoke observed — nothing exists yet.
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	_, preErr := renterAcctRepo.GetByLeaseID(context.Background(), lease.ID, tenantID)
	require.True(t, sharedDomain.IsNotFoundError(preErr), "sanity: no renter_account must pre-exist")

	// --- Act: the real activation path. ---
	require.NoError(t, onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID))

	// (a) A renter_account now exists for the lease, billing_mode=invoice.
	acct, err := renterAcctRepo.GetByLeaseID(context.Background(), lease.ID, tenantID)
	require.NoError(t, err, "IF-13: a renter_account must now exist for the lease")
	assert.Equal(t, financialDomain.BillingModeInvoice, acct.BillingMode)
	assert.Equal(t, renter.ID, acct.RenterID)
	assert.Equal(t, ownerID, acct.OwnerID)
	assert.Equal(t, property.ID, acct.PropertyID)

	// (b) A first invoice was generated with the country-pack-driven amounts:
	// deposit 2×150_000 + prepaid 2×150_000 = 600_000.
	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	invoiceRepo, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository to expose GetByLease")
	invoices, err := invoiceRepo.GetByLease(context.Background(), lease.ID, tenantID)
	require.NoError(t, err, "IF-12: a first invoice must have been generated")
	require.Len(t, invoices, 1)
	inv := invoices[0]
	assert.Equal(t, financialDomain.BillingRoleFirst, inv.BillingRole)
	assert.Equal(t, int64(600_000), inv.TotalAmount.Amount, "deposit(2x) + prepaid(2x) at 150_000/mo, per the country pack's deposit=2/prepaid=2")

	// (c) The renter-AR charge posts to the account — mirroring how G4's own
	// tests invoke the poster directly rather than running the full outbox ->
	// NATS -> inbox dispatch loop (out of scope for this seam; the outbox row
	// itself is proven separately by first_invoice_generator_outbox_test.go).
	poster, _, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	// PostCharge's first step is invoiceRepo.GetByID, which — now that
	// InvoiceRepository is fully pgx (Phase B, Bundle 4) — needs a tenant on
	// ctx (database.TenantFromContext), not just the explicit tenantID param
	// GetByLease above already had. A tenant-less ctx makes GetByID fail and
	// PostCharge silently no-op (its documented best-effort behaviour), which
	// would otherwise make this test's "delta-0" proof pass for the wrong
	// reason (charge never posted).
	tenantCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(tenantCtx, inv.ID, tenantID, actorID))

	posted, err := renterAcctRepo.GetByID(context.Background(), acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(600_000), posted.Balance.Amount, "renter AR balance must reflect the first invoice total")

	// Under Alt-B the renter charge is balance-authoritative: it creates one
	// invoice-sourced transaction and updates the balance (asserted above); the
	// projector derives no standalone renter ledger row for the charge.
	assert.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID),
		"the first-invoice charge must create exactly one invoice-sourced transaction")

	// (d) Reconciliation: ledger balance == invoice outstanding -> match, delta=0.
	reconSvc := financialSvc.NewInvoiceLedgerReconciliationService(
		renterAcctRepo, invoiceRepo,
		financialRepos.NewPaymentAllocationRepository(sharedPilotPool), financialRepos.NewRenterCreditRepository(sharedPilotPool),
	)
	result, err := reconSvc.Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &lease.ID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, financialSvc.ReconciliationMatch, result.Rows[0].Status)
	assert.Equal(t, int64(0), result.Rows[0].Delta, "the end-to-end delta-0 proof")
}

// ---------------------------------------------------------------------------
// Safe-by-default proofs
// ---------------------------------------------------------------------------

// TestFirstInvoiceActivationEndToEnd_FlagOff_NoActivityAtAll proves the global
// flag OFF leaves everything completely untouched, even with a fully-formed
// invoice-mode lease + country pack in place.
func TestFirstInvoiceActivationEndToEnd_FlagOff_NoActivityAtAll(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedCountryPack(t, db, "test_pack_"+tenantID.String(), "ZZ", 2, 2)
	setTenantCountry(t, db, tenantID, "ZZ")

	onActivation, leases, renters, properties := buildE2EOnActivation(t, db, false /* flag OFF */)

	property := seedProperty(t, db, properties, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)
	cleanupE2EFixtures(t, db, tenantID, lease.ID)

	require.NoError(t, onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID))

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	_, err := renterAcctRepo.GetByLeaseID(context.Background(), lease.ID, tenantID)
	assert.True(t, sharedDomain.IsNotFoundError(err), "flag OFF: no renter_account must be created")

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ?`, lease.ID).Scan(&invoiceCount))
	assert.Zero(t, invoiceCount, "flag OFF: no invoice must be generated")
}

// TestFirstInvoiceActivationEndToEnd_ScheduleModeLease_NoActivityEvenWithFlagOn
// proves IF-9 exclusivity holds even with the flag ON: a schedule-mode lease
// (e.g. created before the tenant flipped IsInvoiceGenerationEnabled) must see
// zero activity — no account, no invoice, no country-pack-driven profile
// resolution side effects — from this activation path.
func TestFirstInvoiceActivationEndToEnd_ScheduleModeLease_NoActivityEvenWithFlagOn(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedCountryPack(t, db, "test_pack_"+tenantID.String(), "ZZ", 2, 2)
	setTenantCountry(t, db, tenantID, "ZZ")

	onActivation, leases, renters, properties := buildE2EOnActivation(t, db, true /* flag ON */)

	property := seedProperty(t, db, properties, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	// The critical difference from the primary test: BillingModeSchedule.
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeSchedule)
	cleanupE2EFixtures(t, db, tenantID, lease.ID)

	require.NoError(t, onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID))

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	_, err := renterAcctRepo.GetByLeaseID(context.Background(), lease.ID, tenantID)
	assert.True(t, sharedDomain.IsNotFoundError(err), "schedule-mode lease: no renter_account must be created even with the flag ON")

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ?`, lease.ID).Scan(&invoiceCount))
	assert.Zero(t, invoiceCount, "schedule-mode lease: no invoice must be generated even with the flag ON")
}

// ---------------------------------------------------------------------------
// IF-13 idempotency
// ---------------------------------------------------------------------------

// TestFirstInvoiceActivationEndToEnd_Idempotent_SecondActivationDoesNotDuplicateAccount
// proves the get-or-create is idempotent: re-delivering rental.lease.activated
// (or a second call for any reason) must not create a second renter_account,
// and the idempotent FirstInvoiceGenerator must not create a second invoice.
func TestFirstInvoiceActivationEndToEnd_Idempotent_SecondActivationDoesNotDuplicateAccount(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedCountryPack(t, db, "test_pack_"+tenantID.String(), "ZZ", 2, 2)
	setTenantCountry(t, db, tenantID, "ZZ")

	onActivation, leases, renters, properties := buildE2EOnActivation(t, db, true)

	property := seedProperty(t, db, properties, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)
	cleanupE2EFixtures(t, db, tenantID, lease.ID)

	require.NoError(t, onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID))
	require.NoError(t, onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID), "re-delivery must not error")

	var acctCount int64
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.renter_accounts WHERE lease_id = ?`, lease.ID).Scan(&acctCount))
	assert.Equal(t, int64(1), acctCount, "exactly one renter_account, never duplicated")

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ? AND billing_role = ?`, lease.ID, financialDomain.BillingRoleFirst).Scan(&invoiceCount))
	assert.Equal(t, int64(1), invoiceCount, "exactly one First Invoice, never duplicated")
}

// TestFirstInvoiceActivationEndToEnd_MissingOwner_SkipsInvoiceNonFatally proves
// IF-13's non-fatal contract end to end: a property with no owner assigned
// (OwnerID left empty) must not fail the activation call, must not create a
// renter_account, and must not generate an invoice.
func TestFirstInvoiceActivationEndToEnd_MissingOwner_SkipsInvoiceNonFatally(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, actorID := sharedDomain.NewID(), sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedCountryPack(t, db, "test_pack_"+tenantID.String(), "ZZ", 2, 2)
	setTenantCountry(t, db, tenantID, "ZZ")

	onActivation, leases, renters, _ := buildE2EOnActivation(t, db, true)

	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	// No property seeded at all — lease.PropertyID points at a property that
	// doesn't exist, so the resolver's property lookup fails and OwnerID stays
	// empty, exactly like a real property with no owner assigned.
	missingPropertyID := sharedDomain.NewID()
	lease := seedLease(t, db, leases, tenantID, missingPropertyID, renter.ID, actorID, rentalDomain.BillingModeInvoice)
	cleanupE2EFixtures(t, db, tenantID, lease.ID)

	err := onActivation.OnLeaseActivated(context.Background(), lease.ID, tenantID, actorID)
	require.NoError(t, err, "a missing owner must not fail the whole activation")

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	_, getErr := renterAcctRepo.GetByLeaseID(context.Background(), lease.ID, tenantID)
	assert.True(t, sharedDomain.IsNotFoundError(getErr), "no renter_account can be created without an owner")

	var invoiceCount int64
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.invoices WHERE lease_id = ?`, lease.ID).Scan(&invoiceCount))
	assert.Zero(t, invoiceCount, "no invoice must generate when the account could not be ensured")
}
