package email

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ──────────────────────────────────────────────────────────────────────────────
// Email Template Regression Tests
//
// These tests capture the current rendered HTML output of every email template
// loaded by LoadDefaultTemplates(). They assert on key content markers that
// MUST survive the decoupling migration described in:
//   docs/proposals/bug-fixes/email-template-decoupling.md
//
// When migrating templates from hardcoded Go strings to embedded HTML files,
// run these tests against both the old and new loading paths. If any assertion
// fails, the migration has altered user-visible email content.
//
// Test pattern for each template:
//  1. Load all default templates via LoadDefaultTemplates()
//  2. Execute the template with realistic sample data
//  3. Assert the rendered HTML contains key content markers
//  4. Assert EN/FR parity (same data structure produces valid output in both)
// ──────────────────────────────────────────────────────────────────────────────

// newTestEmailService creates an EmailService with all default templates loaded.
func newTestEmailService(t *testing.T) *EmailService {
	t.Helper()
	svc := NewEmailService(EmailConfig{
		SMTPHost:     "localhost",
		SMTPPort:     "1025",
		SMTPUsername: "test",
		SMTPPassword: "test",
		FromEmail:    "noreply@maagi.com",
		FromName:     "MAAGI",
	}, nil)
	require.NoError(t, svc.LoadDefaultTemplates())
	return svc
}

// newEmbeddedEmailService creates an EmailService with embedded file templates.
func newEmbeddedEmailService(t *testing.T) *EmailService {
	t.Helper()
	svc := NewEmailService(EmailConfig{
		SMTPHost:     "localhost",
		SMTPPort:     "1025",
		SMTPUsername: "test",
		SMTPPassword: "test",
		FromEmail:    "noreply@maagi.com",
		FromName:     "MAAGI",
	}, nil)
	require.NoError(t, svc.LoadEmbeddedTemplates())
	return svc
}

// renderTemplate executes a template with the given data and returns the HTML.
func renderTemplate(t *testing.T, svc *EmailService, templateID string, data map[string]interface{}) string {
	t.Helper()
	tmpl, exists := svc.templates[templateID]
	require.True(t, exists, "template %q must be loaded", templateID)
	var buf bytes.Buffer
	require.NoError(t, tmpl.Execute(&buf, data), "template %q must render without error", templateID)
	return buf.String()
}

// ──────────────────────────────────────────────────────────────────────────────
// Sample data fixtures — mirrors exactly what callers pass
// ──────────────────────────────────────────────────────────────────────────────

func registrationActivationData() map[string]interface{} {
	return map[string]interface{}{
		"FirstName":        "Jean",
		"LastName":         "Dupont",
		"OrganizationName": "Agence Immobilière SARL",
		"Email":            "jean.dupont@example.com",
		"PlanType":         "Professional",
		"ActivationCode":   "ABC123",
		"ActivationURL":    "https://app.maagi.com/activate?code=ABC123",
	}
}

func magicLinkData() map[string]interface{} {
	return map[string]interface{}{
		"MagicLinkURL": "https://app.maagi.com/auth/magic?token=tok_abc123xyz",
		"ExpiresAt":    "14:30 UTC",
		"ExpiresIn":    "15 minutes",
		"SupportEmail": "support@maagi.com",
		"CurrentYear":  2026,
	}
}

func teamInvitationData() map[string]interface{} {
	return map[string]interface{}{
		"InvitationURL": "https://app.maagi.com/invite/accept?token=inv_xyz789",
		"InviterName":   "Marie Curie",
		"AgencyName":    "Agence Immobilière SARL",
		"RoleName":      "Property Manager",
		"ExpiresAt":     "May 9, 2026",
		"ExpiresIn":     "7 days",
		"SupportEmail":  "support@maagi.com",
		"CurrentYear":   2026,
	}
}

