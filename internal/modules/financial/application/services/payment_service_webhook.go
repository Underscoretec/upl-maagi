package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_service_webhook.go — PaymentService webhook processing: parse the
// provider body (single event or batch), resolve the tenant from our payment
// reference, verify the signature with that tenant's credentials, read the
// status back when the provider requires it (PI-SPI), then settle-then-post.

// ProcessWebhook verifies and applies a provider webhook. Because webhooks are
// UNAUTHENTICATED, the tenant is resolved from OUR payment reference echoed in the
// payload (not a caller-supplied tenant), the signature is validated against the
// tenant's own credentials BEFORE any state change, and only a terminal status
// flips the payment. This replaces the previous placeholder-tenant path.
func (s *PaymentService) ProcessWebhook(ctx context.Context, provider string, payload []byte, signature string) (*WebhookEvent, error) {
	s.logger.Info("Processing payment webhook", sharedDomain.Field{Key: "provider", Value: provider})

	// 1. Parse the provider payload into a normalized result (no tenant needed yet).
	parser := s.webhookParserFor(provider)
	if parser == nil {
		return nil, sharedDomain.NewDomainError("unsupported_webhook_provider", "unsupported webhook provider: "+provider)
	}
	// Batch providers (PI-SPI) can carry several events in one body: process each.
	if batch, ok := parser.(BatchWebhookParser); ok {
		results, err := batch.ParseBatch(payload)
		if err != nil {
			return nil, sharedDomain.NewDomainError("invalid_webhook_payload", err.Error())
		}
		return s.processWebhookBatch(ctx, provider, payload, signature, results)
	}

	parsed, err := parser.Parse(payload)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_webhook_payload", err.Error())
	}
	return s.processWebhookResult(ctx, provider, payload, signature, parsed)
}

// processWebhookBatch applies every event of a batch webhook. An event whose
// reference matches no payment is acknowledged and skipped, so the provider does
// not retry it forever; any other error fails the whole batch, which the provider
// retries (processing is idempotent: a settled payment is left as it is).
func (s *PaymentService) processWebhookBatch(ctx context.Context, provider string, payload []byte, signature string, results []*WebhookParseResult) (*WebhookEvent, error) {
	var last *WebhookEvent
	for _, parsed := range results {
		ev, err := s.processWebhookResult(ctx, provider, payload, signature, parsed)
		if err != nil {
			if de, ok := err.(*sharedDomain.DomainError); ok && de.Type == "payment_not_found" {
				s.logger.Warn("Webhook event for an unknown payment acknowledged",
					sharedDomain.Field{Key: "provider", Value: provider},
					sharedDomain.Field{Key: "reference", Value: parsed.Reference})
				continue
			}
			return nil, err
		}
		last = ev
	}
	if last == nil {
		return &WebhookEvent{
			EventID:     sharedDomain.NewID().String(),
			Processed:   false,
			ProcessedAt: time.Now(),
			Message:     "No known payment in webhook",
		}, nil
	}
	return last, nil
}

