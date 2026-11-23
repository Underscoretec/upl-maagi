package modules

import (
	"strings"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
)

func TestInternationalPhone(t *testing.T) {
	cases := []struct{ phone, country, want string }{
		{"+225 07 07 12 34 56", "CI", "+2250707123456"},
		{"0707123456", "CI", "+2250707123456"},
		{"2250707123456", "CI", "+2250707123456"},
		{"00221771234567", "CI", "+221771234567"},
		{"771234567", "SN", "+221771234567"},
		{"0707123456", "", ""}, // no country, no code: unusable
		{"", "CI", ""},
	}
	for _, c := range cases {
		if got := internationalPhone(c.phone, c.country); got != c.want {
			t.Errorf("internationalPhone(%q, %q) = %q, want %q", c.phone, c.country, got, c.want)
		}
	}
}

func TestPaymentLinkText(t *testing.T) {
	msg := financialServices.PaymentLinkMessage{
		AgencyName: "KCRA Homes", URL: "https://app.maagi.com/pay/abc",
		ExpiresAt: time.Date(2026, 11, 18, 20, 28, 0, 0, time.UTC),
	}
	msg.Contact.Language = "fr"
	fr := paymentLinkText(msg)
	if !strings.Contains(fr, "KCRA Homes : payez votre loyer en ligne") || !strings.Contains(fr, "18/11 20:28") || !strings.Contains(fr, msg.URL) {
		t.Errorf("fr = %q", fr)
	}
	msg.Contact.Language = "en"
	en := paymentLinkText(msg)
	if !strings.Contains(en, "pay your rent online") || !strings.Contains(en, "Nov 18 20:28") {
		t.Errorf("en = %q", en)
	}
	if len([]rune(fr)) > 160 || len([]rune(en)) > 160 {
		t.Errorf("messages must fit one SMS: fr=%d en=%d", len([]rune(fr)), len([]rune(en)))
	}
}
