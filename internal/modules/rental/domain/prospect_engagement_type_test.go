package domain

import (
	"testing"

	"maagi/internal/shared/domain"
)

func TestProspectEngagementType_IsValidAndNormalize(t *testing.T) {
	cases := []struct {
		val   ProspectEngagementType
		valid bool
		norm  ProspectEngagementType
	}{
		{ProspectEngagementRental, true, ProspectEngagementRental},
		{ProspectEngagementSales, true, ProspectEngagementSales},
		{ProspectEngagementTax, true, ProspectEngagementTax},
		{ProspectEngagementType(""), false, ProspectEngagementRental},
		{ProspectEngagementType("bogus"), false, ProspectEngagementRental},
	}
	for _, c := range cases {
		if got := c.val.IsValid(); got != c.valid {
			t.Errorf("%q IsValid()=%v want %v", c.val, got, c.valid)
		}
		if got := NormalizeProspectEngagementType(c.val); got != c.norm {
			t.Errorf("Normalize(%q)=%q want %q", c.val, got, c.norm)
		}
	}
}

func TestProspectEngagementType_ScanValue(t *testing.T) {
	var e ProspectEngagementType
	if err := e.Scan(nil); err != nil || e != ProspectEngagementRental {
		t.Fatalf("Scan(nil)=%v,%q want rental", err, e)
	}
	if err := e.Scan("sales"); err != nil || e != ProspectEngagementSales {
		t.Fatalf("Scan(sales)=%v,%q", err, e)
	}
	if err := e.Scan("bogus"); err == nil {
		t.Fatalf("Scan(bogus) should error")
	}
	v, err := ProspectEngagementTax.Value()
	if err != nil || v.(string) != "tax" {
		t.Fatalf("Value()=%v,%v", v, err)
	}
	if v, _ := ProspectEngagementType("").Value(); v.(string) != string(ProspectEngagementRental) {
		t.Fatalf("empty Value() should default to rental")
	}
}

func TestNewProspect_DefaultsEngagementRental(t *testing.T) {
	p, err := NewProspect("a@b.com", "Ada", "Lovelace", "+221771234567", domain.NewID(), domain.NewID())
	if err != nil {
		t.Fatalf("NewProspect: %v", err)
	}
	if p.EngagementType != ProspectEngagementRental {
		t.Errorf("new prospect EngagementType=%q want rental", p.EngagementType)
	}
	p.SetEngagementType(ProspectEngagementSales)
	if p.EngagementType != ProspectEngagementSales {
		t.Errorf("SetEngagementType(sales) → %q", p.EngagementType)
	}
	p.SetEngagementType(ProspectEngagementType("bogus")) // normalizes to rental
	if p.EngagementType != ProspectEngagementRental {
		t.Errorf("SetEngagementType(bogus) should normalize to rental, got %q", p.EngagementType)
	}
}
