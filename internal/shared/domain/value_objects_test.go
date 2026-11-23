package domain

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewID(t *testing.T) {
	id := NewID()
	assert.False(t, id.IsEmpty())
	assert.NotEqual(t, uuid.Nil, id.UUID())
}

func TestParseID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid UUID",
			input:   "550e8400-e29b-41d4-a716-446655440000",
			wantErr: false,
		},
		{
			name:    "invalid UUID",
			input:   "invalid-uuid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := ParseID(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.input, id.String())
			}
		})
	}
}

func TestID_JSON(t *testing.T) {
	id := NewID()

	// Test JSON marshaling
	data, err := json.Marshal(id)
	require.NoError(t, err)

	// Test JSON unmarshaling
	var unmarshaled ID
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, id.String(), unmarshaled.String())
}

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid email",
			input:   "test@example.com",
			want:    "test@example.com",
			wantErr: false,
		},
		{
			name:    "valid email with uppercase",
			input:   "TEST@EXAMPLE.COM",
			want:    "test@example.com",
			wantErr: false,
		},
		{
			name:    "email with spaces",
			input:   "  test@example.com  ",
			want:    "test@example.com",
			wantErr: false,
		},
		{
			name:    "invalid email format",
			input:   "invalid-email",
			wantErr: true,
		},
		{
			name:    "empty email",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := NewEmail(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, email.String())
			}
		})
	}
}

func TestNewPhone(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid phone with country code",
			input:   "+1234567890",
			want:    "+1234567890",
			wantErr: false,
		},
		{
			name:    "valid phone with formatting",
			input:   "(123) 456-7890",
			want:    "1234567890",
			wantErr: false,
		},
		{
			name:    "valid phone with spaces",
			input:   "  123 456 7890  ",
			want:    "1234567890",
			wantErr: false,
		},
		{
			name:    "phone too short",
			input:   "123456",
			wantErr: true,
		},
		{
			name:    "phone too long",
			input:   "12345678901234567890",
			wantErr: true,
		},
		{
			name:    "empty phone",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			phone, err := NewPhone(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, phone.String())
			}
		})
	}
}

func TestNewAddress(t *testing.T) {
	tests := []struct {
		name    string
		street  string
		city    string
		country string
		wantErr bool
	}{
		{
			name:    "valid address",
			street:  "123 Main St",
			city:    "Abidjan",
			country: "Ivory Coast",
			wantErr: false,
		},
		{
			name:    "missing street",
			street:  "",
			city:    "Abidjan",
			country: "Ivory Coast",
			wantErr: true,
		},
		{
			name:    "missing city",
			street:  "123 Main St",
			city:    "",
			country: "Ivory Coast",
			wantErr: true,
		},
		{
			name:    "missing country",
			street:  "123 Main St",
			city:    "Abidjan",
			country: "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			address, err := NewAddress(tt.street, tt.city, tt.country)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.street, address.Street)
				assert.Equal(t, tt.city, address.City)
				assert.Equal(t, tt.country, address.Country)
			}
		})
	}
}

// TestGetCurrencyExponent tests the currency exponent lookup
func TestGetCurrencyExponent(t *testing.T) {
	tests := []struct {
		currency string
		want     int
	}{
		// Zero decimal currencies
		{"XOF", 0},
		{"XAF", 0},
		{"JPY", 0},
		{"KRW", 0},
		{"VND", 0},
		// Three decimal currencies
		{"BHD", 3},
		{"KWD", 3},
		{"OMR", 3},
		// Two decimal currencies (default)
		{"USD", 2},
		{"EUR", 2},
		{"GBP", 2},
		{"NGN", 2},
		// Unknown currency defaults to 2
		{"UNKNOWN", 2},
		// Case insensitive
		{"xof", 0},
		{"usd", 2},
	}

	for _, tt := range tests {
		t.Run(tt.currency, func(t *testing.T) {
			got := GetCurrencyExponent(tt.currency)
			assert.Equal(t, tt.want, got, "GetCurrencyExponent(%s)", tt.currency)
		})
	}
}

