package domain

import (
	"testing"
)

func TestEngagementType_IsValid(t *testing.T) {
	tests := []struct {
		input    EngagementType
		expected bool
	}{
		{EngagementTypeRental, true},
		{EngagementTypeSales, true},
		{EngagementTypeTax, true},
		{EngagementType("unknown"), false},
		{EngagementType(""), false},
	}

	for _, tt := range tests {
		if got := tt.input.IsValid(); got != tt.expected {
			t.Errorf("EngagementType(%q).IsValid() = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestEngagementType_String(t *testing.T) {
	if got := EngagementTypeRental.String(); got != "rental" {
		t.Errorf("EngagementTypeRental.String() = %q, want %q", got, "rental")
	}
}

func TestParseEngagementType(t *testing.T) {
	t.Run("valid types", func(t *testing.T) {
		for _, s := range []string{"rental", "sales", "tax"} {
			et, err := ParseEngagementType(s)
			if err != nil {
				t.Errorf("ParseEngagementType(%q) unexpected error: %v", s, err)
			}
			if et.String() != s {
				t.Errorf("ParseEngagementType(%q) = %q", s, et)
			}
		}
	})

	t.Run("invalid type", func(t *testing.T) {
		_, err := ParseEngagementType("invalid")
		if err == nil {
			t.Error("ParseEngagementType(\"invalid\") expected error, got nil")
		}
	})
}
