package domain

import (
	"testing"

	"maagi/internal/shared/domain"
)

// TestTeamInvitation_PartyType covers the derived party-type classification used
// by the unified invitation flow (Phase 1: derived from metadata until a stored
// column lands in Phase 2).
func TestTeamInvitation_PartyType(t *testing.T) {
	tests := []struct {
		name     string
		metadata domain.JSONMap
		want     string
	}{
		{"nil metadata -> staff", nil, PartyTypeStaff},
		{"empty metadata -> staff", domain.JSONMap{}, PartyTypeStaff},
		{"owner_id present -> owner", domain.JSONMap{"owner_id": "o-123"}, PartyTypeOwner},
		{"explicit party_type -> that", domain.JSONMap{"party_type": "renter"}, PartyTypeRenter},
		{"owner_id wins over party_type", domain.JSONMap{"owner_id": "o-1", "party_type": "renter"}, PartyTypeOwner},
		{"nil owner_id value -> not owner", domain.JSONMap{"owner_id": nil}, PartyTypeStaff},
		{"empty party_type -> staff", domain.JSONMap{"party_type": ""}, PartyTypeStaff},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inv := &TeamInvitation{Metadata: tc.metadata}
			if got := inv.PartyType(); got != tc.want {
				t.Fatalf("PartyType() = %q, want %q", got, tc.want)
			}
		})
	}
}
