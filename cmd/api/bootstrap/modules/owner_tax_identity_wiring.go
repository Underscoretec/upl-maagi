package modules

import (
	"context"
	"errors"

	"maagi/cmd/api/bootstrap"
	ownerServices "maagi/internal/modules/owner/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerTaxIdentityAdapter keeps an owner's tax number on its tax profile (owner and renter onboarding
// redesign §3.3) through the tax module's property tax account service. The service is looked up when
// called, so the owner and tax modules may start in any order.
type ownerTaxIdentityAdapter struct {
	app *bootstrap.Application
}

var _ ownerServices.OwnerTaxIdentity = ownerTaxIdentityAdapter{}

func (a ownerTaxIdentityAdapter) service() (*taxServices.PropertyTaxAccountService, error) {
	tax, ok := a.app.ModuleRegistry.GetModule("Tax").(*TaxModule)
	if !ok || tax == nil || tax.GetPropertyTaxAccountService() == nil {
		return nil, errors.New("the tax module is not available to record the owner's tax profile")
	}
	return tax.GetPropertyTaxAccountService(), nil
}

func (a ownerTaxIdentityAdapter) SetOwnerTaxNumber(ctx context.Context, tenantID, userID, ownerID sharedDomain.ID, taxNumber string) error {
	svc, err := a.service()
	if err != nil {
		return err
	}
	return asOwnerError(svc.SetOwnerTaxNumber(ctx, tenantID, userID, ownerID, taxNumber))
}

func (a ownerTaxIdentityAdapter) SetOwnerTaxSubcategory(ctx context.Context, tenantID, userID, ownerID sharedDomain.ID, subcategory string) error {
	svc, err := a.service()
	if err != nil {
		return err
	}
	return asOwnerError(svc.SetOwnerTaxSubcategory(ctx, tenantID, userID, ownerID, subcategory))
}

// asOwnerError carries a tax rule refusal (a fiscal error such as tax.taxpayer.subcategory_legal_form) to
// the owner module as a domain error with the same code, so the owner API answers 400 with it.
func asOwnerError(err error) error {
	var fe *taxDomain.FiscalError
	if errors.As(err, &fe) {
		return sharedDomain.NewDomainError(fe.Code, fe.Message)
	}
	return err
}
