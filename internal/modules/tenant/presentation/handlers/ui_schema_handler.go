// Package handlers — ui_schema_handler.go
//
// HTTP handler for the customizations framework's UI-schema read path.
// Serves the schemas the tenant's country pack declares — the shape
// the frontend uses to render country-adaptive forms transparently.
//
// Phase M1 endpoints:
//
//   - GET /api/v1/customizations/ui-schemas          — all schemas the
//     tenant's country pack declares (map keyed by schema name)
//   - GET /api/v1/customizations/ui-schemas/:name    — one specific
//     schema; returns {fields: []} when the pack doesn't declare it so
//     the frontend can fall back to its own defaults cleanly
//
// Both endpoints are L1-only in this PR — no L2 tenant overrides. When
// L2 lands (future PR), the same endpoints extend to merge L1 + L2
// before returning.
package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// uiSchemaResolver is the narrow port the handler depends on. Concrete
// implementation is resolvers.UISchemaResolver, wired in bootstrap.
// Kept local so the handler's tests can substitute a fake without
// pulling in the resolver package.
type uiSchemaResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID, schemaName string) (customizations.UISchema, error)
	ResolveAll(ctx context.Context, tenantID domain.ID) (customizations.UISchemaSet, error)
}

// UISchemaHandler serves the read endpoints under
// /api/v1/customizations/ui-schemas/. Kept separate from
// CustomizationsHandler because the concerns are distinct (schema
// resolution vs. financial-group data resolution) and the ports are
// different.
type UISchemaHandler struct {
	resolver uiSchemaResolver
}

// NewUISchemaHandler constructs the handler. Fail-loud on nil so
// bootstrap wiring bugs surface at startup, not at first request.
func NewUISchemaHandler(resolver uiSchemaResolver) *UISchemaHandler {
	if resolver == nil {
		panic("handlers.NewUISchemaHandler: resolver is required")
	}
	return &UISchemaHandler{resolver: resolver}
}

// ─── Response shapes ─────────────────────────────────────────────────────────

type uiSchemaResponse struct {
	Name   string            `json:"name"`
	Fields []schemaFieldWire `json:"fields"`
	// Empty is true when the country pack doesn't declare this schema.
	// The frontend uses this to distinguish "empty schema declared
	// intentionally" from "pack doesn't cover this concept, fall back
	// to consumer defaults".
	Empty bool `json:"empty"`
	// Format, Parse and Parties describe a composite value (postal_address): how it prints, how a
	// one-line value reads, and who is asked for it.
	Format      string            `json:"format,omitempty"`
	FormatBy    string            `json:"format_by,omitempty"`
	Formats     map[string]string `json:"formats,omitempty"`
	Parse       string            `json:"parse,omitempty"`
	ParseValues map[string]string `json:"parse_values,omitempty"`
	Parties     []string          `json:"parties,omitempty"`
}

type uiSchemaSetResponse struct {
	Schemas map[string]uiSchemaResponse `json:"schemas"`
}

// schemaFieldWire mirrors customizations.UISchemaField with explicit
// snake_case JSON tags (per project convention feedback_api_snake_case).
// Kept local so the handler owns its wire shape independently of the
// shared type — a future breaking change to the domain type doesn't
// silently ripple to consumers.
type schemaFieldWire struct {
	Key        string                  `json:"key"`
	Input      string                  `json:"input"`
	Required   bool                    `json:"required"`
	LabelKey   string                  `json:"label_key,omitempty"`
	HintKey    string                  `json:"hint_key,omitempty"`
	Validation *schemaValidationWire   `json:"validation,omitempty"`
	Value      any                     `json:"value,omitempty"`
	Options    []schemaFieldOptionWire `json:"options,omitempty"`
	// OptionGroups offers grouped options as one choice each, then a second choice among them.
	OptionGroups []customizations.UISchemaOptionGroup `json:"option_groups,omitempty"`
	GroupKey     string                               `json:"group_key,omitempty"`
	AppliesWhen  any                                  `json:"applies_when,omitempty"`
}