// TestNewMoney_CurrencyAware tests currency-aware money creation
func TestNewMoney_CurrencyAware(t *testing.T) {
	tests := []struct {
		name          string
		amount        float64
		currency      string
		wantMinor     int64
		wantFloat     float64
		wantFormatted string
	}{
		// XOF: zero decimal currency (exponent = 0)
		{
			name:          "XOF whole amount",
			amount:        5000.0,
			currency:      "XOF",
			wantMinor:     5000,     // No conversion
			wantFloat:     5000.0,   // No decimals
			wantFormatted: "5000 XOF",
		},
		{
			name:          "XOF with decimals (truncated)",
			amount:        5000.50,
			currency:      "XOF",
			wantMinor:     5000,     // Decimals truncated
			wantFloat:     5000.0,
			wantFormatted: "5000 XOF",
		},
		// USD: two decimal currency (exponent = 2)
		{
			name:          "USD standard amount",
			amount:        50.00,
			currency:      "USD",
			wantMinor:     5000,     // 50.00 * 100
			wantFloat:     50.00,
			wantFormatted: "50.00 USD",
		},
		{
			name:          "USD with cents",
			amount:        50.99,
			currency:      "USD",
			wantMinor:     5099,     // 50.99 * 100
			wantFloat:     50.99,
			wantFormatted: "50.99 USD",
		},
		// KWD: three decimal currency (exponent = 3)
		{
			name:          "KWD standard amount",
			amount:        5.000,
			currency:      "KWD",
			wantMinor:     5000,     // 5.000 * 1000
			wantFloat:     5.000,
			wantFormatted: "5.000 KWD",
		},
		{
			name:          "KWD with fils",
			amount:        5.123,
			currency:      "KWD",
			wantMinor:     5123,     // 5.123 * 1000
			wantFloat:     5.123,
			wantFormatted: "5.123 KWD",
		},
		// Default currency (XOF)
		{
			name:          "empty currency defaults to XOF",
			amount:        1000.0,
			currency:      "",
			wantMinor:     1000,
			wantFloat:     1000.0,
			wantFormatted: "1000 XOF",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := NewMoney(tt.amount, tt.currency)
			require.NoError(t, err)

			assert.Equal(t, tt.wantMinor, money.Amount, "minor units")
			assert.Equal(t, tt.wantFloat, money.Float64(), "Float64()")
			assert.Equal(t, tt.wantFormatted, money.String(), "String()")
		})
	}
}

// TestNewMoneyFromMinorUnits tests creating Money from minor units directly
func TestNewMoneyFromMinorUnits(t *testing.T) {
	tests := []struct {
		name      string
		amount    int64
		currency  string
		wantFloat float64
	}{
		{"XOF minor units", 5000, "XOF", 5000.0},
		{"USD minor units (cents)", 5000, "USD", 50.00},
		{"KWD minor units (fils)", 5000, "KWD", 5.000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money := NewMoneyFromMinorUnits(tt.amount, tt.currency)
			assert.Equal(t, tt.amount, money.Amount)
			assert.Equal(t, tt.wantFloat, money.Float64())
		})
	}
}

// TestMoney_Operations tests math operations with currency-aware Money
func TestMoney_Operations(t *testing.T) {
	// Test with USD (2 decimal places)
	usd1, err := NewMoney(100.50, "USD")
	require.NoError(t, err)

	usd2, err := NewMoney(50.25, "USD")
	require.NoError(t, err)

	// Test addition
	result, err := usd1.Add(usd2)
	require.NoError(t, err)
	assert.Equal(t, 150.75, result.Float64())

	// Test subtraction
	result, err = usd1.Subtract(usd2)
	require.NoError(t, err)
	assert.Equal(t, 50.25, result.Float64())

	// Test with XOF (0 decimal places)
	xof1, err := NewMoney(5000, "XOF")
	require.NoError(t, err)

	xof2, err := NewMoney(2000, "XOF")
	require.NoError(t, err)

	result, err = xof1.Add(xof2)
	require.NoError(t, err)
	assert.Equal(t, float64(7000), result.Float64())

	result, err = xof1.Subtract(xof2)
	require.NoError(t, err)
	assert.Equal(t, float64(3000), result.Float64())

	// Test different currencies should fail
	_, err = usd1.Add(xof1)
	assert.Error(t, err)

	_, err = usd1.Subtract(xof1)
	assert.Error(t, err)
}

