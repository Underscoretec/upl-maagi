package services

import (
	"strings"
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

// The statement PDF data never carries the owner's full phone or email.
func TestBuildStatementTemplateData_MasksOwnerContact(t *testing.T) {
	s := &OwnerStatementService{logger: sharedLogger.NewDefaultDomainLogger()}
	statement := &ownerDomain.OwnerStatement{OwnerName: "Jane", OwnerEmail: "koualyna@yahoo.fr"}
	owner := &ownerDomain.Owner{Phone: "+2250708626631"}

	data := s.buildStatementTemplateData(statement, owner)
	o := data["owner"].(map[string]interface{})
	if o["phone"] != "+225 •• •• •• 66 31" || o["email"] != "k•••@y•••.fr" {
		t.Fatalf("owner contact not masked: %v", o)
	}
	for _, raw := range []string{"0708626631", "koualyna", "yahoo"} {
		if strings.Contains(o["phone"].(string)+o["email"].(string), raw) {
			t.Errorf("raw value %q leaked", raw)
		}
	}
}
