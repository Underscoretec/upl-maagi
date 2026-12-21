package query

import (
	"fmt"
	"strings"

	"maagi/internal/shared/searchsql"
)

// BuildWhere renders the parsed filters (and free-text search) into a
// parameterized SQL fragment for pgx, using $N placeholders starting at
// startArg. It returns the fragment (without a leading "WHERE"), the ordered
// argument slice, and the next unused placeholder index.
//
// Column identifiers come exclusively from the FilterConfig allowlist, so they
// are safe to interpolate directly; every value is bound as a placeholder.
//
// Example:
//
//	where, args, next := q.BuildWhere(1)
//	sql := "SELECT * FROM rental.leases"
//	if where != "" { sql += " WHERE " + where }
//	sql += " " + q.OrderBySQL() + fmt.Sprintf(" LIMIT $%d OFFSET $%d", next, next+1)
//	args = append(args, q.Pagination.PageSize, q.Pagination.Offset())
func (q ListQuery) BuildWhere(startArg int) (string, []interface{}, int) {
	if startArg < 1 {
		startArg = 1
	}
	var clauses []string
	var args []interface{}
	arg := startArg

	for _, f := range q.Filters {
		token := sqlOp[f.Op]
		switch f.Op {
		case OpIn:
			vals, ok := f.Value.([]interface{})
			if !ok || len(vals) == 0 {
				// An empty IN () is invalid SQL and matches nothing; emit a
				// constant-false predicate so the overall result is empty.
				clauses = append(clauses, "1 = 0")
				continue
			}
			placeholders := make([]string, 0, len(vals))
			for _, v := range vals {
				placeholders = append(placeholders, fmt.Sprintf("$%d", arg))
				args = append(args, v)
				arg++
			}
			clauses = append(clauses, fmt.Sprintf("%s IN (%s)", f.Column, strings.Join(placeholders, ", ")))
		case OpLike:
			clauses = append(clauses, searchsql.Contains(f.Column, fmt.Sprintf("$%d", arg)))
			args = append(args, fmt.Sprintf("%v", f.Value))
			arg++
		default:
			clauses = append(clauses, fmt.Sprintf("%s %s $%d", f.Column, token, arg))
			args = append(args, f.Value)
			arg++
		}
	}

	if q.Search != "" && len(q.SearchColumns) > 0 {
		clauses = append(clauses, searchsql.AnyContains(q.SearchColumns, fmt.Sprintf("$%d", arg)))
		args = append(args, q.Search)
		arg++
	}

	return strings.Join(clauses, " AND "), args, arg
}

// OrderBySQL renders the ORDER BY clause (including the leading "ORDER BY") from
// the parsed sorts, falling back to DefaultSort. Returns "" when neither is set.
// Columns are allowlisted identifiers and Dir is constrained to ASC/DESC, so the
// result is safe to interpolate.
func (q ListQuery) OrderBySQL() string {
	if len(q.Sorts) > 0 {
		terms := make([]string, 0, len(q.Sorts))
		for _, s := range q.Sorts {
			dir := "ASC"
			if strings.EqualFold(s.Dir, "DESC") {
				dir = "DESC"
			}
			terms = append(terms, s.Column+" "+dir)
		}
		return "ORDER BY " + strings.Join(terms, ", ")
	}
	if q.DefaultSort != "" {
		return "ORDER BY " + q.DefaultSort
	}
	return ""
}
