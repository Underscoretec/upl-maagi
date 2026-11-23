package services

import (
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

func TestSimpleImport(t *testing.T) {
	email, _ := domain.NewEmail("test@example.com")
	companyInfo := tenantDomain.CompanyInfo{
		LegalName: "Test Company",
		Email:     email,
	}
	
	tenant, err := tenantDomain.NewTenant("Test", "test", companyInfo)
	if err != nil {
		t.Fatalf("Failed to create tenant: %v", err)
	}
	
	if tenant.Name != "Test" {
		t.Errorf("Expected name 'Test', got '%s'", tenant.Name)
	}
}