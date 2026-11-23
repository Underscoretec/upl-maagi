package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewPaymentLink_StoresOnlyTheHash(t *testing.T) {
	now := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	link, token, err := NewPaymentLink(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "email", 0, now)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if !ValidPaymentLinkToken(token) {
		t.Fatalf("token %q has the wrong shape", token)
	}
	if link.TokenHash == token || link.TokenHash != HashPaymentLinkToken(token) || len(link.TokenHash) != 64 {
		t.Fatalf("only the SHA-256 hex hash may be stored")
	}
	if !link.ExpiresAt.Equal(now.Add(DefaultPaymentLinkTTL)) || link.Status != PaymentLinkActive {
		t.Fatalf("default TTL / status wrong: %+v", link)
	}
	_, other, _ := NewPaymentLink(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "", 0, now)
	if other == token {
		t.Fatalf("tokens must be random")
	}
}

func TestPaymentLink_Lifecycle(t *testing.T) {
	now := time.Now()
	link, _, _ := NewPaymentLink(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "email", time.Hour, now)
	if !link.Usable(now) || link.State(now) != "active" {
		t.Fatalf("a new link is usable")
	}
	if link.Usable(now.Add(2*time.Hour)) || link.State(now.Add(2*time.Hour)) != "expired" {
		t.Fatalf("an expired link is not usable")
	}
	link.MarkUsed(now)
	if link.Usable(now) || link.State(now) != "used" || link.UsedAt == nil {
		t.Fatalf("a used link is closed: %+v", link)
	}
}

func TestNewPaymentLink_RequiresLeaseAndRenter(t *testing.T) {
	if _, _, err := NewPaymentLink(sharedDomain.NewID(), sharedDomain.ID{}, sharedDomain.NewID(), sharedDomain.NewID(), "", 0, time.Now()); err == nil {
		t.Fatalf("a link without lease must be refused")
	}
}

func TestValidPaymentLinkToken(t *testing.T) {
	for _, bad := range []string{"", "short", "../../../etc/passwd", "a b c"} {
		if ValidPaymentLinkToken(bad) {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestRentNoticeLinkExpiry(t *testing.T) {
	due := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	day := func(m time.Month, d, h int) time.Time { return time.Date(2026, m, d, h, 0, 0, 0, time.UTC) }

	// Notice on Nov 25, due Dec 1, 5 grace days: valid through Dec 6.
	if got, ok := RentNoticeLinkExpiry(due, 5, day(11, 25, 8)); !ok || !got.Equal(day(12, 7, 0)) {
		t.Fatalf("got %v %v", got, ok)
	}
	// Capped at 31 days after issuance.
	if got, ok := RentNoticeLinkExpiry(day(12, 31, 0), 10, day(11, 25, 8)); !ok || !got.Equal(day(11, 25, 8).Add(MaxRentNoticeLinkTTL)) {
		t.Fatalf("cap: got %v %v", got, ok)
	}
	// Late in the grace period: at least one day to pay.
	if got, ok := RentNoticeLinkExpiry(due, 5, day(12, 6, 20)); !ok || !got.Equal(day(12, 7, 20)) {
		t.Fatalf("floor: got %v %v", got, ok)
	}
	// Grace period over: no link.
	if _, ok := RentNoticeLinkExpiry(due, 5, day(12, 7, 0)); ok {
		t.Fatalf("a notice past its grace period gets no link")
	}
}
