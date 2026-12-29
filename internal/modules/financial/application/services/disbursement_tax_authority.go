package services

import (
	"context"
	"strings"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// disbursement_tax_authority.go — the tax authority payee (property tax redesign P0.4a).
//
// The tax authority has no record of its own. Before P0.4a the payment form gave it a new random id on every
// payment, so payments to the authority could not be grouped and its bank account was never found again. The
// payee is now one accounting post of the authority (country pack tax.authority.accounting_posts), identified
// by a stable id derived from the agency and the post code (sharedDomain.TaxAuthorityPayeeID): the server sets
// it, whatever id the caller sent, so every payment to a post shares one payee.

// TaxAuthorityPost is an accounting post of the tax authority of the agency's country.
type TaxAuthorityPost struct {
	Code string
	Name string
	// AuthorityName is the authority's short name in the agency's language (DGI for Côte d'Ivoire).
	AuthorityName string
}

// TaxAuthorityPostResolver looks an accounting post up in the country pack of the agency's country. Owned by
// the financial module, implemented in bootstrap over the tax module's pack data.
type TaxAuthorityPostResolver interface {
	// AccountingPost returns the post, or ok=false when the agency's country pack has no such post.
	AccountingPost(ctx context.Context, tenantID sharedDomain.ID, code string) (post TaxAuthorityPost, ok bool, err error)
}

// Error codes of the tax authority payee.
var (
	ErrAccountingPostOnlyForTaxAuthority = sharedDomain.NewDomainError("accounting_post_only_for_tax_authority",
		"only a payment to the tax authority names an accounting post")
	ErrTaxAuthorityPostUnknown = sharedDomain.NewDomainError("tax_authority_post_unknown",
		"the accounting post is not one of the tax authority's posts in the country pack")
	ErrTaxAuthorityPostsUnavailable = sharedDomain.NewDomainError("tax_authority_posts_unavailable",
		"the tax authority's accounting posts cannot be read right now")
)

// SetTaxAuthorityPostResolver wires the accounting post lookup. Without it a post code is refused.
func (s *DisbursementService) SetTaxAuthorityPostResolver(r TaxAuthorityPostResolver) {
	s.taxAuthorityPosts = r
}

// resolveTaxAuthorityPayee fixes the payee of a payment to the tax authority: the stable id of the accounting
// post (or of the authority itself when no post is named) and the snapshot fields naming the post. For any
// other payee it only refuses a post code.
func (s *DisbursementService) resolveTaxAuthorityPayee(ctx context.Context, req *CreateDisbursementRequest, tenantID sharedDomain.ID) (map[string]interface{}, error) {
	code := strings.ToUpper(strings.TrimSpace(req.AccountingPost))
	if domain.PayeeType(req.PayeeType) != domain.PayeeTypeTaxAuthority {
		if code != "" {
			return nil, ErrAccountingPostOnlyForTaxAuthority
		}
		return nil, nil
	}
	req.PayeeID = sharedDomain.TaxAuthorityPayeeID(tenantID, code)
	if code == "" {
		return nil, nil
	}
	if s.taxAuthorityPosts == nil {
		return nil, ErrTaxAuthorityPostsUnavailable
	}
	post, ok, err := s.taxAuthorityPosts.AccountingPost(ctx, tenantID, code)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTaxAuthorityPostUnknown
	}
	name := post.Name
	if post.AuthorityName != "" {
		name = post.AuthorityName + " — " + post.Name
	}
	return map[string]interface{}{
		"accounting_post":      post.Code,
		"accounting_post_name": post.Name,
		"default_name":         name,
	}, nil
}
