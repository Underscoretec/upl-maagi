package services

import (
	"encoding/json"
	"os"
	"sync"

	"maagi/internal/modules/tax/domain"
)

var (
	ciCategoriesOnce sync.Once
	ciCategoriesData domain.TaxpayerCategories
)

// ciTestCategories returns Côte d'Ivoire's taxpayer categories from the reference country pack, so the
// service tests use the data that ships.
func ciTestCategories() domain.TaxpayerCategories {
	ciCategoriesOnce.Do(func() {
		raw, err := os.ReadFile("../../../../../configs/reference/country_profiles.json")
		if err != nil {
			panic(err)
		}
		var profiles []struct {
			CountryCode string `json:"country_code"`
			Config      struct {
				Tax struct {
					Catalog []domain.CatalogEntry `json:"rules_catalog"`
				} `json:"tax"`
			} `json:"config"`
		}
		if err := json.Unmarshal(raw, &profiles); err != nil {
			panic(err)
		}
		for _, p := range profiles {
			for _, e := range p.Config.Tax.Catalog {
				if p.CountryCode == "CI" && e.RuleKey == domain.RuleKeyTaxpayerCategories {
					var v struct {
						Categories domain.TaxpayerCategories `json:"categories"`
					}
					if err := json.Unmarshal(e.Value, &v); err != nil {
						panic(err)
					}
					ciCategoriesData = v.Categories
				}
			}
		}
		if len(ciCategoriesData) == 0 {
			panic("the CI pack has no taxpayer categories")
		}
	})
	return ciCategoriesData
}
