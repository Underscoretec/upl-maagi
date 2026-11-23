package modules

import (
	"context"
	"strings"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fixedSnapshot struct{ overrides map[string]any }

func (f fixedSnapshot) GetConfigLayerSnapshot(context.Context, sharedDomain.ID) (tenantDomain.ConfigLayerSnapshot, error) {
	return tenantDomain.ConfigLayerSnapshot{Overrides: f.overrides}, nil
}

func TestPaymentLinkPolicyAdapter_DefaultsAndOverrides(t *testing.T) {
	p := paymentLinkPolicyAdapter{}.PaymentLinkPolicy(context.Background(), sharedDomain.NewID())
	if !p.AutoSendWithNotice || p.Channel != "whatsapp" || p.ManualValidity != 72*time.Hour {
		t.Fatalf("defaults = %+v", p)
	}
	p = paymentLinkPolicyAdapter{snap: fixedSnapshot{overrides: map[string]any{
		paymentLinksAutoSendKey: false, paymentLinksChannelKey: "email", paymentLinksValidityKey: float64(168),
	}}}.PaymentLinkPolicy(context.Background(), sharedDomain.NewID())
	if p.AutoSendWithNotice || p.Channel != "email" || p.ManualValidity != 168*time.Hour {
		t.Fatalf("overrides = %+v", p)
	}
}

func TestPaymentLinkText_WithRentNotice(t *testing.T) {
	msg := financialServices.PaymentLinkMessage{
		AgencyName: "KCRA", URL: "https://app.test/pay/abc",
		Contact: financialServices.LeaseRenterContact{Language: "fr"},
		Notice: &financialServices.RentNoticeLinkInfo{
			StatementNumber: "AVIS-AK-2026-0012", AmountDue: 150000, Currency: "XOF",
			DueDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	fr := paymentLinkText(msg)
	for _, want := range []string{"AVIS-AK-2026-0012", "150 000 XOF", "01/12/2026", "https://app.test/pay/abc"} {
		if !strings.Contains(fr, want) {
			t.Errorf("fr text %q lacks %q", fr, want)
		}
	}
	msg.Contact.Language = "en"
	if en := paymentLinkText(msg); !strings.Contains(en, "rent notice AVIS-AK-2026-0012, 150 000 XOF due by Dec 1, 2026") {
		t.Errorf("en text = %q", en)
	}
	if got := formatLinkAmount(1234567, "EUR"); got != "12 345.67 EUR" {
		t.Errorf("formatLinkAmount(EUR) = %q", got)
	}
}

func TestPaymentReceiptText(t *testing.T) {
	msg := financialServices.PaymentReceiptMessage{AgencyName: "KCRA", ReceiptNumber: "REC-AK-2026-0007", Amount: 150000, Currency: "XOF",
		Contact: financialServices.LeaseRenterContact{Language: "fr"}}
	if got := paymentReceiptText(msg); !strings.Contains(got, "150 000 XOF") || !strings.Contains(got, "REC-AK-2026-0007") {
		t.Errorf("fr = %q", got)
	}
	msg.Contact.Language = "en"
	if got := paymentReceiptText(msg); !strings.Contains(got, "payment of 150 000 XOF received") {
		t.Errorf("en = %q", got)
	}
}
