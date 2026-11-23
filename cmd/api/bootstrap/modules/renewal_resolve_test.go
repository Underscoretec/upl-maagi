package modules

import (
	"encoding/json"
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
)

// C2.4: renewal knobs resolve entity (lease map, L3) > tenant (snapshot, L2) > platform (registry, L0).

func leaseOv(kv map[string]string) customizations.EntityOverrides {
	o := customizations.EntityOverrides{Overrides: map[string]json.RawMessage{}}
	for k, v := range kv {
		o.Overrides[k] = json.RawMessage(v)
	}
	return o
}

func snapOf(kv map[string]any) tenantDomain.ConfigLayerSnapshot {
	return tenantDomain.ConfigLayerSnapshot{Overrides: kv}
}

func TestResolveRenewalBool_Layers(t *testing.T) {
	const key = "billing.renewal.recollect_deposit"

	// Nothing set → platform default (false).
	if v, lvl := resolveRenewalBool(customizations.EntityOverrides{}, tenantDomain.ConfigLayerSnapshot{}, key, nil); v != false || lvl != "platform" {
		t.Errorf("default = %v,%s want false,platform", v, lvl)
	}
	// Tenant snapshot sets it → tenant.
	if v, lvl := resolveRenewalBool(customizations.EntityOverrides{}, snapOf(map[string]any{key: true}), key, nil); v != true || lvl != "tenant" {
		t.Errorf("tenant = %v,%s want true,tenant", v, lvl)
	}
	// Lease entity map wins over tenant → entity.
	if v, lvl := resolveRenewalBool(leaseOv(map[string]string{key: "true"}), snapOf(map[string]any{key: false}), key, nil); v != true || lvl != "entity" {
		t.Errorf("entity = %v,%s want true,entity", v, lvl)
	}
}

func TestResolveRenewalInt_Layers(t *testing.T) {
	const key = "billing.renewal.advance_rent_months"

	if v, lvl := resolveRenewalInt(customizations.EntityOverrides{}, tenantDomain.ConfigLayerSnapshot{}, key, nil); v != 0 || lvl != "platform" {
		t.Errorf("default = %d,%s want 0,platform", v, lvl)
	}
	// Tenant snapshot stores numbers as float64 (JSON) or int — both resolve to tenant.
	if v, lvl := resolveRenewalInt(customizations.EntityOverrides{}, snapOf(map[string]any{key: float64(2)}), key, nil); v != 2 || lvl != "tenant" {
		t.Errorf("tenant = %d,%s want 2,tenant", v, lvl)
	}
	// Lease entity map wins → entity.
	if v, lvl := resolveRenewalInt(leaseOv(map[string]string{key: "3"}), snapOf(map[string]any{key: float64(2)}), key, nil); v != 3 || lvl != "entity" {
		t.Errorf("entity = %d,%s want 3,entity", v, lvl)
	}
}

func TestResolveRenewalStrings_Layers(t *testing.T) {
	const key = "billing.renewal.fee_codes"

	// Lease entity map wins → entity.
	v, lvl := resolveRenewalStrings(leaseOv(map[string]string{key: `["renewal_fee"]`}), snapOf(map[string]any{key: []string{"other"}}), key, nil)
	if lvl != "entity" || len(v) != 1 || v[0] != "renewal_fee" {
		t.Errorf("entity = %v,%s want [renewal_fee],entity", v, lvl)
	}
	// Default (registry default is []) → platform, empty.
	v, lvl = resolveRenewalStrings(customizations.EntityOverrides{}, tenantDomain.ConfigLayerSnapshot{}, key, nil)
	if lvl != "platform" || len(v) != 0 {
		t.Errorf("default = %v,%s want [],platform", v, lvl)
	}
}
