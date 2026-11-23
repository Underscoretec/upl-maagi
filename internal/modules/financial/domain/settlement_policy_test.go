package domain

import "testing"

func TestSettlementPolicy_SettledArrears(t *testing.T) {
	// outstanding = 1,000,000 = arrears 600,000 + non-arrears 400,000
	const outstanding = 1_000_000
	const arrears = 600_000

	cases := []struct {
		name     string
		priority DepositApplicationPriority
		applied  int64
		want     int64
	}{
		{"arrears_first partial covers all arrears", DepositPriorityArrearsFirst, 600_000, 600_000},
		{"arrears_first partial under arrears", DepositPriorityArrearsFirst, 200_000, 200_000},
		{"arrears_first full deposit caps at arrears", DepositPriorityArrearsFirst, 1_000_000, 600_000},
		{"restoration_first under non-arrears settles no arrears", DepositPriorityRestorationFirst, 400_000, 0},
		{"restoration_first over non-arrears settles remainder", DepositPriorityRestorationFirst, 700_000, 300_000},
		{"restoration_first full deposit settles all arrears", DepositPriorityRestorationFirst, 1_000_000, 600_000},
		{"pro_rata half deposit → half arrears", DepositPriorityProRata, 500_000, 300_000},
		{"pro_rata full deposit → all arrears", DepositPriorityProRata, 1_000_000, 600_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := SettlementPolicy{DepositApplicationPriority: c.priority}
			got := p.SettledArrears(c.applied, arrears, outstanding)
			if got != c.want {
				t.Fatalf("SettledArrears(%d, %d, %d) = %d, want %d", c.applied, arrears, outstanding, got, c.want)
			}
		})
	}
}

func TestSettlementPolicy_Defaults(t *testing.T) {
	d := DefaultSettlementPolicy()
	if !d.CommissionOnArrears {
		t.Fatal("default must take commission on arrears (AGIRE)")
	}
	if d.DepositApplicationPriority != DepositPriorityArrearsFirst {
		t.Fatalf("default priority = %q, want arrears_first", d.DepositApplicationPriority)
	}
	// Unknown priority normalizes to arrears-first.
	bad := SettlementPolicy{DepositApplicationPriority: "nope"}.Normalized()
	if bad.DepositApplicationPriority != DepositPriorityArrearsFirst {
		t.Fatalf("normalized bad priority = %q, want arrears_first", bad.DepositApplicationPriority)
	}
}

func TestParseSettlementPolicyJSON(t *testing.T) {
	if p, err := ParseSettlementPolicyJSON(nil); err != nil || p != nil {
		t.Fatalf("empty raw → (nil,nil), got (%v,%v)", p, err)
	}
	if p, err := ParseSettlementPolicyJSON([]byte("null")); err != nil || p != nil {
		t.Fatalf("null raw → (nil,nil), got (%v,%v)", p, err)
	}
	p, err := ParseSettlementPolicyJSON([]byte(`{"commission_on_arrears":false,"deposit_application_priority":"pro_rata"}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.CommissionOnArrears || p.DepositApplicationPriority != DepositPriorityProRata {
		t.Fatalf("parsed policy mismatch: %+v", *p)
	}
	if _, err := ParseSettlementPolicyJSON([]byte("{bad")); err == nil {
		t.Fatal("malformed JSON must error")
	}
}
