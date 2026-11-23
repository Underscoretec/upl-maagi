package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// CountryTaxConfig represents tax configuration for a specific country
type CountryTaxConfig struct {
	CountryCode     string              `json:"country_code"`
	CountryName     string              `json:"country_name"`
	Currency        string              `json:"currency"`
	PaymentSchedule PaymentScheduleType `json:"payment_schedule"`
	LegalSystem     LegalSystemType     `json:"legal_system"`
	Language        string              `json:"language"`

	// Payment configuration
	PaymentDeadlines PaymentDeadlineList `json:"payment_deadlines"`
	GracePeriodDays  int                 `json:"grace_period_days"`
	PenaltyRate      float64             `json:"penalty_rate"`     // Monthly penalty rate
	MaxPenaltyRate   float64             `json:"max_penalty_rate"` // Max 50% of original

	// Declaration configuration
	DeclarationCycle    DeclarationType `json:"declaration_cycle"`
	DeclarationDeadline string          `json:"declaration_deadline"` // MM-DD format
	AmendmentPeriodDays int             `json:"amendment_period_days"`

	// Default tax rates by property type
	TaxRates                   TaxRateMap   `json:"tax_rates"`
	ExemptionThreshold         domain.Money `json:"exemption_threshold"`
	ExemptionThresholdAmount   int64
	ExemptionThresholdCurrency string

	// Metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy domain.ID `json:"created_by"`
}

// PaymentDeadline represents a payment deadline configuration
type PaymentDeadline struct {
	Quarter     int    `json:"quarter"`     // 1-4 for quarterly, 1-2 for biannual, 1 for annual
	Month       int    `json:"month"`       // 1-12
	Day         int    `json:"day"`         // 1-31
	Description string `json:"description"` // "Q1 Payment", "First Half", etc.
}

// PaymentDeadlineList is a slice of PaymentDeadline that implements json.Marshaler and json.Unmarshaler
type PaymentDeadlineList []PaymentDeadline

// MarshalJSON implements json.Marshaler
func (pdl PaymentDeadlineList) MarshalJSON() ([]byte, error) {
	return json.Marshal([]PaymentDeadline(pdl))
}

// UnmarshalJSON implements json.Unmarshaler
func (pdl *PaymentDeadlineList) UnmarshalJSON(data []byte) error {
	var deadlines []PaymentDeadline
	if err := json.Unmarshal(data, &deadlines); err != nil {
		return err
	}
	*pdl = PaymentDeadlineList(deadlines)
	return nil
}

// Scan implements the sql.Scanner interface
func (pdl *PaymentDeadlineList) Scan(value interface{}) error {
	if value == nil {
		*pdl = PaymentDeadlineList{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid value")
	}

	return pdl.UnmarshalJSON(bytes)
}

// Value implements the driver.Valuer interface
func (pdl PaymentDeadlineList) Value() (driver.Value, error) {
	return json.Marshal([]PaymentDeadline(pdl))
}

// TaxRateMap represents a mapping of property types to tax rates
type TaxRateMap map[string]float64

// MarshalJSON implements json.Marshaler
func (trm TaxRateMap) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]float64(trm))
}

// UnmarshalJSON implements json.Unmarshaler
func (trm *TaxRateMap) UnmarshalJSON(data []byte) error {
	var rates map[string]float64
	if err := json.Unmarshal(data, &rates); err != nil {
		return err
	}
	*trm = TaxRateMap(rates)
	return nil
}

