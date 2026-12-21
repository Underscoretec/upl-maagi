package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AgencyDocumentDetails is what documents print about the agency itself: its
// identity, its legal details (the country's business_registration form) and
// the accounts renters pay into.
type AgencyDocumentDetails struct {
	Name      string
	LegalName string
	Street    string
	City      string
	Phone     string
	Email     string
	Website   string

	// Legal holds the stored legal details, keyed by form field.
	Legal map[string]any
	// LegalLabels holds the printed names of select values (e.g. legal_form
	// "sarl" → "SARL"), in the document's language.
	LegalLabels map[string]string
	// CapitalCurrency is how the share capital's currency is printed (FCFA, €).
	CapitalCurrency string

	// CollectionAccounts are the agency's active collection accounts marked
	// "show on documents", in display order.
	CollectionAccounts []AgencyCollectionAccount

	// The agency's document settings (documents.print.*): when set, templates
	// get no legal line (agency.legal.line) or no payment details
	// (agency.collection), and skip those blocks.
	HideLegalLine      bool
	HidePaymentDetails bool
}

// AgencyCollectionAccount is one account renters pay into.
type AgencyCollectionAccount struct {
	Kind      string // bank_transfer, mobile_money, …
	Label     string
	IsPrimary bool
	// Details are the account's fields (bank_name, account_name,
	// account_number, bank_code, branch_code, rib_key, iban, swift_code,
	// provider, phone, …), decrypted.
	Details map[string]string
}

// AgencyDetailsProvider supplies AgencyDocumentDetails; implemented in
// bootstrap over the tenant and financial modules.
type AgencyDetailsProvider interface {
	AgencyDocumentDetails(ctx context.Context, tenantID sharedDomain.ID, language string) (*AgencyDocumentDetails, error)
}

// DisplayName is the legal name, else the agency name.
func (d *AgencyDocumentDetails) DisplayName() string {
	if d.LegalName != "" {
		return d.LegalName
	}
	return d.Name
}

