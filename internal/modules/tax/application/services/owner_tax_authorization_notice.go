package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_authorization_notice.go — the owner's message asking them to approve the tax authorization the agency
// proposed (property tax redesign P0.5b2): the document kinds it covers, its end date when it has one, and the link to
// the owner portal where they approve it. It goes once per authorization and channel (the owner tax notice log).

// WithAuthorizations adds the owners' tax authorizations, so the service can send the approval request.
func (s *OwnerTaxNoticeService) WithAuthorizations(a interfaces.TaxAuthorizationRepository) *OwnerTaxNoticeService {
	s.authorizations = a
	return s
}

// NotifyAuthorizationProposed asks the owner to approve a proposed authorization. Nothing goes once it is approved
// or revoked.
func (s *OwnerTaxNoticeService) NotifyAuthorizationProposed(ctx context.Context, tenantID, authorizationID sharedDomain.ID) error {
	if s.authorizations == nil {
		return fmt.Errorf("tax authorization request: authorizations are not wired")
	}
	a, err := s.authorizations.Get(ctx, tenantID, authorizationID)
	if err != nil {
		return fmt.Errorf("tax authorization request: %w", err)
	}
	if a == nil || a.Status != domain.AuthorizationProposed {
		return nil
	}
	agencyName, lang, contact, err := s.audience(ctx, tenantID, a.OwnerID)
	if err != nil {
		return err
	}
	kinds := make([]string, 0, len(a.Kinds))
	for _, k := range a.Kinds {
		kinds = append(kinds, kindLabel(k, lang))
	}
	validTo := ""
	if a.ValidTo != nil {
		validTo = noticeDate(*a.ValidTo, lang)
	}
	data := map[string]interface{}{
		"agency":        map[string]interface{}{"name": agencyName},
		"authority":     map[string]interface{}{"name": s.authorityName(ctx, tenantID, lang)},
		"owner":         map[string]interface{}{"addressedAs": contact.AddressedAs},
		"authorization": map[string]interface{}{"kinds": kinds, "validTo": validTo},
		"links":         map[string]interface{}{"taxCenter": s.portal},
	}
	return s.deliver(ctx, tenantID, interfaces.OwnerTaxAuthorizationRequest, a.OwnerID, a.ID, lang, contact, data, nil)
}

// kindLabel names a kind of document for the owner, in their language.
func kindLabel(kind, lang string) string {
	labels := map[string][2]string{
		domain.DocumentNotice:      {"Tax notices", "Avis d'imposition"},
		domain.DocumentStatement:   {"Account statements", "Fiches de compte"},
		domain.DocumentReceipt:     {"Payment receipts", "Quittances de paiement"},
		domain.DocumentCertificate: {"Tax certificates", "Attestations fiscales"},
	}
	l, ok := labels[kind]
	if !ok {
		return kind
	}
	if lang == "en" {
		return l[0]
	}
	return l[1]
}