// Scan implements the sql.Scanner interface
func (trm *TaxRateMap) Scan(value interface{}) error {
	if value == nil {
		*trm = TaxRateMap{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid value")
	}

	return trm.UnmarshalJSON(bytes)
}

// Value implements the driver.Valuer interface
func (trm TaxRateMap) Value() (driver.Value, error) {
	return json.Marshal(map[string]float64(trm))
}

// TableName returns the table name for GORM
func (CountryTaxConfig) TableName() string {
	return "financial.country_tax_configs"
}

// IsValidPaymentSchedule checks if the payment schedule is valid for this country
func (ctc *CountryTaxConfig) IsValidPaymentSchedule(schedule PaymentScheduleType) bool {
	// Most countries support their configured schedule and annual as fallback
	return schedule == ctc.PaymentSchedule || schedule == PaymentScheduleAnnual
}

// ValidatePenalty validates if a penalty calculation is correct
func (ctc *CountryTaxConfig) ValidatePenalty(penaltyAmount, originalAmount float64, daysLate int) bool {
	if daysLate <= ctc.GracePeriodDays {
		return penaltyAmount == 0
	}

	monthsLate := float64(daysLate-ctc.GracePeriodDays) / 30.0
	expectedPenalty := originalAmount * ctc.PenaltyRate * monthsLate
	maxPenalty := originalAmount * ctc.MaxPenaltyRate

	if expectedPenalty > maxPenalty {
		expectedPenalty = maxPenalty
	}

	// Allow 1% tolerance for rounding
	tolerance := expectedPenalty * 0.01
	return penaltyAmount >= expectedPenalty-tolerance && penaltyAmount <= expectedPenalty+tolerance
}

// SupportsDeclarationType checks if a declaration type is supported
func (ctc *CountryTaxConfig) SupportsDeclarationType(declarationType DeclarationType) bool {
	switch declarationType {
	case DeclarationTypeAnnual:
		return true // All countries support annual
	case DeclarationTypeBiannual:
		return ctc.DeclarationCycle == DeclarationTypeBiannual
	case DeclarationTypeAmendment, DeclarationTypeInitial, DeclarationTypeFinal:
		return true // These are universal
	default:
		return false
	}
}

// GetPaymentDeadlineFor returns the payment deadline for a specific quarter/period
func (ctc *CountryTaxConfig) GetPaymentDeadlineFor(quarter int) *PaymentDeadline {
	for _, deadline := range ctc.PaymentDeadlines {
		if deadline.Quarter == quarter {
			return &deadline
		}
	}
	return nil
}

// GetNextPaymentDeadline returns the next upcoming payment deadline
func (ctc *CountryTaxConfig) GetNextPaymentDeadline(currentTime time.Time, taxYear int) *time.Time {
	for _, deadline := range ctc.PaymentDeadlines {
		deadlineDate := time.Date(taxYear, time.Month(deadline.Month), deadline.Day, 23, 59, 59, 0, time.UTC)
		if deadlineDate.After(currentTime) {
			return &deadlineDate
		}
	}

	// If no deadline this year, return first deadline of next year
	if len(ctc.PaymentDeadlines) > 0 {
		firstDeadline := ctc.PaymentDeadlines[0]
		nextYearDeadline := time.Date(taxYear+1, time.Month(firstDeadline.Month), firstDeadline.Day, 23, 59, 59, 0, time.UTC)
		return &nextYearDeadline
	}

	return nil
}

// GetTaxRateForPropertyType returns the tax rate for a specific property type
func (ctc *CountryTaxConfig) GetTaxRateForPropertyType(propertyType string) float64 {
	if rate, exists := ctc.TaxRates[propertyType]; exists {
		return rate
	}
	// Return default rate if property type not found
	if rate, exists := ctc.TaxRates["default"]; exists {
		return rate
	}
	return 0.02 // 2% default fallback
}

// countryConfigs holds the country tax config. It is EMPTY at init and populated at startup from L1
// (config.country_profiles) via SetCountryTaxConfigs (CFG.2b) — L1 is the single source of record (the
// hardcoded per-country literals were retired in CFG.2c). Tests that exercise GetCountryTaxConfig /
// NewTaxAccount must seed it via SetCountryTaxConfigs.
var countryConfigs = map[string]*CountryTaxConfig{}

// SetCountryTaxConfigs replaces the in-memory country tax-config map with configs loaded from L1
// (config.country_profiles). Bootstrap calls this once at startup (before routes register, so there is
// no concurrent reader), making L1 the source of record while GetCountryTaxConfig + all domain consumers
// stay unchanged. An empty/nil map is IGNORED so a failed or empty L1 read never blanks the built-in
// fallback. _needs_review placeholder countries must be excluded by the loader (they carry no usable
// fiscal config), so GetCountryTaxConfig keeps returning nil for them — unchanged behaviour. (CFG.2b;
// the hardcoded map below is retired in CFG.2c once L1 is the sole source.)
func SetCountryTaxConfigs(m map[string]*CountryTaxConfig) {
	if len(m) == 0 {
		return
	}
	countryConfigs = m
}

// GetCountryTaxConfig returns the tax configuration for a country
func GetCountryTaxConfig(countryCode string) *CountryTaxConfig {
	if config, exists := countryConfigs[countryCode]; exists {
		return config
	}
	return nil
}

// GetLegalSystem returns the legal system for a country
func GetLegalSystem(countryCode string) LegalSystemType {
	if config := GetCountryTaxConfig(countryCode); config != nil {
		return config.LegalSystem
	}
	return LegalSystemMixed // Default fallback
}

// IsValidCurrency checks if a currency is valid for any supported country
func IsValidCurrency(currency string) bool {
	validCurrencies := map[string]bool{
		"XOF": true, // West African CFA franc (WAEMU)
		"GHS": true, // Ghanaian cedi
		"NGN": true, // Nigerian naira
		"SLE": true, // Sierra Leonean leone
		"LRD": true, // Liberian dollar
		"USD": true, // US dollar (accepted in some countries)
	}
	return validCurrencies[currency]
}

// GetSupportedCountries returns a list of all supported countries
func GetSupportedCountries() []string {
	countries := make([]string, 0, len(countryConfigs))
	for country := range countryConfigs {
		countries = append(countries, country)
	}
	return countries
}

// GetCountriesByCurrency returns countries that use a specific currency
func GetCountriesByCurrency(currency string) []string {
	var countries []string
	for code, config := range countryConfigs {
		if config.Currency == currency {
			countries = append(countries, code)
		}
	}
	return countries
}

// GetCountriesByLegalSystem returns countries that use a specific legal system
func GetCountriesByLegalSystem(legalSystem LegalSystemType) []string {
	var countries []string
	for code, config := range countryConfigs {
		if config.LegalSystem == legalSystem {
			countries = append(countries, code)
		}
	}
	return countries
}
