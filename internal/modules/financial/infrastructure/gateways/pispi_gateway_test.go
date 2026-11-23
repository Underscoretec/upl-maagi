package gateways

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakePISPI is a local stand-in for the PI-SPI API Business, built from the
// assumptions in pispi_contract.go. When the sandbox confirms or contradicts an
// assumption, change it here together with the contract file.
type fakePISPI struct {
	srv         *httptest.Server
	tokenCalls  atomic.Int32
	mu          sync.Mutex
	requests    map[string]map[string]interface{} // txId → stored request
	lastBody    map[string]interface{}
	forceStatus int // when set, API calls answer this status
}

const (
	fakeClientID     = "client-1"
	fakeClientSecret = "secret-1"
	fakeAPIKey       = "api-key-1"
	fakeParticipant  = "CI001"
	fakeToken        = "token-abc"
	fakePayeeSHID    = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
)

func newFakePISPI(t *testing.T) *fakePISPI {
	t.Helper()
	f := &fakePISPI{requests: map[string]map[string]interface{}{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		f.tokenCalls.Add(1)
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("client_id") != fakeClientID ||
			r.Form.Get("client_secret") != fakeClientSecret {
			problem(w, http.StatusUnauthorized, "", "invalid_client")
			return
		}
		for _, s := range pispiScopes {
			if !strings.Contains(r.Form.Get("scope"), s) {
				problem(w, http.StatusBadRequest, "", "missing scope "+s)
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"access_token": fakeToken, "expires_in": 3600})
	})
	api := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if f.forceStatus != 0 {
				problem(w, f.forceStatus, "", "forced")
				return
			}
			if r.Header.Get("Authorization") != "Bearer "+fakeToken {
				problem(w, http.StatusUnauthorized, "", "bad token")
				return
			}
			if r.Header.Get(pispiAPIKeyHeader) != fakeAPIKey {
				problem(w, http.StatusForbidden, "", "bad api key")
				return
			}
			h(w, r)
		}
	}
	prefix := "/" + fakeParticipant
	mux.HandleFunc(prefix+pispiRequestsPath, api(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.lastBody = body
		tx, _ := body["txId"].(string)
		if _, dup := f.requests[tx]; dup {
			problem(w, http.StatusConflict, pispiDuplicateReason, "txId already received")
			return
		}
		f.requests[tx] = map[string]interface{}{"txId": tx, "statut": "INITIE", "end2endId": "E2E-" + tx}
		writeJSON(w, http.StatusCreated, f.requests[tx])
	}))
	mux.HandleFunc(prefix+pispiRequestsPath+"/", api(func(w http.ResponseWriter, r *http.Request) {
		tx := strings.TrimPrefix(r.URL.Path, prefix+pispiRequestsPath+"/")
		f.mu.Lock()
		defer f.mu.Unlock()
		req, ok := f.requests[tx]
		if !ok {
			problem(w, http.StatusNotFound, "", "unknown txId")
			return
		}
		writeJSON(w, http.StatusOK, req)
	}))
	mux.HandleFunc(prefix+pispiWebhooksPath, api(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, []interface{}{})
	}))
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakePISPI) setStatus(tx, statut, reason string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests[tx]["statut"] = statut
	if reason != "" {
		f.requests[tx]["statutRaison"] = reason
	}
}

func problem(w http.ResponseWriter, status int, code, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": status, "title": http.StatusText(status), "detail": detail, "code": code})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (f *fakePISPI) config() ProviderConfig {
	return ProviderConfig{
		Environment:   "sandbox",
		BaseURL:       f.srv.URL,
		MerchantID:    fakePayeeSHID,
		APIKey:        fakeAPIKey,
		SecretKey:     fakeClientSecret,
		WebhookSecret: "wh-secret",
		Settings: map[string]string{
			domain.PISPIFieldClientID:        fakeClientID,
			domain.PISPIFieldTokenURL:        f.srv.URL + "/oauth/token",
			domain.PISPIFieldParticipantCode: fakeParticipant,
		},
	}
}

