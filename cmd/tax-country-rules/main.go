// Command tax-country-rules delivers a country's property tax rules from the reference country pack.
//
// The pack (configs/reference/country_profiles.json) is the source: edit a country's tax.rules_catalog
// (a rule change is a new entry that supersedes the old one), tax.rules_context or tax.authority there,
// then run:
//
//	go run ./cmd/tax-country-rules -country CI -check
//	go run ./cmd/tax-country-rules -country CI -write-pack -migration "Supplementary trigger labels per language"
//
// -check resolves the yearly rule sets and reports drift. -write-pack writes the resolved rule sets back
// into the pack (fresh databases are seeded from it). -migration writes the merge migration that brings an
// existing database to the same rules (the seeder is seed-once). -years adds or limits the fiscal years
// (default: the years already in the pack).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/tax/infrastructure/countrypack"
)

const (
	packPath      = "configs/reference/country_profiles.json"
	migrationsDir = "internal/infrastructure/database/migrations"
)

func main() {
	country := flag.String("country", "", "ISO country code (required)")
	check := flag.Bool("check", false, "report drift between the stored rule sets and the catalog")
	writePack := flag.Bool("write-pack", false, "write the resolved rule sets back into the pack")
	migration := flag.String("migration", "", "write a merge migration; the value is its purpose")
	yearsFlag := flag.String("years", "", "fiscal years, comma-separated (default: those in the pack)")
	flag.Parse()
	if err := run(strings.ToUpper(*country), *check, *writePack, *migration, *yearsFlag); err != nil {
		fmt.Fprintln(os.Stderr, "tax-country-rules:", err)
		os.Exit(1)
	}
}

func run(cc string, check, writePack bool, purpose, yearsFlag string) error {
	if len(cc) != 2 {
		return fmt.Errorf("-country is required (ISO code)")
	}
	pack, err := os.ReadFile(packPath)
	if err != nil {
		return fmt.Errorf("run from the repository root: %w", err)
	}
	tp, err := countrypack.Load(pack, cc)
	if err != nil {
		return err
	}
	years := tp.Years()
	if yearsFlag != "" {
		years = nil
		for _, y := range strings.Split(yearsFlag, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(y))
			if err != nil {
				return fmt.Errorf("-years: %w", err)
			}
			years = append(years, n)
		}
		sort.Ints(years)
	}
	if len(years) == 0 {
		return fmt.Errorf("%s has no rule sets yet: pass -years", cc)
	}
	resolved, err := tp.Resolve(years)
	if err != nil {
		return err
	}
	drift, err := tp.Drift(resolved)
	if err != nil {
		return err
	}
	if len(drift) == 0 {
		fmt.Printf("%s: rule sets %v match the catalog\n", cc, years)
	} else {
		fmt.Printf("%s: rule sets to regenerate: %s\n", cc, strings.Join(drift, ", "))
	}
	if check && len(drift) > 0 && !writePack {
		return fmt.Errorf("the pack is out of date: rerun with -write-pack")
	}
	if writePack && len(drift) > 0 {
		out, err := countrypack.SetRuleSets(pack, cc, resolved)
		if err != nil {
			return err
		}
		if err := os.WriteFile(packPath, out, 0o644); err != nil {
			return err
		}
		fmt.Printf("%s: wrote %d rule sets to %s\n", cc, len(resolved), packPath)
	}
	if purpose == "" {
		return nil
	}
	migs, err := readMigrations()
	if err != nil {
		return err
	}
	tpl, err := countrypack.ReadTemplates(migs)
	if err != nil {
		return err
	}
	delivered := countrypack.DeliveredEntryIDs(migs, cc)
	var fresh []string
	for _, e := range tp.Catalog {
		if !delivered[e.ID] {
			fresh = append(fresh, e.ID)
		}
	}
	now := time.Now()
	sql, err := countrypack.BuildMigration(tpl, countrypack.MigrationInput{
		Pack: tp, RuleSets: resolved, Previous: tp.RuleSets, NewEntryIDs: fresh,
		Purpose: purpose, Date: now.Format("2006-01-02"),
	})
	if err != nil {
		return err
	}
	name := filepath.Join(migrationsDir, fmt.Sprintf("%s_tax_rules_%s_%s.sql", now.Format("20060102150405"), strings.ToLower(cc), slug(purpose)))
	if err := os.WriteFile(name, []byte(sql), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: wrote %s (new catalog entries: %s)\n", cc, name, strings.Join(append([]string{}, fresh...), ", "))
	return nil
}

// readMigrations returns every migration that merges tax rules, oldest first.
func readMigrations() ([]string, error) {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(b), "'{tax,") {
			out = append(out, string(b))
		}
	}
	return out, nil
}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if b.Len() >= 40 {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if b.Len() >= 40 {
		if i := strings.LastIndex(out, "_"); i > 0 {
			out = out[:i] // cut at a word boundary
		}
	}
	return out
}
