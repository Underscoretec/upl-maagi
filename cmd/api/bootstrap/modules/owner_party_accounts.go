package modules

import (
	"context"
	"errors"
	"fmt"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnerPartyAccounts stores owners' bank and mobile money accounts in the
// financial module's party accounts (holder_type owner): the owner module's
// BankAccountRepository port, so the owner screens and the Payment Center use
// the same records. The agency and the user come from the request context;
// row-level security keeps each agency to its own accounts.
//
// The owner module starts before the financial module, so the service is
// wired afterwards (init_modules.go); until then every call fails.
type OwnerPartyAccounts struct {
	svc       *financialServices.PartyAccountService
	ownerName func(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error)
}

var _ ownerInterfaces.BankAccountRepository = (*OwnerPartyAccounts)(nil)

// NewOwnerPartyAccounts creates the adapter; Wire gives it the service.
func NewOwnerPartyAccounts() *OwnerPartyAccounts { return &OwnerPartyAccounts{} }

// Wire connects the financial service and the owner name lookup used for the
// account holder's name.
func (a *OwnerPartyAccounts) Wire(
	svc *financialServices.PartyAccountService,
	ownerName func(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error),
) {
	a.svc = svc
	a.ownerName = ownerName
}

// scope returns the caller's agency and user, and fails when the service is
// not wired or the request carries no agency.
func (a *OwnerPartyAccounts) scope(ctx context.Context) (tenantID, userID sharedDomain.ID, err error) {
	if a.svc == nil {
		return tenantID, userID, errors.New("owner accounts: party account service not wired")
	}
	tenantID, err = sharedDomain.ParseID(database.TenantFromContext(ctx))
	if err != nil {
		return tenantID, userID, fmt.Errorf("owner accounts: no agency in the request: %w", err)
	}
	userID, err = sharedDomain.ParseID(database.UserIDFromContext(ctx))
	if err != nil {
		userID = sharedDomain.MustParseID(sharedDomain.SystemUserID)
	}
	return tenantID, userID, nil
}

// ownerAccountKinds maps the owner screens' account types to party account kinds.
var ownerAccountKinds = map[string]financialDomain.DestinationKind{
	"bank":         financialDomain.DestinationKindBankTransfer,
	"mobile_money": financialDomain.DestinationKindMobileMoney,
	"cash":         financialDomain.DestinationKindCashPickup,
	"other":        financialDomain.DestinationKindOther,
}

// partyDetails converts an owner account into a party account kind and details.
func partyDetails(acc *ownerDomain.OwnerFinancialAccount) (financialDomain.DestinationKind, map[string]interface{}) {
	kind, ok := ownerAccountKinds[acc.AccountType]
	if !ok {
		kind = financialDomain.DestinationKindBankTransfer
	}
	switch kind {
	case financialDomain.DestinationKindMobileMoney:
		return kind, map[string]interface{}{
			"provider": acc.BankName, "phone": acc.AccountNumber, "account_name": acc.AccountName,
		}
	case financialDomain.DestinationKindCashPickup:
		return kind, map[string]interface{}{
			"pickup_location": acc.BankName, "contact_name": acc.AccountName,
		}
	case financialDomain.DestinationKindOther:
		description := acc.BankName
		if description == "" {
			description = acc.AccountName
		}
		return kind, map[string]interface{}{"description": description}
	}
	details := map[string]interface{}{
		"bank_name": acc.BankName, "account_number": acc.AccountNumber, "account_name": acc.AccountName,
	}
	for k, v := range map[string]string{"iban": acc.IBAN, "swift_code": acc.SwiftCode, "routing_number": acc.RoutingNumber} {
		if v != "" {
			details[k] = v
		}
	}
	return kind, details
}

// ownerAccount converts a party account back into an owner account.
func ownerAccount(pa *financialDomain.PartyAccount) *ownerDomain.OwnerFinancialAccount {
	acc := &ownerDomain.OwnerFinancialAccount{
		ID:        pa.ID,
		OwnerID:   pa.HolderID,
		IsPrimary: pa.IsPrimary,
		IsActive:  pa.Active,
		Currency:  pa.Currency,
		Notes:     pa.Notes,
		Label:     pa.Label,
		CreatedAt: pa.CreatedAt,
		UpdatedAt: pa.UpdatedAt,
	}
	switch pa.Kind {
	case financialDomain.DestinationKindMobileMoney:
		acc.AccountType = "mobile_money"
		acc.BankName = pa.DetailString("provider")
		acc.AccountNumber = pa.DetailString("phone")
		acc.AccountName = pa.DetailString("account_name")
	case financialDomain.DestinationKindCashPickup:
		acc.AccountType = "cash"
		acc.BankName = pa.DetailString("pickup_location")
		acc.AccountName = pa.DetailString("contact_name")
	case financialDomain.DestinationKindOther:
		acc.AccountType = "other"
		acc.BankName = pa.DetailString("description")
		acc.AccountName = pa.HolderName
	default:
		acc.AccountType = "bank"
		acc.BankName = pa.DetailString("bank_name")
		acc.AccountNumber = pa.DetailString("account_number")
		acc.AccountName = pa.DetailString("account_name")
		acc.IBAN = pa.DetailString("iban")
		acc.SwiftCode = pa.DetailString("swift_code")
		acc.RoutingNumber = pa.DetailString("routing_number")
	}
	return acc
}

func (a *OwnerPartyAccounts) find(ctx context.Context, id sharedDomain.ID) (*financialDomain.PartyAccount, sharedDomain.ID, sharedDomain.ID, error) {
	tenantID, userID, err := a.scope(ctx)
	if err != nil {
		return nil, tenantID, userID, err
	}
	pa, err := a.svc.GetByID(ctx, id, tenantID)
	if errors.Is(err, financialDomain.ErrPartyAccountNotFound) {
		return nil, tenantID, userID, nil
	}
	if err != nil {
		return nil, tenantID, userID, err
	}
	if pa.HolderType != financialDomain.HolderTypeOwner {
		return nil, tenantID, userID, nil
	}
	return pa, tenantID, userID, nil
}

// FindByID returns the owner account, or nil when it does not exist in the
// agency or is not an owner's account.
func (a *OwnerPartyAccounts) FindByID(ctx context.Context, id sharedDomain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	pa, _, _, err := a.find(ctx, id)
	if err != nil || pa == nil {
		return nil, err
	}
	return ownerAccount(pa), nil
}

// FindByOwner returns the owner's active accounts.
func (a *OwnerPartyAccounts) FindByOwner(ctx context.Context, ownerID sharedDomain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	tenantID, _, err := a.scope(ctx)
	if err != nil {
		return nil, err
	}
	list, err := a.svc.ListByHolder(ctx, financialDomain.HolderTypeOwner, ownerID, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]*ownerDomain.OwnerFinancialAccount, len(list))
	for i, pa := range list {
		out[i] = ownerAccount(pa)
	}
	return out, nil
}