func newRealGateway(t *testing.T, cfg ProviderConfig) *PISPIGateway {
	t.Helper()
	gw, err := PISPIAdapterFactory(cfg, AdapterDeps{})
	if err != nil {
		t.Fatalf("factory: %v", err)
	}
	return gw.(*PISPIGateway)
}

func rtp(ref string, amount int64) services.PaymentRequest {
	return services.PaymentRequest{
		Reference: ref, PayerAlias: "9b2e6c1a-0d4f-4b7a-9c3e-2f1a5b6c7d8e", Description: "Loyer novembre",
		Amount: sharedDomain.Money{Amount: amount, Currency: "XOF"},
	}
}

func resetTokenCache() {
	pispiTokens.Lock()
	pispiTokens.m = map[string]cachedPISPIToken{}
	pispiTokens.Unlock()
}

func TestPISPIGateway_RequestToPayAndReadBack(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	gw := newRealGateway(t, f.config())
	ctx := context.Background()

	res, err := gw.ProcessPayment(ctx, rtp("PAY_1", 75000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.ExternalID != "PAY_1" || res.Status != domain.PaymentStatusProcessing || res.RedirectURL != "" {
		t.Fatalf("unexpected result %+v", res)
	}
	// The request body follows the contract.
	b := f.lastBody
	if b["txId"] != "PAY_1" || b["payeAlias"] != fakePayeeSHID || b["montant"].(float64) != 75000 ||
		b["categorie"] != pispiCategoryRent || b["motif"] != "Loyer novembre" {
		t.Fatalf("request body = %v", b)
	}

	st, err := gw.GetPaymentStatus(ctx, "PAY_1")
	if err != nil || st.Status != domain.PaymentStatusProcessing {
		t.Fatalf("pending read-back = %+v, %v", st, err)
	}
	f.setStatus("PAY_1", "IRREVOCABLE", "")
	if st, _ := gw.GetPaymentStatus(ctx, "PAY_1"); st.Status != domain.PaymentStatusCompleted || st.ProcessedAt == nil {
		t.Fatalf("irrevocable read-back = %+v", st)
	}
	f.setStatus("PAY_1", "REJETE", "AC04")
	if st, _ := gw.GetPaymentStatus(ctx, "PAY_1"); st.Status != domain.PaymentStatusFailed || st.FailureReason != "AC04" {
		t.Fatalf("rejected read-back = %+v", st)
	}

	// One token for all those calls (cached).
	if n := f.tokenCalls.Load(); n != 1 {
		t.Fatalf("token fetched %d times, want 1", n)
	}
}

func TestPISPIGateway_RetryWithSameTxIdIsNotAnError(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	gw := newRealGateway(t, f.config())
	if _, err := gw.ProcessPayment(context.Background(), rtp("PAY_DUP", 1000)); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := gw.ProcessPayment(context.Background(), rtp("PAY_DUP", 1000)); err != nil {
		t.Fatalf("a retry with the same txId (409 / DU03) must not fail: %v", err)
	}
}

func TestPISPIGateway_UnknownRequestReadsAsProcessing(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	st, err := newRealGateway(t, f.config()).GetPaymentStatus(context.Background(), "PAY_NOT_YET_VISIBLE")
	if err != nil || st.Status != domain.PaymentStatusProcessing {
		t.Fatalf("404 must read as processing: %+v, %v", st, err)
	}
}

func TestPISPIGateway_RefusesBadAmountsAndConfig(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	gw := newRealGateway(t, f.config())
	usd := rtp("PAY_USD", 1000)
	usd.Amount.Currency = "USD"
	if _, err := gw.ProcessPayment(context.Background(), usd); err == nil {
		t.Errorf("PI-SPI settles XOF only")
	}
	if _, err := gw.ProcessPayment(context.Background(), rtp("PAY_ZERO", 0)); err == nil {
		t.Errorf("a zero amount must be refused")
	}

	incomplete := f.config()
	delete(incomplete.Settings, domain.PISPIFieldTokenURL)
	if _, err := PISPIAdapterFactory(incomplete, AdapterDeps{}); err == nil || !strings.Contains(err.Error(), "token_url") {
		t.Errorf("missing token_url must be reported, got %v", err)
	}
	live := f.config()
	live.Environment = "live"
	if _, err := PISPIAdapterFactory(live, AdapterDeps{}); err == nil || !strings.Contains(err.Error(), "client_certificate") {
		t.Errorf("live without certificate must be refused, got %v", err)
	}
}

func TestPISPIGateway_TestConnection(t *testing.T) {
	codes := func(cs []services.ConnectionCheck) map[string]string {
		out := map[string]string{}
		for _, c := range cs {
			if c.OK {
				out[c.Step] = "ok"
			} else {
				out[c.Step] = c.Code
			}
		}
		return out
	}
	t.Run("all good", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		got := codes(newRealGateway(t, f.config()).TestConnection(context.Background()))
		want := map[string]string{"token": "ok", "api": "ok", "payee_alias": "ok"}
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("checks = %v, want %v", got, want)
			}
		}
	})
	t.Run("wrong client secret", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		cfg := f.config()
		cfg.SecretKey = "wrong"
		got := codes(newRealGateway(t, cfg).TestConnection(context.Background()))
		if got["token"] != services.ConnectionCodeInvalidCredentials || got["api"] != "skipped" {
			t.Fatalf("checks = %v", got)
		}
	})
	t.Run("wrong api key", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		cfg := f.config()
		cfg.APIKey = "wrong"
		got := codes(newRealGateway(t, cfg).TestConnection(context.Background()))
		if got["token"] != "ok" || got["api"] != services.ConnectionCodeMissingPermission {
			t.Fatalf("checks = %v", got)
		}
	})
	t.Run("wrong participant code", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		cfg := f.config()
		cfg.Settings[domain.PISPIFieldParticipantCode] = "XX999"
		got := codes(newRealGateway(t, cfg).TestConnection(context.Background()))
		if got["api"] != services.ConnectionCodeNotFound {
			t.Fatalf("checks = %v", got)
		}
	})
	t.Run("payee alias is not a SHID", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		cfg := f.config()
		cfg.MerchantID = "CI1010010100123456789012345"
		got := codes(newRealGateway(t, cfg).TestConnection(context.Background()))
		if got["payee_alias"] != services.ConnectionCodeMisconfigured {
			t.Fatalf("checks = %v", got)
		}
	})
	t.Run("server unreachable", func(t *testing.T) {
		resetTokenCache()
		f := newFakePISPI(t)
		cfg := f.config()
		f.srv.Close()
		got := codes(newRealGateway(t, cfg).TestConnection(context.Background()))
		if got["token"] != services.ConnectionCodeUnreachable {
			t.Fatalf("checks = %v", got)
		}
	})
}

