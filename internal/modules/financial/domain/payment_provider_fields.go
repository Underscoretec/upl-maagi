package domain

import (
	"net/url"
	"strings"

	sharedDomain "maagi/internal/shared/domain"
)

// payment_provider_fields.go — the platform-defined catalog of provider-specific
// credential fields. The five fixed fields (merchant id, base URL, API key, secret
// key, webhook secret) are columns on every credential; anything beyond them is
// declared here, per provider, and stored in PaymentProviderCredential.Settings
// (non-secret) or .ExtraSecrets (encrypted). The settings API returns this catalog
// so the UI renders the fields; labels are localized client-side from the key.

// ProviderFieldKind tells the UI which input to render and the service how to validate.
type ProviderFieldKind string

const (
	ProviderFieldText ProviderFieldKind = "text"
	ProviderFieldURL  ProviderFieldKind = "url"
	ProviderFieldPEM  ProviderFieldKind = "pem"
)

// ProviderField declares one provider-specific credential field.
type ProviderField struct {
	Key    string            `json:"key"`
	Kind   ProviderFieldKind `json:"kind"`
	Secret bool              `json:"secret"`
	// Required means the provider cannot be enabled without a value.
	Required bool `json:"required"`
	// Environments limits the field to these environments; empty means all.
	Environments []ProviderEnvironment `json:"environments,omitempty"`
}

// appliesTo reports whether the field is used in the given environment.
func (f ProviderField) appliesTo(env ProviderEnvironment) bool {
	if len(f.Environments) == 0 {
		return true
	}
	for _, e := range f.Environments {
		if e == env {
			return true
		}
	}
	return false
}

// PI-SPI field keys.
const (
	PISPIFieldClientID        = "client_id"
	PISPIFieldTokenURL        = "token_url"
	PISPIFieldParticipantCode = "participant_code"
	PISPIFieldClientCert      = "client_certificate"
	PISPIFieldClientKey       = "client_private_key"
)

// ProviderFields returns the provider-specific fields a provider accepts, in
// display order. Providers without extra fields return nil.
func ProviderFields(p PaymentProvider) []ProviderField {
	switch p {
	case PaymentProviderPISPI:
		return []ProviderField{
			{Key: PISPIFieldClientID, Kind: ProviderFieldText, Required: true},
			{Key: PISPIFieldTokenURL, Kind: ProviderFieldURL, Required: true},
			{Key: PISPIFieldParticipantCode, Kind: ProviderFieldText},
			{Key: PISPIFieldClientCert, Kind: ProviderFieldPEM, Secret: true, Required: true,
				Environments: []ProviderEnvironment{ProviderEnvironmentLive}},
			{Key: PISPIFieldClientKey, Kind: ProviderFieldPEM, Secret: true, Required: true,
				Environments: []ProviderEnvironment{ProviderEnvironmentLive}},
		}
	default:
		return nil
	}
}

// ValidateProviderFieldKeys rejects settings or extra-secret keys the provider
// does not declare, and values whose kind does not match (a setting given as a
// secret, or the reverse, or a malformed URL / PEM).
func ValidateProviderFieldKeys(p PaymentProvider, settings, extraSecrets map[string]string, clear []string) error {
	byKey := map[string]ProviderField{}
	for _, f := range ProviderFields(p) {
		byKey[f.Key] = f
	}
	check := func(key, value string, secret bool) error {
		f, ok := byKey[key]
		if !ok || f.Secret != secret {
			return sharedDomain.NewDomainError("invalid_provider_setting", "unknown field for this provider: "+key)
		}
		if value == "" {
			return nil
		}
		switch f.Kind {
		case ProviderFieldURL:
			if u, err := url.Parse(value); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				return sharedDomain.NewDomainError("invalid_provider_setting", "not a valid URL: "+key)
			}
		case ProviderFieldPEM:
			if !strings.Contains(value, "-----BEGIN ") {
				return sharedDomain.NewDomainError("invalid_provider_setting", "not a PEM block: "+key)
			}
		}
		return nil
	}
	for k, v := range settings {
		if err := check(k, v, false); err != nil {
			return err
		}
	}
	for k, v := range extraSecrets {
		if err := check(k, v, true); err != nil {
			return err
		}
	}
	for _, k := range clear {
		if err := check(k, "", true); err != nil {
			return err
		}
	}
	return nil
}

// MissingRequiredProviderFields returns the keys of required fields that have no
// value for the credential's environment. An enabled credential must have none.
func MissingRequiredProviderFields(c *PaymentProviderCredential) []string {
	var missing []string
	for _, f := range ProviderFields(c.Provider) {
		if !f.Required || !f.appliesTo(c.Environment) {
			continue
		}
		v := c.Settings[f.Key]
		if f.Secret {
			v = c.ExtraSecrets[f.Key]
		}
		if strings.TrimSpace(v) == "" {
			missing = append(missing, f.Key)
		}
	}
	return missing
}
