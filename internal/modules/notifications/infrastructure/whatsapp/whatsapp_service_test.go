package whatsapp

import (
	"context"
	"strings"
	"testing"

	"maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/modules/notifications/infrastructure/devsink/devsinktest"
)

func TestWhatsApp_MockDeliversToTheMailCatcher(t *testing.T) {
	sink := devsinktest.Start(t)
	svc := NewService(Config{Provider: ProviderMock, FromNumber: "+2250100000000", MockSMTPAddr: sink.Addr}, nil)
	resp, err := svc.Send(context.Background(), interfaces.WhatsAppMessage{To: "+2250707123456", Text: "Pay here: https://app/pay/x"})
	if err != nil || resp.Provider != "mock" {
		t.Fatalf("send: %+v, %v", resp, err)
	}
	mails := sink.Mails()
	if len(mails) != 1 || mails[0].To[0] != "2250707123456@whatsapp.local" || !strings.Contains(mails[0].Data, "https://app/pay/x") {
		t.Fatalf("mails = %+v", mails)
	}
}

func TestWhatsApp_FailsLoudlyWhenNotConfiguredOrUnknown(t *testing.T) {
	msg := interfaces.WhatsAppMessage{To: "+2250707123456", Text: "hello"}
	if _, err := NewService(Config{}, nil).Send(context.Background(), msg); err != ErrNotConfigured {
		t.Errorf("want ErrNotConfigured, got %v", err)
	}
	if _, err := NewService(Config{Provider: "meta_cloud"}, nil).Send(context.Background(), msg); err == nil {
		t.Errorf("an unimplemented provider must fail")
	}
	if _, err := NewService(Config{Provider: ProviderMock}, nil).Send(context.Background(), interfaces.WhatsAppMessage{To: "0707", Text: "x"}); err == nil {
		t.Errorf("a non-international number must be refused")
	}
}
