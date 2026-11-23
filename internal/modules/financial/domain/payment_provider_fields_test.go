package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func pispiCred(env ProviderEnvironment) *PaymentProviderCredential {
	c, _ := NewPaymentProviderCredential(sharedDomain.NewID(), sharedDomain.NewID(), PaymentProviderPISPI, env, "agency-shid", "https://sandbox.pispi.test")
	return c
}

func TestProviderFields_OnlyPISPIDeclaresExtraFields(t *testing.T) {
	for _, p := range []PaymentProvider{PaymentProviderWave, PaymentProviderOrangeMoney, PaymentProviderMTNMoney, PaymentProviderMock} {
		if f := ProviderFields(p); len(f) != 0 {
			t.Errorf("%s should declare no extra fields, got %v", p, f)
		}
	}
	if len(ProviderFields(PaymentProviderPISPI)) == 0 {
		t.Fatalf("pispi must declare its fields")
	}
}

func TestValidateProviderFieldKeys(t *testing.T) {
	cases := []struct {
		name     string
		provider PaymentProvider
		settings map[string]string
		secrets  map[string]string
		clear    []string
		wantErr  bool
	}{
		{"declared setting", PaymentProviderPISPI, map[string]string{PISPIFieldClientID: "abc"}, nil, nil, false},
		{"valid token url", PaymentProviderPISPI, map[string]string{PISPIFieldTokenURL: "https://auth.pispi.test/token"}, nil, nil, false},
		{"bad token url", PaymentProviderPISPI, map[string]string{PISPIFieldTokenURL: "not a url"}, nil, nil, true},
		{"unknown setting", PaymentProviderPISPI, map[string]string{"colour": "blue"}, nil, nil, true},
		{"secret sent as a setting", PaymentProviderPISPI, map[string]string{PISPIFieldClientCert: "x"}, nil, nil, true},
		{"setting sent as a secret", PaymentProviderPISPI, nil, map[string]string{PISPIFieldClientID: "x"}, nil, true},
		{"pem secret", PaymentProviderPISPI, nil, map[string]string{PISPIFieldClientCert: "-----BEGIN CERTIFICATE-----\nMII\n-----END CERTIFICATE-----"}, nil, false},
		{"not a pem", PaymentProviderPISPI, nil, map[string]string{PISPIFieldClientKey: "hunter2"}, nil, true},
		{"clear a declared secret", PaymentProviderPISPI, nil, nil, []string{PISPIFieldClientKey}, false},
		{"clear an unknown key", PaymentProviderPISPI, nil, nil, []string{"nope"}, true},
		{"wave takes no extra fields", PaymentProviderWave, map[string]string{"client_id": "x"}, nil, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateProviderFieldKeys(tc.provider, tc.settings, tc.secrets, tc.clear)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestMissingRequiredProviderFields_ByEnvironment(t *testing.T) {
	sandbox := pispiCred(ProviderEnvironmentSandbox)
	if got := MissingRequiredProviderFields(sandbox); len(got) != 2 || got[0] != PISPIFieldClientID || got[1] != PISPIFieldTokenURL {
		t.Fatalf("sandbox without client_id and token_url: got %v", got)
	}
	sandbox.Settings = map[string]string{PISPIFieldClientID: "abc", PISPIFieldTokenURL: "https://auth.pispi.test/token"}
	if got := MissingRequiredProviderFields(sandbox); len(got) != 0 {
		t.Fatalf("sandbox needs no certificate: got %v", got)
	}

	live := pispiCred(ProviderEnvironmentLive)
	live.Settings = map[string]string{PISPIFieldClientID: "abc", PISPIFieldTokenURL: "https://auth.pispi.test/token"}
	if got := MissingRequiredProviderFields(live); len(got) != 2 {
		t.Fatalf("live needs the certificate and key: got %v", got)
	}
}

func TestSetExtraSecrets_KeepReplaceClear(t *testing.T) {
	c := pispiCred(ProviderEnvironmentLive)
	by := sharedDomain.NewID()
	c.SetExtraSecrets(map[string]string{PISPIFieldClientCert: "cert-1", PISPIFieldClientKey: "key-1"}, nil, by)
	if c.RotatedAt == nil {
		t.Fatalf("setting secrets must mark the row rotated")
	}
	rotated := *c.RotatedAt

	// Empty keeps, a new value replaces.
	c.SetExtraSecrets(map[string]string{PISPIFieldClientCert: "", PISPIFieldClientKey: "key-2"}, nil, by)
	if c.ExtraSecrets[PISPIFieldClientCert] != "cert-1" || c.ExtraSecrets[PISPIFieldClientKey] != "key-2" {
		t.Fatalf("keep/replace failed: %v", c.ExtraSecrets)
	}

	// Clear removes.
	c.SetExtraSecrets(nil, []string{PISPIFieldClientKey}, by)
	if _, ok := c.ExtraSecrets[PISPIFieldClientKey]; ok {
		t.Fatalf("clear did not remove the key")
	}

	// No change leaves the rotation time alone.
	before := *c.RotatedAt
	c.SetExtraSecrets(map[string]string{PISPIFieldClientCert: "cert-1"}, nil, by)
	if !c.RotatedAt.Equal(before) || c.RotatedAt.Before(rotated) {
		t.Fatalf("an unchanged value must not rotate")
	}
}
