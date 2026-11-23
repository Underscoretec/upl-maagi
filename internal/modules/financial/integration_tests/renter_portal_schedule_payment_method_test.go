//go:build integration

package integration_tests

// Pins the fix for the renter portal's "Payments tab" showing payment_method
// as null/"–" for a schedule-mode paid row whose rental.rent_payments.payment_method
// was never carried over (e.g. a row settled via the cross-module
// payment.completed event bridge — RentalIntegrationService.HandlePaymentCompleted
// — which historically only marked the row paid, without recording the method).
// RenterPortalRepository.GetRenterPayments now falls back to the settling
// financial.payments row via rp.payment_id (a real FK, indexed) when
// rp.payment_method is null. This lives in the financial package (not
// rental/integration_tests) because it needs the full Goose-migrated schema
// (financial.payments + rental.leases together) that this package's shared
// harness already provides; rental/integration_tests' IntegrationTestSuite
// only AutoMigrates the rental schema.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run TestGetRenterPayments_FallsBackToSettlingPayment -v

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestGetRenterPayments_FallsBackToSettlingPayment(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()
	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	property := seedProperty(t, db, propertyRepo, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeSchedule)

	// The settling financial.payments row — created (e.g. by a mobile-money
	// self-service payment) with a real payment_method, independent of whether
	// the rent_payments row ever recorded it.
	financialPaymentID := sharedDomain.NewID()
	require.NoError(t, dbExec(db, `
		INSERT INTO financial.payments (
			id, tenant_id, payment_number, payment_type, status,
			amount, currency, payment_date, payment_method, created_by, created_at
		) VALUES (?, ?, ?, 'rent', 'completed', 150000, 'XOF', CURRENT_DATE, 'orange_money', ?, now())`,
		financialPaymentID.String(), tenantID.String(), "PAY-TEST-"+financialPaymentID.String(), actorID.String(),
	).Error, "seed financial.payments")
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payments WHERE id = ?", financialPaymentID.String()) })

	// The rent_payments row: paid, but payment_method left NULL (the historical
	// gap this fix works around) and linked to the settling payment via payment_id.
	rentPaymentID := sharedDomain.NewID()
	require.NoError(t, dbExec(db, `
		INSERT INTO rental.rent_payments (
			id, tenant_id, lease_id, period_start, period_end, due_date,
			rent_amount, total_amount, paid_amount, status, payment_date,
			payment_method, payment_id, reference_number, late_fee_applied,
			payment_type, created_by, updated_by, created_at, updated_at
		) VALUES (
			?, ?, ?, CURRENT_DATE, CURRENT_DATE + INTERVAL '1 month', CURRENT_DATE,
			150000, 150000, 150000, 'paid', CURRENT_DATE,
			NULL, ?, 'REF-TEST', false,
			'rent', ?, ?, now(), now()
		)`,
		rentPaymentID.String(), tenantID.String(), lease.ID.String(),
		financialPaymentID.String(), actorID.String(), actorID.String(),
	).Error, "seed rental.rent_payments")
	t.Cleanup(func() { dbExec(db, "DELETE FROM rental.rent_payments WHERE id = ?", rentPaymentID.String()) })

	portalRepo := rentalRepos.NewRenterPortalRepository(sharedPilotPool)
	result, err := portalRepo.GetRenterPayments(context.Background(), renter.ID, tenantID, rentalRepos.PaymentFilters{Limit: 20})
	require.NoError(t, err)
	require.Len(t, result.Payments, 1)

	row := result.Payments[0]
	assert.Equal(t, "paid", row.Status)
	if assert.NotNil(t, row.PaymentMethod, "payment_method must fall back to the settling financial.payments row") {
		assert.Equal(t, "orange_money", *row.PaymentMethod)
	}
}
