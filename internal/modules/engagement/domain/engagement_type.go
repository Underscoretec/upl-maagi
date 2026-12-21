package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// EngagementType represents the type of management engagement.
type EngagementType string

const (
	EngagementTypeRental EngagementType = "rental"
	EngagementTypeSales  EngagementType = "sales"
	EngagementTypeTax    EngagementType = "tax"
)

// IsValid returns true if the engagement type is a recognized value.
func (t EngagementType) IsValid() bool {
	switch t {
	case EngagementTypeRental, EngagementTypeSales, EngagementTypeTax:
		return true
	}
	return false
}

// String returns the string representation of the engagement type.
func (t EngagementType) String() string {
	return string(t)
}

// ParseEngagementType parses a string into an EngagementType.
func ParseEngagementType(s string) (EngagementType, error) {
	t := EngagementType(s)
	if !t.IsValid() {
		return "", sharedDomain.NewDomainError("ENGAGEMENT_TYPE_INVALID", fmt.Sprintf("invalid engagement type: %s", s))
	}
	return t, nil
}
