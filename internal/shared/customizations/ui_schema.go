// Package customizations — ui_schema.go
//
// Type definitions for the customizations framework's UI-schema contract.
// See docs/proposals/customizations/02-country-adaptive-forms.md for the
// full design.
//
// UI schemas describe forms in a country-pack — the fields to collect,
// their input types, per-locale labels, and validation. The tenant
// module's UISchemaResolver reads these out of RegulatoryProfileConfig
// and exposes them via GET /api/v1/customizations/ui-schemas/:name.
//
// Foundational invariant #4 (from 01-framework-proposal.md): modules
// render forms by iterating over the resolved schema — no hardcoded
// field lists in module code. This file's types are the exact contract
// consumers can rely on.
package customizations

import "encoding/json"

// UISchema is one form-schema declaration (e.g. "property_address",
// "business_registration"). It's a list of fields the module should
// render, in order. Layout (grouping, columns, section breaks) is the
// module's job; this type only declares WHAT to collect and HOW to
// validate.
type UISchema struct {
	Fields []UISchemaField `json:"fields"`
}

// UISchemaField declares one field in a form.
//
// The vocabulary is intentionally closed — see the tables in
// 02-country-adaptive-forms.md §"Field-declaration vocabulary" for the
// full enum of Input types and Validation predicates. Extending either
// list is a platform release, not a country-pack change.
type UISchemaField struct {
	// Key is the field's stable identifier. Used as the payload key on
	// submission and as the DOM element id. Matches ^[a-z][a-z0-9_]*$.
	Key string `json:"key"`

	// Input is one of the closed enum:
	//   text | number | select | date | phone |
	//   readonly_country | digital_address | email | checkbox
	// Adding to this list = platform release.
	Input string `json:"input"`

	// Required drives client + server validation.
	Required bool `json:"required"`

	// LabelKey resolves through the framework's i18n layer per-locale.
	// Falls back to Key rendered snake_case → Snake case if missing.
	LabelKey string `json:"label_key,omitempty"`

	// HintKey resolves through i18n. Missing hints render nothing.
	HintKey string `json:"hint_key,omitempty"`

	// Validation is the closed-vocabulary predicate bundle for this
	// field. See UISchemaValidation.
	Validation *UISchemaValidation `json:"validation,omitempty"`

	// Value is an optional server-supplied constant (e.g. country="CI"
	// for a readonly_country field). Opaque JSON; the consumer decides
	// how to render it based on Input.
	Value json.RawMessage `json:"value,omitempty"`

	// Options are the choices for Input=select. Ignored otherwise.
	// LabelKey per option resolves via i18n like the field-level LabelKey.
	Options []UISchemaFieldOption `json:"options,omitempty"`

	// AppliesWhen is a closed-vocabulary predicate (same shape as the
	// framework's applies_when elsewhere) that controls conditional
	// field visibility. Nil = always visible. Not consumed in the M1
	// slice — reserved for future use.
	AppliesWhen json.RawMessage `json:"applies_when,omitempty"`

	// GroupKey clusters consecutive fields that share the same value
	// into one titled sub-block on render (fieldset with legend). Empty
	// = ungrouped. Used e.g. for Ivorian cadastral fields (lot, îlot,
	// parcelle) which read as one concept but are three separate values.
	// The value is an i18n key resolving through the same layer as
	// LabelKey.
	GroupKey string `json:"group_key,omitempty"`
}

// UISchemaValidation is the closed-vocabulary predicate set. Fields are
// individually optional; only the predicates present are enforced.
type UISchemaValidation struct {
	// Pattern is a regex (RE2 syntax) applied to the field's string
	// representation. Server-validated on submit; client uses it as a
	// hint / native pattern attribute.
	Pattern string `json:"pattern,omitempty"`

	// Min / Max apply to numeric inputs. Nil = unbounded on that side.
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`

	// MinLength / MaxLength apply to string inputs.
	MinLength *int `json:"min_length,omitempty"`
	MaxLength *int `json:"max_length,omitempty"`

	// Enum is the whitelist of accepted values. Used for select inputs
	// but also for text fields where the country pack knows the closed
	// set (e.g. Ghana region codes).
	Enum []string `json:"enum,omitempty"`
}

// UISchemaFieldOption is one choice in a select input.
type UISchemaFieldOption struct {
	Value    string `json:"value"`
	LabelKey string `json:"label_key,omitempty"`
	// Translations is the option's printed name per language ({"en": …,
	// "fr": …}), for server-side output such as documents (e.g. the legal
	// form on a contract). The UI resolves LabelKey instead.
	Translations map[string]string `json:"translations,omitempty"`
}

// UISchemaSet is the top-level "map of schemas" as it lives inside the
// country pack JSONB. Keyed by schema name (e.g. "property_address",
// "business_registration", "phone").
type UISchemaSet map[string]UISchema
