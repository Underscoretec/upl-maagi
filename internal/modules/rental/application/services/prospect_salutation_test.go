package services

import "testing"

func TestProspectRequestSalutationValid(t *testing.T) {
	empty, dr, bad := "", "dr", "Dr."

	if !(CreateProspectRequest{}).SalutationValid() || !(CreateProspectRequest{Salutation: "miss"}).SalutationValid() {
		t.Error("empty and stored codes are valid on create")
	}
	if (CreateProspectRequest{Salutation: "M."}).SalutationValid() {
		t.Error("a file spelling is not a stored code")
	}
	if !(UpdateProspectRequest{}).SalutationValid() || !(UpdateProspectRequest{Salutation: &empty}).SalutationValid() || !(UpdateProspectRequest{Salutation: &dr}).SalutationValid() {
		t.Error("omitted, empty and stored codes are valid on update")
	}
	if (UpdateProspectRequest{Salutation: &bad}).SalutationValid() {
		t.Error("an unknown code is refused on update")
	}
}
