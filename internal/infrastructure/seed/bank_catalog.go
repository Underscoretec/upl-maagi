package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
)

// bankCatalogFile holds the banks offered per country when a cheque payment is
// recorded (financial.bank_catalog — global, no tenant_id). Seed-once keyed on
// (country, short_name): a missing bank is added, an existing row (possibly
// deactivated or corrected by a platform admin) is never changed.
const bankCatalogFile = "bank_catalog.json"

type bankCatalogFileContent struct {
	Countries map[string][]bankCatalogRow `json:"countries"`
}

type bankCatalogRow struct {
	ShortName string  `json:"short_name"`
	FullName  string  `json:"full_name"`
	SwiftCode *string `json:"swift_code"`
}

const insertBankSQL = `
INSERT INTO financial.bank_catalog (country, short_name, full_name, swift_code)
VALUES ($1, $2, $3, $4)
ON CONFLICT (country, short_name) DO NOTHING`

// seedBankCatalog adds the missing banks of every country in the file. Returns
// how many were inserted; absent file → (0, nil).
func (s *ReferenceSeeder) seedBankCatalog(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, bankCatalogFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping bank catalog", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}
	var content bankCatalogFileContent
	if err := json.Unmarshal(data, &content); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	countries := make([]string, 0, len(content.Countries))
	for c := range content.Countries {
		countries = append(countries, c)
	}
	sort.Strings(countries)

	inserted, total := 0, 0
	for _, country := range countries {
		if len(country) != 2 {
			return 0, fmt.Errorf("bank catalog: country %q is not an ISO 3166-1 alpha-2 code", country)
		}
		for _, b := range content.Countries[country] {
			if b.ShortName == "" || b.FullName == "" {
				return 0, fmt.Errorf("bank catalog: %s bank missing short_name or full_name: %+v", country, b)
			}
			total++
			res, err := tx.ExecContext(ctx, insertBankSQL, country, b.ShortName, b.FullName, b.SwiftCode)
			if err != nil {
				return 0, fmt.Errorf("insert bank %s/%s: %w", country, b.ShortName, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				inserted++
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	log.Printf("🌱 reference seed: bank catalog — %d inserted, %d already present (seed-once)", inserted, total-inserted)
	return inserted, nil
}
