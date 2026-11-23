package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// LegacyCommissionReader yields the single legacy-sourced rule for a lease's scope
// chain, synthesised from the pre-resolver columns (the engagement's commission,
// else the owner default). It returns nil when the legacy sources carry no
// commission for the chain.
//
// This is the strangler bridge (see commission-resolution.md §14): it lets every
// consumer resolve through CommissionResolver while the authoritative data still
// lives in the old columns — so a consumer can be converted with no data migration
// first. Once G4 backfills commission_rules, the bridge is removed and consumers
// read the authored rules directly.
type LegacyCommissionReader interface {
	LegacyRule(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) (*domain.CommissionRule, error)
}

// CompositeCommissionRuleReader satisfies CommissionRuleReader by preferring
// authored commission_rules and falling back to the synthesised legacy rule only
// when no authored rule applies to the chain. An explicit authored rule therefore
// always wins over the legacy default, and — critically for behaviour-preservation
// — authored and legacy are never mixed: if any authored rule matches the chain
// the legacy rule is withheld, so converting a consumer reproduces exactly today's
// legacy resolution until a real rule is authored for that lease.
type CompositeCommissionRuleReader struct {
	authored CommissionRuleReader
	legacy   LegacyCommissionReader
}

// NewCompositeCommissionRuleReader wraps the authored-rule reader (the pgx repo
// over financial.commission_rules) with the legacy bridge.
func NewCompositeCommissionRuleReader(authored CommissionRuleReader, legacy LegacyCommissionReader) *CompositeCommissionRuleReader {
	return &CompositeCommissionRuleReader{authored: authored, legacy: legacy}
}

// InEffectRules returns the authored rules for the chain; only when none of them
// actually applies (in effect at asOf and on the chain) does it append the legacy
// rule. The resolver then picks the most specific of whatever set it gets.
func (c *CompositeCommissionRuleReader) InEffectRules(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) ([]*domain.CommissionRule, error) {
	authored, err := c.authored.InEffectRules(ctx, tenantID, chain, kind, asOf)
	if err != nil {
		return nil, err
	}
	for _, r := range authored {
		if r != nil && r.InEffect(asOf) && chain.Matches(*r) {
			return authored, nil // an authored rule applies — legacy stays out
		}
	}
	if c.legacy == nil {
		return authored, nil
	}
	legacy, err := c.legacy.LegacyRule(ctx, tenantID, chain, kind, asOf)
	if err != nil {
		return nil, err
	}
	if legacy == nil {
		return authored, nil
	}
	return append(authored, legacy), nil
}
