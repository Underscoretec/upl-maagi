package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ID represents a domain entity identifier
type ID struct {
	value uuid.UUID
}

func NewID() ID {
	return ID{value: uuid.New()}
}

// IDFromName returns a stable ID derived from a name (UUID v5 in the URL
// namespace): the same name always gives the same ID. Used to key records that
// come from an external source, such as an imported legacy line.
func IDFromName(name string) ID {
	return ID{value: uuid.NewSHA1(uuid.NameSpaceURL, []byte(name))}
}

func ParseID(s string) (ID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ID{}, fmt.Errorf("invalid ID format: %w", err)
	}
	return ID{value: id}, nil
}

func MustParseID(s string) ID {
	id, err := ParseID(s)
	if err != nil {
		panic(fmt.Sprintf("failed to parse ID: %v", err))
	}
	return id
}

func IDFromUUID(u uuid.UUID) ID {
	return ID{value: u}
}

func (id ID) String() string {
	return id.value.String()
}

func (id ID) UUID() uuid.UUID {
	return id.value
}

func (id ID) IsEmpty() bool {
	return id.value == uuid.Nil
}

func (id ID) IsZero() bool {
	return id.IsEmpty()
}

// GORM integration
func (id *ID) Scan(value interface{}) error {
	if value == nil {
		id.value = uuid.Nil
		return nil
	}

	switch v := value.(type) {
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		id.value = parsed
	case []byte:
		parsed, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		id.value = parsed
	case uuid.UUID:
		id.value = v
	default:
		return fmt.Errorf("cannot scan %T into ID", value)
	}

	return nil
}

func (id ID) Value() (driver.Value, error) {
	return id.value.String(), nil
}

// GormDataType returns the data type for GORM
func (ID) GormDataType() string {
	return "uuid"
}

// JSON marshaling
func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value.String())
}

func (id *ID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := uuid.Parse(s)
	if err != nil {
		return err
	}

	id.value = parsed
	return nil
}

// Email value object
type Email struct {
	value string
}

func NewEmail(email string) (Email, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" {
		return Email{}, NewValidationError("email", "email is required")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return Email{}, NewValidationError("email", "invalid email format")
	}

	return Email{value: email}, nil
}

func (e Email) String() string {
	return e.value
}

func (e Email) IsEmpty() bool {
	return e.value == ""
}

// JSON marshaling
func (e Email) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.value)
}

func (e *Email) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as string first
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		// Handle empty string gracefully for optional email fields
		if s == "" {
			*e = Email{value: ""}
			return nil
		}
		email, err := NewEmail(s)
		if err != nil {
			return err
		}
		*e = email
		return nil
	}

	// Try to unmarshal as object with address field
	var obj struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("email must be either a string or object with address field")
	}

	// Handle empty email gracefully
	if obj.Address == "" {
		*e = Email{value: ""}
		return nil
	}
	email, err := NewEmail(obj.Address)
	if err != nil {
		return err
	}

	*e = email
	return nil
}

// GORM integration
func (e *Email) Scan(value interface{}) error {
	if value == nil {
		e.value = ""
		return nil
	}

	if s, ok := value.(string); ok {
		// Handle empty string gracefully for optional email fields
		if s == "" {
			e.value = ""
			return nil
		}
		email, err := NewEmail(s)
		if err != nil {
			return err
		}
		*e = email
		return nil
	}

	// Handle JSON bytes from JSONB field
	if bytes, ok := value.([]byte); ok {
		return e.UnmarshalJSON(bytes)
	}

	return fmt.Errorf("cannot scan %T into Email", value)
}

func (e Email) Value() (driver.Value, error) {
	return e.value, nil
}

// Phone value object
type Phone struct {
	value string
}