func renterInvitationData() map[string]interface{} {
	return map[string]interface{}{
		"InvitationURL": "https://app.maagi.com/renter/accept?token=rent_abc456",
		"RenterName":    "Amadou Diallo",
		"AgencyName":    "Agence Immobilière SARL",
		"ExpiresIn":     "7 days",
		"SupportEmail":  "support@maagi.com",
		"CurrentYear":   2026,
	}
}

func passwordResetData() map[string]interface{} {
	return map[string]interface{}{
		"ResetURL":       "https://app.maagi.com/reset?token=rst_xyz789",
		"FirstName":      "Jean",
		"ExpiresAt":      "15:00 UTC",
		"ExpiresIn":      "60 minutes",
		"ExpiresInHours": "1 hour",
		"SupportEmail":   "support@maagi.com",
		"CurrentYear":    2026,
	}
}

func passwordResetConfirmationData() map[string]interface{} {
	return map[string]interface{}{
		"FirstName":    "Jean",
		"SupportEmail": "support@maagi.com",
		"CurrentYear":  2026,
		"LoginURL":     "https://app.maagi.com/login",
	}
}

func welcomeData() map[string]interface{} {
	return map[string]interface{}{
		"UserName":   "Jean Dupont",
		"Email":      "jean.dupont@example.com",
		"Role":       "Property Manager",
		"AgencyName": "Agence Immobilière SARL",
		"LoginURL":   "https://app.maagi.com/login",
	}
}

func propertyAlertData() map[string]interface{} {
	return map[string]interface{}{
		"UserName":         "Jean Dupont",
		"AlertMessage":     "A new property has been listed",
		"PropertyTitle":    "3BR Apartment - Plateau",
		"PropertyLocation": "Abidjan, Plateau",
		"PropertyType":     "Apartment",
		"PropertyStatus":   "Available",
		"PropertyURL":      "https://app.maagi.com/properties/123",
	}
}

func viewingReminderData() map[string]interface{} {
	return map[string]interface{}{
		"UserName":         "Jean Dupont",
		"PropertyTitle":    "3BR Apartment - Plateau",
		"ViewingDate":      "May 5, 2026",
		"ViewingTime":      "10:00 AM",
		"PropertyLocation": "Abidjan, Plateau",
		"AgentName":        "Marie Curie",
		"ViewingURL":       "https://app.maagi.com/viewings/456",
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Registration Activation
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_RegistrationActivation_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "registration_activation_en", registrationActivationData())

	assert.Contains(t, html, "Welcome to MAAGI", "Must contain English greeting")
	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "Dupont", "Must contain last name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain organization name")
	assert.Contains(t, html, "jean.dupont@example.com", "Must contain email")
	assert.Contains(t, html, "Professional", "Must contain plan type")
	assert.Contains(t, html, "ABC123", "Must contain activation code")
	assert.Contains(t, html, "https://app.maagi.com/activate?code=ABC123", "Must contain activation URL")
	assert.Contains(t, html, "24 hours", "Must contain expiry notice")
	assert.Contains(t, html, "Activate Your Account", "Must contain CTA button text")
	assert.Contains(t, html, "<!DOCTYPE html>", "Must be valid HTML document")
}

func TestTemplate_RegistrationActivation_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "registration_activation_fr", registrationActivationData())

	assert.Contains(t, html, "Bienvenue chez MAAGI", "Must contain French greeting")
	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "Dupont", "Must contain last name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain organization name")
	assert.Contains(t, html, "jean.dupont@example.com", "Must contain email")
	assert.Contains(t, html, "ABC123", "Must contain activation code")
	assert.Contains(t, html, "https://app.maagi.com/activate?code=ABC123", "Must contain activation URL")
	assert.Contains(t, html, "24 heures", "Must contain French expiry notice")
	assert.Contains(t, html, "Activer votre compte", "Must contain French CTA")
	assert.NotContains(t, html, "Welcome to MAAGI", "Must NOT contain English greeting")
}

