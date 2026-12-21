package services

import (
	"context"
	"errors"
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

type currencyRepoStub struct {
	tenantDomain.TenantRepository
	tenant   *tenantDomain.Tenant
	currency string
	err      error
}

func (r currencyRepoStub) FindByID(context.Context, domain.ID) (*tenantDomain.Tenant, error) {
	return r.tenant, nil
}
func (r currencyRepoStub) GetTenantCurrency(context.Context, domain.ID) (string, error) {
	return r.currency, r.err
}

func TestGetTenant_ReturnsCurrencyAndCountry(t *testing.T) {
	ci := "CI"
	tenant := &tenantDomain.Tenant{Country: &ci}
	svc := &TenantService{tenantRepo: currencyRepoStub{tenant: tenant, currency: "XOF"}}

	dto, err := svc.GetTenant(context.Background(), domain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if dto.Currency != "XOF" {
		t.Fatalf("currency = %q", dto.Currency)
	}
	if dto.Country == nil || *dto.Country != "CI" {
		t.Fatalf("country = %v", dto.Country)
	}
}

func TestGetTenant_CurrencyLookupFailureIsAnError(t *testing.T) {
	svc := &TenantService{tenantRepo: currencyRepoStub{tenant: &tenantDomain.Tenant{}, err: errors.New("db down")}}
	if _, err := svc.GetTenant(context.Background(), domain.NewID()); err == nil {
		t.Fatal("a failed currency lookup must not be answered with a made-up currency")
	}
}
