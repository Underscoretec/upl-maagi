package domain_test

import (
	"os"
	"testing"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

// main_test.go — CFG.2c. The hardcoded country tax-config map was retired; at runtime it is loaded from
// L1 (config.country_profiles) via SetCountryTaxConfigs. Domain unit tests have no DB, so they seed the
// configs they exercise here. Senegal (SN) mirrors the former built-in values the tests assert against.
func TestMain(m *testing.M) {
	domain.SetCountryTaxConfigs(map[string]*domain.CountryTaxConfig{
		"SN": {
			CountryCode:         "SN",
			CountryName:         "Senegal",
			Currency:            "XOF",
			PaymentSchedule:     domain.PaymentScheduleQuarterly,
			LegalSystem:         domain.LegalSystemCivilLaw,
			Language:            "fr",
			GracePeriodDays:     5,
			PenaltyRate:         0.02,
			MaxPenaltyRate:      0.50,
			DeclarationCycle:    domain.DeclarationTypeAnnual,
			DeclarationDeadline: "12-31",
			AmendmentPeriodDays: 90,
			TaxRates: domain.TaxRateMap{
				"house": 0.025, "apartment": 0.02, "commercial": 0.03, "land": 0.015, "default": 0.02,
			},
			ExemptionThreshold: shared.Money{Amount: 5000000, Currency: "XOF"},
			PaymentDeadlines: domain.PaymentDeadlineList{
				{Quarter: 1, Month: 3, Day: 15, Description: "Q1 Payment"},
				{Quarter: 2, Month: 6, Day: 15, Description: "Q2 Payment"},
				{Quarter: 3, Month: 9, Day: 15, Description: "Q3 Payment"},
				{Quarter: 4, Month: 12, Day: 15, Description: "Q4 Payment"},
			},
		},
	})
	os.Exit(m.Run())
}