func TestTemplate_RegistrationActivation_Parity(t *testing.T) {
	svc := newTestEmailService(t)
	data := registrationActivationData()
	en := renderTemplate(t, svc, "registration_activation_en", data)
	fr := renderTemplate(t, svc, "registration_activation_fr", data)

	// Both must render without error and contain the same dynamic data
	for _, dynamicValue := range []string{"Jean", "Dupont", "ABC123", "jean.dupont@example.com"} {
		assert.Contains(t, en, dynamicValue, "EN must contain %s", dynamicValue)
		assert.Contains(t, fr, dynamicValue, "FR must contain %s", dynamicValue)
	}
	// Both must be valid HTML
	assert.Contains(t, en, "<!DOCTYPE html>")
	assert.Contains(t, fr, "<!DOCTYPE html>")
}

// ──────────────────────────────────────────────────────────────────────────────
// Magic Link
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_MagicLink_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "magic_link_en", magicLinkData())

	assert.Contains(t, html, "tok_abc123xyz", "Must contain magic link token in URL")
	assert.Contains(t, html, "14:30 UTC", "Must contain expiry time")
	assert.Contains(t, html, "15 minutes", "Must contain duration")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.Contains(t, html, "2026", "Must contain current year")
	assert.Contains(t, html, "<!DOCTYPE html>")
}

func TestTemplate_MagicLink_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "magic_link_fr", magicLinkData())

	assert.Contains(t, html, "tok_abc123xyz", "Must contain magic link token in URL")
	assert.Contains(t, html, "14:30 UTC", "Must contain expiry time")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.NotContains(t, html, "Access Your Account", "Must NOT contain English CTA")
}

func TestTemplate_MagicLink_Parity(t *testing.T) {
	svc := newTestEmailService(t)
	data := magicLinkData()
	en := renderTemplate(t, svc, "magic_link_en", data)
	fr := renderTemplate(t, svc, "magic_link_fr", data)

	// URL must be identical in both languages
	assert.Contains(t, en, "tok_abc123xyz")
	assert.Contains(t, fr, "tok_abc123xyz")
}

// ──────────────────────────────────────────────────────────────────────────────
// Team Invitation
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_TeamInvitation_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "team_invitation_en", teamInvitationData())

	assert.Contains(t, html, "Marie Curie", "Must contain inviter name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain agency name")
	assert.Contains(t, html, "Property Manager", "Must contain role name")
	assert.Contains(t, html, "inv_xyz789", "Must contain invitation token in URL")
	assert.Contains(t, html, "May 9, 2026", "Must contain expiry date")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.Contains(t, html, "<!DOCTYPE html>")
}

func TestTemplate_TeamInvitation_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "team_invitation_fr", teamInvitationData())

	assert.Contains(t, html, "Marie Curie", "Must contain inviter name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain agency name")
	assert.Contains(t, html, "Property Manager", "Must contain role name")
	assert.Contains(t, html, "inv_xyz789", "Must contain invitation token in URL")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.NotContains(t, html, "You've Been Invited", "Must NOT contain English heading")
}

// ──────────────────────────────────────────────────────────────────────────────
// Renter Invitation
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_RenterInvitation_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "renter_invitation_en", renterInvitationData())

	assert.Contains(t, html, "Amadou Diallo", "Must contain renter name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain agency name")
	assert.Contains(t, html, "rent_abc456", "Must contain invitation token in URL")
	assert.Contains(t, html, "7 days", "Must contain expiry duration")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.Contains(t, html, "<!DOCTYPE html>")
}

func TestTemplate_RenterInvitation_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "renter_invitation_fr", renterInvitationData())

	assert.Contains(t, html, "Amadou Diallo", "Must contain renter name")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain agency name")
	assert.Contains(t, html, "rent_abc456", "Must contain invitation token in URL")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
}

