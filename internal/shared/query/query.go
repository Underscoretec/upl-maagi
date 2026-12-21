// Package query provides a generic, resource-agnostic parser for collection
// list/filter/sort/search query parameters, plus appliers that turn the parsed
// spec into a GORM query or a parameterized pgx WHERE clause.
//
// It replaces per-handler `c.Query(...)` filter plumbing and the sibling
// `POST /search` endpoints (API simplification item 9). Each resource declares
// a FilterConfig allowlist — the safety boundary that maps API field names to DB
// columns, constrains operators, and prevents arbitrary-column filtering / SQL
// injection. See docs/proposals/api-simplification/generic-query-filtering.md.
package query

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/presentation"
)

// Operator is a comparison operator permitted on a filter field.
type Operator string

const (
	OpEq   Operator = "eq"
	OpNe   Operator = "ne"
	OpGt   Operator = "gt"
	OpGte  Operator = "gte"
	OpLt   Operator = "lt"
	OpLte  Operator = "lte"
	OpLike Operator = "like"
	OpIn   Operator = "in"
)

// sqlOp maps an Operator to its SQL comparison token.
var sqlOp = map[Operator]string{
	OpEq: "=", OpNe: "<>", OpGt: ">", OpGte: ">=",
	OpLt: "<", OpLte: "<=", OpLike: "ILIKE", OpIn: "IN",
}

// FieldType constrains how a raw string value is parsed and validated.
type FieldType string

const (
	TypeString FieldType = "string"
	TypeInt    FieldType = "int"
	TypeFloat  FieldType = "float"
	TypeBool   FieldType = "bool"
	TypeUUID   FieldType = "uuid"
	TypeDate   FieldType = "date" // RFC3339 timestamp or YYYY-MM-DD
	TypeEnum   FieldType = "enum"
)

// FieldConfig declares one filterable field: the DB column it maps to, its type,
// the operators allowed on it, and (for TypeEnum) the permitted values.
type FieldConfig struct {
	Column     string
	Type       FieldType
	Ops        []Operator
	EnumValues []string
}

func (fc FieldConfig) allows(op Operator) bool {
	for _, o := range fc.Ops {
		if o == op {
			return true
		}
	}
	return false
}

// FilterConfig is a resource's allowlist. It is the security boundary: only
// fields/columns declared here can be filtered, sorted, or searched.
type FilterConfig struct {
	// Fields maps an API field name (query-param key) to its column config.
	Fields map[string]FieldConfig
	// Sortable maps an API sort field to its DB column.
	Sortable map[string]string
	// SearchColumns are searched (OR'd, accent- and case-insensitive contains,
	// see searchsql) for the free-text `q` param. Must be
	// trusted column identifiers (never user input).
	SearchColumns []string
	// DefaultSort is applied when no `sort` param is given, e.g. "created_at DESC".
	DefaultSort string
}

// Filter is one parsed, validated predicate. Column is always an allowlisted
// identifier; Value is a scalar, a []any (for IN), or the search text (for LIKE).
type Filter struct {
	Column string
	Op     Operator
	Value  interface{}
}

// Sort is one parsed ORDER BY term. Column is allowlisted; Dir is "ASC"/"DESC".
type Sort struct {
	Column string
	Dir    string
}