func NewPhone(phone string) (Phone, error) {
	phone = strings.TrimSpace(phone)

	if phone == "" {
		return Phone{}, NewValidationError("phone", "phone is required")
	}

	// Remove all non-digit characters except +
	phoneRegex := regexp.MustCompile(`[^\d+]`)
	cleaned := phoneRegex.ReplaceAllString(phone, "")

	// Validate phone number (simple validation)
	if len(cleaned) < 10 || len(cleaned) > 15 {
		return Phone{}, NewValidationError("phone", "phone number must be between 10 and 15 digits")
	}

	return Phone{value: cleaned}, nil
}

func (p Phone) String() string {
	return p.value
}

func (p Phone) IsEmpty() bool {
	return p.value == ""
}

// JSON marshaling
func (p Phone) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.value)
}

func (p *Phone) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as string first
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		// Handle empty string gracefully for optional phone fields
		if s == "" {
			*p = Phone{value: ""}
			return nil
		}
		phone, err := NewPhone(s)
		if err != nil {
			return err
		}
		*p = phone
		return nil
	}

	// Try to unmarshal as object with country_code and number fields
	var obj struct {
		CountryCode string `json:"country_code"`
		Number      string `json:"number"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("phone must be either a string or object with country_code and number fields")
	}

	phoneStr := obj.CountryCode + obj.Number
	// Handle empty phone string gracefully
	if phoneStr == "" {
		*p = Phone{value: ""}
		return nil
	}
	phone, err := NewPhone(phoneStr)
	if err != nil {
		return err
	}

	*p = phone
	return nil
}

// GORM integration
func (p *Phone) Scan(value interface{}) error {
	if value == nil {
		p.value = ""
		return nil
	}

	if s, ok := value.(string); ok {
		// Handle empty string gracefully for optional phone fields
		if s == "" {
			p.value = ""
			return nil
		}
		phone, err := NewPhone(s)
		if err != nil {
			return err
		}
		*p = phone
		return nil
	}

	// Handle JSON bytes from JSONB field
	if bytes, ok := value.([]byte); ok {
		return p.UnmarshalJSON(bytes)
	}

	return fmt.Errorf("cannot scan %T into Phone", value)
}

func (p Phone) Value() (driver.Value, error) {
	return p.value, nil
}

// Address value object
type Address struct {
	Street     string  `json:"street"`
	City       string  `json:"city"`
	District   string  `json:"district,omitempty"`
	PostalCode string  `json:"postal_code,omitempty"`
	Country    string  `json:"country"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
}

func NewAddress(street, city, country string) (Address, error) {
	street = strings.TrimSpace(street)
	city = strings.TrimSpace(city)
	country = strings.TrimSpace(country)

	if street == "" {
		return Address{}, NewValidationError("street", "street is required")
	}

	if city == "" {
		return Address{}, NewValidationError("city", "city is required")
	}

	if country == "" {
		return Address{}, NewValidationError("country", "country is required")
	}

	return Address{
		Street:  street,
		City:    city,
		Country: country,
	}, nil
}

func (a Address) String() string {
	parts := []string{a.Street, a.City}
	if a.District != "" {
		parts = append(parts, a.District)
	}
	parts = append(parts, a.Country)
	return strings.Join(parts, ", ")
}

func (a Address) IsEmpty() bool {
	return a.Street == "" && a.City == "" && a.Country == ""
}

// GORM integration for JSON column
func (a *Address) Scan(value interface{}) error {
	if value == nil {
		*a = Address{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, a)
	}

	return fmt.Errorf("cannot scan %T into Address", value)
}

func (a Address) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Money value object for handling currency amounts
// Supports ISO 4217 currencies with proper decimal handling (exponent/fraction)
type Money struct {
	Amount   int64  `json:"amount"`   // Amount in minor units (cents for USD, whole units for XOF)
	Currency string `json:"currency"` // ISO 4217 currency code
}