// ──────────────────────────────────────────────────────────────────────────────
// Password Reset
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_PasswordReset_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "password_reset_en", passwordResetData())

	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "rst_xyz789", "Must contain reset token in URL")
	assert.Contains(t, html, "15:00 UTC", "Must contain expiry time")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.Contains(t, html, "2026", "Must contain current year")
	assert.Contains(t, html, "<!DOCTYPE html>")
}

func TestTemplate_PasswordReset_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "password_reset_fr", passwordResetData())

	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "rst_xyz789", "Must contain reset token in URL")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
}

// ──────────────────────────────────────────────────────────────────────────────
// Password Reset Confirmation
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_PasswordResetConfirmation_EN(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "password_reset_confirmation_en", passwordResetConfirmationData())

	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "https://app.maagi.com/login", "Must contain login URL")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
	assert.Contains(t, html, "2026", "Must contain current year")
	assert.Contains(t, html, "<!DOCTYPE html>")
}

func TestTemplate_PasswordResetConfirmation_FR(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "password_reset_confirmation_fr", passwordResetConfirmationData())

	assert.Contains(t, html, "Jean", "Must contain first name")
	assert.Contains(t, html, "https://app.maagi.com/login", "Must contain login URL")
	assert.Contains(t, html, "support@maagi.com", "Must contain support email")
}

// ──────────────────────────────────────────────────────────────────────────────
// Generic Templates (EN only)
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_Welcome(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "welcome", welcomeData())

	assert.Contains(t, html, "Jean Dupont", "Must contain user name")
	assert.Contains(t, html, "jean.dupont@example.com", "Must contain email")
	assert.Contains(t, html, "Property Manager", "Must contain role")
	assert.Contains(t, html, "Agence Immobilière SARL", "Must contain agency")
	assert.Contains(t, html, "https://app.maagi.com/login", "Must contain login URL")
	assert.Contains(t, html, "Welcome to MAAGI", "Must contain welcome heading")
}

func TestTemplate_PropertyAlert(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "property_alert", propertyAlertData())

	assert.Contains(t, html, "Jean Dupont", "Must contain user name")
	assert.Contains(t, html, "A new property has been listed", "Must contain alert message")
	assert.Contains(t, html, "3BR Apartment - Plateau", "Must contain property title")
	assert.Contains(t, html, "Abidjan, Plateau", "Must contain location")
	assert.Contains(t, html, "Apartment", "Must contain property type")
	assert.Contains(t, html, "Available", "Must contain status")
	assert.Contains(t, html, "https://app.maagi.com/properties/123", "Must contain property URL")
}

func TestTemplate_ViewingReminder(t *testing.T) {
	svc := newTestEmailService(t)
	html := renderTemplate(t, svc, "viewing_reminder", viewingReminderData())

	assert.Contains(t, html, "Jean Dupont", "Must contain user name")
	assert.Contains(t, html, "3BR Apartment - Plateau", "Must contain property title")
	assert.Contains(t, html, "May 5, 2026", "Must contain viewing date")
	assert.Contains(t, html, "10:00 AM", "Must contain viewing time")
	assert.Contains(t, html, "Marie Curie", "Must contain agent name")
	assert.Contains(t, html, "https://app.maagi.com/viewings/456", "Must contain viewing URL")
}

// ──────────────────────────────────────────────────────────────────────────────
// Localized Template Resolution
// ──────────────────────────────────────────────────────────────────────────────

func TestLocalizedTemplateResolution_AllBilingualPairsExist(t *testing.T) {
	svc := newTestEmailService(t)

	bilingualBases := []string{
		"registration_activation",
		"magic_link",
		"team_invitation",
		"renter_invitation",
		"password_reset",
		"password_reset_confirmation",
		"report_completed",
	}

	for _, base := range bilingualBases {
		t.Run(base, func(t *testing.T) {
			_, enExists := svc.templates[base+"_en"]
			_, frExists := svc.templates[base+"_fr"]
			assert.True(t, enExists, "%s_en must exist", base)
			assert.True(t, frExists, "%s_fr must exist", base)
		})
	}
}