type schemaValidationWire struct {
	Pattern   string   `json:"pattern,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	MinLength *int     `json:"min_length,omitempty"`
	MaxLength *int     `json:"max_length,omitempty"`
	Enum      []string `json:"enum,omitempty"`
}

type schemaFieldOptionWire struct {
	Value    string `json:"value"`
	LabelKey string `json:"label_key,omitempty"`
	// Translations is the country pack's label per language; the UI shows it ahead of LabelKey.
	Translations map[string]string `json:"translations,omitempty"`
	// Hidden options are accepted but not offered on forms.
	Hidden bool `json:"hidden,omitempty"`
	// Aliases are other spellings of the option, for search.
	Aliases []string `json:"aliases,omitempty"`
	// Descriptions is a secondary label per language shown under the option.
	Descriptions map[string]string `json:"descriptions,omitempty"`
	// ShortTranslations is a short label per language for tables and chips.
	ShortTranslations map[string]string `json:"short_translations,omitempty"`
	// Group and VariantTranslations put the option in one of the field's option_groups.
	Group               string            `json:"group,omitempty"`
	VariantTranslations map[string]string `json:"variant_translations,omitempty"`
}

// ─── Handlers ────────────────────────────────────────────────────────────────

// GetUISchema returns the schema with the given name for the tenant's
// country pack. Returns { name, fields: [], empty: true } when the pack
// doesn't declare this schema — NOT a 404, because the resolution
// contract says "missing = fall back to consumer defaults", not "error".
//
// Route: GET /api/v1/customizations/ui-schemas/:name
func (h *UISchemaHandler) GetUISchema(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	name := c.Param("name")
	if name == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CUSTOMIZATIONS_MISSING_SCHEMA_NAME", "Missing schema name in URL", nil)
		return
	}

	schema, err := h.resolver.Resolve(c.Request.Context(), tenantID, name)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_UI_SCHEMA_RESOLVE_FAILED", "Failed to resolve UI schema", err)
		return
	}

	resp := uiSchemaResponse{
		Name:        name,
		Fields:      fieldsToWire(schema.Fields),
		Empty:       len(schema.Fields) == 0,
		Format:      schema.Format,
		FormatBy:    schema.FormatBy,
		Formats:     schema.Formats,
		Parse:       schema.Parse,
		ParseValues: schema.ParseValues,
		Parties:     schema.Parties,
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "UI schema resolved", resp)
}

// GetUISchemas returns every schema the tenant's country pack declares.
// Used by the demo /schemas landing page. Returns an empty map (not
// null) when the pack contributes nothing so the frontend iterates
// uniformly.
//
// Route: GET /api/v1/customizations/ui-schemas
func (h *UISchemaHandler) GetUISchemas(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	set, err := h.resolver.ResolveAll(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_UI_SCHEMA_RESOLVE_FAILED", "Failed to resolve UI schemas", err)
		return
	}

	out := make(map[string]uiSchemaResponse, len(set))
	for name, schema := range set {
		out[name] = uiSchemaResponse{
			Name:        name,
			Fields:      fieldsToWire(schema.Fields),
			Empty:       len(schema.Fields) == 0,
			Format:      schema.Format,
			FormatBy:    schema.FormatBy,
			Formats:     schema.Formats,
			Parse:       schema.Parse,
			ParseValues: schema.ParseValues,
			Parties:     schema.Parties,
		}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "UI schemas resolved", uiSchemaSetResponse{Schemas: out})
}

// ─── Wire conversion ─────────────────────────────────────────────────────────

func fieldsToWire(in []customizations.UISchemaField) []schemaFieldWire {
	out := make([]schemaFieldWire, len(in))
	for i, f := range in {
		w := schemaFieldWire{
			Key:      f.Key,
			Input:    f.Input,
			Required: f.Required,
			LabelKey: f.LabelKey,
			HintKey:  f.HintKey,
			GroupKey: f.GroupKey,
		}
		if f.Validation != nil {
			w.Validation = &schemaValidationWire{
				Pattern:   f.Validation.Pattern,
				Min:       f.Validation.Min,
				Max:       f.Validation.Max,
				MinLength: f.Validation.MinLength,
				MaxLength: f.Validation.MaxLength,
				Enum:      f.Validation.Enum,
			}
		}
		if len(f.Value) > 0 {
			// Passthrough — decode the raw JSON so the response marshals
			// it as the pack author intended (string, number, bool, etc.)
			// rather than as a base64-encoded byte string.
			var v any
			if err := json.Unmarshal(f.Value, &v); err == nil {
				w.Value = v
			}
		}
		if len(f.AppliesWhen) > 0 {
			// Passthrough, like Value: {"<field key>": "<value>"} shows the
			// field (and applies its Required) only while that field has
			// that value.
			var v any
			if err := json.Unmarshal(f.AppliesWhen, &v); err == nil {
				w.AppliesWhen = v
			}
		}
		if len(f.Options) > 0 {
			opts := make([]schemaFieldOptionWire, len(f.Options))
			for j, o := range f.Options {
				opts[j] = schemaFieldOptionWire{Value: o.Value, LabelKey: o.LabelKey, Translations: o.Translations, Hidden: o.Hidden,
					Aliases: o.Aliases, Descriptions: o.Descriptions, ShortTranslations: o.ShortTranslations, Group: o.Group, VariantTranslations: o.VariantTranslations}
			}
			w.Options = opts
			w.OptionGroups = f.OptionGroups
		}
		out[i] = w
	}
	return out
}