// currencyExponents maps ISO 4217 currency codes to their decimal places (exponent)
// Default is 2 for most currencies. XOF, JPY, etc. have 0. BHD, KWD, etc. have 3.
// Reference: https://en.wikipedia.org/wiki/ISO_4217
var currencyExponents = map[string]int{
	// Zero decimal currencies (exponent = 0)
	"XOF": 0, // West African CFA franc
	"XAF": 0, // Central African CFA franc
	"XPF": 0, // CFP franc
	"JPY": 0, // Japanese yen
	"KRW": 0, // South Korean won
	"VND": 0, // Vietnamese dong
	"CLP": 0, // Chilean peso
	"ISK": 0, // Icelandic króna
	"UGX": 0, // Ugandan shilling
	"RWF": 0, // Rwandan franc
	"DJF": 0, // Djiboutian franc
	"GNF": 0, // Guinean franc
	"KMF": 0, // Comorian franc
	"PYG": 0, // Paraguayan guaraní
	"VUV": 0, // Vanuatu vatu
	"MGA": 0, // Malagasy ariary (actually 1/5 but treated as 0)
	"MRU": 0, // Mauritanian ouguiya (actually 1/5 but treated as 0)

	// Three decimal currencies (exponent = 3)
	"BHD": 3, // Bahraini dinar
	"IQD": 3, // Iraqi dinar
	"JOD": 3, // Jordanian dinar
	"KWD": 3, // Kuwaiti dinar
	"LYD": 3, // Libyan dinar
	"OMR": 3, // Omani rial
	"TND": 3, // Tunisian dinar

	// All other currencies default to 2 decimal places (exponent = 2)
	// This includes: USD, EUR, GBP, CHF, CAD, AUD, CNY, INR, NGN, GHS, KES, ZAR, etc.
}

// GetCurrencyExponent returns the number of decimal places for a currency
// Returns 2 (standard cents) for unknown currencies
func GetCurrencyExponent(currency string) int {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if exp, ok := currencyExponents[currency]; ok {
		return exp
	}
	return 2 // Default: 2 decimal places (cents)
}

// currencyMultiplier returns the multiplier for converting major to minor units
func currencyMultiplier(currency string) float64 {
	exp := GetCurrencyExponent(currency)
	multiplier := 1.0
	for i := 0; i < exp; i++ {
		multiplier *= 10
	}
	return multiplier
}

// NewMoney creates a Money value from a major unit amount (e.g., dollars, francs)
// The amount is converted to minor units based on currency exponent
// For XOF (exponent=0): 5000.0 -> 5000 (no conversion)
// For USD (exponent=2): 50.00 -> 5000 (multiplied by 100)
// For KWD (exponent=3): 5.000 -> 5000 (multiplied by 1000)
func NewMoney(amount float64, currency string) (Money, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))

	if currency == "" {
		currency = "XOF" // Default to West African CFA franc
	}

	// Convert to minor units using currency-specific multiplier
	multiplier := currencyMultiplier(currency)
	amountMinor := int64(amount * multiplier)

	return Money{
		Amount:   amountMinor,
		Currency: currency,
	}, nil
}

// NewMoneyFromMinorUnits creates a Money value directly from minor units
// Use this when the amount is already in the smallest currency unit
func NewMoneyFromMinorUnits(amount int64, currency string) Money {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "XOF"
	}
	return Money{Amount: amount, Currency: currency}
}

// Exponent returns the ISO 4217 exponent (decimal places) for this currency
func (m Money) Exponent() int {
	return GetCurrencyExponent(m.Currency)
}

// Float64 returns the amount in major units as a float64
// For XOF: 5000 -> 5000.0 (no decimal places)
// For USD: 5000 -> 50.00 (2 decimal places)
func (m Money) Float64() float64 {
	multiplier := currencyMultiplier(m.Currency)
	if multiplier == 0 {
		return float64(m.Amount)
	}
	return float64(m.Amount) / multiplier
}

// String returns a formatted string representation
// Uses appropriate decimal places based on currency exponent
func (m Money) String() string {
	exp := m.Exponent()
	format := fmt.Sprintf("%%.%df %%s", exp)
	return fmt.Sprintf(format, m.Float64(), m.Currency)
}