func TestPISPIGateway_UnauthorizedDropsCachedToken(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	gw := newRealGateway(t, f.config())
	if _, err := gw.ProcessPayment(context.Background(), rtp("PAY_A", 1000)); err != nil {
		t.Fatalf("process: %v", err)
	}
	f.forceStatus = http.StatusUnauthorized
	if _, err := gw.GetPaymentStatus(context.Background(), "PAY_A"); err == nil {
		t.Fatalf("a 401 must surface")
	}
	f.forceStatus = 0
	if _, err := gw.GetPaymentStatus(context.Background(), "PAY_A"); err != nil {
		t.Fatalf("after a 401 a fresh token must be fetched: %v", err)
	}
	if n := f.tokenCalls.Load(); n != 2 {
		t.Fatalf("token fetched %d times, want 2", n)
	}
}

func TestPISPIGateway_WebhookSignature(t *testing.T) {
	resetTokenCache()
	f := newFakePISPI(t)
	gw := newRealGateway(t, f.config())
	body := []byte(`{"data":[{"txId":"PAY_1"}]}`)
	if err := gw.ValidateWebhook(body, signPISPI("wh-secret", body)); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := gw.ValidateWebhook(body, signPISPI("other", body)); err == nil {
		t.Fatalf("a signature with another secret must fail")
	}
}
