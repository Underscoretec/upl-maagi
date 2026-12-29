package services

import (
	"context"
	"fmt"
	"strconv"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_document_notice.go — the owner's message of a request for tax documents and its reminder (property tax
// redesign P0.5b2): the documents still asked for, the agency's note, and the link to the owner portal where the owner
// sends each one or says they do not have it. Each goes once per request and channel (the owner tax notice log).

// WithDocumentRequests adds the requests for documents, so the service can send their messages.
func (s *OwnerTaxNoticeService) WithDocumentRequests(d interfaces.TaxDocumentRepository) *OwnerTaxNoticeService {
	s.documents = d
	return s
}

// NotifyDocumentRequest sends the owner the request's message (reminder: its reminder), listing the documents still
// not answered. Nothing goes when every document was answered or held meanwhile.
func (s *OwnerTaxNoticeService) NotifyDocumentRequest(ctx context.Context, tenantID, requestID sharedDomain.ID, reminder bool) error {
	if s.documents == nil {
		return fmt.Errorf("tax document request: requests are not wired")
	}
	req, err := s.documents.GetRequest(ctx, tenantID, requestID)
	if err != nil {
		return fmt.Errorf("tax document request: %w", err)
	}
	if req == nil || req.RequestedFrom != domain.RequestedFromOwner {
		return nil
	}
	facts, err := s.documents.TaxpayerDocumentFacts(ctx, tenantID, req.TaxpayerProfileID)
	if err != nil {
		return fmt.Errorf("tax document request: documents: %w", err)
	}
	if facts == nil {
		return nil
	}
	agencyName, lang, contact, err := s.audience(ctx, tenantID, req.OwnerID)
	if err != nil {
		return err
	}
	var lines []map[string]interface{}
	for _, d := range BuildTaxpayerDocuments(facts, nil, 2000, s.now()).Documents {
		if d.RequestID == nil || *d.RequestID != requestID || d.Status != domain.DocumentRequested {
			continue
		}
		lines = append(lines, map[string]interface{}{"label": documentLabel(d, lang), "returned": d.Reason})
	}
	if len(lines) == 0 {
		return nil
	}
	sent := ""
	if req.SentAt != nil {
		sent = noticeDate(*req.SentAt, lang)
	}
	kind := interfaces.OwnerTaxDocumentRequest
	if reminder {
		kind = interfaces.OwnerTaxDocumentReminder
	}
	data := map[string]interface{}{
		"agency":    map[string]interface{}{"name": agencyName},
		"authority": map[string]interface{}{"name": s.authorityName(ctx, tenantID, lang)},
		"owner":     map[string]interface{}{"addressedAs": contact.AddressedAs},
		"request":   map[string]interface{}{"note": req.Note, "sentOn": sent, "documents": lines, "count": strconv.Itoa(len(lines))},
		"links":     map[string]interface{}{"taxCenter": s.portal},
	}
	return s.deliver(ctx, tenantID, kind, req.OwnerID, requestID, lang, contact, data, nil)
}

// documentLabel names a document for the owner, in their language.
func documentLabel(d TaxDocumentResponse, lang string) string {
	fr := lang != "en"
	year := strconv.Itoa(d.FiscalYear)
	switch d.Kind {
	case domain.DocumentNotice:
		if fr {
			return "Avis d'imposition " + year + suffix(d.AssetLabel)
		}
		return "Tax notice " + year + suffix(d.AssetLabel)
	case domain.DocumentStatement:
		if fr {
			return "Fiche de compte " + year
		}
		return "Account statement " + year
	case domain.DocumentReceipt:
		paid := ""
		if d.PaidOn != nil {
			paid = noticeDate(*d.PaidOn, lang)
		}
		amount := noticeMoney(d.Amount, d.Currency)
		if fr {
			return "Quittance du paiement du " + paid + " (" + amount + ")"
		}
		return "Receipt for the payment of " + paid + " (" + amount + ")"
	}
	if fr {
		return "Attestation " + year
	}
	return "Certificate " + year
}

func suffix(s string) string {
	if s == "" {
		return ""
	}
	return " – " + s
}
