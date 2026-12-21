package customizations

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Field error codes returned by UISchema.Validate. The frontend localizes
// them; they never reach the user as text.
const (
	FieldErrRequired      = "required"
	FieldErrInvalidFormat = "invalid_format"
	FieldErrInvalidOption = "invalid_option"
	FieldErrOutOfRange    = "out_of_range"
	FieldErrInvalidType   = "invalid_type"
)

// FieldError is one rejected value.
type FieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

// Validate checks submitted values against the schema and returns the
// values to store.
//
// A field with applies_when ({"<other field key>": "<value>", ...}) is shown
// only while every named field has that value; a hidden field is neither
// required nor stored. Keys the schema does not declare are dropped. Strings
// are trimmed, numbers accept JSON numbers or numeric strings, and empty
// optional values are dropped.
func (s UISchema) Validate(values map[string]any) (map[string]any, []FieldError) {
	clean := make(map[string]any)
	var errs []FieldError

	// Visibility depends on the submitted controlling values, so read them
	// as strings first.
	asString := func(key string) string {
		v, ok := values[key]
		if !ok || v == nil {
			return ""
		}
		if str, ok := v.(string); ok {
			return strings.TrimSpace(str)
		}
		return fmt.Sprint(v)
	}

	for _, f := range s.Fields {
		if f.Input == "readonly_country" {
			continue
		}
		visible, err := fieldVisible(f.AppliesWhen, asString)
		if err != nil {
			errs = append(errs, FieldError{Field: f.Key, Code: FieldErrInvalidFormat})
			continue
		}
		if !visible {
			continue
		}

		raw, present := values[f.Key]
		value, code := normalizeFieldValue(f, raw, present)
		if code != "" {
			errs = append(errs, FieldError{Field: f.Key, Code: code})
			continue
		}
		if value == nil {
			if f.Required {
				errs = append(errs, FieldError{Field: f.Key, Code: FieldErrRequired})
			}
			continue
		}
		if code := checkFieldValue(f, value); code != "" {
			errs = append(errs, FieldError{Field: f.Key, Code: code})
			continue
		}
		clean[f.Key] = value
	}
	return clean, errs
}

// fieldVisible evaluates applies_when: every key must equal the named
// field's current value.
func fieldVisible(appliesWhen json.RawMessage, valueOf func(string) string) (bool, error) {
	if len(appliesWhen) == 0 || string(appliesWhen) == "null" {
		return true, nil
	}
	var cond map[string]any
	if err := json.Unmarshal(appliesWhen, &cond); err != nil {
		return false, err
	}
	for key, want := range cond {
		if valueOf(key) != fmt.Sprint(want) {
			return false, nil
		}
	}
	return true, nil
}

// normalizeFieldValue returns nil for an empty value, or an error code when
// the value has the wrong type for the input.
func normalizeFieldValue(f UISchemaField, raw any, present bool) (any, string) {
	if !present || raw == nil {
		return nil, ""
	}
	switch f.Input {
	case "number":
		switch v := raw.(type) {
		case float64:
			return v, ""
		case json.Number:
			n, err := v.Float64()
			if err != nil {
				return nil, FieldErrInvalidType
			}
			return n, ""
		case string:
			s := strings.TrimSpace(v)
			if s == "" {
				return nil, ""
			}
			n, err := strconv.ParseFloat(strings.ReplaceAll(s, " ", ""), 64)
			if err != nil {
				return nil, FieldErrInvalidType
			}
			return n, ""
		default:
			return nil, FieldErrInvalidType
		}
	case "checkbox":
		b, ok := raw.(bool)
		if !ok {
			return nil, FieldErrInvalidType
		}
		return b, ""
	default:
		s, ok := raw.(string)
		if !ok {
			return nil, FieldErrInvalidType
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, ""
		}
		return s, ""
	}
}

func checkFieldValue(f UISchemaField, value any) string {
	if f.Input == "select" && len(f.Options) > 0 {
		s, _ := value.(string)
		found := false
		for _, o := range f.Options {
			if o.Value == s {
				found = true
				break
			}
		}
		if !found {
			return FieldErrInvalidOption
		}
	}
	if f.Input == "date" {
		if _, err := time.Parse("2006-01-02", value.(string)); err != nil {
			return FieldErrInvalidFormat
		}
	}
	v := f.Validation
	if v == nil {
		return ""
	}
	switch val := value.(type) {
	case string:
		if v.Pattern != "" {
			re, err := regexp.Compile(v.Pattern)
			if err != nil || !re.MatchString(val) {
				return FieldErrInvalidFormat
			}
		}
		n := len([]rune(val))
		if (v.MinLength != nil && n < *v.MinLength) || (v.MaxLength != nil && n > *v.MaxLength) {
			return FieldErrInvalidFormat
		}
		if len(v.Enum) > 0 {
			for _, e := range v.Enum {
				if e == val {
					return ""
				}
			}
			return FieldErrInvalidOption
		}
	case float64:
		if (v.Min != nil && val < *v.Min) || (v.Max != nil && val > *v.Max) {
			return FieldErrOutOfRange
		}
	}
	return ""
}
