package modules

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"maagi/cmd/api/bootstrap"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	taxEvents "maagi/internal/modules/tax/infrastructure/events"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_notice_wiring.go — adapters for the owner's property tax messages (taxServices.OwnerTaxNoticeService,
// property tax redesign P0.4d, R7): the owner's contact details, the agency's name and language (shared with the payout
// notice), the agency's tax_payment_notice and tax_receipt_notice templates (documents module, Handlebars) and the
// email / SMS / WhatsApp senders. Messages are recorded in tax.owner_tax_notices.

type ownerTaxNoticeContacts struct{ owners *ownerServices.OwnerService }

func (c ownerTaxNoticeContacts) OwnerContact(ctx context.Context, tenantID, ownerID sharedDomain.ID, lang string) (taxServices.OwnerTaxNoticeContact, error) {
	o, err := c.owners.GetOwner(ctx, tenantID, ownerID)
	if err != nil {
		return taxServices.OwnerTaxNoticeContact{}, err
	}
	if o == nil {
		return taxServices.OwnerTaxNoticeContact{}, fmt.Errorf("owner not found")
	}
	return taxServices.OwnerTaxNoticeContact{
		OwnerID: ownerID, AddressedAs: o.AddressedAs(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)),
		Email: strings.TrimSpace(o.Email), Phone: strings.TrimSpace(o.Phone),
	}, nil
}

// ownerTaxNoticeRenderer renders the agency's template of a notice type and variant: the agency's own copy when it has
// one, else the platform's.
type ownerTaxNoticeRenderer struct {
	templates documentsDomain.TemplateRepository
	versions  documentsDomain.TemplateVersionRepository
	engine    *rendering.HandlebarsEngine
}

