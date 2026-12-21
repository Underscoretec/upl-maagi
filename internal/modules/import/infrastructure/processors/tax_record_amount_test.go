package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Amounts in a tax record file keep only the number, whatever the currency written next to it.
func TestCleanNumericValue_DropsAnyCurrency(t *testing.T) {
	for in, want := range map[string]string{
		"1 500 000 FCFA": "1500000",
		"1,500,000 XOF":  "1500000",
		"GHS 2,400.50":   "2400.50",
		"€ 1 200":        "1200",
		"-350 000":       "-350000",
		"  42  ":         "42",
	} {
		assert.Equal(t, want, cleanNumericValue(in), in)
	}
}
