package modules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	documentsDomain "maagi/internal/modules/documents/domain"
	documentsServices "maagi/internal/modules/documents/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	tenantServices "maagi/internal/modules/tenant/application/services"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// AgencyDocumentDetails gives documents what they print about the agency
// (documents' AgencyDetailsProvider port): the tenant record's identity and
// legal details, the brand settings' contact details, and the agency's
// collection accounts from the financial module.
//
// The documents module creates it at startup; the tenant and financial
// services are wired after route registration (init_modules.go). Until then
// every call fails.
type AgencyDocumentDetails struct {
	brands   documentsDomain.BrandSettingsRepository
	tenants  *tenantServices.TenantService
	schemas  agencyLegalSchemaResolver
	accounts *financialServices.PartyAccountService
	settings configSnapshotReader
}

type agencyLegalSchemaResolver interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID, schemaName string) (customizations.UISchema, error)
}

var _ documentsServices.AgencyDetailsProvider = (*AgencyDocumentDetails)(nil)

func NewAgencyDocumentDetails(brands documentsDomain.BrandSettingsRepository) *AgencyDocumentDetails {
	return &AgencyDocumentDetails{brands: brands}
}

// Wire connects the tenant and financial services, and the agency's settings
// (documents.print.*).
func (a *AgencyDocumentDetails) Wire(
	tenants *tenantServices.TenantService,
	schemas agencyLegalSchemaResolver,
	accounts *financialServices.PartyAccountService,
	settings configSnapshotReader,
) {
	a.tenants, a.schemas, a.accounts, a.settings = tenants, schemas, accounts, settings
}

// Wired reports whether every dependency is connected.
func (a *AgencyDocumentDetails) Wired() bool {
	return a.tenants != nil && a.schemas != nil && a.accounts != nil && a.settings != nil
}

const (
	printLegalLineKey      = "documents.print.legal_line"
	printPaymentDetailsKey = "documents.print.payment_details"
)

// printSetting reads one of the agency's documents.print.* switches: its
// override, else the registry default.
func (a *AgencyDocumentDetails) printSetting(ctx context.Context, tenantID sharedDomain.ID, key string) (bool, error) {
	snap, err := a.settings.GetConfigLayerSnapshot(ctx, tenantID)
	if err != nil {
		return false, fmt.Errorf("agency document details: read document settings: %w", err)
	}
	if v, ok := snap.Override(key); ok {
		if b, ok := v.(bool); ok {
			return b, nil
		}
	}
	if d, ok := customizations.Def(key); ok {
		if b, ok := d.Default.(bool); ok {
			return b, nil
		}
	}
	return true, nil
}

// capitalCurrency is how the share capital's currency is printed, by country.
var capitalCurrency = map[string]string{"CI": "FCFA", "FR": "€"}

func (a *AgencyDocumentDetails) AgencyDocumentDetails(ctx context.Context, tenantID sharedDomain.ID, language string) (*documentsServices.AgencyDocumentDetails, error) {
	if !a.Wired() {
		return nil, errors.New("agency document details: not wired")
	}
	tenant, err := a.tenants.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("agency document details: read agency: %w", err)
	}
	ci := tenant.CompanyInfo
	d := &documentsServices.AgencyDocumentDetails{
		Name:        tenant.Name,
		LegalName:   ci.LegalName,
		Street:      ci.Address.Street,
		City:        ci.Address.City,
		Phone:       ci.Phone.String(),
		Email:       ci.Email.String(),
		Website:     ci.Website,
		Legal:       ci.Legal,
		LegalLabels: map[string]string{},
	}
	if tenant.Country != nil {
		d.CapitalCurrency = capitalCurrency[*tenant.Country]
	}
	printLegal, err := a.printSetting(ctx, tenantID, printLegalLineKey)
	if err != nil {
		return nil, err
	}
	printPayment, err := a.printSetting(ctx, tenantID, printPaymentDetailsKey)
	if err != nil {
		return nil, err
	}
	d.HideLegalLine, d.HidePaymentDetails = !printLegal, !printPayment

	// Contact details: brand settings first, then the tenant record.
	if a.brands != nil {
		if b, bErr := a.brands.FindByTenantID(ctx, tenantID); bErr == nil && b != nil {
			d.Name = firstNonEmpty(b.CompanyName, d.Name)
			d.Phone = firstNonEmpty(b.CompanyPhone, d.Phone)
			d.Email = firstNonEmpty(b.CompanyEmail, d.Email)
			d.Website = firstNonEmpty(b.CompanyWebsite, d.Website)
			if d.Street == "" {
				d.Street = b.CompanyAddress
			}
		}
	}

	// Printed names of select values (the legal form), in the document's language.
	if len(ci.Legal) > 0 {
		schema, sErr := a.schemas.Resolve(ctx, tenantID, tenantServices.LegalDetailsSchema)
		if sErr != nil {
			return nil, fmt.Errorf("agency document details: read legal details form: %w", sErr)
		}
		for _, f := range schema.Fields {
			value, ok := ci.Legal[f.Key].(string)
			if !ok || f.Input != "select" {
				continue
			}
			for _, o := range f.Options {
				if o.Value == value {
					d.LegalLabels[f.Key] = firstNonEmpty(o.Translations[language], o.Translations["fr"], value)
				}
			}
		}
	}

	accounts, err := a.accounts.ListByHolder(ctx, financialDomain.HolderTypeAgency, tenantID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("agency document details: read collection accounts: %w", err)
	}
	sort.SliceStable(accounts, func(i, j int) bool {
		if accounts[i].SortOrder != accounts[j].SortOrder {
			return accounts[i].SortOrder < accounts[j].SortOrder
		}
		return accounts[i].IsPrimary && !accounts[j].IsPrimary
	})
	for _, pa := range accounts {
		if !pa.Active || !pa.ShowOnDocuments || !pa.HasPurpose(financialDomain.AccountPurposeCollection) {
			continue
		}
		d.CollectionAccounts = append(d.CollectionAccounts, documentsServices.AgencyCollectionAccount{
			Kind:      string(pa.Kind),
			Label:     pa.Label,
			IsPrimary: pa.IsPrimary,
			Details:   detailStrings(pa.Details),
		})
	}
	return d, nil
}

// detailStrings flattens an account's details to printable strings.
func detailStrings(raw sharedDomain.JSONRaw) map[string]string {
	var m map[string]any
	out := map[string]string{}
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return out
	}
	for k, v := range m {
		switch x := v.(type) {
		case string:
			out[k] = x
		case nil:
		default:
			out[k] = fmt.Sprint(x)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
