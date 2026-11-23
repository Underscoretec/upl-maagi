package processors

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
)

func TestParseCommissionValue(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		nilOut bool
		calc   string
		rateBP int
		amount int64
		tiers  int
	}{
		{name: "bare percentage", in: "10", calc: "percentage", rateBP: 1000},
		{name: "pct prefix with decimal", in: "pct:7.5", calc: "percentage", rateBP: 750},
		{name: "fixed", in: "fixed:40000", calc: "fixed", amount: 40000},
		{name: "tiered three bands", in: "tiered:500000@5;1000000@3;*@2", calc: "tiered", tiers: 3},
		{name: "empty", in: "", nilOut: true},
		{name: "garbage", in: "garbage", nilOut: true},
		{name: "fixed non-numeric", in: "fixed:abc", nilOut: true},
		{name: "fixed negative", in: "fixed:-5", nilOut: true},
		{name: "tiered empty", in: "tiered:", nilOut: true},
		{name: "tiered malformed segment", in: "tiered:500000;*@2", nilOut: true},
		{name: "zero percentage (no commission)", in: "0", calc: "percentage"},
		{name: "zero with pct prefix", in: "pct:0", calc: "percentage"},
		{name: "negative percentage", in: "-5", nilOut: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parseCommissionValue(c.in, "XOF")
			if c.nilOut {
				if got != nil {
					t.Fatalf("parseCommissionValue(%q) = %+v, want nil", c.in, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("parseCommissionValue(%q) = nil, want non-nil", c.in)
			}
			if got.CalcType != c.calc {
				t.Fatalf("CalcType = %q, want %q", got.CalcType, c.calc)
			}
			if c.rateBP != 0 && got.RateBP != c.rateBP {
				t.Fatalf("RateBP = %d, want %d", got.RateBP, c.rateBP)
			}
			if c.amount != 0 && got.AmountMinor != c.amount {
				t.Fatalf("AmountMinor = %d, want %d", got.AmountMinor, c.amount)
			}
			if c.tiers != 0 && len(got.Tiers) != c.tiers {
				t.Fatalf("Tiers = %d, want %d", len(got.Tiers), c.tiers)
			}
		})
	}
}

func TestValidateCommissionCell(t *testing.T) {
	cases := []struct {
		name  string
		value string
		ok    bool
	}{
		{"empty is valid", "", true},
		{"bare percentage", "10", true},
		{"pct prefix", "pct:7.5", true},
		{"fixed", "fixed:40000", true},
		{"tiered valid", "tiered:500000@5;1000000@3;*@2", true},
		{"percentage over 100", "150", false},
		{"garbage", "garbage", false},
		{"tiered not ascending", "tiered:1000000@3;500000@5;*@2", false},
		{"tiered no open band", "tiered:500000@5;1000000@3", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := validateCommissionCell("rental_commission_rate", c.value)
			if c.ok && ve != nil {
				t.Fatalf("validateCommissionCell(%q) = %v, want nil", c.value, ve)
			}
			if !c.ok && ve == nil {
				t.Fatalf("validateCommissionCell(%q) = nil, want error", c.value)
			}
		})
	}
}

func TestCommissionInputDisplayRate(t *testing.T) {
	if dr := parseCommissionValue("12.5", "XOF").displayRate(); dr == nil || *dr != 12.5 {
		t.Fatalf("percentage displayRate = %v, want 12.5", dr)
	}
	if dr := parseCommissionValue("fixed:40000", "XOF").displayRate(); dr != nil {
		t.Fatalf("fixed displayRate = %v, want nil", dr)
	}
	if dr := parseCommissionValue("tiered:500000@5;*@2", "XOF").displayRate(); dr != nil {
		t.Fatalf("tiered displayRate = %v, want nil", dr)
	}
}

// recordingCommissionWriter captures the rules the import authors.
type recordingCommissionWriter struct {
	engagements map[domain.ID]CommissionInput
	leases      map[domain.ID]CommissionInput
}

func newRecordingCommissionWriter() *recordingCommissionWriter {
	return &recordingCommissionWriter{
		engagements: map[domain.ID]CommissionInput{},
		leases:      map[domain.ID]CommissionInput{},
	}
}

func (w *recordingCommissionWriter) EnsureEngagementCommission(_ context.Context, engagementID, _, _ domain.ID, input CommissionInput) error {
	w.engagements[engagementID] = input
	return nil
}

func (w *recordingCommissionWriter) EnsureLeaseCommission(_ context.Context, leaseID, _, _ domain.ID, input CommissionInput) error {
	w.leases[leaseID] = input
	return nil
}

// An engagement gets a default rule only when all its rows carry the same
// commission; blank cells (inherit) don't count. Mixed engagements are reported.
func TestAuthorUniformEngagementCommissions(t *testing.T) {
	w := newRecordingCommissionWriter()
	p := &LegacyComboImportProcessor{commissionWriter: w}

	uniform, mixed, blankOnly, withBlank := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	ten := parseCommissionValue("10", "XOF")
	five := parseCommissionValue("5", "XOF")

	p.noteEngagementCommission(uniform, ten)
	p.noteEngagementCommission(uniform, parseCommissionValue("pct:10", "XOF"))
	p.noteEngagementCommission(mixed, ten)
	p.noteEngagementCommission(mixed, five)
	p.noteEngagementCommission(blankOnly, nil)
	p.noteEngagementCommission(withBlank, five)
	p.noteEngagementCommission(withBlank, nil)

	got := p.authorUniformEngagementCommissions(context.Background(), domain.NewID(), domain.NewID())

	if len(got) != 1 || got[0] != mixed {
		t.Fatalf("mixed engagements = %v, want [%s]", got, mixed)
	}
	if r, ok := w.engagements[uniform]; !ok || r.RateBP != 1000 {
		t.Errorf("uniform engagement rule = %+v (written=%v), want 10%%", r, ok)
	}
	if r, ok := w.engagements[withBlank]; !ok || r.RateBP != 500 {
		t.Errorf("engagement with a blank row = %+v (written=%v), want 5%%", r, ok)
	}
	if _, ok := w.engagements[mixed]; ok {
		t.Error("mixed engagement must not get a default rule")
	}
	if _, ok := w.engagements[blankOnly]; ok {
		t.Error("engagement with only blank cells must not get a rule")
	}

	// The collected cells are consumed: a second call authors nothing more.
	if again := p.authorUniformEngagementCommissions(context.Background(), domain.NewID(), domain.NewID()); len(again) != 0 {
		t.Errorf("second call reported %v, want none", again)
	}
}

func TestAuthorLeaseCommission(t *testing.T) {
	w := newRecordingCommissionWriter()
	p := &LegacyComboImportProcessor{commissionWriter: w}
	lease := domain.NewID()

	p.authorLeaseCommission(context.Background(), lease, domain.NewID(), domain.NewID(), parseCommissionValue("fixed:40000", "XOF"))
	p.authorLeaseCommission(context.Background(), domain.NewID(), domain.NewID(), domain.NewID(), nil)

	if len(w.leases) != 1 {
		t.Fatalf("lease rules written = %d, want 1 (a blank cell writes none)", len(w.leases))
	}
	if r := w.leases[lease]; r.CalcType != commissionCalcFixed || r.AmountMinor != 40000 {
		t.Errorf("lease rule = %+v, want fixed 40000", r)
	}
}
