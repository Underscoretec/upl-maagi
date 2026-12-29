package modules

import (
	"context"
	"fmt"
	"strings"

	"maagi/cmd/api/bootstrap"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	taxServices "maagi/internal/modules/tax/application/services"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// withholding_request_wiring.go — the renter withholding proof service (property tax redesign §6.2) with
// its credits and its official request: the lease's renter contact, the agency's name, the agency's
// withholding_proof_request templates (documents module, Handlebars) and the email / WhatsApp / SMS
// senders. Shared by the API and the daily River check.

type withholdingRequestContacts struct{ reader *financialRepos.LeaseRenterContactReader }

func (c withholdingRequestContacts) RenterContact(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*taxServices.WithholdingRequestContact, error) {
	r, err := c.reader.LeaseRenterContact(ctx, tenantID, leaseID)
	if err != nil || r == nil {
		return nil, err
	}
	lang := "fr"
	if strings.HasPrefix(strings.ToLower(r.Language), "en") {
		lang = "en"
	}
	return &taxServices.WithholdingRequestContact{
		AddressedAs: r.AddressedAs(lang, sharedDomain.PartyTitlesShown(ctx, tenantID)),
		Email:       strings.TrimSpace(r.Email), Phone: strings.TrimSpace(r.Phone), Language: lang,
	}, nil
}

type withholdingRequestAgency struct{ tenants *TenantLanguageAdapter }

func (a withholdingRequestAgency) AgencyName(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	name, err := a.tenants.GetTenantName(ctx, tenantID)
	return strings.TrimSpace(name), err
}

// withholdingRequestRenderer renders the agency's withholding_proof_request template of a variant: the
// agency's own copy when it has one, else the platform's.
type withholdingRequestRenderer struct {
	templates documentsDomain.TemplateRepository
	versions  documentsDomain.TemplateVersionRepository
	engine    *rendering.HandlebarsEngine
}

func (r withholdingRequestRenderer) RenderWithholdingRequest(ctx context.Context, tenantID sharedDomain.ID, variant, lang string, data map[string]interface{}) (string, error) {
	tpl, err := r.templates.GetByVariant(ctx, tenantID, documentsDomain.TypeWithholdingProofRequest, variant)
	if err != nil {
		return "", err
	}
	if tpl == nil {
		return "", fmt.Errorf("no withholding proof request template for %s", variant)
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

type withholdingRequestEmail struct{ email notificationInterfaces.EmailService }

func (withholdingRequestEmail) Channel() string { return "email" }

func (c withholdingRequestEmail) SendWithholdingRequest(ctx context.Context, _ sharedDomain.ID, to taxServices.WithholdingRequestContact, subject, body string) error {
	_, err := c.email.SendEmail(ctx, notificationInterfaces.EmailRequest{To: to.Email, Subject: subject, Body: body, IsHTML: true})
	return err
}

type withholdingRequestPhone struct {
	channel  string // sms | whatsapp
	sms      notificationInterfaces.SMSService
	whatsApp notificationInterfaces.WhatsAppService
	country  func(ctx context.Context, tenantID sharedDomain.ID) string
}

func (c withholdingRequestPhone) Channel() string { return c.channel }

func (c withholdingRequestPhone) SendWithholdingRequest(ctx context.Context, tenantID sharedDomain.ID, to taxServices.WithholdingRequestContact, _, body string) error {
	phone := internationalPhone(to.Phone, c.country(ctx, tenantID))
	if phone == "" {
		return fmt.Errorf("no phone number")
	}
	if c.channel == "whatsapp" {
		_, err := c.whatsApp.Send(ctx, notificationInterfaces.WhatsAppMessage{To: phone, Text: body, Template: "withholding_proof_request"})
		return err
	}
	_, err := c.sms.SendSMS(ctx, notificationInterfaces.SMSRequest{To: phone, Message: body})
	return err
}

// buildWithholdingProofService wires the proof service with credits and, when templates and at least one
// sender are available, the official request.
func buildWithholdingProofService(app *bootstrap.Application) *taxServices.WithholdingProofService {
	svc := taxServices.NewWithholdingProofService(
		taxRepositories.NewSqlcWithholdingProofRepository(app.PilotPgxPool),
		taxRepositories.NewSqlcRentWithholdingReader(app.PilotPgxPool),
		tenantCountryResolver(app),
	).WithCredits(taxRepositories.NewSqlcTaxCreditRepository(app.PilotPgxPool)).
		// Proofs listed in Part 3 of a recorded DGI statement are flagged (P0.5d2). The reader decrypts nothing, so
		// the statement repository needs no encryptor here.
		WithAppliedWithholdings(taxRepositories.NewSqlcDgiStatementRepository(app.PilotPgxPool, nil))
	// A verified withholding credit takes over the opening payment a DGI account statement wrote for the same tax.
	dossiers := taxRepositories.NewSqlcDossierRepository(app.PilotPgxPool)
	svc = svc.WithOpeningPaymentReplacer(taxServices.NewTaxPaymentRecordService(dossiers, taxRepositories.NewSqlcTaxPaymentRecordRepository(app.PilotPgxPool),
		taxRepositories.NewSqlcTaxPaymentAllocationRepository(app.PilotPgxPool), database.NewPgxTxManager(app.PilotPgxPool), nil))

	tenantRepo, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
	templates, tok := app.RepositoryRegistry.Get("documents.template").(documentsDomain.TemplateRepository)
	versions, vok := app.RepositoryRegistry.Get("documents.version").(documentsDomain.TemplateVersionRepository)
	if !ok || !tok || !vok {
		app.Logger.Warn("renter withholding requests disabled: tenant or document template repositories unavailable")
		return svc
	}
	country := func(ctx context.Context, tenantID sharedDomain.ID) string {
		c, _ := tenantRepo.GetCountry(ctx, tenantID)
		return c
	}
	var channels []taxServices.WithholdingRequestChannel
	if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
		channels = append(channels, withholdingRequestEmail{email: emailSvc})
	}
	if waSvc, ok := bootstrap.GetTyped[notificationInterfaces.WhatsAppService](app.ServiceRegistry, "notification.whatsAppService"); ok {
		channels = append(channels, withholdingRequestPhone{channel: "whatsapp", whatsApp: waSvc, country: country})
	}
	if smsSvc, ok := bootstrap.GetTyped[notificationInterfaces.SMSService](app.ServiceRegistry, "notification.smsService"); ok {
		channels = append(channels, withholdingRequestPhone{channel: "sms", sms: smsSvc, country: country})
	}
	if len(channels) == 0 {
		app.Logger.Warn("renter withholding requests disabled: no email, WhatsApp or SMS sender configured")
		return svc
	}
	return svc.WithRequests(
		withholdingRequestContacts{reader: financialRepos.NewLeaseRenterContactReader(app.PilotPgxPool)},
		withholdingRequestAgency{tenants: NewTenantLanguageAdapter(tenantRepo)},
		withholdingRequestRenderer{templates: templates, versions: versions, engine: rendering.NewHandlebarsEngine(app.Logger)},
		channels...,
	)
}
