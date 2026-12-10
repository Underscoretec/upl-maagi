package integration_tests

import (
	"database/sql"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
)

// seedGorm opens a local *sql.DB (pgx) over the clone DSN for seeding fixtures.
func seedGorm(dsn string) *sql.DB {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic("open seed db: " + err.Error())
	}
	return db
}

type execResult struct{ Error error }

// dbExec/dbQueryRow preserve the former gorm call shapes over *sql.DB, rebinding
// `?` placeholders to the `$N` form the pgx driver requires.
func dbExec(db *sql.DB, query string, args ...any) execResult {
	_, err := db.Exec(rebind(query), args...)
	return execResult{Error: err}
}

func dbQueryRow(db *sql.DB, query string, args ...any) *sql.Row {
	return db.QueryRow(rebind(query), args...)
}

func rebind(q string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}