// ListQuery is the parsed, validated query for a collection GET. It carries no
// driver dependency; the appliers (BuildWhere / OrderBySQL here) turn it into a
// concrete pgx query.
type ListQuery struct {
	Pagination presentation.PaginationParams
	Filters    []Filter
	Sorts      []Sort
	Search     string
	// SearchColumns / DefaultSort are copied from the FilterConfig at parse time
	// so the appliers are self-contained.
	SearchColumns []string
	DefaultSort   string
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Parse reads the standard collection query params off the request and validates
// them against cfg. Returns a 400-worthy error on any unknown field, disallowed
// operator, bad value, or invalid enum. Pagination defaults are applied.
//
// Supported params:
//
//	page, page_size            — pagination
//	q                          — free-text (searchsql contains across cfg.SearchColumns)
//	sort=field:asc,other:desc  — sorting (fields must be in cfg.Sortable)
//	<field>=<value>            — filter, operator defaults to eq
//	<field>=<op>:<value>       — filter with op in {eq,ne,gt,gte,lt,lte,like,in}
//	<field>=in:a,b,c           — IN list
func Parse(c *gin.Context, cfg FilterConfig) (ListQuery, error) {
	var q ListQuery
	_ = c.ShouldBindQuery(&q.Pagination)
	q.Pagination.Defaults()
	q.SearchColumns = cfg.SearchColumns
	q.DefaultSort = cfg.DefaultSort

	// Free-text search. Canonical param is `q`; `search` is accepted as an alias
	// (several frontend services send `search`) so a mismatch never silently drops
	// the term. Only applies when SearchColumns are configured.
	if len(cfg.SearchColumns) > 0 {
		s := strings.TrimSpace(c.Query("q"))
		if s == "" {
			s = strings.TrimSpace(c.Query("search"))
		}
		if s != "" {
			q.Search = s
		}
	}

	if sortRaw := strings.TrimSpace(c.Query("sort")); sortRaw != "" {
		for _, term := range strings.Split(sortRaw, ",") {
			term = strings.TrimSpace(term)
			if term == "" {
				continue
			}
			field, dir := term, "ASC"
			if i := strings.IndexByte(term, ':'); i >= 0 {
				field = strings.TrimSpace(term[:i])
				switch strings.ToLower(strings.TrimSpace(term[i+1:])) {
				case "desc":
					dir = "DESC"
				case "asc", "":
					dir = "ASC"
				default:
					return q, fmt.Errorf("invalid sort direction in %q (use asc|desc)", term)
				}
			}
			col, ok := cfg.Sortable[field]
			if !ok {
				return q, fmt.Errorf("field %q is not sortable", field)
			}
			q.Sorts = append(q.Sorts, Sort{Column: col, Dir: dir})
		}
	}

	for field, fc := range cfg.Fields {
		raw, present := c.GetQuery(field)
		if !present || raw == "" {
			continue
		}
		op := OpEq
		val := raw
		if i := strings.IndexByte(raw, ':'); i >= 0 {
			maybeOp := Operator(strings.ToLower(strings.TrimSpace(raw[:i])))
			if _, known := sqlOp[maybeOp]; known {
				op = maybeOp
				val = raw[i+1:]
			}
		}
		if !fc.allows(op) {
			return q, fmt.Errorf("operator %q not allowed on field %q", op, field)
		}
		f := Filter{Column: fc.Column, Op: op}
		if op == OpIn {
			parts := strings.Split(val, ",")
			vals := make([]interface{}, 0, len(parts))
			for _, p := range parts {
				pv, err := parseValue(strings.TrimSpace(p), fc)
				if err != nil {
					return q, fmt.Errorf("field %q: %w", field, err)
				}
				vals = append(vals, pv)
			}
			f.Value = vals
		} else {
			pv, err := parseValue(strings.TrimSpace(val), fc)
			if err != nil {
				return q, fmt.Errorf("field %q: %w", field, err)
			}
			if op == OpLike {
				// The search text as typed; BuildWhere escapes it and compares
				// search forms (accent- and case-insensitive contains).
				f.Value = fmt.Sprintf("%v", pv)
			} else {
				f.Value = pv
			}
		}
		q.Filters = append(q.Filters, f)
	}
	return q, nil
}

// parseValue converts a raw string to the field's typed value, validating format.
func parseValue(raw string, fc FieldConfig) (interface{}, error) {
	switch fc.Type {
	case TypeString:
		return raw, nil
	case TypeInt:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("expected an integer, got %q", raw)
		}
		return v, nil
	case TypeFloat:
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("expected a number, got %q", raw)
		}
		return v, nil
	case TypeBool:
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("expected a boolean, got %q", raw)
		}
		return v, nil
	case TypeUUID:
		if !uuidRe.MatchString(raw) {
			return nil, fmt.Errorf("expected a UUID, got %q", raw)
		}
		return raw, nil
	case TypeDate:
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t, nil
		}
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			return t, nil
		}
		return nil, fmt.Errorf("expected an RFC3339 or YYYY-MM-DD date, got %q", raw)
	case TypeEnum:
		for _, e := range fc.EnumValues {
			if raw == e {
				return raw, nil
			}
		}
		return nil, fmt.Errorf("value %q not in {%s}", raw, strings.Join(fc.EnumValues, ", "))
	default:
		return raw, nil
	}
}
