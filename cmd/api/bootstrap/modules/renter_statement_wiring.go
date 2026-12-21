package modules

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialHandlers "maagi/internal/modules/financial/presentation/handlers"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// statementEnrichmentAdapter implements
// financialHandlers.StatementEnrichmentResolver by resolving the lease/property
// and renter from the rental and property modules' repositories. Declared at
// the composition root (not inside the financial module) because resolving
// these requires importing rental/property domain, which the financial module
// must not do directly (same rationale as paymentMethodTenantOverrideAdapter
// and renterClientCodeResolver above). Nil-safe throughout: any missing
// dependency or lookup miss simply returns "" rather than erroring — this is
// agency-facing display metadata for the Statements list, not authoritative
// data.
type statementEnrichmentAdapter struct {
	leases     rentalDomain.LeaseRepository
	renters    rentalDomain.RenterProfileRepository
	properties propertyDomain.PropertyRepository
}

// ResolveLease returns the lease number and property title for a lease.
func (a statementEnrichmentAdapter) ResolveLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (leaseNumber, propertyName string) {
	if a.leases == nil {
		return "", ""
	}
	lease, err := a.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil || lease == nil {
		return "", ""
	}
	leaseNumber = lease.LeaseNumber
	if a.properties != nil && !lease.PropertyID.IsEmpty() {
		if property, err := a.properties.FindByID(ctx, lease.PropertyID); err == nil && property != nil {
			propertyName = property.Title
		}
	}
	return leaseNumber, propertyName
}

// ResolveClientName returns the renter's display name for a client id — first
// FullName, then First+Last, then email, best-effort. NOTE: a renter statement's
// ClientID is the renter PROFILE id (rental.renters.id), not a user id, so this
// resolves via GetByIDWithTenant — GetByUserID would nearly always miss.
func (a statementEnrichmentAdapter) ResolveClientName(ctx context.Context, tenantID, clientID sharedDomain.ID) string {
	if a.renters == nil {
		return ""
	}
	renter, err := a.renters.GetByIDWithTenant(ctx, clientID, tenantID)
	if err != nil || renter == nil {
		return ""
	}
	if renter.FullName != "" {
		return renter.FullName
	}
	var name string
	if renter.FirstName != nil {
		name = *renter.FirstName
	}
	if renter.LastName != nil {
		if name != "" {
			name += " "
		}
		name += *renter.LastName
	}
	if name != "" {
		return name
	}
	return renter.Email
}

// renterIdentityAdapter implements financialHandlers.RenterIdentityResolver:
// authenticated user id → renter profile id (rental.renters.id), the id renter
// statements are keyed on. Backs the renter-portal /me endpoints.
type renterIdentityAdapter struct {
	renters rentalDomain.RenterProfileRepository
}

func (a renterIdentityAdapter) ResolveRenterProfileID(ctx context.Context, userID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	if a.renters == nil {
		return sharedDomain.ID{}, fmt.Errorf("renter repository unavailable")
	}
	profile, err := a.renters.GetByUserID(ctx, userID, tenantID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if profile == nil {
		return sharedDomain.ID{}, fmt.Errorf("no renter profile linked to user")
	}
	return profile.ID, nil
}

// tenantLanguageGetter is the small port renterContactAdapter uses to resolve a
// tenant's primary language. Satisfied by tenantLangResolverAdapter. Optional.
type tenantLanguageGetter interface {
	GetPrimaryLanguage(ctx context.Context, tenantID sharedDomain.ID) string
}

// renterContactAdapter implements financialHandlers.RenterContactResolver:
// renter profile id → delivery contact (email, name, locale). Locale is the
// tenant's primary language when a resolver is wired, else empty (the handler
// then defaults to French). Backs can_send gating + the send recipient.
type renterContactAdapter struct {
	renters rentalDomain.RenterProfileRepository
	lang    tenantLanguageGetter // optional
}

func (a renterContactAdapter) ResolveRenterContact(ctx context.Context, renterProfileID, tenantID sharedDomain.ID) (financialHandlers.RenterContact, error) {
	if a.renters == nil {
		return financialHandlers.RenterContact{}, fmt.Errorf("renter repository unavailable")
	}
	profile, err := a.renters.GetByIDWithTenant(ctx, renterProfileID, tenantID)
	if err != nil {
		return financialHandlers.RenterContact{}, err
	}
	if profile == nil {
		return financialHandlers.RenterContact{}, fmt.Errorf("renter profile not found")
	}
	locale := ""
	if a.lang != nil {
		locale = a.lang.GetPrimaryLanguage(ctx, tenantID)
	}
	return financialHandlers.RenterContact{
		Email:      profile.Email,
		Name:       profile.AddressedAs(contactLanguage(locale), sharedDomain.PartyTitlesShown(ctx, tenantID)),
		Salutation: renterPersonSalutation(profile),
		Locale:     locale,
	}, nil
}

// contactLanguage is the language a renter is addressed in: the agency's
// English, else French.
func contactLanguage(locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "en") {
		return "en"
	}
	return "fr"
}