// TestMoney_Multiply tests multiplication
func TestMoney_Multiply(t *testing.T) {
	money, err := NewMoney(100.00, "USD")
	require.NoError(t, err)

	result := money.Multiply(1.5)
	assert.Equal(t, 150.00, result.Float64())

	// XOF multiplication
	xof, err := NewMoney(1000, "XOF")
	require.NoError(t, err)

	result = xof.Multiply(2.5)
	assert.Equal(t, float64(2500), result.Float64())
}

// TestMoney_Comparisons tests comparison methods
func TestMoney_Comparisons(t *testing.T) {
	usd1, _ := NewMoney(100.00, "USD")
	usd2, _ := NewMoney(50.00, "USD")
	usd3, _ := NewMoney(100.00, "USD")
	xof, _ := NewMoney(100, "XOF")

	// Equals
	assert.True(t, usd1.Equals(usd3))
	assert.False(t, usd1.Equals(usd2))
	assert.False(t, usd1.Equals(xof)) // Different currency

	// GreaterThan
	assert.True(t, usd1.GreaterThan(usd2))
	assert.False(t, usd2.GreaterThan(usd1))
	assert.False(t, usd1.GreaterThan(xof)) // Different currency returns false

	// LessThan
	assert.True(t, usd2.LessThan(usd1))
	assert.False(t, usd1.LessThan(usd2))
	assert.False(t, usd1.LessThan(xof)) // Different currency returns false
}

// TestMoney_SignMethods tests IsZero, IsPositive, IsNegative, Abs, Negate
func TestMoney_SignMethods(t *testing.T) {
	zero, _ := NewMoney(0, "USD")
	positive, _ := NewMoney(100, "USD")
	negative := Money{Amount: -10000, Currency: "USD"}

	// IsZero
	assert.True(t, zero.IsZero())
	assert.False(t, positive.IsZero())

	// IsPositive
	assert.True(t, positive.IsPositive())
	assert.False(t, zero.IsPositive())
	assert.False(t, negative.IsPositive())

	// IsNegative
	assert.True(t, negative.IsNegative())
	assert.False(t, zero.IsNegative())
	assert.False(t, positive.IsNegative())

	// Abs
	assert.Equal(t, int64(10000), negative.Abs().Amount)
	assert.Equal(t, int64(10000), positive.Abs().Amount)

	// Negate
	assert.Equal(t, int64(-10000), positive.Negate().Amount)
	assert.Equal(t, int64(10000), negative.Negate().Amount)
}

// TestMoney_String tests string formatting for different currencies
func TestMoney_String(t *testing.T) {
	tests := []struct {
		amount   int64
		currency string
		want     string
	}{
		{5000, "XOF", "5000 XOF"},        // Zero decimals
		{5000, "USD", "50.00 USD"},       // Two decimals
		{5000, "KWD", "5.000 KWD"},       // Three decimals
		{12345, "USD", "123.45 USD"},
		{12345, "XOF", "12345 XOF"},
		{12345, "KWD", "12.345 KWD"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			money := NewMoneyFromMinorUnits(tt.amount, tt.currency)
			assert.Equal(t, tt.want, money.String())
		})
	}
}

// TestMoney_FormatAmount tests amount formatting without currency
func TestMoney_FormatAmount(t *testing.T) {
	tests := []struct {
		amount   int64
		currency string
		want     string
	}{
		{5000, "XOF", "5000"},
		{5000, "USD", "50.00"},
		{5000, "KWD", "5.000"},
	}

	for _, tt := range tests {
		t.Run(tt.currency, func(t *testing.T) {
			money := NewMoneyFromMinorUnits(tt.amount, tt.currency)
			assert.Equal(t, tt.want, money.FormatAmount())
		})
	}
}