// FormatAmount returns just the formatted amount without currency code
func (m Money) FormatAmount() string {
	exp := m.Exponent()
	format := fmt.Sprintf("%%.%df", exp)
	return fmt.Sprintf(format, m.Float64())
}

// IsZero returns true if the amount is zero
func (m Money) IsZero() bool {
	return m.Amount == 0
}

// IsNegative returns true if the amount is negative
func (m Money) IsNegative() bool {
	return m.Amount < 0
}

// IsPositive returns true if the amount is positive
func (m Money) IsPositive() bool {
	return m.Amount > 0
}

// Abs returns the absolute value of the money amount
func (m Money) Abs() Money {
	if m.Amount < 0 {
		return Money{Amount: -m.Amount, Currency: m.Currency}
	}
	return m
}

// Negate returns the negated value
func (m Money) Negate() Money {
	return Money{Amount: -m.Amount, Currency: m.Currency}
}

// Add adds two Money values (must be same currency)
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("cannot add different currencies: %s and %s", m.Currency, other.Currency)
	}

	return Money{
		Amount:   m.Amount + other.Amount,
		Currency: m.Currency,
	}, nil
}

// Subtract subtracts another Money value (must be same currency)
func (m Money) Subtract(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("cannot subtract different currencies: %s and %s", m.Currency, other.Currency)
	}

	return Money{
		Amount:   m.Amount - other.Amount,
		Currency: m.Currency,
	}, nil
}

// Multiply multiplies the amount by a factor
func (m Money) Multiply(factor float64) Money {
	return Money{
		Amount:   int64(float64(m.Amount) * factor),
		Currency: m.Currency,
	}
}

// Equals checks if two Money values are equal
func (m Money) Equals(other Money) bool {
	return m.Amount == other.Amount && m.Currency == other.Currency
}

// GreaterThan checks if this amount is greater than another (must be same currency)
func (m Money) GreaterThan(other Money) bool {
	if m.Currency != other.Currency {
		return false
	}
	return m.Amount > other.Amount
}

// LessThan checks if this amount is less than another (must be same currency)
func (m Money) LessThan(other Money) bool {
	if m.Currency != other.Currency {
		return false
	}
	return m.Amount < other.Amount
}

