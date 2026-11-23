package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"maagi/internal/shared/domain"
)

// DecimalInt64 is a custom type that handles scanning DECIMAL database columns into int64
// It converts decimal values (like "500000.00") to cents (int64: 50000000)
type DecimalInt64 int64

// Scan implements the sql.Scanner interface for DecimalInt64
func (d *DecimalInt64) Scan(value interface{}) error {
	if value == nil {
		*d = 0
		return nil
	}

	switch v := value.(type) {
	case int64:
		*d = DecimalInt64(v * 100) // Convert to cents
		return nil
	case float64:
		*d = DecimalInt64(v * 100) // Convert to cents
		return nil
	case []byte:
		// Parse the decimal string (e.g., "500000.00")
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return fmt.Errorf("cannot parse decimal value %q: %w", string(v), err)
		}
		*d = DecimalInt64(f * 100) // Convert to cents
		return nil
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return fmt.Errorf("cannot parse decimal value %q: %w", v, err)
		}
		*d = DecimalInt64(f * 100) // Convert to cents
		return nil
	default:
		return fmt.Errorf("cannot scan %T into DecimalInt64", value)
	}
}

// Value implements the driver.Valuer interface for DecimalInt64
func (d DecimalInt64) Value() (driver.Value, error) {
	// Convert cents back to decimal for storage
	return float64(d) / 100.0, nil
}

// Int64 returns the value as int64 (in cents)
func (d DecimalInt64) Int64() int64 {
	return int64(d)
}

// Int64Ptr returns a pointer to the int64 value (in cents)
func (d DecimalInt64) Int64Ptr() *int64 {
	v := int64(d)
	return &v
}

// StatusChange represents a status change in the renter's history
type StatusChange struct {
	FromStatus RenterStatus `json:"from_status"`
	ToStatus   RenterStatus `json:"to_status"`
	Reason     string       `json:"reason"`
	ChangedAt  time.Time    `json:"changed_at"`
	ChangedBy  domain.ID    `json:"changed_by"`
	Notes      *string      `json:"notes,omitempty"`
}

// StatusHistoryList is a custom type for []StatusChange that implements database scanning
type StatusHistoryList []StatusChange

// Value implements driver.Valuer interface for database storage
func (s StatusHistoryList) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	return json.Marshal(s)
}

