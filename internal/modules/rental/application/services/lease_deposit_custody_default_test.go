package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

type fixedCustody rentalDomain.DepositCustody

func (f fixedCustody) DefaultDepositCustody(context.Context, domain.ID) (rentalDomain.DepositCustody, error) {
	return rentalDomain.DepositCustody(f), nil
}

func TestDefaultDepositCustody_UsesTheAgencyDefaultOnlyWithADeposit(t *testing.T) {
	ctx, tenant := context.Background(), domain.NewID()
	s := (&LeaseService{}).WithDepositCustodyDefault(fixedCustody(rentalDomain.DepositHeldByOwner))

	assert.Equal(t, rentalDomain.DepositHeldByOwner, s.defaultDepositCustody(ctx, tenant, 400_000))
	assert.Equal(t, rentalDomain.DepositNoneRequired, s.defaultDepositCustody(ctx, tenant, 0), "no deposit, nothing to hold")
	assert.Equal(t, rentalDomain.DepositHeldByAgency, (&LeaseService{}).defaultDepositCustody(ctx, tenant, 400_000), "unwired: held by the agency")
}
