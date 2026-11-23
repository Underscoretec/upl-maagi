package domain

import (
	"context"
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Enums ───────────────────────────────────────────────────────────────────

// DestinationKind identifies the payment channel for a PaymentDestination.
type DestinationKind string

const (
	DestinationKindBankTransfer DestinationKind = "bank_transfer"
	DestinationKindMobileMoney  DestinationKind = "mobile_money"
	DestinationKindCashPickup   DestinationKind = "cash_pickup"
	DestinationKindCheckToPayee DestinationKind = "check_to_payee"
	DestinationKindWireSwift    DestinationKind = "wire_swift"
	DestinationKindOther        DestinationKind = "other"
)

// IsValidDestinationKind reports whether s is a recognised DestinationKind.
func IsValidDestinationKind(s string) bool {
	switch DestinationKind(s) {
	case DestinationKindBankTransfer, DestinationKindMobileMoney,
		DestinationKindCashPickup, DestinationKindCheckToPayee,
		DestinationKindWireSwift, DestinationKindOther:
		return true
	}
	return false
}

// ─── Kind-specific detail structs ────────────────────────────────────────────

// BankAccountDetails holds the sub-fields for a bank_transfer destination.
type BankAccountDetails struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	IBAN          string `json:"iban,omitempty"`
	SwiftCode     string `json:"swift_code,omitempty"`
	RoutingNumber string `json:"routing_number,omitempty"`
}

// MobileMoneyDetails holds the sub-fields for a mobile_money destination.
type MobileMoneyDetails struct {
	Provider    string `json:"provider"`
	Phone       string `json:"phone"`
	AccountName string `json:"account_name"`
}

// CashPickupDetails holds the sub-fields for a cash_pickup destination.
type CashPickupDetails struct {
	PickupLocation string `json:"pickup_location"`
	ContactName    string `json:"contact_name"`
	ContactPhone   string `json:"contact_phone,omitempty"`
}

// CheckToPayeeDetails holds the sub-fields for a check_to_payee destination.
type CheckToPayeeDetails struct {
	PayableTo      string `json:"payable_to"`
	MailingAddress string `json:"mailing_address"`
}

// WireSwiftDetails holds the sub-fields for a wire_swift destination.
type WireSwiftDetails struct {
	SwiftCode        string `json:"swift_code"`
	BankName         string `json:"bank_name"`
	AccountNumber    string `json:"account_number"`
	AccountName      string `json:"account_name"`
	IntermediaryBank string `json:"intermediary_bank,omitempty"`
}

// OtherDestinationDetails holds the sub-fields for an other destination.
type OtherDestinationDetails struct {
	Description string `json:"description"`
}

// ─── Aggregate ────────────────────────────────────────────────────────────────

// PaymentDestination is a registered payment channel for a payee.
// The Details JSONB shape is driven by Kind and validated in domain code.
type PaymentDestination struct {
	sharedDomain.AggregateRoot

	// Payee linkage
	PayeeType PayeeType       `json:"payee_type"`
	PayeeID   sharedDomain.ID `json:"payee_id"`
	PayeeName string          `json:"payee_name"`

	// Kind drives the Details schema
	Kind    DestinationKind      `json:"kind"`
	Details sharedDomain.JSONRaw `json:"details"`

	// UI / operator metadata
	IsPrimary bool   `json:"is_primary"`
	Label     string `json:"label"`
	Currency  string `json:"currency"`

	// Lifecycle
	Active bool `json:"active"`

	// Verification
	Verified           bool             `json:"verified"`
	VerifiedAt         *time.Time       `json:"verified_at,omitempty"`
	VerifiedBy         *sharedDomain.ID `json:"verified_by,omitempty"`
	VerificationMethod string           `json:"verification_method,omitempty"`

	// Soft-delete audit
	DeletedBy *sharedDomain.ID `json:"deleted_by,omitempty"`
	DeletedAt *time.Time       `json:"deleted_at,omitempty"`
}

// TableName tells GORM which table backs this aggregate.
func (PaymentDestination) TableName() string {
	return "financial.payment_destination"
}

// ─── Generic constructor ───────────────────────────────────────────────────────

