package modules

import (
	"context"
	"fmt"
	"strings"

	"maagi/cmd/api/bootstrap"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payout_notice_wiring.go — adapters for the owner's payout notice
// (financialServices.PayoutNoticeService): the owner's contact details, the
// agency's name and language, the agency's payout_notice template (documents
// module, Handlebars) and the email / SMS / WhatsApp senders. Notices are
// recorded in financial.payout_notices.

type payoutNoticeContacts struct{ owners *ownerServices.OwnerService }

func (c payoutNoticeContacts) OwnerContact(ctx context.Context, tenantID, ownerID sharedDomain.ID, lang string) (financialServices.PayoutNoticeContact, error) {
	o, err := c.owners.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return financialServices.PayoutNoticeContact{}, err
	}
	if o == nil {
		return financialServices.PayoutNoticeContact{}, fmt.Errorf("owner not found")
	}
	return financialServices.PayoutNoticeContact{
		OwnerID: ownerID, AddressedAs: o.AddressedAs(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)), Email: strings.TrimSpace(o.Email), Phone: strings.TrimSpace(o.Phone),
	}, nil
}

type payoutNoticeAgency struct{ tenants *TenantLanguageAdapter }

func (a payoutNoticeAgency) AgencyNameAndLanguage(ctx context.Context, tenantID sharedDomain.ID) (string, string, error) {
	name, err := a.tenants.GetTenantName(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	lang := "fr"
	if l, err := a.tenants.GetPrimaryLanguage(ctx, tenantID); err == nil && strings.HasPrefix(strings.ToLower(l), "en") {
		lang = "en"
	}
	return strings.TrimSpace(name), lang, nil
}

// payoutNoticeRenderer renders the agency's payout_notice template: the agency's
// own copy of the variant when it has one, else the platform's.
type payoutNoticeRenderer struct {
	templates documentsDomain.TemplateRepository
	versions  documentsDomain.TemplateVersionRepository
	engine    *rendering.HandlebarsEngine
}

func (r payoutNoticeRenderer) RenderPayoutNotice(ctx context.Context, tenantID sharedDomain.ID, variant, lang string, data map[string]interface{}) (string, error) {
	tpl, err := r.templates.GetByVariant(ctx, tenantID, documentsDomain.TypePayoutNotice, variant)
	if err != nil {
		return "", err
	}
	if tpl == nil {
		return "", fmt.Errorf("no payout notice template for %s", variant)
	}
	content := tpl.HTMLTemplate
	var version *documentsDomain.TemplateVersion
	if tpl.CurrentVersionID != nil && !tpl.CurrentVersionID.IsEmpty() {
		version, err = r.versions.FindByID(ctx, *tpl.CurrentVersionID)
	} else {
		version, err = r.versions.GetLatestPublished(ctx, tpl.ID)
	}
	if err == nil && version != nil && version.HTMLTemplate != "" {
		content = version.HTMLTemplate
	}
	return r.engine.Render(content, &rendering.RenderContext{Data: data, Language: lang})
}

type payoutNoticeEmail struct {
	email notificationInterfaces.EmailService
}

func (payoutNoticeEmail) Channel() string { return "email" }

func (c payoutNoticeEmail) SendPayoutNotice(ctx context.Context, _ sharedDomain.ID, to financialServices.PayoutNoticeContact, subject, body string) error {
	_, err := c.email.SendEmail(ctx, notificationInterfaces.EmailRequest{To: to.Email, Subject: subject, Body: body, IsHTML: true})
	return err
}

type payoutNoticePhone struct {
	channel  string // sms | whatsapp
	sms      notificationInterfaces.SMSService
	whatsApp notificationInterfaces.WhatsAppService
	country  func(ctx context.Context, tenantID sharedDomain.ID) string
}

func (c payoutNoticePhone) Channel() string { return c.channel }

func (c payoutNoticePhone) SendPayoutNotice(ctx context.Context, tenantID sharedDomain.ID, to financialServices.PayoutNoticeContact, _, body string) error {
	phone := internationalPhone(to.Phone, c.country(ctx, tenantID))
	if phone == "" {
		return fmt.Errorf("no phone number")
	}
	if c.channel == "whatsapp" {
		_, err := c.whatsApp.Send(ctx, notificationInterfaces.WhatsAppMessage{To: phone, Text: body, Template: "payout_notice"})
		return err
	}
	_, err := c.sms.SendSMS(ctx, notificationInterfaces.SMSRequest{To: phone, Message: body})
	return err
}

// buildPayoutNoticeService wires the notice: email, SMS and WhatsApp, each when
// its sender is configured.
func buildPayoutNoticeService(app *bootstrap.Application, funding financialServices.DisbursementFundingReader) (*financialServices.PayoutNoticeService, error) {
	owner, ok := app.ModuleRegistry.GetModule("Owner").(*OwnerModule)
	if !ok || owner == nil || owner.GetOwnerService() == nil {
		return nil, fmt.Errorf("owner module unavailable")
	}
	tenantRepo, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
	if !ok {
		return nil, fmt.Errorf("tenant repository unavailable")
	}
	templates, ok := app.RepositoryRegistry.Get("documents.template").(documentsDomain.TemplateRepository)
	if !ok {
		return nil, fmt.Errorf("document templates unavailable")
	}
	versions, ok := app.RepositoryRegistry.Get("documents.version").(documentsDomain.TemplateVersionRepository)
	if !ok {
		return nil, fmt.Errorf("document template versions unavailable")
	}
	country := func(ctx context.Context, tenantID sharedDomain.ID) string {
		c, _ := tenantRepo.GetCountry(ctx, tenantID)
		return c
	}
	var channels []financialServices.PayoutNoticeChannel
	if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
		channels = append(channels, payoutNoticeEmail{email: emailSvc})
	}
	if smsSvc, ok := bootstrap.GetTyped[notificationInterfaces.SMSService](app.ServiceRegistry, "notification.smsService"); ok {
		channels = append(channels, payoutNoticePhone{channel: "sms", sms: smsSvc, country: country})
	}
	if waSvc, ok := bootstrap.GetTyped[notificationInterfaces.WhatsAppService](app.ServiceRegistry, "notification.whatsAppService"); ok {
		channels = append(channels, payoutNoticePhone{channel: "whatsapp", whatsApp: waSvc, country: country})
	}
	if len(channels) == 0 {
		return nil, fmt.Errorf("no email, SMS or WhatsApp sender configured")
	}
	svc := financialServices.NewPayoutNoticeService(
		payoutNoticeContacts{owners: owner.GetOwnerService()},
		payoutNoticeAgency{tenants: NewTenantLanguageAdapter(tenantRepo)},
		payoutNoticeRenderer{templates: templates, versions: versions, engine: rendering.NewHandlebarsEngine(app.Logger)},
		financialRepos.NewPayoutNoticeRepository(app.PilotPgxPool),
		app.Logger,
		channels...,
	)
	if funding != nil {
		svc.WithFundingReader(funding)
	}
	return svc, nil
}
