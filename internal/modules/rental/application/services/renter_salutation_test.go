package services

import "testing"

func TestRenterRequestSalutationValid(t *testing.T) {
	empty, dr, bad := "", "dr", "Dr."

	if !(CreateRenterProfileRequest{}).SalutationValid() || !(CreateRenterProfileRequest{Salutation: "miss"}).SalutationValid() {
		t.Error("empty and stored codes are valid on create")
	}
	if (CreateRenterProfileRequest{Salutation: "M."}).SalutationValid() {
		t.Error("a file spelling is not a stored code")
	}
	if !(UpdateRenterProfileRequest{}).SalutationValid() || !(UpdateRenterProfileRequest{Salutation: &empty}).SalutationValid() || !(UpdateRenterProfileRequest{Salutation: &dr}).SalutationValid() {
		t.Error("omitted, empty and stored codes are valid on update")
	}
	if (UpdateRenterProfileRequest{Salutation: &bad}).SalutationValid() {
		t.Error("an unknown code is refused on update")
	}
}
