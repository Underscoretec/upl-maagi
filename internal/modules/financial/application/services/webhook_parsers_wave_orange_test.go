package services_test

import (
	"testing"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
)

func TestWaveWebhookParser(t *testing.T) {
	p := services.NewWaveWebhookParser()
	body := []byte(`{"type":"checkout.session.completed","data":{"id":"cos-1","client_reference":"PAY-9","transaction_id":"Tcos-1","payment_status":"succeeded","checkout_status":"complete"}}`)
	res, err := p.Parse(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if res.Reference != "PAY-9" {
		t.Fatalf("reference from client_reference, got %q", res.Reference)
	}
	if res.ProviderTxnID != "Tcos-1" {
		t.Fatalf("providerTxnID from transaction_id, got %q", res.ProviderTxnID)
	}
	if res.Status != domain.PaymentStatusCompleted {
		t.Fatalf("succeeded → completed, got %q", res.Status)
	}
}

func TestOrangeWebhookParser(t *testing.T) {
	p := services.NewOrangeWebhookParser()
	body := []byte(`{"status":"SUCCESS","order_id":"ORD-9","txnid":"OM-abc","notif_token":"nt"}`)
	res, err := p.Parse(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if res.Reference != "ORD-9" {
		t.Fatalf("reference from order_id, got %q", res.Reference)
	}
	if res.ProviderTxnID != "OM-abc" {
		t.Fatalf("providerTxnID from txnid, got %q", res.ProviderTxnID)
	}
	if res.Status != domain.PaymentStatusCompleted {
		t.Fatalf("SUCCESS → completed, got %q", res.Status)
	}

	// FAILED → failed
	res, _ = p.Parse([]byte(`{"status":"FAILED","order_id":"ORD-10","txnid":"OM-x"}`))
	if res.Status != domain.PaymentStatusFailed {
		t.Fatalf("FAILED → failed, got %q", res.Status)
	}
}

func TestDefaultWebhookParsers_WiresPrimaryRails(t *testing.T) {
	p := services.DefaultWebhookParsers()
	for _, provider := range []string{
		string(domain.PaymentProviderMock),
		string(domain.PaymentProviderWave),
		string(domain.PaymentProviderOrangeMoney),
	} {
		if p[provider] == nil {
			t.Fatalf("provider %q must have a webhook parser wired", provider)
		}
	}
}
