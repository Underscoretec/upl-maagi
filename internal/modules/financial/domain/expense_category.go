package domain

// ExpenseCategory is a closed enum of expense classification categories.
type ExpenseCategory string

const (
	// Property operations — default bearer: owner
	CategoryMaintenance ExpenseCategory = "maintenance"
	CategoryRepair      ExpenseCategory = "repair"
	CategoryInsurance   ExpenseCategory = "insurance"
	CategoryUtilities   ExpenseCategory = "utilities"
	CategoryHOAFees     ExpenseCategory = "hoa_fees"
	CategoryPropertyTax ExpenseCategory = "property_tax"
	CategoryLandTax     ExpenseCategory = "land_tax"
	CategoryCleaning    ExpenseCategory = "cleaning"
	CategorySecurity    ExpenseCategory = "security"
	CategoryGardening   ExpenseCategory = "gardening"

	// Agency management — default bearer: agency
	CategoryOfficeRent     ExpenseCategory = "office_rent"
	CategorySoftware       ExpenseCategory = "software_subscription"
	CategoryMarketing      ExpenseCategory = "marketing"
	CategoryLegal          ExpenseCategory = "professional_legal"
	CategoryAccounting     ExpenseCategory = "professional_accounting"
	CategoryBankFees       ExpenseCategory = "bank_fees"
	CategoryOfficeSupplies ExpenseCategory = "office_supplies"
	CategoryTravel         ExpenseCategory = "travel"

	// Renter-attributable — default bearer: renter
	CategoryDamage      ExpenseCategory = "damage"
	CategoryLatePenalty ExpenseCategory = "late_penalty"

	// Catch-all
	CategoryOther ExpenseCategory = "other"
)

// validExpenseCategories is the set of all valid expense category values.
var validExpenseCategories = map[ExpenseCategory]struct{}{
	CategoryMaintenance:    {},
	CategoryRepair:         {},
	CategoryInsurance:      {},
	CategoryUtilities:      {},
	CategoryHOAFees:        {},
	CategoryPropertyTax:    {},
	CategoryLandTax:        {},
	CategoryCleaning:       {},
	CategorySecurity:       {},
	CategoryGardening:      {},
	CategoryOfficeRent:     {},
	CategorySoftware:       {},
	CategoryMarketing:      {},
	CategoryLegal:          {},
	CategoryAccounting:     {},
	CategoryBankFees:       {},
	CategoryOfficeSupplies: {},
	CategoryTravel:         {},
	CategoryDamage:         {},
	CategoryLatePenalty:    {},
	CategoryOther:          {},
}

// ownerBearerCategories are categories whose default bearer is "owner".
var ownerBearerCategories = map[ExpenseCategory]struct{}{
	CategoryMaintenance: {},
	CategoryRepair:      {},
	CategoryInsurance:   {},
	CategoryUtilities:   {},
	CategoryHOAFees:     {},
	CategoryPropertyTax: {},
	CategoryLandTax:     {},
	CategoryCleaning:    {},
	CategorySecurity:    {},
	CategoryGardening:   {},
}

// agencyBearerCategories are categories whose default bearer is "agency".
var agencyBearerCategories = map[ExpenseCategory]struct{}{
	CategoryOfficeRent:     {},
	CategorySoftware:       {},
	CategoryMarketing:      {},
	CategoryLegal:          {},
	CategoryAccounting:     {},
	CategoryBankFees:       {},
	CategoryOfficeSupplies: {},
	CategoryTravel:         {},
}

// renterBearerCategories are categories whose default bearer is "renter".
var renterBearerCategories = map[ExpenseCategory]struct{}{
	CategoryDamage:      {},
	CategoryLatePenalty: {},
}

// IsValid returns true if c is a known ExpenseCategory value.
func (c ExpenseCategory) IsValid() bool {
	_, ok := validExpenseCategories[c]
	return ok
}

// DefaultBearer returns the natural bearer type for this expense category.
// The caller may override this based on business context.
func (c ExpenseCategory) DefaultBearer() ExpenseBearerType {
	if _, ok := ownerBearerCategories[c]; ok {
		return ExpenseBearerOwner
	}
	if _, ok := agencyBearerCategories[c]; ok {
		return ExpenseBearerAgency
	}
	if _, ok := renterBearerCategories[c]; ok {
		return ExpenseBearerRenter
	}
	// CategoryOther defaults to agency
	return ExpenseBearerAgency
}
