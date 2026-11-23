package modules

import (
	"context"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_link_policy_wiring.go — the agency's payment link settings
// (payments.links.* knobs) and the payment link sent with each rent notice.

const (
	paymentLinksAutoSendKey = "payments.links.auto_send_with_notice"
	paymentLinksChannelKey  = "payments.links.channel"
	paymentLinksValidityKey = "payments.links.manual_validity_hours"
)

// paymentLinkPolicyAdapter reads the agency's overrides of the payment link
// knobs, else the registry defaults.
type paymentLinkPolicyAdapter struct{ snap configSnapshotReader }

var _ financialServices.PaymentLinkPolicyReader = paymentLinkPolicyAdapter{}

func (a paymentLinkPolicyAdapter) PaymentLinkPolicy(ctx context.Context, tenantID sharedDomain.ID) financialServices.PaymentLinkPolicy {
	value := func(key string) any {
		if a.snap != nil {
			if snap, err := a.snap.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
				if v, ok := snap.Override(key); ok {
					return v
				}
			}
		}
		if d, ok := customizations.Def(key); ok {
			return d.Default
		}
		return nil
	}
	p := financialServices.DefaultPaymentLinkPolicy()
	if b, ok := value(paymentLinksAutoSendKey).(bool); ok {
		p.AutoSendWithNotice = b
	}
	if ch, ok := value(paymentLinksChannelKey).(string); ok && ch != "" {
		p.Channel = ch
	}
	if h := intOf(value(paymentLinksValidityKey)); h > 0 {
		p.ManualValidity = time.Duration(h) * time.Hour
	}
	return p
}

// leaseGraceDaysAdapter resolves a lease's grace period through the lease's
// effective payment profile (platform → country → agency → lease).
type leaseGraceDaysAdapter struct {
	leases   rentalDomain.LeaseRepository
	profiles *rentalServices.LeaseEffectiveProfileResolver
}

var _ financialServices.LeaseGraceDaysReader = leaseGraceDaysAdapter{}

func (a leaseGraceDaysAdapter) GraceDays(ctx context.Context, tenantID, leaseID sharedDomain.ID) int {
	if a.leases == nil {
		return rentalDomain.DefaultPaymentProfile().EffectiveGraceDays()
	}
	lease, err := a.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil || lease == nil {
		return rentalDomain.DefaultPaymentProfile().EffectiveGraceDays()
	}
	if a.profiles == nil {
		return rentalDomain.DefaultPaymentProfile().EffectiveGraceDays()
	}
	return a.profiles.ResolveForLease(ctx, lease).EffectiveGraceDays()
}

// rentNoticeLinkSender adapts the financial RentNoticePaymentLinks to the
// statement handler's port. The sender is set in the route phase (when the
// delivery channels exist); until then nothing is sent.
type rentNoticeLinkSender struct{ m *FinancialModule }

func (s rentNoticeLinkSender) SendForInvoice(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (any, error) {
	if s.m == nil {
		return nil, financialServices.ErrRentNoticeLinkSkipped{Reason: "payment links not wired yet"}
	}
	links := s.m.rentNoticeLinks.Load()
	if links == nil {
		return nil, financialServices.ErrRentNoticeLinkSkipped{Reason: "payment links not wired yet"}
	}
	return links.SendForInvoice(ctx, tenantID, invoiceID)
}

func (rentNoticeLinkSender) IsSkipped(err error) bool {
	return financialServices.IsRentNoticeLinkSkipped(err)
}
