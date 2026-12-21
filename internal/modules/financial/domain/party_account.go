package domain

import (
	"context"
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Enums ───────────────────────────────────────────────────────────────────

// DestinationKind identifies the payment channel for a PartyAccount.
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
// BankCode, BranchCode and RIBKey are the Côte d'Ivoire RIB parts (code
// banque, code guichet, clé RIB); other countries use IBAN and SWIFT.
type BankAccountDetails struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	IBAN          string `json:"iban,omitempty"`
	SwiftCode     string `json:"swift_code,omitempty"`
	RoutingNumber string `json:"routing_number,omitempty"`
	BankCode      string `json:"bank_code,omitempty"`
	BranchCode    string `json:"branch_code,omitempty"`
	RIBKey        string `json:"rib_key,omitempty"`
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

// ─── Holders and purposes ─────────────────────────────────────────────────────

// HolderType says who holds an account: the agency itself (its collection
// accounts) or one of the parties it pays (the disbursement payee types).
type HolderType string

const (
	HolderTypeAgency       HolderType = "agency"
	HolderTypeOwner        HolderType = "owner"
	HolderTypeVendor       HolderType = "vendor"
	HolderTypeRenter       HolderType = "renter"
	HolderTypeTaxAuthority HolderType = "tax_authority"
	HolderTypeOther        HolderType = "other"
)

// IsValidHolderType reports whether s is a recognised HolderType.
func IsValidHolderType(s string) bool {
	switch HolderType(s) {
	case HolderTypeAgency, HolderTypeOwner, HolderTypeVendor, HolderTypeRenter,
		HolderTypeTaxAuthority, HolderTypeOther:
		return true
	}
	return false
}

// HolderTypeOf is the holder type of a disbursement payee (same values).
func HolderTypeOf(p PayeeType) HolderType { return HolderType(p) }

// AccountPurpose says which way money moves through an account.
type AccountPurpose string

const (
	// AccountPurposeCollection: renters pay the agency into it.
	AccountPurposeCollection AccountPurpose = "collection"
	// AccountPurposePayout: the agency pays the holder into it.
	AccountPurposePayout AccountPurpose = "payout"
)

// IsValidAccountPurpose reports whether s is a recognised AccountPurpose.
func IsValidAccountPurpose(s string) bool {
	return s == string(AccountPurposeCollection) || s == string(AccountPurposePayout)
}

// DefaultPurposes is what an account is for when nobody says: the agency's own
// accounts collect, everyone else's receive payouts.
func DefaultPurposes(h HolderType) []AccountPurpose {
	if h == HolderTypeAgency {
		return []AccountPurpose{AccountPurposeCollection}
	}
	return []AccountPurpose{AccountPurposePayout}
}

// SensitiveDetailKeys are the details the repository encrypts at rest
// (sensitive_details); every other detail is stored in clear.
var SensitiveDetailKeys = []string{"account_number", "iban", "swift_code", "routing_number", "rib_key"}

// ─── Aggregate ────────────────────────────────────────────────────────────────

// PartyAccount is an account money is paid into or out of: one of the
// agency's collection accounts, or the payout account of an owner, vendor,
// renter or the tax authority. The Details JSONB shape is driven by Kind and
// validated in domain code. Details holds every field in memory; the
// repository stores the SensitiveDetailKeys encrypted.
type PartyAccount struct {
	sharedDomain.AggregateRoot

	// Holder linkage
	HolderType HolderType      `json:"holder_type"`
	HolderID   sharedDomain.ID `json:"holder_id"`
	HolderName string          `json:"holder_name"`

	// Kind drives the Details schema
	Kind    DestinationKind      `json:"kind"`
	Details sharedDomain.JSONRaw `json:"details"`

	// What the account is for: collection, payout, or both.
	Purposes []AccountPurpose `json:"purposes"`
	// BankID is the bank in financial.bank_catalog, when known.
	BankID *sharedDomain.ID `json:"bank_id,omitempty"`

	// UI / operator metadata
	IsPrimary       bool   `json:"is_primary"`
	Label           string `json:"label"`
	Currency        string `json:"currency"`
	ShowOnDocuments bool   `json:"show_on_documents"`
	SortOrder       int    `json:"sort_order"`
	Notes           string `json:"notes"`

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
func (PartyAccount) TableName() string {
	return "financial.party_accounts"
}

// HasPurpose reports whether the account is used for p.
func (pd *PartyAccount) HasPurpose(p AccountPurpose) bool {
	for _, x := range pd.Purposes {
		if x == p {
			return true
		}
	}
	return false
}

// DetailString returns one string detail ("" when absent).
func (pd *PartyAccount) DetailString(key string) string {
	var m map[string]interface{}
	if len(pd.Details) == 0 || json.Unmarshal(pd.Details, &m) != nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

// ─── Generic constructor ───────────────────────────────────────────────────────

// NewPartyAccount creates a PartyAccount with validated inputs and the
// holder's default purposes. details must be a valid JSON encoding of the
// kind-specific sub-struct.
func NewPartyAccount(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	kind DestinationKind,
	details sharedDomain.JSONRaw,
	isPrimary bool,
	label string,
	currency string,
) (*PartyAccount, error) {
	if !IsValidHolderType(string(holderType)) {
		return nil, sharedDomain.NewDomainError("invalid_holder_type",
			"holder_type must be one of: agency, owner, vendor, renter, tax_authority, other")
	}
	if holderID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_holder_id", "holder_id is required")
	}
	if !IsValidDestinationKind(string(kind)) {
		return nil, sharedDomain.NewDomainError("invalid_destination_kind",
			"kind must be one of: bank_transfer, mobile_money, cash_pickup, check_to_payee, wire_swift, other")
	}
	if currency == "" {
		currency = "XOF"
	}

	pd := &PartyAccount{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		HolderType:    holderType,
		HolderID:      holderID,
		HolderName:    holderName,
		Kind:          kind,
		Details:       details,
		Purposes:      DefaultPurposes(holderType),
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

// NewBankAccountDestination creates a bank_transfer PartyAccount.
// BankName, AccountNumber, and AccountName are required.
func NewBankAccountDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d BankAccountDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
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
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindBankTransfer, details, isPrimary, label, currency,
	)
}

// NewMobileMoneyDestination creates a mobile_money PartyAccount.
// Provider, Phone, and AccountName are required.
func NewMobileMoneyDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d MobileMoneyDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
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
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindMobileMoney, details, isPrimary, label, currency,
	)
}

