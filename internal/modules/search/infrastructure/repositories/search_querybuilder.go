package repositories

import (
	"fmt"
	"strings"
)

// sqlCond is a small dynamic WHERE builder for the raw-pgx search repository. It
// accumulates AND-ed condition fragments (written with `?` placeholders, GORM
// style, so the ported filter logic stays 1:1 with the original) plus their args,
// and renders a `$N`-placeholdered WHERE clause for pgx. buildWhere() renumbers
// every `?` left-to-right into $1..$n across all fragments, in arg order.
type sqlCond struct {
	frags []string
	args  []any
}

// add appends a condition fragment and its args. The fragment uses `?`
// placeholders (one per arg, in order).
func (c *sqlCond) add(frag string, args ...any) {
	c.frags = append(c.frags, frag)
	c.args = append(c.args, args...)
}

// buildWhere returns the " WHERE ..." clause (empty string when no conditions)
// with `?` renumbered to $1.., and the ordered args. startArg is the next
// placeholder index to use (1-based) so callers can append LIMIT/OFFSET args
// after the WHERE args.
func (c *sqlCond) buildWhere(startArg int) (string, []any, int) {
	if len(c.frags) == 0 {
		return "", nil, startArg
	}
	joined := strings.Join(c.frags, " AND ")
	renumbered, next := renumberPlaceholders(joined, startArg)
	return " WHERE " + renumbered, c.args, next
}

// renumberPlaceholders replaces each `?` in sql (left-to-right) with $startArg,
// $startArg+1, ... and returns the rewritten sql plus the next free index.
func renumberPlaceholders(sql string, startArg int) (string, int) {
	var b strings.Builder
	n := startArg
	for i := 0; i < len(sql); i++ {
		if sql[i] == '?' {
			b.WriteString("$")
			b.WriteString(fmt.Sprintf("%d", n))
			n++
			continue
		}
		b.WriteByte(sql[i])
	}
	return b.String(), n
}
