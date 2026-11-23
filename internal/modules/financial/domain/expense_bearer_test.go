package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpenseBearerType_IsValid(t *testing.T) {
	t.Run("valid bearer types", func(t *testing.T) {
		valid := []ExpenseBearerType{
			ExpenseBearerOwner, ExpenseBearerRenter, ExpenseBearerAgency, ExpenseBearerPassthrough,
		}
		for _, b := range valid {
			assert.True(t, b.IsValid(), "expected %s to be valid", b)
		}
	})

	t.Run("invalid bearer types", func(t *testing.T) {
		invalid := []ExpenseBearerType{
			"",
			"unknown",
			"Owner",
			"RENTER",
		}
		for _, b := range invalid {
			assert.False(t, b.IsValid(), "expected %s to be invalid", b)
		}
	})
}
