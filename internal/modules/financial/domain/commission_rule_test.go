package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func mPtr(n int64) *sharedDomain.Money { return &sharedDomain.Money{Amount: n, Currency: "XOF"} }

// bands is the canonical flat-by-band schedule used by the tiered tests:
// <=500000 -> 5%, <=1000000 -> 3%, above -> 2% (the "*" open-ended top band).
func bands() []CommissionTier {
	return []CommissionTier{
		{UpTo: 500_000, RateBP: 500},
		{UpTo: 1_000_000, RateBP: 300},
		{UpTo: 0, RateBP: 200},
	}
}

// TestCommissionRule_Compute pins the per-rule commission math: percentage scales
// with recovery; fixed is prorate-and-capped (the §7 decision); tiered selects the
// band by rentDue (flat-by-band) and applies that rate to the recovered amount.
func TestCommissionRule_Compute(t *testing.T) {
	cases := []struct {
		name      string
		rule      CommissionRule
		recovered int64
		rentDue   int64
		want      int64
	}{
		{"percentage 10% of 300000", CommissionRule{CalcType: CommissionCalcPercentage, RateBP: 1000}, 300_000, 300_000, 30_000},
		{"percentage 2.5% of 400000", CommissionRule{CalcType: CommissionCalcPercentage, RateBP: 250}, 400_000, 400_000, 10_000},
		{"percentage nothing recovered", CommissionRule{CalcType: CommissionCalcPercentage, RateBP: 1000}, 0, 300_000, 0},
		{"fixed full recovery", CommissionRule{CalcType: CommissionCalcFixed, Amount: mPtr(50_000)}, 300_000, 300_000, 50_000},
		{"fixed half recovered -> prorated", CommissionRule{CalcType: CommissionCalcFixed, Amount: mPtr(50_000)}, 150_000, 300_000, 25_000},
		{"fixed overpaid -> capped", CommissionRule{CalcType: CommissionCalcFixed, Amount: mPtr(50_000)}, 450_000, 300_000, 50_000},
		{"fixed nothing recovered", CommissionRule{CalcType: CommissionCalcFixed, Amount: mPtr(50_000)}, 0, 300_000, 0},
		{"fixed zero rentDue", CommissionRule{CalcType: CommissionCalcFixed, Amount: mPtr(50_000)}, 100_000, 0, 0},
		{"fixed nil amount", CommissionRule{CalcType: CommissionCalcFixed}, 300_000, 300_000, 0},
		// tiered flat-by-band: band chosen by rentDue, rate applied to recovered.
		{"tiered low band 5%", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 400_000, 400_000, 20_000},
		{"tiered boundary is inclusive (<=500000 -> 5%)", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 500_000, 500_000, 25_000},
		{"tiered mid band 3%", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 700_000, 700_000, 21_000},
		{"tiered open top band 2%", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 2_000_000, 2_000_000, 40_000},
		{"tiered band by rentDue, rate on recovered (half)", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 200_000, 400_000, 10_000},
		{"tiered empty tiers -> 0", CommissionRule{CalcType: CommissionCalcTiered}, 300_000, 300_000, 0},
		{"tiered zero rentDue -> 0", CommissionRule{CalcType: CommissionCalcTiered, Tiers: bands()}, 300_000, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.rule.Compute(c.recovered, c.rentDue); got != c.want {
				t.Fatalf("Compute(%d, %d) = %d, want %d", c.recovered, c.rentDue, got, c.want)
			}
		})
	}
}

// TestCommissionRule_Validate_Tiered pins the tiered authoring guards: ascending
// bands with exactly one open-ended top band, each rate in (0, 100%].
func TestCommissionRule_Validate_Tiered(t *testing.T) {
	id := sharedDomain.NewID()
	base := func(tiers []CommissionTier) CommissionRule {
		return CommissionRule{
			TenantID: sharedDomain.NewID(), Scope: CommissionScopeEngagement, ScopeID: &id,
			Kind: CommissionKindManagement, CalcType: CommissionCalcTiered, Tiers: tiers,
		}
	}
	cases := []struct {
		name  string
		tiers []CommissionTier
		ok    bool
	}{
		{"valid ascending with open top", bands(), true},
		{"no tiers", nil, false},
		{"no open-ended top band", []CommissionTier{{UpTo: 500_000, RateBP: 500}, {UpTo: 1_000_000, RateBP: 300}}, false},
		{"open band not last", []CommissionTier{{UpTo: 0, RateBP: 200}, {UpTo: 500_000, RateBP: 500}}, false},
		{"not ascending", []CommissionTier{{UpTo: 1_000_000, RateBP: 300}, {UpTo: 500_000, RateBP: 500}, {UpTo: 0, RateBP: 200}}, false},
		{"rate over 100%", []CommissionTier{{UpTo: 500_000, RateBP: 10_001}, {UpTo: 0, RateBP: 200}}, false},
		{"zero rate", []CommissionTier{{UpTo: 500_000, RateBP: 0}, {UpTo: 0, RateBP: 200}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := base(c.tiers).Validate()
			if c.ok && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			if !c.ok && err == nil {
				t.Fatalf("Validate() = nil, want error")
			}
		})
	}
}

// A 0% percentage rule is valid: no commission on that scope.
func TestCommissionRule_ZeroPercentageIsValid(t *testing.T) {
	id := sharedDomain.NewID()
	r := CommissionRule{TenantID: sharedDomain.NewID(), Scope: CommissionScopeLease, ScopeID: &id,
		Kind: CommissionKindManagement, CalcType: CommissionCalcPercentage, RateBP: 0,
		Basis: CommissionBasisMonthlyRent, Trigger: "per_period"}
	if err := r.Validate(); err != nil {
		t.Fatalf("0%% must be valid: %v", err)
	}
	r.RateBP = -1
	if err := r.Validate(); err == nil {
		t.Fatalf("a negative rate must be refused")
	}
}