func TestLocalizedTemplateResolution_ENvsNonExistentLanguage(t *testing.T) {
	svc := newTestEmailService(t)

	// When requesting an unsupported language, the service falls back to _en.
	// Verify that _en templates exist for all bases (the fallback path).
	bases := []string{
		"registration_activation",
		"magic_link",
		"team_invitation",
		"renter_invitation",
		"password_reset",
		"password_reset_confirmation",
	}

	for _, base := range bases {
		_, exists := svc.templates[base+"_en"]
		assert.True(t, exists, "%s_en must exist as fallback", base)
	}
}

func TestLocalizedTemplateResolution_GenericTemplatesExist(t *testing.T) {
	svc := newTestEmailService(t)

	generics := []string{"welcome", "property_alert", "viewing_reminder"}
	for _, name := range generics {
		_, exists := svc.templates[name]
		assert.True(t, exists, "%s must exist", name)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Structural Assertions (HTML validity, key elements)
// ──────────────────────────────────────────────────────────────────────────────

func TestAllTemplates_ProduceValidHTML(t *testing.T) {
	svc := newTestEmailService(t)

	templateDataMap := map[string]map[string]interface{}{
		"registration_activation_en":       registrationActivationData(),
		"registration_activation_fr":       registrationActivationData(),
		"magic_link_en":                    magicLinkData(),
		"magic_link_fr":                    magicLinkData(),
		"team_invitation_en":               teamInvitationData(),
		"team_invitation_fr":               teamInvitationData(),
		"renter_invitation_en":             renterInvitationData(),
		"renter_invitation_fr":             renterInvitationData(),
		"password_reset_en":                passwordResetData(),
		"password_reset_fr":                passwordResetData(),
		"password_reset_confirmation_en":   passwordResetConfirmationData(),
		"password_reset_confirmation_fr":   passwordResetConfirmationData(),
		"welcome":                          welcomeData(),
		"property_alert":                   propertyAlertData(),
		"viewing_reminder":                 viewingReminderData(),
	}

	for templateID, data := range templateDataMap {
		t.Run(templateID, func(t *testing.T) {
			html := renderTemplate(t, svc, templateID, data)

			// Basic HTML structure
			assert.Contains(t, html, "<html", "Must contain <html> tag")
			assert.Contains(t, html, "</html>", "Must contain closing </html> tag")
			assert.Contains(t, html, "<body", "Must contain <body> tag")
			assert.Contains(t, html, "</body>", "Must contain closing </body> tag")

			// Must not contain Go template artifacts (unresolved variables)
			assert.NotContains(t, html, "{{.", "Must not contain unresolved template variables")
			assert.NotContains(t, html, "<no value>", "Must not contain <no value> from missing data")

			// Must produce non-trivial output
			assert.Greater(t, len(html), 500, "Rendered HTML must be substantial (>500 chars)")
		})
	}
}

func TestAllTemplates_ContainCTALinks(t *testing.T) {
	svc := newTestEmailService(t)

	// Each bilingual template pair must contain an <a href=...> CTA button
	templateDataMap := map[string]map[string]interface{}{
		"registration_activation_en": registrationActivationData(),
		"registration_activation_fr": registrationActivationData(),
		"magic_link_en":              magicLinkData(),
		"magic_link_fr":              magicLinkData(),
		"team_invitation_en":         teamInvitationData(),
		"team_invitation_fr":         teamInvitationData(),
		"renter_invitation_en":       renterInvitationData(),
		"renter_invitation_fr":       renterInvitationData(),
		"password_reset_en":          passwordResetData(),
		"password_reset_fr":          passwordResetData(),
	}

	for templateID, data := range templateDataMap {
		t.Run(templateID, func(t *testing.T) {
			html := renderTemplate(t, svc, templateID, data)
			assert.True(t, strings.Contains(html, "<a href=") || strings.Contains(html, "<a\nhref="),
				"Template %s must contain at least one CTA link", templateID)
		})
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// URL Safety — URLs must not be double-escaped or broken
// ──────────────────────────────────────────────────────────────────────────────

func TestTemplate_URLsNotDoubleEscaped(t *testing.T) {
	svc := newTestEmailService(t)

	tests := []struct {
		templateID string
		data       map[string]interface{}
		urlField   string
	}{
		{"registration_activation_en", registrationActivationData(), "https://app.maagi.com/activate?code=ABC123"},
		{"magic_link_en", magicLinkData(), "https://app.maagi.com/auth/magic?token=tok_abc123xyz"},
		{"team_invitation_en", teamInvitationData(), "https://app.maagi.com/invite/accept?token=inv_xyz789"},
		{"renter_invitation_en", renterInvitationData(), "https://app.maagi.com/renter/accept?token=rent_abc456"},
		{"password_reset_en", passwordResetData(), "https://app.maagi.com/reset?token=rst_xyz789"},
	}

	for _, tc := range tests {
		t.Run(tc.templateID, func(t *testing.T) {
			html := renderTemplate(t, svc, tc.templateID, tc.data)

			// URL must appear in the output (in href or text)
			assert.Contains(t, html, tc.urlField, "URL must appear in rendered output")

			// Must not be double-escaped (& → &amp;amp; or similar)
			assert.NotContains(t, html, "&amp;amp;", "URL must not be double-escaped")
		})
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// FR-specific content assertions — key French phrases that must survive
// ──────────────────────────────────────────────────────────────────────────────

func TestFrenchTemplates_ContainExpectedPhrases(t *testing.T) {
	svc := newTestEmailService(t)

	tests := []struct {
		templateID     string
		data           map[string]interface{}
		expectedPhrase string
		description    string
	}{
		{"registration_activation_fr", registrationActivationData(), "Bienvenue chez MAAGI", "French welcome heading"},
		{"registration_activation_fr", registrationActivationData(), "Activer votre compte", "French CTA button"},
		{"registration_activation_fr", registrationActivationData(), "24 heures", "French expiry duration"},
		{"registration_activation_fr", registrationActivationData(), "code d'activation", "French activation code label"},
		{"magic_link_fr", magicLinkData(), "lien d'acc", "French magic link heading"},
		{"team_invitation_fr", teamInvitationData(), "rejoindre", "French invitation text"},
		{"renter_invitation_fr", renterInvitationData(), "portail locataire", "French renter portal reference"},
		{"password_reset_fr", passwordResetData(), "mot de passe", "French password reset reference"},
		{"password_reset_confirmation_fr", passwordResetConfirmationData(), "initialis", "French password reset confirmation"},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			html := renderTemplate(t, svc, tc.templateID, tc.data)
			htmlLower := strings.ToLower(html)
			phraseLower := strings.ToLower(tc.expectedPhrase)
			assert.Contains(t, htmlLower, phraseLower,
				"FR template %s must contain phrase %q (%s)", tc.templateID, tc.expectedPhrase, tc.description)
		})
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Template Count — guard against accidentally dropping templates during migration
// ──────────────────────────────────────────────────────────────────────────────

func TestLoadDefaultTemplates_TemplateCount(t *testing.T) {
	svc := newTestEmailService(t)

	// LoadDefaultTemplates loads 21 templates (15 original + 3 new FR + 3 bare-name aliases).
	expectedMinimum := 21
	actual := len(svc.templates)
	assert.GreaterOrEqual(t, actual, expectedMinimum,
		"Must have at least %d templates loaded (got %d). Did the migration drop a template?",
		expectedMinimum, actual)

	// Enumerate expected template IDs
	expectedTemplates := []string{
		// Bare names (backward compat)
		"welcome",
		"property_alert",
		"viewing_reminder",
		// Bilingual pairs
		"welcome_en",
		"welcome_fr",
		"property_alert_en",
		"property_alert_fr",
		"viewing_reminder_en",
		"viewing_reminder_fr",
		"registration_activation_en",
		"registration_activation_fr",
		"magic_link_en",
		"magic_link_fr",
		"team_invitation_en",
		"team_invitation_fr",
		"renter_invitation_en",
		"renter_invitation_fr",
		"password_reset_en",
		"password_reset_fr",
		"password_reset_confirmation_en",
		"password_reset_confirmation_fr",
	}

	for _, id := range expectedTemplates {
		_, exists := svc.templates[id]
		assert.True(t, exists, "Template %q must be loaded", id)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Embedded vs Legacy — the critical migration regression test
//
// This test renders every template via BOTH LoadDefaultTemplates (legacy) and
// LoadEmbeddedTemplates (new), then asserts the HTML output is identical.
// If this test passes, the migration is safe.
// ──────────────────────────────────────────────────────────────────────────────

func TestEmbeddedTemplates_MatchLegacyOutput(t *testing.T) {
	legacy := newTestEmailService(t)
	embedded := newEmbeddedEmailService(t)

	templateDataMap := map[string]map[string]interface{}{
		"registration_activation_en":     registrationActivationData(),
		"registration_activation_fr":     registrationActivationData(),
		"magic_link_en":                  magicLinkData(),
		"magic_link_fr":                  magicLinkData(),
		"team_invitation_en":             teamInvitationData(),
		"team_invitation_fr":             teamInvitationData(),
		"renter_invitation_en":           renterInvitationData(),
		"renter_invitation_fr":           renterInvitationData(),
		"password_reset_en":              passwordResetData(),
		"password_reset_fr":              passwordResetData(),
		"password_reset_confirmation_en": passwordResetConfirmationData(),
		"password_reset_confirmation_fr": passwordResetConfirmationData(),
		"welcome_en":                     welcomeData(),
		"welcome_fr":                     welcomeData(),
		"property_alert_en":              propertyAlertData(),
		"property_alert_fr":              propertyAlertData(),
		"viewing_reminder_en":            viewingReminderData(),
		"viewing_reminder_fr":            viewingReminderData(),
	}

	for templateID, data := range templateDataMap {
		t.Run(templateID, func(t *testing.T) {
			legacyHTML := strings.TrimSpace(renderTemplate(t, legacy, templateID, data))
			embeddedHTML := strings.TrimSpace(renderTemplate(t, embedded, templateID, data))

			assert.Equal(t, legacyHTML, embeddedHTML,
				"Template %q: embedded output must match legacy output (after trimming leading/trailing whitespace)", templateID)
		})
	}
}

func TestLoadEmbeddedTemplates_TemplateCount(t *testing.T) {
	svc := newEmbeddedEmailService(t)

	expectedMinimum := 21
	actual := len(svc.templates)
	assert.GreaterOrEqual(t, actual, expectedMinimum,
		"Embedded loader must load at least %d templates (got %d)", expectedMinimum, actual)

	expectedTemplates := []string{
		"welcome",
		"welcome_en",
		"welcome_fr",
		"property_alert",
		"property_alert_en",
		"property_alert_fr",
		"viewing_reminder",
		"viewing_reminder_en",
		"viewing_reminder_fr",
		"registration_activation_en",
		"registration_activation_fr",
		"magic_link_en",
		"magic_link_fr",
		"team_invitation_en",
		"team_invitation_fr",
		"renter_invitation_en",
		"renter_invitation_fr",
		"password_reset_en",
		"password_reset_fr",
		"password_reset_confirmation_en",
		"password_reset_confirmation_fr",
	}

	for _, id := range expectedTemplates {
		_, exists := svc.templates[id]
		assert.True(t, exists, "Embedded template %q must be loaded", id)
	}
}
