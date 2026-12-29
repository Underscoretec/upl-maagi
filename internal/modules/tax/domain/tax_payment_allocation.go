package domain

import (
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// tax_payment_allocation.go — property tax redesign P0.4b (docs/proposals/owner/tax/property-tax-management-
// redesign.md, "P0.4 design: paying the tax from the reserve"). A payment to the tax authority is made on the
// owners' behalf (product owner, 2026-12-22): it names the instalments it pays, one allocation per instalment,
// each drawing on the tax reserve of the instalment's owner and, from P0.4c, on an agency advance.

// TaxPaymentAllocationStatus is where an allocation stands.
type TaxPaymentAllocationStatus string

const (
	// AllocationPlanned: the payment is a draft or awaits signature; the instalment and the owner's reserve part
	// are held.
	AllocationPlanned TaxPaymentAllocationStatus = "planned"
	// AllocationSent: the payment left; the owner's reserve leg is posted and the instalment counts it as paid.
	AllocationSent TaxPaymentAllocationStatus = "sent"
	// AllocationReleased: the payment was cancelled or failed before it left; nothing is held any more.
	AllocationReleased TaxPaymentAllocationStatus = "released"
)

// TaxPaymentAdvanceAllowed says whether an allocation may carry an agency advance for a shortfall. On since P0.4c
// (PC1: allowed whatever the plan's shortfall rule): the financial module requests the owner's advance with the draft
// payment and holds the payment until it is approved.
const TaxPaymentAdvanceAllowed = true

// Error codes of tax payment allocations (the financial module words them in its own error style).
const (
	ErrCodePaymentInvalidAllocation    = "tax.payment.invalid_allocation"
	ErrCodePaymentObligationNotFound   = "tax.payment.obligation_not_found"
	ErrCodePaymentObligationNotPayable = "tax.payment.obligation_not_payable"
	ErrCodePaymentOverallocated        = "tax.payment.obligation_overallocated"
	ErrCodePaymentCurrencyMismatch     = "tax.payment.currency_mismatch"
	ErrCodePaymentMixedPosts           = "tax.payment.mixed_posts"
	ErrCodePaymentAdvanceNotAvailable  = "tax.payment.advance_not_available"
)

// TaxPaymentAllocation is one instalment paid by a payment to the tax authority.
type TaxPaymentAllocation struct {
	ID             sharedDomain.ID
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	DossierID      sharedDomain.ID
	InstallmentID  sharedDomain.ID
	OwnerID        sharedDomain.ID
	TaxableAssetID sharedDomain.ID
	PropertyID     *sharedDomain.ID
	PlanID         *sharedDomain.ID
	PlanVersionID  *sharedDomain.ID
	AccountingPost string
	// Amount = FromReserve + Advance, in minor units of Currency.
	Amount              int64
	FromReserve         int64
	Advance             int64
	Currency            string
	Status              TaxPaymentAllocationStatus
	LedgerTransactionID *sharedDomain.ID
	SentAt              *time.Time
	CreatedBy           sharedDomain.ID
	// FiscalYear and InstallmentNumber describe the instalment (statement labels).
	FiscalYear        int
	InstallmentNumber int
}

// TaxPaymentAllocationID is the id of the allocation of an instalment to a payment, derived so that saving the
// same allocation again inserts nothing.
func TaxPaymentAllocationID(tenantID, disbursementID, installmentID sharedDomain.ID) sharedDomain.ID {
	return sharedDomain.IDFromName("tax_payment_allocation:" + tenantID.String() + ":" + disbursementID.String() + ":" + installmentID.String())
}

// NormalizeAccountingPost is the form accounting post codes are compared in.
func NormalizeAccountingPost(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// PackAccountingPost maps the post a taxpayer profile names to the country pack's code: the code when the pack
// lists it, empty otherwise (the payment then goes to the authority itself). Côte d'Ivoire's pack lists no post
// yet (posts are learnt from notices), so every instalment pays the authority itself for now.
func PackAccountingPost(countryCode, raw string) string {
	raw = NormalizeAccountingPost(raw)
	if raw == "" || countryCode == "" {
		return ""
	}
	authority, ok := GetCountryTaxAuthority(countryCode)
	if !ok {
		return ""
	}
	for _, p := range authority.AccountingPosts {
		if strings.EqualFold(p.Code, raw) {
			return p.Code
		}
	}
	return ""
}

// EventTypeTaxPaymentRecorded is raised per tax file when a payment to the tax authority that pays its
// instalments is sent (bound to the tax-events stream).
const EventTypeTaxPaymentRecorded = "tax.payment.recorded"

// TaxPaymentRecordedEvent says a payment to the tax authority paid instalments of a tax file.
type TaxPaymentRecordedEvent struct {
	sharedDomain.BaseDomainEvent
}

// NewTaxPaymentRecordedEvent builds the event for the allocations of one tax file.
func NewTaxPaymentRecordedEvent(tenantID, dossierID, disbursementID sharedDomain.ID, allocations []*TaxPaymentAllocation, by sharedDomain.ID, at time.Time) TaxPaymentRecordedEvent {
	e := TaxPaymentRecordedEvent{BaseDomainEvent: sharedDomain.NewBaseDomainEvent(EventTypeTaxPaymentRecorded, dossierID, "TaxDossier", by, tenantID)}
	var amount, fromReserve int64
	currency := ""
	instalments := make([]string, 0, len(allocations))
	allocationIDs := make([]string, 0, len(allocations))
	owner := ""
	for _, a := range allocations {
		amount += a.Amount
		fromReserve += a.FromReserve
		currency = a.Currency
		owner = a.OwnerID.String()
		instalments = append(instalments, a.InstallmentID.String())
		allocationIDs = append(allocationIDs, a.ID.String())
	}
	e.Payload["tenant_id"] = tenantID.String()
	e.Payload["dossier_id"] = dossierID.String()
	e.Payload["disbursement_id"] = disbursementID.String()
	e.Payload["owner_id"] = owner
	e.Payload["installment_ids"] = instalments
	e.Payload["allocation_ids"] = allocationIDs
	e.Payload["amount"] = amount
	e.Payload["from_reserve_amount"] = fromReserve
	e.Payload["currency"] = currency
	e.Payload["paid_at"] = at.UTC().Format(time.RFC3339)
	e.Payload["source"] = "payment_center"
	return e
}
