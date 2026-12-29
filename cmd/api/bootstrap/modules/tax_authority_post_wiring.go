package modules

import (
	"context"
	"strings"

	financialServices "maagi/internal/modules/financial/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_authority_post_wiring.go — property tax redesign P0.4a: the financial module's TaxAuthorityPostResolver
// over the tax module's country pack data (tax.authority.accounting_posts). A Payment Center payment to the tax
// authority names one accounting post; the payee id is derived from it.

type taxAuthorityPostAdapter struct {
	country  func(ctx context.Context, tenantID sharedDomain.ID) string
	language func(ctx context.Context, tenantID sharedDomain.ID) string // nil: English names
}

var _ financialServices.TaxAuthorityPostResolver = taxAuthorityPostAdapter{}

func (a taxAuthorityPostAdapter) AccountingPost(ctx context.Context, tenantID sharedDomain.ID, code string) (financialServices.TaxAuthorityPost, bool, error) {
	country := ""
	if a.country != nil {
		country = a.country(ctx, tenantID)
	}
	if country == "" {
		return financialServices.TaxAuthorityPost{}, false, nil
	}
	authority, ok := taxDomain.GetCountryTaxAuthority(country)
	if !ok {
		return financialServices.TaxAuthorityPost{}, false, nil
	}
	lang := "en"
	if a.language != nil {
		if l := a.language(ctx, tenantID); l != "" {
			lang = l
		}
	}
	short := authority.ShortName[lang]
	if short == "" {
		short = authority.ShortName["en"]
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	for _, p := range authority.AccountingPosts {
		if strings.EqualFold(p.Code, code) {
			return financialServices.TaxAuthorityPost{Code: p.Code, Name: p.Name, AuthorityName: short}, true, nil
		}
	}
	return financialServices.TaxAuthorityPost{}, false, nil
}