// FindPrimaryByOwner returns the owner's default bank account, or nil.
func (a *OwnerPartyAccounts) FindPrimaryByOwner(ctx context.Context, ownerID sharedDomain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	tenantID, _, err := a.scope(ctx)
	if err != nil {
		return nil, err
	}
	pa, err := a.svc.GetPrimary(ctx, financialDomain.HolderTypeOwner, ownerID, financialDomain.DestinationKindBankTransfer, tenantID)
	if errors.Is(err, financialDomain.ErrPartyAccountNoPrimary) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ownerAccount(pa), nil
}

// Create stores a new owner account (primary as the account says).
func (a *OwnerPartyAccounts) Create(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	return a.CreateWithPrimary(ctx, account, account.IsPrimary)
}

// CreateWithPrimary stores a new owner account; when makePrimary is true the
// owner's previous primary account stops being primary in the same
// transaction. The account gets the stored id.
func (a *OwnerPartyAccounts) CreateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error {
	tenantID, userID, err := a.scope(ctx)
	if err != nil {
		return err
	}
	holderName := ""
	if a.ownerName != nil {
		if name, nameErr := a.ownerName(ctx, tenantID, account.OwnerID); nameErr == nil {
			holderName = name
		}
	}
	kind, details := partyDetails(account)
	created, err := a.svc.Create(ctx, financialServices.CreatePartyAccountRequest{
		HolderType:      string(financialDomain.HolderTypeOwner),
		HolderID:        account.OwnerID,
		HolderName:      holderName,
		DestinationKind: string(kind),
		IsPrimary:       makePrimary,
		Currency:        account.Currency,
		Notes:           account.Notes,
		DisplayLabel:    account.Label,
		Details:         details,
	}, tenantID, userID)
	if err != nil {
		return err
	}
	account.ID = created.ID
	account.IsPrimary = created.IsPrimary
	account.CreatedAt = created.CreatedAt
	account.UpdatedAt = created.UpdatedAt
	return nil
}

// Update stores changes to an owner account.
func (a *OwnerPartyAccounts) Update(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	return a.UpdateWithPrimary(ctx, account, false)
}

// UpdateWithPrimary stores changes to an owner account and, when makePrimary
// is true, makes it the owner's primary account in the same transaction.
func (a *OwnerPartyAccounts) UpdateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error {
	pa, tenantID, userID, err := a.find(ctx, account.ID)
	if err != nil {
		return err
	}
	if pa == nil || pa.HolderID != account.OwnerID {
		return financialDomain.ErrPartyAccountNotFound
	}
	_, details := partyDetails(account)
	edits := financialServices.UpdatePartyAccountRequest{
		Details:      details,
		Notes:        &account.Notes,
		DisplayLabel: &account.Label,
		Currency:     &account.Currency,
	}
	if makePrimary {
		primary := true
		edits.IsPrimary = &primary
	}
	updated, err := a.svc.Update(ctx, account.ID, edits, tenantID, userID)
	if err != nil {
		return err
	}
	account.IsPrimary = updated.IsPrimary
	account.UpdatedAt = updated.UpdatedAt
	return nil
}

// Delete deactivates an owner account (kept for disbursement history).
func (a *OwnerPartyAccounts) Delete(ctx context.Context, id sharedDomain.ID) error {
	pa, tenantID, userID, err := a.find(ctx, id)
	if err != nil {
		return err
	}
	if pa == nil {
		return financialDomain.ErrPartyAccountNotFound
	}
	return a.svc.SoftDelete(ctx, id, tenantID, userID)
}

// SetPrimary makes one of the owner's accounts primary.
func (a *OwnerPartyAccounts) SetPrimary(ctx context.Context, ownerID, accountID sharedDomain.ID) error {
	pa, tenantID, userID, err := a.find(ctx, accountID)
	if err != nil {
		return err
	}
	if pa == nil || pa.HolderID != ownerID {
		return financialDomain.ErrPartyAccountNotFound
	}
	primary := true
	_, err = a.svc.Update(ctx, accountID, financialServices.UpdatePartyAccountRequest{IsPrimary: &primary}, tenantID, userID)
	return err
}
