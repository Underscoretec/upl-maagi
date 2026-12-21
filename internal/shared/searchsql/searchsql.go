// Package searchsql builds accent-, case-, apostrophe- and hyphen-insensitive
// "contains" predicates for free-text search. Both sides are compared in their
// search form (app.search_key and app.search_pattern, see the
// 20261128083204_search_key migration), so "kouame" finds "Kouamé" and
// "nguessan" finds "N’Guessan". LIKE wildcards in the bound text are escaped by
// the database, so bind the user's text as typed.
//
// Usage, with pgx placeholders:
//
//	args = append(args, q)
//	where += " AND " + searchsql.AnyContains([]string{"r.first_name", "r.last_name"}, fmt.Sprintf("$%d", len(args)))
//
// In sqlc queries, write the predicate directly:
//
//	app.search_key(col) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
package searchsql

import "strings"

// Contains returns a predicate that is true when the search form of expr
// contains the search form of the text bound to param ("$3" or "?"). expr must
// be a trusted SQL expression (a column or a concatenation of columns), never
// user input.
func Contains(expr, param string) string {
	return "app.search_key(" + expr + ") LIKE '%' || app.search_pattern(" + param + ") || '%'"
}

// AnyContains ORs Contains over several expressions that share one argument,
// wrapped in parentheses.
func AnyContains(exprs []string, param string) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = Contains(e, param)
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// StartsWith is Contains anchored at the start of expr, for prefix suggestions.
func StartsWith(expr, param string) string {
	return "app.search_key(" + expr + ") LIKE app.search_pattern(" + param + ") || '%'"
}
