package modules

import (
	"html"
	"strings"
	"testing"
)

func TestMockCheckoutHTML_RendersPaymentContextEscaped(t *testing.T) {
	provider := "Wave"
	outcome := "approved"
	confirmURL := "https://app.example.test/renter/payments/return?outcome=approved"
	cancelURL := "https://app.example.test/renter/payments/return?outcome=cancelled"
	amount := formatMockAmount("5000", "XOF")
	ref := `PAY-<script>alert(1)</script>-1`

	if amount != "5000 XOF" {
		t.Fatalf("formatMockAmount: expected %q, got %q", "5000 XOF", amount)
	}

	page := mockCheckoutHTML(provider, outcome, confirmURL, cancelURL, amount, ref)

	if !strings.Contains(page, "5000 XOF") {
		t.Fatalf("page must show the formatted amount, got: %s", page)
	}
	if !strings.Contains(page, "Pay 5000 XOF") {
		t.Fatalf("primary button must read 'Pay <amount> <currency>', got: %s", page)
	}
	if !strings.Contains(page, `href="`+html.EscapeString(cancelURL)+`"`) {
		t.Fatalf("cancel link must point at the cancel URL, got: %s", page)
	}
	if !strings.Contains(page, confirmURL) {
		t.Fatalf("script target must contain the confirm URL, got: %s", page)
	}
	// the raw reference must never appear unescaped (XSS guard)
	if strings.Contains(page, "<script>alert(1)</script>") {
		t.Fatalf("reference must be HTML-escaped, got unescaped script tag: %s", page)
	}
	if !strings.Contains(page, html.EscapeString(ref)) {
		t.Fatalf("escaped reference must appear in the page, got: %s", page)
	}
	if !strings.Contains(page, "Wave") {
		t.Fatalf("provider name must be shown, got: %s", page)
	}
}

func TestMockCheckoutHTML_OutcomeBadgeReflectsToken(t *testing.T) {
	cases := map[string]string{
		"approved": "Payment approved",
		"declined": "Payment declined",
		"pending":  "Awaiting confirmation",
	}
	for outcome, want := range cases {
		page := mockCheckoutHTML("Orange Money", outcome, "https://x.test/confirm", "https://x.test/cancel", "2000 XOF", "REF-1")
		if !strings.Contains(page, want) {
			t.Fatalf("outcome %q: expected badge text %q in page", outcome, want)
		}
	}
}

func TestMockCheckoutHTML_NoAmountDegradesGracefully(t *testing.T) {
	page := mockCheckoutHTML("Wave", "approved", "https://x.test/confirm", "https://x.test/cancel", "", "")
	if !strings.Contains(page, ">Pay<") {
		t.Fatalf("with no amount, button should fall back to plain 'Pay', got: %s", page)
	}
}

func TestFormatMockAmount(t *testing.T) {
	cases := []struct{ amount, currency, want string }{
		{"5000", "XOF", "5000 XOF"},
		{"5000", "usd", "50.00 USD"},
		{"", "XOF", ""},
		{"5000", "", ""},
		{"not-a-number", "XOF", ""},
	}
	for _, c := range cases {
		got := formatMockAmount(c.amount, c.currency)
		if got != c.want {
			t.Fatalf("formatMockAmount(%q,%q) = %q, want %q", c.amount, c.currency, got, c.want)
		}
	}
}
