package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// vendor_bank_accounts.go: a vendor's bank details are its primary payout
// bank account in financial.party_accounts (holder_type vendor). The vendor
// API keeps its bank_details field; this file maps it onto that account.

// vendorBankDetailsEmpty reports whether nothing usable was given.
func vendorBankDetailsEmpty(bd *domain.VendorBankDetails) bool {
	return bd == nil || (bd.BankName == "" && bd.AccountNumber == "" && bd.IBAN == "" &&
		bd.SwiftCode == "" && bd.RoutingCode == "" && bd.AccountHolder == "")
}

func vendorBankDetailsMap(v *domain.Vendor) map[string]interface{} {
	bd := v.BankDetails
	holder := bd.AccountHolder
	if holder == "" {
		holder = v.DisplayName
	}
	m := map[string]interface{}{"bank_name": bd.BankName, "account_number": bd.AccountNumber, "account_name": holder}
	for k, val := range map[string]string{"iban": bd.IBAN, "swift_code": bd.SwiftCode, "routing_number": bd.RoutingCode} {
		if val != "" {
			m[k] = val
		}
	}
	return m
}

// saveBankDetails writes vendor.BankDetails as the vendor's primary payout
// bank account (creating it, or updating the existing one). Nil or empty
// details leave the vendor's accounts as they are. ctx carries the vendor's
// transaction, which the account write joins.
func (r *VendorRepository) saveBankDetails(ctx context.Context, v *domain.Vendor) error {
	if vendorBankDetailsEmpty(v.BankDetails) {
		return nil
	}
	if r.accounts == nil {
		return errors.New("vendor repository: no party account repository for bank details")
	}
	raw, err := json.Marshal(vendorBankDetailsMap(v))
	if err != nil {
		return fmt.Errorf("vendor bank details: %w", err)
	}
	details := sharedDomain.JSONRaw(raw)
	label := v.BankDetails.BankName
	if label == "" {
		label = "Bank"
	}
	label += " – " + firstNonEmpty(v.BankDetails.AccountHolder, v.DisplayName)

	existing, err := r.accounts.FindPrimaryForHolder(ctx, domain.HolderTypeVendor, v.ID, domain.DestinationKindBankTransfer, v.TenantID)
	switch {
	case err == nil && existing.Kind == domain.DestinationKindBankTransfer:
		existing.Details = details
		existing.Label = label
		existing.HolderName = v.DisplayName
		existing.UpdatedBy = v.UpdatedBy
		existing.UpdatedAt = v.UpdatedAt
		return r.accounts.Update(ctx, existing)
	case err == nil:
		// The primary account is not a bank account: keep it, and add the bank
		// account as a non-primary one.
		return r.createVendorBankAccount(ctx, v, details, label, false)
	case errors.Is(err, domain.ErrPartyAccountNoPrimary):
		return r.createVendorBankAccount(ctx, v, details, label, true)
	default:
		return fmt.Errorf("vendor bank details: %w", err)
	}
}

func (r *VendorRepository) createVendorBankAccount(ctx context.Context, v *domain.Vendor, details sharedDomain.JSONRaw, label string, primary bool) error {
	createdBy := v.UpdatedBy
	if createdBy.IsEmpty() {
		createdBy = v.CreatedBy
	}
	pa, err := domain.NewPartyAccount(v.TenantID, createdBy, domain.HolderTypeVendor, v.ID, v.DisplayName,
		domain.DestinationKindBankTransfer, details, primary, label, "XOF")
	if err != nil {
		return err
	}
	return r.accounts.Create(ctx, pa)
}

// attachBankDetails fills BankDetails from each vendor's primary bank
// account (or its first active bank account when the primary is another kind).
func (r *VendorRepository) attachBankDetails(ctx context.Context, tenantID sharedDomain.ID, vendors []*domain.Vendor) error {
	if r.accounts == nil || len(vendors) == 0 {
		return nil
	}
	ids := make([]sharedDomain.ID, 0, len(vendors))
	for _, v := range vendors {
		if v != nil {
			ids = append(ids, v.ID)
		}
	}
	accounts, err := r.accounts.FindActiveByHolders(ctx, domain.HolderTypeVendor, ids, tenantID)
	if err != nil {
		return fmt.Errorf("vendor bank details: %w", err)
	}
	best := map[sharedDomain.ID]*domain.PartyAccount{}
	for _, pa := range accounts {
		if pa.Kind != domain.DestinationKindBankTransfer {
			continue
		}
		if cur, ok := best[pa.HolderID]; !ok || (pa.IsPrimary && !cur.IsPrimary) {
			best[pa.HolderID] = pa
		}
	}
	for _, v := range vendors {
		if v == nil {
			continue
		}
		if pa, ok := best[v.ID]; ok {
			v.BankDetails = &domain.VendorBankDetails{
				BankName:      pa.DetailString("bank_name"),
				AccountNumber: pa.DetailString("account_number"),
				AccountHolder: pa.DetailString("account_name"),
				SwiftCode:     pa.DetailString("swift_code"),
				IBAN:          pa.DetailString("iban"),
				RoutingCode:   pa.DetailString("routing_number"),
			}
		}
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
