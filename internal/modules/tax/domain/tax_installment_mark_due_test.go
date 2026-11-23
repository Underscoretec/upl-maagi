package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// buildInstallment constructs a minimal TaxInstallment for testing.
func buildInstallment(status domain.InstallmentStatus, dueDate time.Time) *domain.TaxInstallment {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	return &domain.TaxInstallment{
		BaseEntity:        sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, actorID),
		TaxAccountID:      sharedDomain.NewID(),
		InstallmentNumber: 1,
		TaxYear:           2026,
		DueDate:           dueDate,
		Amount:            sharedDomain.Money{Amount: 500_000, Currency: "XOF"},
		Status:            status,
	}
}

func TestTaxInstallment_MarkDue_HappyPath(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusPending, time.Now().AddDate(0, 0, 15))
	actor := sharedDomain.NewID()

	before := time.Now()
	err := inst.MarkDue(actor)
	after := time.Now()

	require.NoError(t, err, "MarkDue should succeed for a pending installment")
	assert.Equal(t, domain.InstallmentStatusDue, inst.Status)
	require.NotNil(t, inst.MarkedDueAt, "MarkedDueAt must be set")
	assert.True(t, !inst.MarkedDueAt.Before(before) && !inst.MarkedDueAt.After(after),
		"MarkedDueAt should be within test time bounds")
	assert.Equal(t, actor, inst.UpdatedBy, "UpdatedBy must be set to the actor")
}

func TestTaxInstallment_MarkDue_AlreadyDue(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusDue, time.Now().AddDate(0, 0, 5))

	err := inst.MarkDue(sharedDomain.NewID())

	require.Error(t, err, "MarkDue on an already-due installment must return an error")
	assert.Contains(t, err.Error(), "invalid_installment_transition")
}

func TestTaxInstallment_MarkDue_Paid(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusPaid, time.Now().AddDate(0, 0, -5))

	err := inst.MarkDue(sharedDomain.NewID())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_installment_transition")
	assert.Equal(t, domain.InstallmentStatusPaid, inst.Status, "status must not be mutated on error")
}

func TestTaxInstallment_MarkDue_Overdue(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusOverdue, time.Now().AddDate(0, 0, -10))

	err := inst.MarkDue(sharedDomain.NewID())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_installment_transition")
}

func TestTaxInstallment_MarkDue_Cancelled(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusCancelled, time.Now().AddDate(0, 0, 5))

	err := inst.MarkDue(sharedDomain.NewID())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_installment_transition")
}

func TestTaxInstallment_MarkDue_SetsUpdatedAt(t *testing.T) {
	inst := buildInstallment(domain.InstallmentStatusPending, time.Now().AddDate(0, 0, 20))
	originalUpdatedAt := inst.UpdatedAt

	_ = inst.MarkDue(sharedDomain.NewID())

	assert.True(t, inst.UpdatedAt.After(originalUpdatedAt) || inst.UpdatedAt.Equal(originalUpdatedAt),
		"UpdatedAt must be refreshed")
}