// NewPaymentDestination creates a PaymentDestination with validated inputs.
// details must be a valid JSON encoding of the kind-specific sub-struct.
func NewPaymentDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	kind DestinationKind,
	details sharedDomain.JSONRaw,
	isPrimary bool,
	label string,
	currency string,
) (*PaymentDestination, error) {
	if !IsValidPayeeType(string(payeeType)) {
		return nil, sharedDomain.NewDomainError("invalid_payee_type",
			"payee_type must be one of: owner, vendor, renter, tax_authority, other")
	}
	if payeeID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_payee_id", "payee_id is required")
	}
	if !IsValidDestinationKind(string(kind)) {
		return nil, sharedDomain.NewDomainError("invalid_destination_kind",
			"kind must be one of: bank_transfer, mobile_money, cash_pickup, check_to_payee, wire_swift, other")
	}
	if currency == "" {
		currency = "XOF"
	}

	pd := &PaymentDestination{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		PayeeType:     payeeType,
		PayeeID:       payeeID,
		PayeeName:     payeeName,
		Kind:          kind,
		Details:       details,
		IsPrimary:     isPrimary,
		Label:         label,
		Currency:      currency,
		Active:        true,
		Verified:      false,
	}

	if pd.Details == nil {
		pd.Details = sharedDomain.JSONRaw("{}")
	}

	return pd, nil
}

// ─── Kind-specific constructors ───────────────────────────────────────────────

// NewBankAccountDestination creates a bank_transfer PaymentDestination.
// BankName, AccountNumber, and AccountName are required.
func NewBankAccountDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d BankAccountDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.BankName == "" {
		return nil, sharedDomain.NewDomainError("missing_bank_name",
			"bank_name is required for a bank_transfer destination")
	}
	if d.AccountNumber == "" {
		return nil, sharedDomain.NewDomainError("missing_account_number",
			"account_number is required for a bank_transfer destination")
	}
	if d.AccountName == "" {
		return nil, sharedDomain.NewDomainError("missing_account_name",
			"account_name is required for a bank_transfer destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := d.BankName + " – " + d.AccountName
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindBankTransfer, details, isPrimary, label, currency,
	)
}

// NewMobileMoneyDestination creates a mobile_money PaymentDestination.
// Provider, Phone, and AccountName are required.
func NewMobileMoneyDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d MobileMoneyDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.Provider == "" {
		return nil, sharedDomain.NewDomainError("missing_provider",
			"provider is required for a mobile_money destination")
	}
	if d.Phone == "" {
		return nil, sharedDomain.NewDomainError("missing_phone",
			"phone is required for a mobile_money destination")
	}
	if d.AccountName == "" {
		return nil, sharedDomain.NewDomainError("missing_account_name",
			"account_name is required for a mobile_money destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := d.Provider + " – " + d.Phone
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindMobileMoney, details, isPrimary, label, currency,
	)
}

// NewCashPickupDestination creates a cash_pickup PaymentDestination.
// PickupLocation and ContactName are required.
func NewCashPickupDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d CashPickupDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.PickupLocation == "" {
		return nil, sharedDomain.NewDomainError("missing_pickup_location",
			"pickup_location is required for a cash_pickup destination")
	}
	if d.ContactName == "" {
		return nil, sharedDomain.NewDomainError("missing_contact_name",
			"contact_name is required for a cash_pickup destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := "Cash pickup – " + d.PickupLocation
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindCashPickup, details, isPrimary, label, currency,
	)
}

// NewCheckToPayeeDestination creates a check_to_payee PaymentDestination.
// PayableTo and MailingAddress are required.
func NewCheckToPayeeDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d CheckToPayeeDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.PayableTo == "" {
		return nil, sharedDomain.NewDomainError("missing_payable_to",
			"payable_to is required for a check_to_payee destination")
	}
	if d.MailingAddress == "" {
		return nil, sharedDomain.NewDomainError("missing_mailing_address",
			"mailing_address is required for a check_to_payee destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := "Check to " + d.PayableTo
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindCheckToPayee, details, isPrimary, label, currency,
	)
}

// NewWireSwiftDestination creates a wire_swift PaymentDestination.
// SwiftCode, BankName, AccountNumber, and AccountName are required.
func NewWireSwiftDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d WireSwiftDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.SwiftCode == "" {
		return nil, sharedDomain.NewDomainError("missing_swift_code",
			"swift_code is required for a wire_swift destination")
	}
	if d.BankName == "" {
		return nil, sharedDomain.NewDomainError("missing_bank_name",
			"bank_name is required for a wire_swift destination")
	}
	if d.AccountNumber == "" {
		return nil, sharedDomain.NewDomainError("missing_account_number",
			"account_number is required for a wire_swift destination")
	}
	if d.AccountName == "" {
		return nil, sharedDomain.NewDomainError("missing_account_name",
			"account_name is required for a wire_swift destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := "SWIFT " + d.SwiftCode + " – " + d.BankName
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindWireSwift, details, isPrimary, label, currency,
	)
}

