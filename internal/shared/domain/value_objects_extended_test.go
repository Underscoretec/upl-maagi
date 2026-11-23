package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ValueObjectsExtendedTestSuite struct {
	suite.Suite
}

func (suite *ValueObjectsExtendedTestSuite) TestIDCreationAndManipulation() {
	// Test NewID
	id1 := NewID()
	id2 := NewID()
	assert.False(suite.T(), id1.IsEmpty())
	assert.False(suite.T(), id2.IsEmpty())
	assert.NotEqual(suite.T(), id1, id2) // Should be unique

	// Test String representation
	idStr := id1.String()
	assert.NotEmpty(suite.T(), idStr)
	assert.Len(suite.T(), idStr, 36) // UUID string length

	// Test ParseID
	parsedID, err := ParseID(idStr)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), id1, parsedID)

	// Test ParseID with invalid string
	_, err = ParseID("invalid-uuid")
	assert.Error(suite.T(), err)

	// Test empty ID
	var emptyID ID
	assert.True(suite.T(), emptyID.IsEmpty())

	// Test UUID method
	uuid := id1.UUID()
	assert.NotNil(suite.T(), uuid)
	assert.Equal(suite.T(), id1.value, uuid)
}

func (suite *ValueObjectsExtendedTestSuite) TestIDGormIntegration() {
	id := NewID()
	
	// Test Value method (for GORM driver)
	value, err := id.Value()
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), id.String(), value)

	// Test Scan method with string
	var scannedID ID
	err = scannedID.Scan(id.String())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), id, scannedID)

	// Test Scan method with nil
	var nilID ID
	err = nilID.Scan(nil)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), nilID.IsEmpty())

	// Test Scan method with invalid type
	var invalidID ID
	err = invalidID.Scan(123)
	assert.Error(suite.T(), err)
}

func (suite *ValueObjectsExtendedTestSuite) TestIDJSONMarshaling() {
	id := NewID()
	
	// Test MarshalJSON
	jsonData, err := json.Marshal(id)
	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), string(jsonData), id.String())

	// Test UnmarshalJSON
	var unmarshaledID ID
	err = json.Unmarshal(jsonData, &unmarshaledID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), id, unmarshaledID)

	// Test UnmarshalJSON with invalid JSON
	var invalidID ID
	err = json.Unmarshal([]byte(`"invalid-uuid"`), &invalidID)
	assert.Error(suite.T(), err)
}

func (suite *ValueObjectsExtendedTestSuite) TestEmailValidation() {
	// Test valid emails
	validEmails := []string{
		"test@example.com",
		"user.name@domain.co.uk",
		"first.last+tag@subdomain.domain.com",
		"user123@test-domain.org",
		"a@b.co",
	}

	for _, emailStr := range validEmails {
		email, err := NewEmail(emailStr)
		assert.NoError(suite.T(), err, "Should accept valid email: %s", emailStr)
		assert.Equal(suite.T(), emailStr, email.String())
		assert.False(suite.T(), email.IsEmpty())
	}

	// Test invalid emails
	invalidEmails := []string{
		"",
		"invalid",
		"@domain.com",
		"user@",
		"user@domain",
		"user.domain.com",
		"user@domain.",
		"user space@domain.com",
	}

	for _, emailStr := range invalidEmails {
		_, err := NewEmail(emailStr)
		assert.Error(suite.T(), err, "Should reject invalid email: %s", emailStr)
	}

	// Test email normalization
	email, err := NewEmail("  TEST@EXAMPLE.COM  ")
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "test@example.com", email.String())
}

func (suite *ValueObjectsExtendedTestSuite) TestEmailJSONMarshaling() {
	email, _ := NewEmail("test@example.com")
	
	// Test MarshalJSON
	jsonData, err := json.Marshal(email)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), `"test@example.com"`, string(jsonData))

	// Test UnmarshalJSON
	var unmarshaledEmail Email
	err = json.Unmarshal(jsonData, &unmarshaledEmail)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), email, unmarshaledEmail)
}

