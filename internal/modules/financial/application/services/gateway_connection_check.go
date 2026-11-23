package services

import (
	"context"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// gateway_connection_check.go — "test connection" for a tenant's payment
// gateway credential: each provider proves its credentials with calls that
// change nothing, reported step by step so the agency sees which item is wrong.

// ConnectionCheck is one step of a connection test. Step and Code are stable
// machine values the client localizes; Detail is the provider's own message.
type ConnectionCheck struct {
	Step   string `json:"step"`
	OK     bool   `json:"ok"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Connection-check codes shared by providers.
const (
	ConnectionCodeInvalidCredentials = "invalid_credentials" // 401: client id/secret, token or certificate
	ConnectionCodeMissingPermission  = "missing_permission"  // 403: API key or scope
	ConnectionCodeNotFound           = "endpoint_not_found"  // 404 on a resource that must exist
	ConnectionCodeUnreachable        = "unreachable"         // network / TLS failure
	ConnectionCodeMisconfigured      = "misconfigured"       // a required setting is missing or invalid
	ConnectionCodeUnexpected         = "unexpected_response" // anything else
	ConnectionCodeNotSupported       = "connection_test_not_supported"
)

// ConnectionTester is implemented by gateways that can test their credentials.
type ConnectionTester interface {
	TestConnection(ctx context.Context) []ConnectionCheck
}

// CredentialGatewayBuilder builds a gateway from a credential whether or not it
// is enabled yet (a connection test runs before enabling). Implemented by the
// gateway resolver.
type CredentialGatewayBuilder interface {
	BuildFromCredential(cred *domain.PaymentProviderCredential) (PaymentGateway, error)
}

// ConnectionTestResult is the outcome of testing one credential.
type ConnectionTestResult struct {
	Provider    domain.PaymentProvider     `json:"provider"`
	Environment domain.ProviderEnvironment `json:"environment"`
	OK          bool                       `json:"ok"`
	Checks      []ConnectionCheck          `json:"checks"`
}

// SetGatewayBuilder wires the gateway builder used by TestConnection.
func (s *PaymentProviderCredentialService) SetGatewayBuilder(b CredentialGatewayBuilder) {
	s.gatewayBuilder = b
}

// TestConnection tests the stored credential for provider/environment with the
// provider's own read-only calls. It never changes the credential.
func (s *PaymentProviderCredentialService) TestConnection(ctx context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, environment domain.ProviderEnvironment) (*ConnectionTestResult, error) {
	if environment == "" {
		environment = domain.ProviderEnvironmentSandbox
	}
	cred, err := s.find(ctx, tenantID, provider, environment)
	if err != nil {
		return nil, err
	}
	if cred == nil {
		return nil, domain.ErrProviderNotConfigured
	}
	result := &ConnectionTestResult{Provider: provider, Environment: environment}
	if s.gatewayBuilder == nil {
		result.Checks = []ConnectionCheck{{Step: "gateway", Code: ConnectionCodeNotSupported}}
		return result, nil
	}
	gw, err := s.gatewayBuilder.BuildFromCredential(cred)
	if err != nil {
		result.Checks = []ConnectionCheck{{Step: "configuration", Code: ConnectionCodeMisconfigured, Detail: err.Error()}}
		return result, nil
	}
	tester, ok := gw.(ConnectionTester)
	if !ok {
		result.Checks = []ConnectionCheck{{Step: "gateway", Code: ConnectionCodeNotSupported}}
		return result, nil
	}
	result.Checks = tester.TestConnection(ctx)
	result.OK = len(result.Checks) > 0
	for _, c := range result.Checks {
		if !c.OK {
			result.OK = false
		}
	}
	return result, nil
}