// avisEmailAdapter implements financialHandlers.AvisNotificationSender over the
// notifications EmailService, using the avis_available_{en,fr} template. Modeled
// on RenterInvitationEmailAdapter: a localized HTML email with a portal link and
// NO attachment — the renter views/downloads the PDF from the portal itself.
type avisEmailAdapter struct {
	emailService notificationInterfaces.EmailService
}

func (a avisEmailAdapter) SendAvisAvailable(ctx context.Context, to, locale string, data financialHandlers.AvisEmailData) error {
	if locale != "fr" && locale != "en" {
		locale = "fr"
	}
	agencyName := data.AgencyName
	if agencyName == "" {
		agencyName = "MAAGI"
	}
	renterName := data.RenterName
	if renterName == "" {
		if locale == "fr" {
			renterName = "Cher locataire"
		} else {
			renterName = "Dear tenant"
		}
	}

	templateData := map[string]interface{}{
		"RenterName":      renterName,
		"AgencyName":      agencyName,
		"PortalURL":       data.PortalURL,
		"StatementNumber": data.StatementNumber,
		"PeriodLabel":     formatAvisPeriod(data.PeriodStart, locale),
		"SupportEmail":    "support@maagi.com",
		"CurrentYear":     time.Now().Year(),
	}

	_, err := a.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"avis_available", // base template ID — service appends _en / _fr
		locale,
		avisSubject(locale, data.StatementNumber),
		to,
		templateData,
	)
	return err
}

func avisSubject(locale, statementNumber string) string {
	if locale == "fr" {
		if statementNumber != "" {
			return fmt.Sprintf("Votre avis d'échéance %s est disponible", statementNumber)
		}
		return "Votre avis d'échéance est disponible"
	}
	if statementNumber != "" {
		return fmt.Sprintf("Your rent statement %s is available", statementNumber)
	}
	return "Your rent statement is available"
}

// formatAvisPeriod renders a period-start date as a localized "Month YYYY" label
// for the email body. Empty string when no period is set.
func formatAvisPeriod(periodStart *time.Time, locale string) string {
	if periodStart == nil {
		return ""
	}
	months := map[string][]string{
		"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
		"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	}
	names, ok := months[locale]
	if !ok {
		names = months["en"]
	}
	m := int(periodStart.Month())
	if m < 1 || m > 12 {
		return ""
	}
	label := fmt.Sprintf("%s %d", names[m-1], periodStart.Year())
	if locale == "fr" {
		return strings.TrimSpace(label)
	}
	return label
}

// renterPersonSalutation is the renter's title code: set for an individual,
// empty for a company or any other non-individual renter.
func renterPersonSalutation(renter *rentalDomain.RenterProfile) string {
	if renter == nil || renter.Salutation == nil {
		return ""
	}
	if renter.RenterType != rentalDomain.RenterTypeIndividual && renter.RenterType != "" {
		return ""
	}
	return *renter.Salutation
}
