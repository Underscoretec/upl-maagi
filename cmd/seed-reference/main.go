// Command seed-reference runs the reference-data seeders (internal/infrastructure/seed)
// against a given database. It is the standalone entrypoint the baseline
// equivalence harness uses to seed a fresh baseline DB so its reference rows can
// be compared against a full migration replay; it is also usable operationally
// to (re)seed reference data into an environment out of band.
//
// Usage:
//
//	go run ./cmd/seed-reference -dsn "host=… user=migration_role …" -dir configs/reference
//
// It is idempotent (safe to re-run); see the seed package for per-domain semantics.
package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"time"

	_ "github.com/lib/pq"

	"maagi/internal/infrastructure/seed"
)

func main() {
	dsn := flag.String("dsn", "", "PostgreSQL DSN (lib/pq keyword or URL form)")
	dir := flag.String("dir", "configs/reference", "directory holding the reference JSON files")
	flag.Parse()
	if *dsn == "" {
		log.Fatal("seed-reference: -dsn is required")
	}

	db, err := sql.Open("postgres", *dsn)
	if err != nil {
		log.Fatalf("seed-reference: open db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("seed-reference: ping db: %v", err)
	}

	if err := seed.NewReferenceSeeder(db, *dir).SeedAll(ctx); err != nil {
		log.Fatalf("seed-reference: %v", err)
	}
	log.Println("seed-reference: done")
}