// LegalString returns a stored legal value as text.
func (d *AgencyDocumentDetails) LegalString(key string) string {
	v, ok := d.Legal[key]
	if !ok || v == nil {
		return ""
	}
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// RegistrationNumber is the number that identifies the company: the Côte
// d'Ivoire Identifiant Unique when the agency has one, else its RCCM.
func (d *AgencyDocumentDetails) RegistrationNumber() string {
	if idu := d.LegalString("idu"); idu != "" {
		return idu
	}
	return d.LegalString("rccm")
}

// Licence is the real estate agent licence as printed, when the agency has
// one: "N°1800044/MCLU/CAB/CAPPI/DK du 12/11/2018". Optional: not every
// agency is licensed.
func (d *AgencyDocumentDetails) Licence(language string) string {
	number := d.LegalString("licence_number")
	if number == "" {
		return ""
	}
	date, err := time.Parse("2006-01-02", d.LegalString("licence_date"))
	if err != nil {
		return number
	}
	if language == "en" {
		return number + " of " + date.Format("02/01/2006")
	}
	return number + " du " + date.Format("02/01/2006")
}

// legalIdentifiers are the registration and tax numbers printed on the legal
// line, in order, with the abbreviation each country's documents use. Keys
// follow the country forms (business_registration).
var legalIdentifiers = []struct{ key, fr, en string }{
	{"idu", "IDU", "IDU"},
	{"rccm", "RCCM", "RCCM"},
	{"ncc", "NCC", "NCC"},
	{"dfe", "DFE", "DFE"},
	{"cnps", "CNPS", "CNPS"},
	{"siren", "SIREN", "SIREN"},
	{"rcs_city", "RCS", "RCS"},
	{"vat_number", "TVA", "VAT"},
}

// LegalLine is the letterhead line documents print in their footer: legal
// form and capital, registration and tax numbers, licence. Empty when the
// agency has recorded no legal details.
// "SARL au capital de 1 000 000 FCFA · RCCM CI-ABJ-2005-B-3439 · NCC 0532236X"
func (d *AgencyDocumentDetails) LegalLine(language string) string {
	var parts []string
	if s := d.LegalSummary(language); s != "" {
		parts = append(parts, s)
	}
	for _, id := range legalIdentifiers {
		v := d.LegalString(id.key)
		if v == "" {
			continue
		}
		label := id.fr
		if language == "en" {
			label = id.en
		}
		parts = append(parts, label+" "+v)
	}
	if l := d.Licence(language); l != "" {
		if language == "en" {
			parts = append(parts, "Licence "+l)
		} else {
			parts = append(parts, "Agrément "+l)
		}
	}
	return strings.Join(parts, " · ")
}

// LegalSummary is the legal form and share capital as printed under the
// agency's name: "SARL au capital de 1 000 000 FCFA".
func (d *AgencyDocumentDetails) LegalSummary(language string) string {
	form := d.LegalLabels["legal_form"]
	capital, hasCapital := d.Legal["share_capital"].(float64)
	switch {
	case form == "":
		return ""
	case !hasCapital || capital <= 0:
		return form
	case language == "en":
		return fmt.Sprintf("%s with a share capital of %s %s", form, groupThousands(capital, ","), d.CapitalCurrency)
	default:
		return fmt.Sprintf("%s au capital de %s %s", form, groupThousands(capital, " "), d.CapitalCurrency)
	}
}

// TemplateData is the `agency` object templates receive:
//
//	agency.name, legal_name, address, city, phone, email, website
//	agency.legal.<field>          stored legal details, plus <field>_label for
//	                              select fields, registration_number, summary,
//	                              licence and line (the footer letterhead line)
//	agency.collection.accounts[]  every account shown on documents, in order
//	agency.collection.bank        the default bank account (or the first one)
//	agency.collection.mobile_money[]
func (d *AgencyDocumentDetails) TemplateData(language string) map[string]any {
	legal := make(map[string]any, len(d.Legal)+len(d.LegalLabels)+2)
	for k, v := range d.Legal {
		legal[k] = v
	}
	for k, label := range d.LegalLabels {
		legal[k+"_label"] = label
	}
	legal["registration_number"] = d.RegistrationNumber()
	legal["summary"] = d.LegalSummary(language)
	legal["licence"] = d.Licence(language)
	legal["line"] = d.LegalLine(language)
	if d.HideLegalLine {
		legal["line"] = ""
	}

	accounts := make([]map[string]any, 0, len(d.CollectionAccounts))
	mobile := make([]map[string]any, 0)
	var bank map[string]any
	shown := d.CollectionAccounts
	if d.HidePaymentDetails {
		shown = nil
	}
	for _, a := range shown {
		m := a.templateData()
		accounts = append(accounts, m)
		switch a.Kind {
		case "bank_transfer", "wire_swift":
			if bank == nil || (a.IsPrimary && bank["is_primary"] != true) {
				bank = m
			}
		case "mobile_money":
			mobile = append(mobile, m)
		}
	}

	address := strings.TrimSpace(d.Street)
	if d.City != "" && !strings.Contains(strings.ToLower(address), strings.ToLower(d.City)) {
		address = strings.TrimSpace(strings.Trim(address+", "+d.City, ", "))
	}

	return map[string]any{
		"name":       d.DisplayName(),
		"legal_name": d.LegalName,
		"address":    address,
		"city":       d.City,
		"phone":      d.Phone,
		"email":      d.Email,
		"website":    d.Website,
		"legal":      legal,
		"collection": map[string]any{
			"accounts":     accounts,
			"bank":         bank,
			"mobile_money": mobile,
		},
	}
}

func (a AgencyCollectionAccount) templateData() map[string]any {
	m := map[string]any{"kind": a.Kind, "label": a.Label, "is_primary": a.IsPrimary}
	for k, v := range a.Details {
		m[k] = v
	}
	// The RIB as printed: bank code, branch code, account number, key.
	var rib []string
	for _, k := range []string{"bank_code", "branch_code", "account_number", "rib_key"} {
		if a.Details[k] != "" {
			rib = append(rib, a.Details[k])
		}
	}
	if len(rib) == 4 {
		m["rib"] = strings.Join(rib, " ")
	}
	return m
}

// groupThousands prints a whole amount with a thousands separator.
func groupThousands(v float64, sep string) string {
	digits := strconv.FormatFloat(v, 'f', 0, 64)
	neg := strings.HasPrefix(digits, "-")
	digits = strings.TrimPrefix(digits, "-")
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// SetAgencyDetails gives documents the agency's legal details and collection
// accounts (the `agency` template object).
func (s *DocumentGenerationService) SetAgencyDetails(provider AgencyDetailsProvider) {
	s.agencyDetails = provider
}

// agencyTemplateData returns the `agency` object for a document, or nil when
// it can't be read: the document still renders, without those details.
func (s *DocumentGenerationService) agencyTemplateData(ctx context.Context, tenantID sharedDomain.ID, language string) map[string]any {
	if s.agencyDetails == nil {
		return nil
	}
	details, err := s.agencyDetails.AgencyDocumentDetails(ctx, tenantID, language)
	if err != nil || details == nil {
		if err != nil {
			s.logger.Error("Agency details unavailable for document",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return nil
	}
	return details.TemplateData(language)
}
