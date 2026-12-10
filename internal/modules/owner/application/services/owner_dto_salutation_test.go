package services

import "testing"

func TestOwnerRequestSalutationsValid(t *testing.T) {
	empty, mr, bad := "", "mr", "Monsieur"

	if !(CreateOwnerRequest{}).SalutationsValid() || !(CreateOwnerRequest{Salutation: "mrs", ManagerSalutation: "pr"}).SalutationsValid() {
		t.Error("empty and stored codes are valid on create")
	}
	if (CreateOwnerRequest{Salutation: "Mme"}).SalutationsValid() || (CreateOwnerRequest{ManagerSalutation: "sir"}).SalutationsValid() {
		t.Error("unknown codes are refused on create")
	}
	if !(UpdateOwnerRequest{}).SalutationsValid() || !(UpdateOwnerRequest{Salutation: &empty, ManagerSalutation: &mr}).SalutationsValid() {
		t.Error("omitted, empty and stored codes are valid on update")
	}
	if (UpdateOwnerRequest{Salutation: &bad}).SalutationsValid() {
		t.Error("an unknown code is refused on update")
	}
}