// TestMoney_JSON tests JSON marshaling and unmarshaling
func TestMoney_JSON(t *testing.T) {
	tests := []struct {
		name     string
		input    Money
		wantJSON string
	}{
		{
			name:     "XOF amount",
			input:    NewMoneyFromMinorUnits(5000, "XOF"),
			wantJSON: `{"amount":5000,"currency":"XOF"}`,
		},
		{
			name:     "USD amount",
			input:    NewMoneyFromMinorUnits(5099, "USD"),
			wantJSON: `{"amount":5099,"currency":"USD"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal
			data, err := json.Marshal(tt.input)
			require.NoError(t, err)
			assert.JSONEq(t, tt.wantJSON, string(data))

			// Unmarshal
			var unmarshaled Money
			err = json.Unmarshal(data, &unmarshaled)
			require.NoError(t, err)
			assert.Equal(t, tt.input.Amount, unmarshaled.Amount)
			assert.Equal(t, tt.input.Currency, unmarshaled.Currency)
		})
	}
}

// TestMoney_UnmarshalJSON_EdgeCases tests edge cases in JSON unmarshaling
func TestMoney_UnmarshalJSON_EdgeCases(t *testing.T) {
	tests := []struct {
		name         string
		jsonInput    string
		wantAmount   int64
		wantCurrency string
	}{
		{
			name:         "integer amount",
			jsonInput:    `{"amount": 5000, "currency": "XOF"}`,
			wantAmount:   5000,
			wantCurrency: "XOF",
		},
		{
			name:         "float amount (whole number)",
			jsonInput:    `{"amount": 5000.0, "currency": "USD"}`,
			wantAmount:   5000,
			wantCurrency: "USD",
		},
		{
			name:         "null amount",
			jsonInput:    `{"amount": null, "currency": "XOF"}`,
			wantAmount:   0,
			wantCurrency: "XOF",
		},
		{
			name:         "empty currency defaults to XOF",
			jsonInput:    `{"amount": 1000, "currency": ""}`,
			wantAmount:   1000,
			wantCurrency: "XOF",
		},
		{
			name:         "lowercase currency normalized",
			jsonInput:    `{"amount": 1000, "currency": "usd"}`,
			wantAmount:   1000,
			wantCurrency: "USD",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var money Money
			err := json.Unmarshal([]byte(tt.jsonInput), &money)
			require.NoError(t, err)
			assert.Equal(t, tt.wantAmount, money.Amount)
			assert.Equal(t, tt.wantCurrency, money.Currency)
		})
	}
}

// TestMoney_Exponent tests the Exponent method
func TestMoney_Exponent(t *testing.T) {
	xof := NewMoneyFromMinorUnits(1000, "XOF")
	assert.Equal(t, 0, xof.Exponent())

	usd := NewMoneyFromMinorUnits(1000, "USD")
	assert.Equal(t, 2, usd.Exponent())

	kwd := NewMoneyFromMinorUnits(1000, "KWD")
	assert.Equal(t, 3, kwd.Exponent())
}

// TestMoney_RoundTrip tests that values survive JSON round-trip correctly
func TestMoney_RoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		currency string
	}{
		{"XOF round trip", 5000, "XOF"},
		{"USD round trip", 50.99, "USD"},
		{"KWD round trip", 5.123, "KWD"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create money from major units
			original, err := NewMoney(tt.amount, tt.currency)
			require.NoError(t, err)

			// Marshal to JSON
			data, err := json.Marshal(original)
			require.NoError(t, err)

			// Unmarshal back
			var restored Money
			err = json.Unmarshal(data, &restored)
			require.NoError(t, err)

			// Verify the value is preserved
			assert.Equal(t, original.Amount, restored.Amount)
			assert.Equal(t, original.Currency, restored.Currency)
			assert.Equal(t, original.Float64(), restored.Float64())
		})
	}
}