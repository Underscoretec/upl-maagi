package customizations

import (
	"reflect"
	"testing"
)

// Every registered knob must declare an explicit override scope — a new knob is forced to make a
// deliberate L1/L2/L3 decision rather than silently inheriting the minimal default.
func TestEveryRegistryKeyHasExplicitScope(t *testing.T) {
	for _, d := range registry {
		if _, ok := knobScope[d.Key]; !ok {
			t.Errorf("knob %q has no explicit entry in knobScope (declare its override scope)", d.Key)
		}
	}
}

// knobScope must not reference keys that aren't registered (typo / stale entry guard).
func TestKnobScopeKeysAreRegistered(t *testing.T) {
	reg := make(map[string]bool, len(registry))
	for _, d := range registry {
		reg[d.Key] = true
	}
	for k := range knobScope {
		if !reg[k] {
			t.Errorf("knobScope declares %q which is not a registered ConfigDef", k)
		}
	}
}

func TestLayerScope_Allows(t *testing.T) {
	cases := []struct {
		key            string
		l0, l1, l2, l3 bool
	}{
		// tax law: L0 + L1-authoritative only — tenants cannot override
		{"billing.invoice.tax_line_mode", true, true, false, false},
		// full ladder: country default, tenant policy, per-lease override
		{"billing.payment_schedule.due_day", true, true, true, true},
		{"billing.first_payment.security_deposit_months", true, true, true, true},
		// day-overflow: tenant-wide, not per-lease
		{"billing.payment_schedule.day_overflow_policy", true, true, true, false},
		// tenant-only business policy
		{"statements.owner.attribution_basis", true, false, true, false},
		// plan-derived: L0 only, no overrides
		{"limits.users.max_count", true, false, false, false},
		// the pack selector: tenant
		{"compliance.regulatory_profile", true, false, true, false},
		// the previously-dangling alias target, now a real knob
		{"billing.payment_schedule.lead_time_days", true, true, true, true},
	}
	for _, c := range cases {
		s := ScopeForKey(c.key)
		if got := s.Allows(LayerPlatform); got != c.l0 {
			t.Errorf("%s L0: got %v want %v", c.key, got, c.l0)
		}
		if got := s.Allows(LayerCountry); got != c.l1 {
			t.Errorf("%s L1: got %v want %v", c.key, got, c.l1)
		}
		if got := s.Allows(LayerTenant); got != c.l2 {
			t.Errorf("%s L2: got %v want %v", c.key, got, c.l2)
		}
		if got := s.Allows(LayerEntity); got != c.l3 {
			t.Errorf("%s L3: got %v want %v", c.key, got, c.l3)
		}
	}
}

// ScopeForKey canonicalizes a legacy key before lookup (write-path compat).
func TestScopeForKey_CanonicalizesLegacyKey(t *testing.T) {
	legacy := ScopeForKey("payment_profile.due_day") // → billing.payment_schedule.due_day
	canonical := ScopeForKey("billing.payment_schedule.due_day")
	if !reflect.DeepEqual(legacy, canonical) {
		t.Fatalf("legacy key scope %+v != canonical %+v", legacy, canonical)
	}
	if !legacy.Allows(LayerEntity) {
		t.Errorf("payment_profile.due_day should allow L3 via canonicalization")
	}
}

// AllowsEntityKind: an Entity-scoped key with no explicit kinds applies to the default kind (lease)
// only; an explicit list gates by membership; a non-Entity key never allows any kind.
func TestLayerScope_AllowsEntityKind(t *testing.T) {
	billing := LayerScope{Country: true, Tenant: true, Entity: true}
	if !billing.AllowsEntityKind(DefaultEntityKind) {
		t.Errorf("Entity+no-kinds should allow the default kind %q", DefaultEntityKind)
	}
	if billing.AllowsEntityKind("property") {
		t.Errorf("Entity+no-kinds must NOT allow a non-default kind")
	}
	prop := LayerScope{Entity: true, EntityKinds: []string{"property"}}
	if !prop.AllowsEntityKind("property") || prop.AllowsEntityKind("lease") {
		t.Errorf("explicit EntityKinds gates by membership")
	}
	if (LayerScope{Tenant: true}).AllowsEntityKind("lease") {
		t.Errorf("a non-Entity key must not allow any entity kind")
	}
}

// AssertLayerAllowed is the write-boundary gate for L2 + L3.
func TestAssertLayerAllowed(t *testing.T) {
	// max_count is L0-only ({}) — rejected at both tenant and entity.
	if AssertLayerAllowed("limits.users.max_count", LayerTenant, "") == nil {
		t.Errorf("max_count must be rejected at the tenant layer (L0-only)")
	}
	if AssertLayerAllowed("limits.users.max_count", LayerEntity, DefaultEntityKind) == nil {
		t.Errorf("max_count must be rejected at the entity layer")
	}
	// A tenant-scoped key is allowed at L2.
	if err := AssertLayerAllowed("statements.owner.attribution_basis", LayerTenant, ""); err != nil {
		t.Errorf("attribution_basis should be allowed at L2: %v", err)
	}
	// A lease-overridable billing key is allowed at L3 for lease, rejected for property.
	if err := AssertLayerAllowed("billing.first_payment.security_deposit_months", LayerEntity, DefaultEntityKind); err != nil {
		t.Errorf("deposit_months should be allowed at entity/lease: %v", err)
	}
	if AssertLayerAllowed("billing.first_payment.security_deposit_months", LayerEntity, "property") == nil {
		t.Errorf("deposit_months must be rejected for entity kind property")
	}
}

// AllowsLayer on a ConfigDef routes through the scope map.
func TestConfigDef_AllowsLayer(t *testing.T) {
	d, ok := Def("billing.invoice.tax_line_mode")
	if !ok {
		t.Fatal("tax_line_mode not registered")
	}
	if d.AllowsLayer(LayerTenant) {
		t.Error("tax_line_mode must NOT be tenant-overridable")
	}
	if !d.AllowsLayer(LayerCountry) {
		t.Error("tax_line_mode must be country-overridable")
	}
}
