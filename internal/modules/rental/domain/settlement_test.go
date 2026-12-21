package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestSettlement(t *testing.T) *SettlementCalculation {
	t.Helper()
	leaseID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()
	deposit := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")
	terminationDate := time.Now().AddDate(0, 1, 0)

	calc, err := NewSettlementCalculation(
		leaseID, renterID, ownerID, propertyID,
		nil, terminationDate, nil,
		deposit, calculatedBy,
	)
	require.NoError(t, err)
	require.NotNil(t, calc)
	return calc
}

func TestNewSettlementCalculation_Success(t *testing.T) {
	calc := newTestSettlement(t)

	assert.False(t, calc.LeaseID.IsEmpty())
	assert.False(t, calc.RenterID.IsEmpty())
	assert.False(t, calc.OwnerID.IsEmpty())
	assert.False(t, calc.PropertyID.IsEmpty())
	assert.Equal(t, int64(500000), calc.SecurityDepositHeld.Amount)
	assert.Equal(t, "XOF", calc.SecurityDepositHeld.Currency)
	assert.Equal(t, int64(0), calc.DeductionsTotal.Amount)
	assert.Equal(t, int64(500000), calc.NetBalance.Amount)
	assert.Empty(t, calc.Deductions)
	assert.False(t, calc.Finalized)
}