func (r ownerTaxNoticeRenderer) RenderOwnerTaxNotice(ctx context.Context, tenantID sharedDomain.ID, docType, variant, lang string, data map[string]interface{}) (string, error) {
	tpl, err := r.templates.GetByVariant(ctx, tenantID, documentsDomain.DocumentType(docType), variant)
	if err != nil {
		return "", err
	}
	if tpl == nil {
		return "", fmt.Errorf("no %s template for %s", docType, variant)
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

// ownerTaxNoticeEmail sends the email, with the receipt's file attached when the message has one.
type ownerTaxNoticeEmail struct {
	email notificationInterfaces.EmailService
}

func (ownerTaxNoticeEmail) Channel() string { return "email" }

func (c ownerTaxNoticeEmail) SendOwnerTaxNotice(ctx context.Context, _ sharedDomain.ID, to taxServices.OwnerTaxNoticeContact, msg taxServices.OwnerTaxNoticeMessage) error {
	req := notificationInterfaces.EmailRequest{To: to.Email, Subject: msg.Subject, Body: msg.Body, IsHTML: true}
	for _, a := range msg.Attachments {
		req.Attachments = append(req.Attachments, notificationInterfaces.Attachment{Filename: a.Filename, ContentType: a.ContentType, Content: a.Content})
	}
	_, err := c.email.SendEmail(ctx, req)
	return err
}

// ownerTaxNoticePhone sends the SMS or WhatsApp text. WhatsApp carries no media: the text holds the link.
type ownerTaxNoticePhone struct {
	channel  string // sms | whatsapp
	sms      notificationInterfaces.SMSService
	whatsApp notificationInterfaces.WhatsAppService
	country  func(ctx context.Context, tenantID sharedDomain.ID) string
}

func (c ownerTaxNoticePhone) Channel() string { return c.channel }

func (c ownerTaxNoticePhone) SendOwnerTaxNotice(ctx context.Context, tenantID sharedDomain.ID, to taxServices.OwnerTaxNoticeContact, msg taxServices.OwnerTaxNoticeMessage) error {
	phone := internationalPhone(to.Phone, c.country(ctx, tenantID))
	if phone == "" {
		return fmt.Errorf("no phone number")
	}
	if c.channel == "whatsapp" {
		_, err := c.whatsApp.Send(ctx, notificationInterfaces.WhatsAppMessage{To: phone, Text: msg.Body, Template: msg.Kind})
		return err
	}
	_, err := c.sms.SendSMS(ctx, notificationInterfaces.SMSRequest{To: phone, Message: msg.Body})
	return err
}

// buildOwnerTaxNoticeService wires the owner's tax messages: email, SMS and WhatsApp, each when its sender is configured.
func buildOwnerTaxNoticeService(app *bootstrap.Application, dossiers *taxServices.DossierService) (*taxServices.OwnerTaxNoticeService, error) {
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
	var channels []taxServices.OwnerTaxNoticeChannel
	if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
		channels = append(channels, ownerTaxNoticeEmail{email: emailSvc})
	}
	if smsSvc, ok := bootstrap.GetTyped[notificationInterfaces.SMSService](app.ServiceRegistry, "notification.smsService"); ok {
		channels = append(channels, ownerTaxNoticePhone{channel: "sms", sms: smsSvc, country: country})
	}
	if waSvc, ok := bootstrap.GetTyped[notificationInterfaces.WhatsAppService](app.ServiceRegistry, "notification.whatsAppService"); ok {
		channels = append(channels, ownerTaxNoticePhone{channel: "whatsapp", whatsApp: waSvc, country: country})
	}
	if len(channels) == 0 {
		return nil, fmt.Errorf("no email, SMS or WhatsApp sender configured")
	}
	portalURL := ""
	if base := strings.TrimRight(app.Config.GetFrontendURL(), "/"); base != "" {
		portalURL = base + "/owner/tax-center"
	}
	svc := taxServices.NewOwnerTaxNoticeService(
		taxRepositories.NewSqlcOwnerTaxNoticeRepository(app.PilotPgxPool),
		ownerTaxNoticeContacts{owners: owner.GetOwnerService()},
		payoutNoticeAgency{tenants: NewTenantLanguageAdapter(tenantRepo)},
		ownerTaxNoticeRenderer{templates: templates, versions: versions, engine: rendering.NewHandlebarsEngine(app.Logger)},
		taxRepositories.NewSqlcTaxReceiptRepository(app.PilotPgxPool),
		portalURL,
		app.Logger,
		channels...,
	).WithCountry(tenantCountryResolver(app)).WithReceiptFiles(taxFileAccess{app: app})
	if dossiers != nil {
		svc.WithDossiers(dossiers)
	}
	return svc, nil
}

// registerOwnerTaxNoticeHandlers builds the owner tax notice service and subscribes its two handlers to the event bus.
func (m *TaxModule) registerOwnerTaxNoticeHandlers(app *bootstrap.Application) error {
	dossiers := taxServices.NewDossierService(
		taxRepositories.NewSqlcDossierRepository(app.PilotPgxPool),
		taxRepositories.NewSqlcTaxableAssetRepository(app.PilotPgxPool),
		nil,
		nil,
	)
	notices, err := buildOwnerTaxNoticeService(app, dossiers)
	if err != nil {
		return fmt.Errorf("owner tax notices: %w", err)
	}
	if err := taxEvents.RegisterOwnerTaxNoticeHandlers(app.EventSystem.GetEventBus(), notices, notices, app.Logger, app.InboxStore); err != nil {
		return fmt.Errorf("failed to register the owner tax notice handlers: %w", err)
	}
	return nil
}

// lazyDocumentRequestNotifier sends the owner's message of a request for documents (P0.5b2) through the owner tax
// notice service, built on first use: the senders and templates are registered by other modules' startup.
type lazyDocumentRequestNotifier struct {
	app  *bootstrap.Application
	m    *TaxModule
	once sync.Once
	svc  *taxServices.OwnerTaxNoticeService
	err  error
}

var _ taxServices.DocumentRequestNotifier = (*lazyDocumentRequestNotifier)(nil)

func (n *lazyDocumentRequestNotifier) build() error {
	n.once.Do(func() {
		n.svc, n.err = buildOwnerTaxNoticeService(n.app, nil)
		if n.err == nil {
			n.svc.WithDocumentRequests(taxRepositories.NewSqlcTaxDocumentRepository(n.app.PilotPgxPool)).
				WithAuthorizations(taxRepositories.NewSqlcTaxAuthorizationRepository(n.app.PilotPgxPool))
			if n.m != nil {
				n.svc.WithReportPDFs(lazyTaxReportRenderer{m: n.m})
			}
		}
	})
	if n.err != nil {
		return fmt.Errorf("owner tax notices: %w", n.err)
	}
	return nil
}

func (n *lazyDocumentRequestNotifier) NotifyDocumentRequest(ctx context.Context, tenantID, requestID sharedDomain.ID, reminder bool) error {
	if err := n.build(); err != nil {
		return err
	}
	return n.svc.NotifyDocumentRequest(ctx, tenantID, requestID, reminder)
}

func (n *lazyDocumentRequestNotifier) NotifyTaxReport(ctx context.Context, r taxServices.OwnerTaxReportNotice) (string, error) {
	if err := n.build(); err != nil {
		return "", err
	}
	return n.svc.NotifyTaxReport(ctx, r)
}

func (n *lazyDocumentRequestNotifier) NotifyAuthorizationProposed(ctx context.Context, tenantID, authorizationID sharedDomain.ID) error {
	if err := n.build(); err != nil {
		return err
	}
	return n.svc.NotifyAuthorizationProposed(ctx, tenantID, authorizationID)
}

// documentRequestNotifier is the module's one notifier (shared by the routes and the reminders).
func (m *TaxModule) documentRequestNotifier(app *bootstrap.Application) *lazyDocumentRequestNotifier {
	if m.docNotifier == nil {
		m.docNotifier = &lazyDocumentRequestNotifier{app: app, m: m}
	}
	return m.docNotifier
}