// Custom JSON unmarshaling to handle amounts from database/API
// The Amount field is ALWAYS stored in minor units - no conversion needed
func (m *Money) UnmarshalJSON(data []byte) error {
	// Try standard format first: {"amount": 5000, "currency": "XOF"}
	var raw struct {
		Amount   interface{} `json:"amount"`
		Currency string      `json:"currency"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	m.Currency = strings.ToUpper(strings.TrimSpace(raw.Currency))
	if m.Currency == "" {
		m.Currency = "XOF" // Default currency
	}

	// Handle various numeric types from JSON
	// Amount is always stored in minor units, so no conversion needed
	switch v := raw.Amount.(type) {
	case float64:
		// JSON numbers are always float64, convert to int64
		// The value is already in minor units
		m.Amount = int64(v)
	case int64:
		m.Amount = v
	case int:
		m.Amount = int64(v)
	case nil:
		m.Amount = 0
	default:
		return fmt.Errorf("unsupported amount type: %T", raw.Amount)
	}

	return nil
}

// Custom JSON marshaling to maintain int64 format
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}{
		Amount:   m.Amount,
		Currency: m.Currency,
	})
}

// GORM integration for JSONB storage
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		*m = Money{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, m)
	}

	if str, ok := value.(string); ok {
		return json.Unmarshal([]byte(str), m)
	}

	return fmt.Errorf("cannot scan %T into Money", value)
}

func (m Money) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// GormDataType tells GORM this is a scalar JSONB type, not an embeddable struct.
// Without this, GORM v2 tries to decompose Money into separate columns (Amount,
// Currency) when the field tag says "embedded", and refuses to do so because Money
// implements driver.Valuer. With GormDataType returning "jsonb", GORM treats it
// as a single JSONB column and uses Scan/Value for serialization.
func (Money) GormDataType() string {
	return "jsonb"
}

// JSONRaw is a driver-neutral jsonb value: raw JSON bytes with database
// Valuer/Scanner + json.Marshaler/Unmarshaler. It is a drop-in replacement for
// gorm.io/datatypes.JSON (byte-for-byte identical Value/Scan/Marshal/Unmarshal
// behavior) that carries no GORM dependency, so domain models stay driver-free.
type JSONRaw json.RawMessage

func (j JSONRaw) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

func (j *JSONRaw) Scan(value interface{}) error {
	if value == nil {
		*j = JSONRaw("null")
		return nil
	}
	var bytes []byte
	if s, ok := value.(fmt.Stringer); ok {
		bytes = []byte(s.String())
	} else {
		switch v := value.(type) {
		case []byte:
			if len(v) > 0 {
				bytes = make([]byte, len(v))
				copy(bytes, v)
			}
		case string:
			bytes = []byte(v)
		default:
			return fmt.Errorf("failed to unmarshal JSONB value: %v", value)
		}
	}
	*j = JSONRaw(json.RawMessage(bytes))
	return nil
}

func (j JSONRaw) MarshalJSON() ([]byte, error) {
	return json.RawMessage(j).MarshalJSON()
}

func (j *JSONRaw) UnmarshalJSON(b []byte) error {
	result := json.RawMessage{}
	err := result.UnmarshalJSON(b)
	*j = JSONRaw(result)
	return err
}

// JSONMap is a custom type for map[string]interface{} that properly serializes to PostgreSQL JSONB
type JSONMap map[string]interface{}

// Value implements driver.Valuer interface for GORM
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner interface for GORM
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return fmt.Errorf("cannot scan %T into JSONMap", value)
	}
}

// Timestamp is a custom type for time.Time that provides GORM and JSON support
type Timestamp time.Time

// NewTimestamp creates a new Timestamp with the current UTC time
func NewTimestamp() Timestamp {
	return Timestamp(time.Now().UTC())
}

// TimestampFromTime creates a Timestamp from a time.Time
func TimestampFromTime(t time.Time) Timestamp {
	return Timestamp(t.UTC())
}

// Time returns the underlying time.Time value
func (t Timestamp) Time() time.Time {
	return time.Time(t)
}

// String returns the RFC3339 string representation
func (t Timestamp) String() string {
	return time.Time(t).Format(time.RFC3339)
}

// IsZero reports whether t represents the zero time instant
func (t Timestamp) IsZero() bool {
	return time.Time(t).IsZero()
}

// Before reports whether t is before u
func (t Timestamp) Before(u Timestamp) bool {
	return time.Time(t).Before(time.Time(u))
}

// After reports whether t is after u
func (t Timestamp) After(u Timestamp) bool {
	return time.Time(t).After(time.Time(u))
}

// Equal reports whether t and u represent the same time instant
func (t Timestamp) Equal(u Timestamp) bool {
	return time.Time(t).Equal(time.Time(u))
}

// JSON marshaling
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if time.Time(t).IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(time.Time(t).Format(time.RFC3339))
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	// Handle null
	if string(data) == "null" {
		*t = Timestamp{}
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return err
	}

	*t = Timestamp(parsed.UTC())
	return nil
}

// GORM integration
func (t *Timestamp) Scan(value interface{}) error {
	if value == nil {
		*t = Timestamp{}
		return nil
	}

	if v, ok := value.(time.Time); ok {
		*t = Timestamp(v.UTC())
		return nil
	}

	return fmt.Errorf("cannot scan %T into Timestamp", value)
}

func (t Timestamp) Value() (driver.Value, error) {
	if time.Time(t).IsZero() {
		return nil, nil
	}
	return time.Time(t), nil
}

// GormDataType returns the data type for GORM
func (Timestamp) GormDataType() string {
	return "timestamp"
}
