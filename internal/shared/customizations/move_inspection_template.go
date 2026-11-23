// Package customizations — move_inspection_template.go
//
// MoveInspectionTemplate is the server-authoritative, configurable inspection
// template for a handover's condition report (état des lieux): the rooms → items
// checklist, the condition scale, and the utility meters. It replaces the former
// hardcoded client-side checklist so new property types / markets / tenants are a
// configuration change, not a frontend code change.
//
// Resolution ladder (L0 → L1 → L2), mirrored by
// tenant/application/resolvers.MoveInspectionTemplateResolver:
//
//	L0 — Code default: DefaultInspectionTemplate(furnished) (furnished-aware).
//	L1 — Country pack: config.defaults.move_inspection_template (e.g. CI provider
//	     meters — CIE / SODECI).
//	L2 — Tenant override: tenant.organizations.settings.move_inspection_template.
//
// Merge semantics are per-SECTION replacement (MergeInspectionTemplate): a layer
// that provides a non-empty condition_scale / meters / rooms replaces that whole
// section; sections it leaves empty inherit the layer below. furnished is a
// property of the resolution request, never of an override — the base default
// alone is furnished-aware.
//
// Values are stable CODES; the UI localizes them (moveEvents.areas.* / items.* /
// conditions.* / utilities.*), falling back to the optional Label.
package customizations

// InspectionConditionOption is one step of the condition scale (e.g. good/worn).
type InspectionConditionOption struct {
	Code  string `json:"code"`
	Label string `json:"label,omitempty"` // fallback when the UI has no i18n for the code
}

// InspectionMeter is a utility meter to read at the handover.
type InspectionMeter struct {
	Code  string `json:"code"`            // electricity | water | gas | ...
	Unit  string `json:"unit,omitempty"`  // kWh | m3 | ...
	Label string `json:"label,omitempty"` // provider-specific display (e.g. "CIE") — config override
}

// InspectionItem is one inspectable element within a room.
type InspectionItem struct {
	Key   string `json:"key"`
	Label string `json:"label,omitempty"`
}

// InspectionRoom is a room/area grouping its items.
type InspectionRoom struct {
	Key   string           `json:"key"`
	Label string           `json:"label,omitempty"`
	Items []InspectionItem `json:"items"`
}

// MoveInspectionTemplate is the resolved template served to the inspection UI,
// and also the stored override shape (L1/L2) — an override simply leaves the
// sections it does not customize empty.
type MoveInspectionTemplate struct {
	// Furnished reflects which variant was resolved. Meaningless on a stored
	// override (MergeInspectionTemplate preserves the base's value).
	Furnished      bool                        `json:"furnished"`
	ConditionScale []InspectionConditionOption `json:"condition_scale"`
	Meters         []InspectionMeter           `json:"meters"`
	Rooms          []InspectionRoom            `json:"rooms"`
}

// IsEmptyOverride reports whether a stored value contributes nothing — every
// section empty — so a layer can signal "skip me" to the resolver.
func (t MoveInspectionTemplate) IsEmptyOverride() bool {
	return len(t.ConditionScale) == 0 && len(t.Meters) == 0 && len(t.Rooms) == 0
}

// MergeInspectionTemplate merges an override onto a base by SECTION: each section
// (condition_scale, meters, rooms) the override provides non-empty REPLACES the
// base's section wholesale; sections the override leaves empty keep the base's.
// Furnished always comes from the base — an override never changes which variant
// was requested.
//
// Exported so callers (tests, the resolver, future composition rules) can merge
// two templates directly without the full Resolve path.
func MergeInspectionTemplate(base, override MoveInspectionTemplate) MoveInspectionTemplate {
	out := base
	if len(override.ConditionScale) > 0 {
		out.ConditionScale = override.ConditionScale
	}
	if len(override.Meters) > 0 {
		out.Meters = override.Meters
	}
	if len(override.Rooms) > 0 {
		out.Rooms = override.Rooms
	}
	return out
}

// inspectionItems builds an item list from keys.
func inspectionItems(keys ...string) []InspectionItem {
	out := make([]InspectionItem, 0, len(keys))
	for _, k := range keys {
		out = append(out, InspectionItem{Key: k})
	}
	return out
}

// DefaultInspectionTemplate is the platform-default (L0) template. When furnished,
// it adds appliance/furniture items to the relevant rooms. The default condition
// scale is the 4-level new/good/worn/bad (+ n/a); meters are electricity/water/gas.
func DefaultInspectionTemplate(furnished bool) MoveInspectionTemplate {
	kitchenItems := inspectionItems("walls", "floor", "sink", "cabinets")
	livingItems := inspectionItems("walls", "floor", "ceiling", "windows", "lighting")
	bedroomItems := inspectionItems("walls", "floor", "windows", "closet")
	if furnished {
		kitchenItems = append(kitchenItems, InspectionItem{Key: "appliances"})
		livingItems = append(livingItems, InspectionItem{Key: "furniture"})
		bedroomItems = append(bedroomItems, InspectionItem{Key: "furniture"})
	}

	return MoveInspectionTemplate{
		Furnished: furnished,
		ConditionScale: []InspectionConditionOption{
			{Code: "new"}, {Code: "good"}, {Code: "worn"}, {Code: "bad"}, {Code: "na"},
		},
		Meters: []InspectionMeter{
			{Code: "electricity", Unit: "kWh"},
			{Code: "water", Unit: "m3"},
			{Code: "gas", Unit: "m3"},
		},
		Rooms: []InspectionRoom{
			{Key: "general", Items: inspectionItems("walls", "floor", "ceiling")},
			{Key: "entrance", Items: inspectionItems("walls", "floor", "door", "lighting")},
			{Key: "living", Items: livingItems},
			{Key: "kitchen", Items: kitchenItems},
			{Key: "bedroom", Items: bedroomItems},
			{Key: "bathroom", Items: inspectionItems("walls", "floor", "shower", "sink")},
			{Key: "toilet", Items: inspectionItems("walls", "floor")},
			{Key: "exterior", Items: inspectionItems("balcony", "parking")},
		},
	}
}
