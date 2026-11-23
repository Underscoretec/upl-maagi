package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpenseSourceType_IsValid(t *testing.T) {
	t.Run("valid source types", func(t *testing.T) {
		valid := []ExpenseSourceType{
			ExpenseSourceManual, ExpenseSourceWorkOrder, ExpenseSourceRecurring,
			ExpenseSourceTax, ExpenseSourceImport,
		}
		for _, s := range valid {
			assert.True(t, s.IsValid(), "expected %s to be valid", s)
		}
	})

	t.Run("invalid source types", func(t *testing.T) {
		invalid := []ExpenseSourceType{
			"",
			"unknown",
			"Manual",
			"WORK_ORDER",
		}
		for _, s := range invalid {
			assert.False(t, s.IsValid(), "expected %s to be invalid", s)
		}
	})
}
