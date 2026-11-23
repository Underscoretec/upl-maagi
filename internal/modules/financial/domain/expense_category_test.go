package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpenseCategory_IsValid(t *testing.T) {
	t.Run("valid categories", func(t *testing.T) {
		valid := []ExpenseCategory{
			CategoryMaintenance, CategoryRepair, CategoryInsurance, CategoryUtilities,
			CategoryHOAFees, CategoryPropertyTax, CategoryLandTax, CategoryCleaning,
			CategorySecurity, CategoryGardening, CategoryOfficeRent, CategorySoftware,
			CategoryMarketing, CategoryLegal, CategoryAccounting, CategoryBankFees,
			CategoryOfficeSupplies, CategoryTravel, CategoryDamage, CategoryLatePenalty,
			CategoryOther,
		}
		for _, c := range valid {
			assert.True(t, c.IsValid(), "expected %s to be valid", c)
		}
	})

	t.Run("invalid categories", func(t *testing.T) {
		invalid := []ExpenseCategory{
			"",
			"unknown",
			"Maintenance",  // case-sensitive
			"OFFICE_RENT",
		}
		for _, c := range invalid {
			assert.False(t, c.IsValid(), "expected %s to be invalid", c)
		}
	})
}

func TestExpenseCategory_DefaultBearer(t *testing.T) {
	tests := []struct {
		category ExpenseCategory
		expected ExpenseBearerType
	}{
		// Owner-bearing categories
		{CategoryMaintenance, ExpenseBearerOwner},
		{CategoryRepair, ExpenseBearerOwner},
		{CategoryInsurance, ExpenseBearerOwner},
		{CategoryUtilities, ExpenseBearerOwner},
		{CategoryHOAFees, ExpenseBearerOwner},
		{CategoryPropertyTax, ExpenseBearerOwner},
		{CategoryLandTax, ExpenseBearerOwner},
		{CategoryCleaning, ExpenseBearerOwner},
		{CategorySecurity, ExpenseBearerOwner},
		{CategoryGardening, ExpenseBearerOwner},
		// Agency-bearing categories
		{CategoryOfficeRent, ExpenseBearerAgency},
		{CategorySoftware, ExpenseBearerAgency},
		{CategoryMarketing, ExpenseBearerAgency},
		{CategoryLegal, ExpenseBearerAgency},
		{CategoryAccounting, ExpenseBearerAgency},
		{CategoryBankFees, ExpenseBearerAgency},
		{CategoryOfficeSupplies, ExpenseBearerAgency},
		{CategoryTravel, ExpenseBearerAgency},
		// Renter-bearing categories
		{CategoryDamage, ExpenseBearerRenter},
		{CategoryLatePenalty, ExpenseBearerRenter},
		// Catch-all
		{CategoryOther, ExpenseBearerAgency},
	}

	for _, tt := range tests {
		t.Run(string(tt.category), func(t *testing.T) {
			got := tt.category.DefaultBearer()
			assert.Equal(t, tt.expected, got)
		})
	}
}