// NewOtherDestination creates an other PaymentDestination.
// Description is required.
func NewOtherDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	d OtherDestinationDetails,
	isPrimary bool,
	currency string,
) (*PaymentDestination, error) {
	if d.Description == "" {
		return nil, sharedDomain.NewDomainError("missing_description",
			"description is required for an other destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := d.Description
	return NewPaymentDestination(
		tenantID, createdBy, payeeType, payeeID, payeeName,
		DestinationKindOther, details, isPrimary, label, currency,
	)
}

// ─── Transition methods ───────────────────────────────────────────────────────

// MarkVerified records that the destination has been independently verified.
// Double-verify is idempotent — calling it on an already-verified destination
// updates the timestamp and verifier but does not return an error.
func (pd *PaymentDestination) MarkVerified(method string, at time.Time, by sharedDomain.ID) {
	now := time.Now().UTC()
	pd.Verified = true
	pd.VerifiedAt = &at
	pd.VerifiedBy = &by
	pd.VerificationMethod = method
	pd.UpdatedBy = by
	pd.UpdatedAt = now
	pd.IncrementVersion()
}

// SoftDelete deactivates the destination without removing the row.
// Deactivated destinations are retained for audit and disbursement snapshots.
func (pd *PaymentDestination) SoftDelete(by sharedDomain.ID) {
	now := time.Now().UTC()
	pd.Active = false
	pd.DeletedBy = &by
	pd.DeletedAt = &now
	pd.UpdatedBy = by
	pd.UpdatedAt = now
	pd.IncrementVersion()
}

// ─── Internal helpers ─────────────────────────────────────────────────────────

// marshalDetails converts a typed details struct to sharedDomain.JSONRaw.
func marshalDetails(v interface{}) (sharedDomain.JSONRaw, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, sharedDomain.NewDomainError("details_marshal_error",
			"failed to marshal destination details: "+err.Error())
	}
	return sharedDomain.JSONRaw(b), nil
}

// ─── Repository errors ────────────────────────────────────────────────────────

// ErrPaymentDestinationNotFound is returned when a PaymentDestination cannot
// be located for the given id/tenantID pair (not found or RLS-filtered).
var ErrPaymentDestinationNotFound = sharedDomain.NewDomainError(
	"payment_destination_not_found",
	"payment destination not found",
)

// ErrPaymentDestinationNoPrimary is returned by FindPrimaryForPayee when no
// active primary destination exists for the specified payee.
var ErrPaymentDestinationNoPrimary = sharedDomain.NewDomainError(
	"payment_destination_no_primary",
	"no active primary payment destination found for this payee",
)

// ─── Repository interface ─────────────────────────────────────────────────────

// PaymentDestinationRepository defines the persistence contract for
// PaymentDestination aggregates.
type PaymentDestinationRepository interface {
	// Create persists a new PaymentDestination. The caller is responsible for
	// setting TenantID on the aggregate before calling Create.
	Create(ctx context.Context, d *PaymentDestination) error

	// FindByID retrieves a PaymentDestination scoped to the given tenantID.
	// Returns ErrPaymentDestinationNotFound when the row does not exist or is
	// in a different tenant.
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*PaymentDestination, error)

	// Update persists state changes to an existing PaymentDestination, scoped
	// by id AND tenant_id. Returns ErrPaymentDestinationNotFound when no row
	// is matched (not found or RLS-filtered).
	Update(ctx context.Context, d *PaymentDestination) error

	// FindActiveByPayee returns all active (active = true) destinations for
	// the specified payee within the tenant, ordered by created_at ASC.
	FindActiveByPayee(ctx context.Context, payeeType PayeeType, payeeID, tenantID sharedDomain.ID) ([]*PaymentDestination, error)

	// FindPrimaryForPayee returns the single active primary destination for the
	// payee. Returns ErrPaymentDestinationNoPrimary when no primary exists.
	FindPrimaryForPayee(ctx context.Context, payeeType PayeeType, payeeID, tenantID sharedDomain.ID) (*PaymentDestination, error)

	// SoftDelete deactivates the destination without removing the row. It calls
	// SoftDelete on the aggregate (which sets active=false and records the
	// deleted_by/deleted_at audit fields) and then persists the result. The by
	// parameter is the ID of the operator performing the deletion.
	SoftDelete(ctx context.Context, id, tenantID sharedDomain.ID, by sharedDomain.ID) error
}