// Scan implements sql.Scanner interface for database retrieval
func (s *StatusHistoryList) Scan(value interface{}) error {
	if value == nil {
		*s = StatusHistoryList{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into StatusHistoryList", value)
	}

	if len(bytes) == 0 {
		*s = StatusHistoryList{}
		return nil
	}

	return json.Unmarshal(bytes, s)
}

// EmergencyContactInfo represents emergency contact details
type EmergencyContactInfo struct {
	Name         string `json:"name"`
	Relationship string `json:"relationship"`
	Phone        string `json:"phone"`
	Email        string `json:"email,omitempty"`
}

// EmploymentInfo represents renter employment details
type EmploymentInfo struct {
	EmployerName    string    `json:"employer_name"`
	JobTitle        string    `json:"job_title"`
	EmploymentType  string    `json:"employment_type"` // full_time, part_time, contract, self_employed
	StartDate       time.Time `json:"start_date"`
	EmployerContact string    `json:"employer_contact"`
	EmployerAddress string    `json:"employer_address"`
	YearsEmployed   int       `json:"years_employed"`
	IsCurrentJob    bool      `json:"is_current_job"`
}

// BankInfo represents renter banking information
type BankInfo struct {
	BankName      string `json:"bank_name"`
	AccountType   string `json:"account_type"` // checking, savings
	AccountExists bool   `json:"account_exists"`
	// Note: We don't store account numbers for security
}

// RentalHistoryEntry represents a previous rental experience
type RentalHistoryEntry struct {
	PropertyAddress  string    `json:"property_address"`
	LandlordName     string    `json:"landlord_name"`
	LandlordContact  string    `json:"landlord_contact"`
	StartDate        time.Time `json:"start_date"`
	EndDate          time.Time `json:"end_date"`
	MonthlyRent      int64     `json:"monthly_rent"` // Amount in minor currency units
	Currency         string    `json:"currency"`
	ReasonForLeaving string    `json:"reason_for_leaving"`
	CanContact       bool      `json:"can_contact"`
}

// Reference represents a character reference
type Reference struct {
	Name         string `json:"name"`
	Relationship string `json:"relationship"`
	Phone        string `json:"phone"`
	Email        string `json:"email,omitempty"`
	YearsKnown   int    `json:"years_known"`
}

// ReferenceSlice is a custom type for []Reference that implements GORM scanner/valuer for JSONB
type ReferenceSlice []Reference

// Scan implements the sql.Scanner interface for ReferenceSlice
func (r *ReferenceSlice) Scan(value interface{}) error {
	if value == nil {
		*r = ReferenceSlice{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into ReferenceSlice", value)
	}

	if len(bytes) == 0 {
		*r = ReferenceSlice{}
		return nil
	}

	return json.Unmarshal(bytes, r)
}

// Value implements the driver.Valuer interface for ReferenceSlice
func (r ReferenceSlice) Value() (driver.Value, error) {
	if r == nil || len(r) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(r)
}

// RenterDocuments represents uploaded renter documents (renamed from TenantDocuments)
type RenterDocuments struct {
	IdentityDocumentURL *string  `json:"identity_document_url,omitempty"`
	IncomeProofURL      *string  `json:"income_proof_url,omitempty"`
	EmploymentLetterURL *string  `json:"employment_letter_url,omitempty"`
	BankStatementURL    *string  `json:"bank_statement_url,omitempty"`
	RentalHistoryURL    *string  `json:"rental_history_url,omitempty"`
	CreditReportURL     *string  `json:"credit_report_url,omitempty"`
	AdditionalDocuments []string `json:"additional_documents,omitempty"`
}

// RentalPreferences represents renter preferences for properties
type RentalPreferences struct {
	MaxRent           int64      `json:"max_rent"`
	Currency          string     `json:"currency"`
	PreferredAreas    []string   `json:"preferred_areas"`
	PropertyTypes     []string   `json:"property_types,omitempty"`
	MinBedrooms       int        `json:"min_bedrooms"`
	MinBathrooms      int        `json:"min_bathrooms"`
	LeaseDuration     int        `json:"lease_duration,omitempty"`
	NumberOfOccupants int        `json:"number_of_occupants,omitempty"`
	PetFriendly       bool       `json:"pet_friendly"`
	PetDetails        string     `json:"pet_details,omitempty"`
	FurnishedRequired bool       `json:"furnished_required"`
	ParkingRequired   bool       `json:"parking_required"`
	PreferredMoveIn   *time.Time `json:"preferred_move_in,omitempty"`
}

// Database interface implementations
func (eci *EmergencyContactInfo) Scan(value interface{}) error {
	return scanJSONValue(value, eci)
}

func (eci EmergencyContactInfo) Value() (driver.Value, error) {
	return json.Marshal(eci)
}

func (ei *EmploymentInfo) Scan(value interface{}) error {
	return scanJSONValue(value, ei)
}

func (ei EmploymentInfo) Value() (driver.Value, error) {
	return json.Marshal(ei)
}

func (bi *BankInfo) Scan(value interface{}) error {
	return scanJSONValue(value, bi)
}

func (bi BankInfo) Value() (driver.Value, error) {
	return json.Marshal(bi)
}

func (rd *RenterDocuments) Scan(value interface{}) error {
	return scanJSONValue(value, rd)
}

func (rd RenterDocuments) Value() (driver.Value, error) {
	return json.Marshal(rd)
}

func (rp *RentalPreferences) Scan(value interface{}) error {
	return scanJSONValue(value, rp)
}

func (rp RentalPreferences) Value() (driver.Value, error) {
	return json.Marshal(rp)
}

func (sc *StatusChange) Scan(value interface{}) error {
	return scanJSONValue(value, sc)
}

func (sc StatusChange) Value() (driver.Value, error) {
	return json.Marshal(sc)
}
