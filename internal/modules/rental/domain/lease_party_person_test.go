package domain

import (
	"encoding/json"
	"strings"
	"testing"

	"maagi/internal/shared/domain"
)

func TestLeasePersonParty(t *testing.T) {
	lease, tenant, user := domain.NewID(), domain.NewID(), domain.NewID()
	p, err := NewLeasePersonParty(tenant, lease, user, PartyRoleOccupant, "mr", "  Paul  Yao ", "+225", "")
	if err != nil || p.FullName != "Paul Yao" {
		t.Fatalf("a named occupant: %v %+v", err, p)
	}
	raw, _ := json.Marshal(p)
	if strings.Contains(string(raw), `"renter_id"`) {
		t.Errorf("a person party has no renter_id in JSON: %s", raw)
	}
	if !strings.Contains(string(raw), `"full_name":"Paul Yao"`) {
		t.Errorf("the person's name is in JSON: %s", raw)
	}
	if _, err := NewLeasePersonParty(tenant, lease, user, PartyRoleCoRenter, "", "Awa", "", ""); err == nil {
		t.Error("a co-renter must be a renter")
	}
	if _, err := NewLeasePersonParty(tenant, lease, user, PartyRoleBillingContact, "", " ", "", ""); err == nil {
		t.Error("a person needs a name")
	}
	if _, err := NewLeasePersonParty(tenant, lease, user, PartyRoleAuthorizedSignatory, "sir", "X", "", ""); err == nil {
		t.Error("an unknown title is refused")
	}
	renter := domain.NewID()
	rp, err := NewLeaseParty(tenant, lease, renter, user, PartyRoleThirdPartyPayer)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(rp)
	if !strings.Contains(string(raw), renter.String()) {
		t.Errorf("a renter party keeps its renter_id: %s", raw)
	}
}