// NewCashPickupDestination creates a cash_pickup PartyAccount.
// PickupLocation and ContactName are required.
func NewCashPickupDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d CashPickupDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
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
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindCashPickup, details, isPrimary, label, currency,
	)
}

// NewCheckToPayeeDestination creates a check_to_payee PartyAccount.
// PayableTo and MailingAddress are required.
func NewCheckToPayeeDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d CheckToPayeeDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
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
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindCheckToPayee, details, isPrimary, label, currency,
	)
}

// NewWireSwiftDestination creates a wire_swift PartyAccount.
// SwiftCode, BankName, AccountNumber, and AccountName are required.
func NewWireSwiftDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d WireSwiftDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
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
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindWireSwift, details, isPrimary, label, currency,
	)
}

// NewOtherDestination creates an other PartyAccount.
// Description is required.
func NewOtherDestination(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	holderType HolderType,
	holderID sharedDomain.ID,
	holderName string,
	d OtherDestinationDetails,
	isPrimary bool,
	currency string,
) (*PartyAccount, error) {
	if d.Description == "" {
		return nil, sharedDomain.NewDomainError("missing_description",
			"description is required for an other destination")
	}

	details, err := marshalDetails(d)
	if err != nil {
		return nil, err
	}

	label := d.Description
	return NewPartyAccount(
		tenantID, createdBy, holderType, holderID, holderName,
		DestinationKindOther, details, isPrimary, label, currency,
	)
}

// ─── Transition methods ───────────────────────────────────────────────────────

// MarkVerified records that the destination has been independently verified.
// Double-verify is idempotent — calling it on an already-verified destination
// updates the timestamp and verifier but does not return an error.
func (pd *PartyAccount) MarkVerified(method string, at time.Time, by sharedDomain.ID) {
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
func (pd *PartyAccount) SoftDelete(by sharedDomain.ID) {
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

// ErrPartyAccountNotFound is returned when a PartyAccount cannot
// be located for the given id/tenantID pair (not found or RLS-filtered).
var ErrPartyAccountNotFound = sharedDomain.NewDomainError(
	"payment_destination_not_found",
	"payment destination not found",
)

// ErrPartyAccountNoPrimary is returned by FindPrimaryForHolder when no
// active primary account exists for the specified holder.
var ErrPartyAccountNoPrimary = sharedDomain.NewDomainError(
	"payment_destination_no_primary",
	"no active primary payment destination found for this payee",
)

// ─── Repository interface ─────────────────────────────────────────────────────

// PartyAccountRepository defines the persistence contract for PartyAccount
// aggregates. Every method runs under the tenant's row-level security, so an
// account of another agency is never found.
type PartyAccountRepository interface {
	// Create persists a new PartyAccount. The caller is responsible for
	// setting TenantID on the aggregate before calling Create.
	Create(ctx context.Context, d *PartyAccount) error

	// FindByID retrieves a PartyAccount scoped to the given tenantID.
	// Returns ErrPartyAccountNotFound when the row does not exist or is
	// in a different tenant.
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*PartyAccount, error)

	// Update persists state changes to an existing PartyAccount, scoped
	// by id AND tenant_id. Returns ErrPartyAccountNotFound when no row
	// is matched (not found or RLS-filtered).
	Update(ctx context.Context, d *PartyAccount) error

	// FindActiveByHolder returns all active (active = true) accounts of the
	// holder within the tenant, ordered by sort_order then created_at.
	FindActiveByHolder(ctx context.Context, holderType HolderType, holderID, tenantID sharedDomain.ID) ([]*PartyAccount, error)

	// FindActiveByHolders is FindActiveByHolder for several holders of one
	// type at once (vendor lists).
	FindActiveByHolders(ctx context.Context, holderType HolderType, holderIDs []sharedDomain.ID, tenantID sharedDomain.ID) ([]*PartyAccount, error)

	// FindPrimaryForHolder returns the single active primary account of the
	// holder. Returns ErrPartyAccountNoPrimary when no primary exists.
	// One default per kind: a holder can have a default bank account and a
	// default Mobile Money number.
	FindPrimaryForHolder(ctx context.Context, holderType HolderType, holderID sharedDomain.ID, kind DestinationKind, tenantID sharedDomain.ID) (*PartyAccount, error)

	// SoftDelete deactivates the account without removing the row. It calls
	// SoftDelete on the aggregate (which sets active=false and records the
	// deleted_by/deleted_at audit fields) and then persists the result. The by
	// parameter is the ID of the operator performing the deletion.
	SoftDelete(ctx context.Context, id, tenantID sharedDomain.ID, by sharedDomain.ID) error
}
