package handlers

import "testing"

func TestParseCustomLines(t *testing.T) {
	got := parseCustomLines(`[{"label":"Peinture","amount":15000},{"label":"Remise","amount":5000,"discount":true},{"label":"","amount":10},{"label":"Zero","amount":0}]`)
	if len(got) != 2 {
		t.Fatalf("got %d lines, want 2 (blank label and zero amount dropped): %+v", len(got), got)
	}
	if got[0].Label != "Peinture" || got[0].Amount != 15000 || got[0].Discount {
		t.Fatalf("line 0 = %+v", got[0])
	}
	if !got[1].Discount {
		t.Fatalf("line 1 should be a discount: %+v", got[1])
	}
	for _, raw := range []string{"", "  ", "not json", `{"label":"x"}`} {
		if lines := parseCustomLines(raw); lines != nil {
			t.Fatalf("parseCustomLines(%q) = %+v, want nil", raw, lines)
		}
	}
}