func (suite *ValueObjectsExtendedTestSuite) TestPhoneValidation() {
	// Test valid phones
	validPhones := []struct {
		input    string
		expected string
	}{
		{"+1234567890", "+1234567890"},
		{"1234567890", "1234567890"},
		{"+33 1 23 45 67 89", "+33123456789"},
		{"+44 20 7123 4567", "+442071234567"},
	}

	for _, test := range validPhones {
		phone, err := NewPhone(test.input)
		assert.NoError(suite.T(), err, "Should accept valid phone: %s", test.input)
		assert.Equal(suite.T(), test.expected, phone.String())
		assert.False(suite.T(), phone.IsEmpty())
	}

	// Test invalid phones
	invalidPhones := []string{
		"",
		"abc",
		"123",
		"+",
		"123abc456",
	}

	for _, phoneStr := range invalidPhones {
		_, err := NewPhone(phoneStr)
		assert.Error(suite.T(), err, "Should reject invalid phone: %s", phoneStr)
	}
}

func (suite *ValueObjectsExtendedTestSuite) TestMoneyValidation() {
	// Test valid money
	validAmounts := []struct {
		amount   float64
		currency string
	}{
		{100.50, "USD"},
		{0.00, "EUR"},
		{1000000.99, "GBP"},
		{50.25, "CAD"},
	}

	for _, test := range validAmounts {
		money, err := NewMoney(test.amount, test.currency)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), int64(test.amount*100), money.Amount) // Stored in cents
		assert.Equal(suite.T(), test.currency, money.Currency)
		if test.amount == 0.0 {
			assert.True(suite.T(), money.IsZero())
		} else {
			assert.False(suite.T(), money.IsZero())
		}
		
		// Test Float64 conversion
		floatAmount := money.Float64()
		assert.InDelta(suite.T(), test.amount, floatAmount, 0.01)
		
		// Test string representation
		str := money.String()
		assert.Contains(suite.T(), str, test.currency)
	}

	// Test zero money
	zeroMoney, err := NewMoney(0.00, "USD")
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), zeroMoney.IsZero())

	// Money validation is basic - just test that we can create money with any currency code
}

func (suite *ValueObjectsExtendedTestSuite) TestMoneyOperations() {
	money1, _ := NewMoney(100.50, "USD")
	money2, _ := NewMoney(50.25, "USD")
	
	// Test Add
	result, err := money1.Add(money2)
	assert.NoError(suite.T(), err)
	assert.InDelta(suite.T(), 150.75, result.Float64(), 0.01)

	// Test Subtract
	result, err = money1.Subtract(money2)
	assert.NoError(suite.T(), err)
	assert.InDelta(suite.T(), 50.25, result.Float64(), 0.01)

	// Multiply method not implemented in this version

	// Test operations with different currencies
	moneyEUR, _ := NewMoney(100.00, "EUR")
	_, err = money1.Add(moneyEUR)
	assert.Error(suite.T(), err) // Should fail due to currency mismatch
}

func (suite *ValueObjectsExtendedTestSuite) TestAddressValidation() {
	// Test valid address
	validAddress := Address{
		Street:     "123 Main St",
		City:       "New York",
		District:   "Manhattan",
		PostalCode: "10001",
		Country:    "USA",
	}

	assert.False(suite.T(), validAddress.IsEmpty())

	// Test string representation
	addrStr := validAddress.String()
	assert.Contains(suite.T(), addrStr, "123 Main St")
	assert.Contains(suite.T(), addrStr, "New York")

	// Test empty address
	var emptyAddr Address
	assert.True(suite.T(), emptyAddr.IsEmpty())
}

func TestValueObjectsExtendedTestSuite(t *testing.T) {
	suite.Run(t, new(ValueObjectsExtendedTestSuite))
}