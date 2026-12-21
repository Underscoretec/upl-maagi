package domain_test

import (
	"encoding/json"
	"os"
	"sync"

	domain "maagi/internal/modules/tax/domain"
)

// Côte d'Ivoire's taxpayer category codes, as the country pack names them. The code under test never
// names them; only the tests do.
const (
	tpIndividual           = domain.TaxpayerType("individual")
	tpIndividualEnterprise = domain.TaxpayerType("individual_enterprise")
	tpLegalEntity          = domain.TaxpayerType("legal_entity")
	tpLargeEnterprise      = domain.TaxpayerType("large_enterprise")
	tpMediumEnterprise     = domain.TaxpayerType("medium_enterprise")
)

var (
	ciPackOnce sync.Once
	ciPack     struct {
		Catalog []domain.CatalogEntry
		Context domain.RulesContext
	}
)

// loadCIPack reads Côte d'Ivoire's rules catalog from the reference country pack, so the tests check the
// data that ships.
func loadCIPack() {
	ciPackOnce.Do(func() {
		raw, err := os.ReadFile("../../../../configs/reference/country_profiles.json")
		if err != nil {
			panic(err)
		}
		var profiles []struct {
			CountryCode string `json:"country_code"`
			Config      struct {
				Tax struct {
					Catalog []domain.CatalogEntry `json:"rules_catalog"`
					Context domain.RulesContext   `json:"rules_context"`
				} `json:"tax"`
			} `json:"config"`
		}
		if err := json.Unmarshal(raw, &profiles); err != nil {
			panic(err)
		}
		for _, p := range profiles {
			if p.CountryCode == "CI" {
				ciPack.Catalog, ciPack.Context = p.Config.Tax.Catalog, p.Config.Tax.Context
			}
		}
	})
}

// ciCategories returns Côte d'Ivoire's taxpayer categories from the reference pack.
func ciCategories() domain.TaxpayerCategories {
	loadCIPack()
	for _, e := range ciPack.Catalog {
		if e.RuleKey == domain.RuleKeyTaxpayerCategories {
			var v struct {
				Categories domain.TaxpayerCategories `json:"categories"`
			}
			if err := json.Unmarshal(e.Value, &v); err != nil {
				panic(err)
			}
			return v.Categories
		}
	}
	panic("the CI pack has no taxpayer categories")
}
