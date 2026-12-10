package handlers

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestCommissionRuleRequest_Tiers maps the API's tiers (minor-unit bounds, null for
// the open top band, percent rates) onto domain bands and back.
func TestCommissionRuleRequest_Tiers(t *testing.T) {
	upTo := int64(500_000)
	req := commissionRuleRequest{
		Scope: "tenant", Kind: "management", CalcType: "tiered", TierMode: "progressive",
		Tiers: []tierDTO{{UpTo: &upTo, RatePercent: 8}, {RatePercent: 5}},
	}
	rule, err := req.toDomain()
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.CommissionTier{{UpTo: 500_000, RateBP: 800}, {UpTo: 0, RateBP: 500}}
	if len(rule.Tiers) != 2 || rule.Tiers[0] != want[0] || rule.Tiers[1] != want[1] {
		t.Fatalf("tiers = %+v, want %+v", rule.Tiers, want)
	}
	if rule.TierMode != domain.CommissionTierProgressive {
		t.Fatalf("tier mode = %q", rule.TierMode)
	}
	if err := rule.Validate(); err != nil {
		t.Fatalf("valid tiered rule refused: %v", err)
	}

	resp := toResponse(rule)
	if resp.TierMode != "progressive" || len(resp.Tiers) != 2 || resp.Tiers[1].UpTo != nil || *resp.Tiers[0].UpTo != 500_000 || resp.Tiers[0].RatePercent != 8 {
		t.Fatalf("response tiers = %+v mode %q", resp.Tiers, resp.TierMode)
	}
}
