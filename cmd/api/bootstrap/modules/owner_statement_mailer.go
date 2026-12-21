package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/cmd/api/bootstrap"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerStatementMailer emails an owner statement (or preview) PDF with the
// "owner_statement" template, in the agency's primary language (French unless
// it is English), signed with the agency's name. The email service is looked
// up per send, as the notifications module may start after the owner module.
type ownerStatementMailer struct {
	app     *bootstrap.Application
	tenants *TenantLanguageAdapter // nil: French, "MAAGI"
}

func (m ownerStatementMailer) SendStatementEmail(ctx context.Context, msg ownerServices.StatementEmail) error {
	emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](m.app.ServiceRegistry, "notification.emailService")
	if !ok {
		return fmt.Errorf("email service unavailable")
	}
	sender, ok := emailSvc.(notificationInterfaces.LocalizedAttachmentEmailSender)
	if !ok {
		return fmt.Errorf("email service cannot attach files")
	}

	locale, agency := "fr", "MAAGI"
	if m.tenants != nil {
		if lang, err := m.tenants.GetPrimaryLanguage(ctx, msg.TenantID); err == nil && strings.HasPrefix(strings.ToLower(lang), "en") {
			locale = "en"
		}
		if name, err := m.tenants.GetTenantName(ctx, msg.TenantID); err == nil && strings.TrimSpace(name) != "" {
			agency = strings.TrimSpace(name)
		}
	}
	name := strings.TrimSpace(msg.OwnerName)
	if msg.Owner != nil {
		name = msg.Owner.AddressedAs(locale, sharedDomain.PartyTitlesShown(ctx, msg.TenantID))
	}
	if name == "" {
		name = map[string]string{"fr": "Madame, Monsieur", "en": "Dear owner"}[locale]
	}

	var subject string
	switch {
	case msg.Preview && locale == "fr":
		subject = "Aperçu de votre relevé de compte — " + msg.PeriodLabel
	case msg.Preview:
		subject = "Preview of your account statement — " + msg.PeriodLabel
	case locale == "fr":
		subject = "Relevé de compte " + msg.StatementNumber + " — " + msg.PeriodLabel
	default:
		subject = "Account statement " + msg.StatementNumber + " — " + msg.PeriodLabel
	}

	data := map[string]interface{}{
		"AgencyName":      agency,
		"OwnerName":       name,
		"PeriodLabel":     msg.PeriodLabel,
		"StatementNumber": msg.StatementNumber,
		"NetDue":          formatLinkAmount(msg.NetDue.Amount, msg.NetDue.Currency),
		"Preview":         msg.Preview,
		"CurrentYear":     time.Now().Year(),
	}
	_, err := sender.SendLocalizedTemplatedEmailWithAttachments(ctx, "owner_statement", locale, subject, msg.To, data,
		[]notificationInterfaces.Attachment{{Filename: msg.Filename, ContentType: "application/pdf", Content: msg.PDF}})
	return err
}

var _ ownerServices.StatementMailer = ownerStatementMailer{}

// ownerStatementReviewRulesKey is the agency setting holding the review rules.
const ownerStatementReviewRulesKey = "statements.owner.review_rules"

// reviewRulesAdapter reads the agency's owner statement review rules from its
// saved settings, over the platform defaults (a field left out keeps its
// default). The settings repository is looked up per call: the tenant module
// may register it after the owner module starts.
type reviewRulesAdapter struct {
	app *bootstrap.Application
}

func (a reviewRulesAdapter) OwnerStatementReviewRules(ctx context.Context, tenantID sharedDomain.ID) (ownerServices.ReviewRules, error) {
	rules := ownerServices.DefaultReviewRules
	settings, ok := bootstrap.GetTypedRepo[configSnapshotReader](a.app.RepositoryRegistry, "tenant.tenant")
	if !ok {
		return rules, fmt.Errorf("agency settings unavailable")
	}
	snap, err := settings.GetConfigLayerSnapshot(ctx, tenantID)
	if err != nil {
		return rules, err
	}
	v, ok := snap.Override(ownerStatementReviewRulesKey)
	if !ok || v == nil {
		return rules, nil
	}
	raw, err := json.Marshal(v) // a map, or a JSON string kept as such
	if err != nil {
		return rules, err
	}
	if s, isString := v.(string); isString {
		raw = []byte(s)
	}
	if err := json.Unmarshal(raw, &rules); err != nil {
		return ownerServices.DefaultReviewRules, fmt.Errorf("review rules: %w", err)
	}
	return rules, nil
}

var _ ownerServices.ReviewRulesReader = reviewRulesAdapter{}
