package modules

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

// seededPayoutNotices reads the platform's payout_notice templates from the seed file, by variant.
func seededPayoutNotices(t *testing.T) map[string]string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "configs", "reference", "document_templates.json"))
	require.NoError(t, err)
	var rows []struct {
		DocumentType string `json:"document_type"`
		Variant      string `json:"variant"`
		HTMLTemplate string `json:"html_template"`
	}
	require.NoError(t, json.Unmarshal(raw, &rows))
	out := map[string]string{}
	for _, r := range rows {
		if r.DocumentType == string(documentsDomain.TypePayoutNotice) {
			out[r.Variant] = r.HTMLTemplate
		}
	}
	return out
}

// templateFromSeed returns the seeded template of the asked variant; it has no current version
// (noVersions), so the template's own content is rendered.
type templateFromSeed struct {
	documentsDomain.TemplateRepository
	byVariant map[string]string
}

type noVersions struct{ documentsDomain.TemplateVersionRepository }

func (s templateFromSeed) GetByVariant(_ context.Context, _ sharedDomain.ID, _ documentsDomain.DocumentType, variant string) (*documentsDomain.Template, error) {
	return &documentsDomain.Template{ID: sharedDomain.NewID(), HTMLTemplate: s.byVariant[variant]}, nil
}

func (noVersions) GetLatestPublished(context.Context, sharedDomain.ID) (*documentsDomain.TemplateVersion, error) {
	return nil, nil
}

type sentNotice struct{ subject, body string }

type captureChannel struct {
	name string
	sent *sentNotice
}

func (c captureChannel) Channel() string { return c.name }
func (c captureChannel) SendPayoutNotice(_ context.Context, _ sharedDomain.ID, _ financialServices.PayoutNoticeContact, subject, body string) error {
	*c.sent = sentNotice{subject, body}
	return nil
}

type fixedContact struct{}

func (fixedContact) OwnerContact(context.Context, sharedDomain.ID, sharedDomain.ID, string) (financialServices.PayoutNoticeContact, error) {
	return financialServices.PayoutNoticeContact{AddressedAs: "Mme Christelle Flora Adjo", Email: "adjo@example.com", Phone: "0700000000"}, nil
}

type fixedAgency struct{ lang string }

func (a fixedAgency) AgencyNameAndLanguage(context.Context, sharedDomain.ID) (string, string, error) {
	return "Agire Group", a.lang, nil
}

// The platform's payout notice renders in French and English, by email (with a subject) and
// as plain text for SMS and WhatsApp (ordinary spaces: they keep an SMS in the GSM alphabet).
func TestPayoutNotice_PlatformTemplatesRender(t *testing.T) {
	seed := seededPayoutNotices(t)
	require.Len(t, seed, 3, "email, sms and whatsapp")
	renderer := payoutNoticeRenderer{
		templates: templateFromSeed{byVariant: seed}, versions: noVersions{},
		engine: rendering.NewHandlebarsEngine(sharedLogger.NewDefaultDomainLogger()),
	}
	paid := financialServices.PaidDisbursement{
		TenantID: sharedDomain.NewID(), DisbursementID: sharedDomain.NewID(), PayeeType: "owner", PayeeID: sharedDomain.NewID(),
		Amount: 517000, Currency: "XOF", Method: "bank_transfer", Reference: "VIR-0107", PaidAt: time.Date(2026, 1, 7, 10, 0, 0, 0, time.UTC),
	}

	for _, tc := range []struct{ lang, subject, smsStart, ref string }{
		{"fr", "Versement de 517 000 F CFA effectué", "Agire Group : Mme Christelle Flora Adjo, nous vous avons versé 517 000 F CFA le 7 janvier 2026 par virement bancaire", "(réf. VIR-0107)"},
		{"en", "Payment of 517 000 F CFA sent to you", "Agire Group: Mme Christelle Flora Adjo, we sent you 517 000 F CFA on 7 January 2026 by bank transfer", "(ref. VIR-0107)"},
	} {
		var email, sms sentNotice
		svc := financialServices.NewPayoutNoticeService(fixedContact{}, fixedAgency{tc.lang}, renderer, nil, nil,
			captureChannel{"email", &email}, captureChannel{"sms", &sms})
		require.NoError(t, svc.Notify(context.Background(), paid), tc.lang)

		assert.Equal(t, tc.subject, email.subject, tc.lang)
		assert.Contains(t, email.body, "Agire Group", tc.lang)
		assert.Contains(t, email.body, "VIR-0107", tc.lang)
		assert.NotContains(t, email.body, "{{", tc.lang)
		assert.Contains(t, sms.body, tc.smsStart, tc.lang)
		assert.Contains(t, sms.body, tc.ref, tc.lang)
		assert.NotContains(t, sms.body, "<", tc.lang)
		assert.NotContains(t, sms.body, "advance", "no advance paid with it")
	}
}
