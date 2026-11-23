package domain

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type LeaseFeeTestSuite struct {
	suite.Suite
	lease *Lease
}

func TestLeaseFeeSuite(t *testing.T) {
	suite.Run(t, new(LeaseFeeTestSuite))
}

func (suite *LeaseFeeTestSuite) SetupTest() {
	tenantID := domain.NewID()
	createdBy := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	terms := NewLeaseTerms()
	terms.SecurityDepositRefundable = true

	lease, err := NewLease(
		context.Background(),
		propertyID,
		&renterID, // Pass as pointer
		tenantID,
		createdBy,
		domain.Money{Amount: 500000, Currency: "XOF"}, // Monthly rent
		domain.Money{Amount: 1000000, Currency: "XOF"}, // Security deposit
		time.Now(),
		time.Now().AddDate(1, 0, 0),
		terms,
		nil,
		nil,
	)
	suite.Require().NoError(err)
	suite.lease = lease
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalMonthlyCharges_BaseRentOnly() {
	// No additional fees
	total := suite.lease.CalculateTotalMonthlyCharges()
	assert.Equal(suite.T(), int64(500000), total.Amount)
	assert.Equal(suite.T(), "XOF", total.Currency)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalMonthlyCharges_WithRecurringFees() {
	// Add recurring fees
	suite.lease.RentalConditions.Fees = RentalFees{
		RecurringFees: []RentalFee{
			{Name: "Maintenance", Amount: domain.Money{Amount: 25000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyMonthly},
			{Name: "Garbage", Amount: domain.Money{Amount: 10000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyMonthly},
		},
	}

	total := suite.lease.CalculateTotalMonthlyCharges()
	// 500000 + 25000 + 10000 = 535000
	assert.Equal(suite.T(), int64(535000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalMonthlyCharges_WithLegacySurcharges() {
	// Add legacy surcharges
	petSurcharge := domain.Money{Amount: 15000, Currency: "XOF"}
	parkingFee := domain.Money{Amount: 20000, Currency: "XOF"}
	storageFee := domain.Money{Amount: 10000, Currency: "XOF"}

	suite.lease.RentalConditions.PetRentSurcharge = &petSurcharge
	suite.lease.RentalConditions.ParkingFee = &parkingFee
	suite.lease.RentalConditions.StorageFee = &storageFee

	total := suite.lease.CalculateTotalMonthlyCharges()
	// 500000 + 15000 + 20000 + 10000 = 545000
	assert.Equal(suite.T(), int64(545000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalMonthlyCharges_Combined() {
	// Add both new fees and legacy surcharges
	suite.lease.RentalConditions.Fees = RentalFees{
		RecurringFees: []RentalFee{
			{Name: "Maintenance", Amount: domain.Money{Amount: 25000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyMonthly},
		},
	}
	petSurcharge := domain.Money{Amount: 15000, Currency: "XOF"}
	suite.lease.RentalConditions.PetRentSurcharge = &petSurcharge

	total := suite.lease.CalculateTotalMonthlyCharges()
	// 500000 + 25000 + 15000 = 540000
	assert.Equal(suite.T(), int64(540000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalOneTimeFees_SecurityDepositOnly() {
	total := suite.lease.CalculateTotalOneTimeFees()
	// Only security deposit
	assert.Equal(suite.T(), int64(1000000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalOneTimeFees_WithOneTimeFees() {
	suite.lease.RentalConditions.Fees = RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
			{Name: "Key Deposit", Amount: domain.Money{Amount: 20000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
		},
	}

	total := suite.lease.CalculateTotalOneTimeFees()
	// 1000000 (security) + 50000 + 20000 = 1070000
	assert.Equal(suite.T(), int64(1070000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateTotalOneTimeFees_WithPetDeposit() {
	petDeposit := domain.Money{Amount: 100000, Currency: "XOF"}
	suite.lease.RentalConditions.PetDeposit = &petDeposit

	total := suite.lease.CalculateTotalOneTimeFees()
	// 1000000 (security) + 100000 (pet) = 1100000
	assert.Equal(suite.T(), int64(1100000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestCalculateMoveInCost() {
	suite.lease.RentalConditions.Fees = RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
		},
	}

	total := suite.lease.CalculateMoveInCost()
	// First month (500000) + security deposit (1000000) + application fee (50000) = 1550000
	assert.Equal(suite.T(), int64(1550000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestAddOneTimeFee() {
	fee := RentalFee{
		ID:          "fee-1",
		Name:        "Cleaning Deposit",
		Amount:      domain.Money{Amount: 30000, Currency: "XOF"},
		Refundable:  true,
		Mandatory:   true,
	}

	updatedBy := domain.NewID()
	err := suite.lease.AddOneTimeFee(fee, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), suite.lease.RentalConditions.Fees.OneTimeFees, 1)
	assert.Equal(suite.T(), updatedBy, suite.lease.UpdatedBy)
}

func (suite *LeaseFeeTestSuite) TestAddRecurringFee() {
	fee := RentalFee{
		ID:        "fee-2",
		Name:      "Water Service",
		Amount:    domain.Money{Amount: 15000, Currency: "XOF"},
		Frequency: RecurringFrequencyMonthly,
		Mandatory: true,
	}

	updatedBy := domain.NewID()
	err := suite.lease.AddRecurringFee(fee, updatedBy)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), suite.lease.RentalConditions.Fees.RecurringFees, 1)
	assert.Equal(suite.T(), updatedBy, suite.lease.UpdatedBy)
}

func (suite *LeaseFeeTestSuite) TestAddRecurringFee_InvalidNoFrequency() {
	fee := RentalFee{
		ID:     "fee-2",
		Name:   "Water Service",
		Amount: domain.Money{Amount: 15000, Currency: "XOF"},
		// Missing frequency
	}

	updatedBy := domain.NewID()
	err := suite.lease.AddRecurringFee(fee, updatedBy)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "frequency is required")
}

func (suite *LeaseFeeTestSuite) TestGetRefundableAmount() {
	// Add refundable and non-refundable fees
	suite.lease.RentalConditions.Fees = RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Key Deposit", Amount: domain.Money{Amount: 20000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: true},
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: false},
			{Name: "Cleaning Deposit", Amount: domain.Money{Amount: 30000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: true},
		},
	}

	total := suite.lease.GetRefundableAmount()
	// Security deposit (1000000) + Key Deposit (20000) + Cleaning Deposit (30000) = 1050000
	assert.Equal(suite.T(), int64(1050000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestGetRefundableAmount_NonRefundableSecurityDeposit() {
	// Set security deposit as non-refundable
	suite.lease.LeaseTerms.SecurityDepositRefundable = false

	suite.lease.RentalConditions.Fees = RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Key Deposit", Amount: domain.Money{Amount: 20000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: true},
		},
	}

	total := suite.lease.GetRefundableAmount()
	// Only Key Deposit (20000)
	assert.Equal(suite.T(), int64(20000), total.Amount)
}

func (suite *LeaseFeeTestSuite) TestGetFees() {
	suite.lease.RentalConditions.Fees = RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Fee 1", Amount: domain.Money{Amount: 10000, Currency: "XOF"}},
		},
		RecurringFees: []RentalFee{
			{Name: "Fee 2", Amount: domain.Money{Amount: 5000, Currency: "XOF"}},
		},
	}

	fees := suite.lease.GetFees()
	assert.Len(suite.T(), fees.OneTimeFees, 1)
	assert.Len(suite.T(), fees.RecurringFees, 1)
}
