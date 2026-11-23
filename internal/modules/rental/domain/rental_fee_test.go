package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type RentalFeeTestSuite struct {
	suite.Suite
}

func TestRentalFeeSuite(t *testing.T) {
	suite.Run(t, new(RentalFeeTestSuite))
}

func (suite *RentalFeeTestSuite) TestRentalFee_Validate_Success() {
	fee := RentalFee{
		ID:          "fee-1",
		Name:        "Application Fee",
		Description: "Non-refundable application processing fee",
		Amount:      domain.Money{Amount: 50000, Currency: "XOF"},
		FeeType:     FeeTypeOneTime,
		Mandatory:   true,
		Refundable:  false,
		TaxExempt:   false,
	}

	err := fee.Validate()
	assert.NoError(suite.T(), err)
}

func (suite *RentalFeeTestSuite) TestRentalFee_Validate_RecurringFee_Success() {
	fee := RentalFee{
		ID:          "fee-2",
		Name:        "Maintenance Fee",
		Description: "Monthly building maintenance",
		Amount:      domain.Money{Amount: 25000, Currency: "XOF"},
		FeeType:     FeeTypeRecurring,
		Frequency:   RecurringFrequencyMonthly,
		Mandatory:   true,
		Refundable:  false,
		TaxExempt:   false,
	}

	err := fee.Validate()
	assert.NoError(suite.T(), err)
}

func (suite *RentalFeeTestSuite) TestRentalFee_Validate_EmptyName() {
	fee := RentalFee{
		Name:    "",
		Amount:  domain.Money{Amount: 50000, Currency: "XOF"},
		FeeType: FeeTypeOneTime,
	}

	err := fee.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "fee name is required")
}

func (suite *RentalFeeTestSuite) TestRentalFee_Validate_NegativeAmount() {
	fee := RentalFee{
		Name:    "Invalid Fee",
		Amount:  domain.Money{Amount: -1000, Currency: "XOF"},
		FeeType: FeeTypeOneTime,
	}

	err := fee.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "cannot be negative")
}

func (suite *RentalFeeTestSuite) TestRentalFee_Validate_RecurringWithoutFrequency() {
	fee := RentalFee{
		Name:    "Recurring Fee",
		Amount:  domain.Money{Amount: 25000, Currency: "XOF"},
		FeeType: FeeTypeRecurring,
		// No frequency set
	}

	err := fee.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "frequency is required for recurring fees")
}

func (suite *RentalFeeTestSuite) TestRentalFees_AddOneTimeFee() {
	fees := &RentalFees{}

	fee := RentalFee{
		ID:          "fee-1",
		Name:        "Application Fee",
		Amount:      domain.Money{Amount: 50000, Currency: "XOF"},
		Mandatory:   true,
		Refundable:  false,
	}

	err := fees.AddOneTimeFee(fee)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), fees.OneTimeFees, 1)
	assert.Equal(suite.T(), FeeTypeOneTime, fees.OneTimeFees[0].FeeType)
}

func (suite *RentalFeeTestSuite) TestRentalFees_AddRecurringFee() {
	fees := &RentalFees{}

	fee := RentalFee{
		ID:        "fee-2",
		Name:      "Maintenance Fee",
		Amount:    domain.Money{Amount: 25000, Currency: "XOF"},
		Frequency: RecurringFrequencyMonthly,
		Mandatory: true,
	}

	err := fees.AddRecurringFee(fee)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), fees.RecurringFees, 1)
	assert.Equal(suite.T(), FeeTypeRecurring, fees.RecurringFees[0].FeeType)
}

func (suite *RentalFeeTestSuite) TestRentalFees_CalculateTotalOneTimeFees() {
	fees := &RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
			{Name: "Key Deposit", Amount: domain.Money{Amount: 20000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
			{Name: "Admin Fee", Amount: domain.Money{Amount: 15000, Currency: "XOF"}, FeeType: FeeTypeOneTime},
		},
	}

	total := fees.CalculateTotalOneTimeFees("XOF")
	assert.Equal(suite.T(), int64(85000), total.Amount)
	assert.Equal(suite.T(), "XOF", total.Currency)
}

func (suite *RentalFeeTestSuite) TestRentalFees_CalculateMonthlyRecurringFees() {
	fees := &RentalFees{
		RecurringFees: []RentalFee{
			{Name: "Maintenance", Amount: domain.Money{Amount: 25000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyMonthly},
			{Name: "Garbage", Amount: domain.Money{Amount: 10000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyMonthly},
			{Name: "Annual Insurance", Amount: domain.Money{Amount: 120000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Frequency: RecurringFrequencyAnnually},
		},
	}

	total := fees.CalculateMonthlyRecurringFees("XOF")
	// Should only include monthly fees (25000 + 10000 = 35000)
	assert.Equal(suite.T(), int64(35000), total.Amount)
	assert.Equal(suite.T(), "XOF", total.Currency)
}

func (suite *RentalFeeTestSuite) TestRentalFees_GetMandatoryFees() {
	fees := &RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Mandatory: true},
			{Name: "Optional Key", Amount: domain.Money{Amount: 5000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Mandatory: false},
		},
		RecurringFees: []RentalFee{
			{Name: "Maintenance", Amount: domain.Money{Amount: 25000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Mandatory: true},
			{Name: "Pet Fee", Amount: domain.Money{Amount: 15000, Currency: "XOF"}, FeeType: FeeTypeRecurring, Mandatory: false},
		},
	}

	oneTime, recurring := fees.GetMandatoryFees()
	assert.Len(suite.T(), oneTime, 1)
	assert.Len(suite.T(), recurring, 1)
	assert.Equal(suite.T(), "Application Fee", oneTime[0].Name)
	assert.Equal(suite.T(), "Maintenance", recurring[0].Name)
}

func (suite *RentalFeeTestSuite) TestRentalFees_GetRefundableFees() {
	fees := &RentalFees{
		OneTimeFees: []RentalFee{
			{Name: "Key Deposit", Amount: domain.Money{Amount: 20000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: true},
			{Name: "Application Fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: false},
			{Name: "Cleaning Deposit", Amount: domain.Money{Amount: 30000, Currency: "XOF"}, FeeType: FeeTypeOneTime, Refundable: true},
		},
	}

	refundable := fees.GetRefundableFees()
	assert.Len(suite.T(), refundable, 2)
	assert.Equal(suite.T(), "Key Deposit", refundable[0].Name)
	assert.Equal(suite.T(), "Cleaning Deposit", refundable[1].Name)
}

func (suite *RentalFeeTestSuite) TestRentalFees_EmptyCollection() {
	fees := &RentalFees{}

	totalOneTime := fees.CalculateTotalOneTimeFees("XOF")
	totalRecurring := fees.CalculateMonthlyRecurringFees("XOF")
	oneTime, recurring := fees.GetMandatoryFees()
	refundable := fees.GetRefundableFees()

	assert.Equal(suite.T(), int64(0), totalOneTime.Amount)
	assert.Equal(suite.T(), int64(0), totalRecurring.Amount)
	assert.Nil(suite.T(), oneTime)
	assert.Nil(suite.T(), recurring)
	assert.Nil(suite.T(), refundable)
}