// processWebhookResult applies one normalized webhook event: resolve the tenant
// from our reference, verify the signature with that tenant's credentials, then
// update the payment (settle-then-post on completion).
func (s *PaymentService) processWebhookResult(ctx context.Context, provider string, payload []byte, signature string, parsed *WebhookParseResult) (*WebhookEvent, error) {
	if parsed.Reference == "" {
		return nil, sharedDomain.NewDomainError("payment_not_found", "webhook carries no payment reference")
	}

	// 2. Resolve the owning tenant from our reference (SECURITY DEFINER; no RLS ctx).
	if s.webhookTenant == nil {
		return nil, sharedDomain.NewDomainError("webhook_not_configured", "webhook tenant resolver not configured")
	}
	tenantID, paymentID, err := s.webhookTenant.TenantForPaymentReference(ctx, parsed.Reference)
	if err != nil {
		return nil, sharedDomain.NewDomainError("payment_not_found", "no payment for reference "+parsed.Reference)
	}

	// 3. From here on, scope everything to the resolved tenant.
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)

	// 4. Validate the signature against the tenant's gateway BEFORE any state change.
	gateway, err := s.webhookGatewayFor(ctx, provider, tenantID)
	if err != nil {
		return nil, err
	}
	if err := gateway.ValidateWebhook(payload, signature); err != nil {
		return nil, sharedDomain.NewDomainError("webhook_verification_failed", err.Error())
	}

	// 5. Load the payment under the tenant's RLS scope and apply the update.
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, sharedDomain.NewDomainError("payment_not_found", "payment not found: "+paymentID.String())
	}

	// Read-back providers (PI-SPI): the webhook is only a cue. A payment already
	// settled or closed is left as it is; otherwise the status that counts is the
	// one read from the provider with the tenant's credentials.
	if parsed.ReadBack {
		if isTerminalPaymentStatus(payment.Status) {
			return &WebhookEvent{
				EventID: sharedDomain.NewID().String(), PaymentID: payment.ID, TenantID: tenantID,
				EventType: parsed.EventType, Processed: true, ProcessedAt: time.Now(),
				Message: "Payment already final",
			}, nil
		}
		externalID := payment.ExternalReference
		if externalID == "" {
			externalID = parsed.Reference
		}
		read, rErr := gateway.GetPaymentStatus(ctx, externalID)
		if rErr != nil {
			return nil, fmt.Errorf("read back payment %s from %s: %w", parsed.Reference, provider, rErr)
		}
		parsed.Status = ""
		if read != nil && isTerminalPaymentStatus(read.Status) {
			parsed.Status = read.Status
			if read.FailureReason != "" {
				payment.FailureReason = read.FailureReason
			}
		}
	}

	if parsed.ProviderTxnID != "" {
		payment.ExternalReference = parsed.ProviderTxnID
	}
	providerMap := map[string]interface{}{
		"provider_id":     parsed.ProviderTxnID,
		"last_event_type": parsed.EventType,
		"webhook_event":   parsed.Raw,
	}
	if jsonBytes, jErr := json.Marshal(providerMap); jErr == nil {
		payment.SetProviderDetails(domain.PaymentProviderDetails{
			ProviderID:   parsed.ProviderTxnID,
			ProviderData: sharedDomain.JSONRaw(jsonBytes),
		})
	}

	handled := parsed.Status != ""
	if handled {
		if err := payment.UpdateStatus(parsed.Status, &systemUser, "Updated via webhook", parsed.EventType); err != nil {
			// If the transition is disallowed because status is unchanged, ignore.
			if domainErr, ok := err.(*sharedDomain.DomainError); !ok || domainErr.Type != "status_unchanged" {
				return nil, err
			}
		}
	}

	// Settle-then-post (P0-3): when the payment SETTLES, persist the status flip
	// and enqueue PaymentCompletedEvent in the SAME tx, so a crash can never leave a
	// completed payment without its ledger event. A durable handler
	// (PaymentCompletedLedgerHandler) posts the ledger idempotently. Pending /
	// non-terminal callbacks enqueue nothing — no money is recognized before
	// settlement. Falls back to a plain update only if the tx/outbox aren't wired.
	if handled && parsed.Status == domain.PaymentStatusCompleted {
		if err := s.persistSettledPayment(ctx, payment, tenantID); err != nil {
			return nil, err
		}
	} else {
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return nil, err
		}
	}

	updated := domain.PaymentStatus("")
	if handled {
		updated = parsed.Status
	}
	return &WebhookEvent{
		EventID:       sharedDomain.NewID().String(),
		PaymentID:     payment.ID,
		TenantID:      tenantID,
		EventType:     parsed.EventType,
		Processed:     true,
		ProcessedAt:   time.Now(),
		Message:       "Webhook processed",
		UpdatedStatus: updated,
	}, nil
}

// webhookParserFor returns the parser registered for a provider (nil if none).
func (s *PaymentService) webhookParserFor(provider string) WebhookParser {
	if s.webhookParsers == nil {
		return nil
	}
	return s.webhookParsers[provider]
}

// webhookGatewayFor returns the gateway used to VALIDATE a provider's webhook.
// Mobile-money providers resolve per-tenant credentials via the GatewayResolver
// (trying live then sandbox); other providers (Stripe) use the legacy registry.
func (s *PaymentService) webhookGatewayFor(ctx context.Context, provider string, tenantID sharedDomain.ID) (PaymentGateway, error) {
	if s.gatewayResolver != nil && domain.IsValidPaymentProvider(provider) {
		p := domain.PaymentProvider(provider)
		for _, env := range []domain.ProviderEnvironment{domain.ProviderEnvironmentLive, domain.ProviderEnvironmentSandbox} {
			gw, err := s.gatewayResolver.For(ctx, tenantID, p, env)
			if err == nil {
				return gw, nil
			}
			if !errors.Is(err, domain.ErrProviderNotConfigured) {
				return nil, err
			}
		}
		return nil, domain.ErrProviderNotConfigured
	}
	gw, ok := s.paymentGateways[provider]
	if !ok {
		return nil, fmt.Errorf("unsupported webhook provider: %s", provider)
	}
	return gw, nil
}