func TestNewSettlementCalculation_ValidationErrors(t *testing.T) {
	validID := sharedDomain.NewID()
	deposit := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")
	termDate := time.Now().AddDate(0, 1, 0)

	tests := []struct {
		name     string
		leaseID  sharedDomain.ID
		renterID sharedDomain.ID
		ownerID  sharedDomain.ID
		propID   sharedDomain.ID
		termDate time.Time
		calcBy   sharedDomain.ID
		wantErr  string
	}{
		{"empty lease ID", sharedDomain.ID{}, validID, validID, validID, termDate, validID, "invalid_lease_id"},
		{"empty renter ID", validID, sharedDomain.ID{}, validID, validID, termDate, validID, "invalid_renter_id"},
		{"empty owner ID", validID, validID, sharedDomain.ID{}, validID, termDate, validID, "invalid_owner_id"},
		{"empty property ID", validID, validID, validID, sharedDomain.ID{}, termDate, validID, "invalid_property_id"},
		{"zero termination date", validID, validID, validID, validID, time.Time{}, validID, "invalid_termination_date"},
		{"empty calculated by", validID, validID, validID, validID, termDate, sharedDomain.ID{}, "invalid_calculated_by"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := NewSettlementCalculation(
				tt.leaseID, tt.renterID, tt.ownerID, tt.propID,
				nil, tt.termDate, nil,
				deposit, tt.calcBy,
			)
			assert.Nil(t, calc)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestSettlementCalculation_Calculate_CreditBalance(t *testing.T) {
	// Deposit 500,000 XOF, deductions 200,000 XOF → refund 300,000 XOF
	calc := newTestSettlement(t)

	err := calc.AddDeduction(SettlementDeduction{
		Type:        DeductionTypeRepairCost,
		Description: "Wall repair",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(150000, "XOF"),
	})
	require.NoError(t, err)

	err = calc.AddDeduction(SettlementDeduction{
		Type:        DeductionTypeCleaningFee,
		Description: "Deep cleaning",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"),
	})
	require.NoError(t, err)

	assert.Equal(t, int64(200000), calc.DeductionsTotal.Amount)
	assert.Equal(t, int64(300000), calc.NetBalance.Amount)
	assert.True(t, calc.IsRefundDue())
	assert.False(t, calc.IsPaymentDue())
	assert.False(t, calc.IsZeroBalance())
	assert.Equal(t, int64(300000), calc.GetRefundAmount().Amount)
	assert.Equal(t, int64(0), calc.GetAmountOwedByRenter().Amount)
}

func TestSettlementCalculation_Calculate_DebitBalance(t *testing.T) {
	// Deposit 500,000 XOF, deductions 800,000 XOF → renter owes 300,000 XOF
	calc := newTestSettlement(t)

	err := calc.AddDeduction(SettlementDeduction{
		Type:        DeductionTypeUnpaidRent,
		Description: "Unpaid rent - 2 months",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(600000, "XOF"),
	})
	require.NoError(t, err)

	err = calc.AddDeduction(SettlementDeduction{
		Type:        DeductionTypeLateFees,
		Description: "Late fees accumulated",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(200000, "XOF"),
	})
	require.NoError(t, err)

	assert.Equal(t, int64(800000), calc.DeductionsTotal.Amount)
	assert.Equal(t, int64(-300000), calc.NetBalance.Amount)
	assert.False(t, calc.IsRefundDue())
	assert.True(t, calc.IsPaymentDue())
	assert.False(t, calc.IsZeroBalance())
	assert.Equal(t, int64(300000), calc.GetAmountOwedByRenter().Amount)
	assert.Equal(t, int64(0), calc.GetRefundAmount().Amount)
}

func TestSettlementCalculation_Calculate_ZeroBalance(t *testing.T) {
	// Deposit 500,000 XOF, deductions 500,000 XOF → zero balance
	calc := newTestSettlement(t)

	err := calc.AddDeduction(SettlementDeduction{
		Type:        DeductionTypeUnpaidRent,
		Description: "Unpaid rent",
		Amount:      sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"),
	})
	require.NoError(t, err)

	assert.Equal(t, int64(500000), calc.DeductionsTotal.Amount)
	assert.Equal(t, int64(0), calc.NetBalance.Amount)
	assert.False(t, calc.IsRefundDue())
	assert.False(t, calc.IsPaymentDue())
	assert.True(t, calc.IsZeroBalance())
}

func TestSettlementCalculation_Calculate_NoDeductions(t *testing.T) {
	calc := newTestSettlement(t)

	// No deductions → full refund
	assert.Equal(t, int64(0), calc.DeductionsTotal.Amount)
	assert.Equal(t, int64(500000), calc.NetBalance.Amount)
	assert.True(t, calc.IsRefundDue())
	assert.Equal(t, int64(500000), calc.GetRefundAmount().Amount)
}

func TestSettlementCalculation_AddDeduction_Validation(t *testing.T) {
	calc := newTestSettlement(t)

	t.Run("invalid deduction type", func(t *testing.T) {
		err := calc.AddDeduction(SettlementDeduction{
			Type:        "invalid_type",
			Description: "Test",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid_deduction_type")
	})

	t.Run("empty description", func(t *testing.T) {
		err := calc.AddDeduction(SettlementDeduction{
			Type:        DeductionTypeRepairCost,
			Description: "",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "deduction_description_required")
	})

	t.Run("zero amount", func(t *testing.T) {
		err := calc.AddDeduction(SettlementDeduction{
			Type:        DeductionTypeRepairCost,
			Description: "Test repair",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "deduction_amount_must_be_positive")
	})

	t.Run("currency mismatch", func(t *testing.T) {
		err := calc.AddDeduction(SettlementDeduction{
			Type:        DeductionTypeRepairCost,
			Description: "Test repair",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(10000, "EUR"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency_mismatch")
	})
}

func TestSettlementCalculation_Finalize(t *testing.T) {
	t.Run("finalize successfully", func(t *testing.T) {
		calc := newTestSettlement(t)
		_ = calc.AddDeduction(SettlementDeduction{
			Type:        DeductionTypeCleaningFee,
			Description: "Cleaning",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"),
		})

		err := calc.Finalize()
		assert.NoError(t, err)
		assert.True(t, calc.Finalized)
	})

	t.Run("cannot finalize twice", func(t *testing.T) {
		calc := newTestSettlement(t)
		_ = calc.Finalize()

		err := calc.Finalize()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "settlement_already_finalized")
	})

	t.Run("cannot add deduction after finalize", func(t *testing.T) {
		calc := newTestSettlement(t)
		_ = calc.Finalize()

		err := calc.AddDeduction(SettlementDeduction{
			Type:        DeductionTypeRepairCost,
			Description: "Test",
			Amount:      sharedDomain.NewMoneyFromMinorUnits(10000, "XOF"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "settlement_already_finalized")
	})
}

func TestSettlementDeduction_Validate(t *testing.T) {
	tests := []struct {
		name    string
		d       SettlementDeduction
		wantErr bool
	}{
		{
			"valid deduction",
			SettlementDeduction{Type: DeductionTypeRepairCost, Description: "Fix wall", Amount: sharedDomain.NewMoneyFromMinorUnits(10000, "XOF")},
			false,
		},
		{
			"all valid types",
			SettlementDeduction{Type: DeductionTypeLeaseBreakFee, Description: "Break fee", Amount: sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.d.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
