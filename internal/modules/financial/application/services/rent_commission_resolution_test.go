package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// scopeReader is an engagement reader that also resolves the lease's unit and
// engagement (LeaseScopeReader).
type scopeReader struct {
	activeEngagement *sharedDomain.ID
	unit, leaseEng   *sharedDomain.ID
}

func (s scopeReader) ActiveRentalEngagement(context.Context, sharedDomain.ID, sharedDomain.ID) (*sharedDomain.ID, *float64, bool, error) {
	return s.activeEngagement, nil, s.activeEngagement != nil, nil
}

func (s scopeReader) LeaseScope(context.Context, sharedDomain.ID, sharedDomain.ID) (*sharedDomain.ID, *sharedDomain.ID, error) {
	return s.unit, s.leaseEng, nil
}

func pct(scope domain.CommissionScope, id *sharedDomain.ID, bp int) *domain.CommissionRule {
	return &domain.CommissionRule{Scope: scope, ScopeID: id, Kind: domain.CommissionKindManagement, CalcType: domain.CommissionCalcPercentage, RateBP: bp}
}

func TestResolveRentCommission_LeaseScope(t *testing.T) {
	tenantID, propertyID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	unitID, closedEngagement := sharedDomain.NewID(), sharedDomain.NewID()
	invoice := &domain.Invoice{PropertyID: &propertyID, LeaseID: &leaseID}
	rent := sharedDomain.NewMoneyFromMinorUnits(100000, "XOF")

	t.Run("a unit rule applies through the invoice's lease", func(t *testing.T) {
		resolver := NewCommissionResolver(staticReader{pct(domain.CommissionScopeUnit, &unitID, 500), pct(domain.CommissionScopeTenant, nil, 1000)})
		got := resolveRentCommission(context.Background(), tenantID, invoice, rent, 0, time.Now(), scopeReader{unit: &unitID}, resolver, nil)
		if got.Amount.Amount != 5000 || got.Source != "commission_rule" {
			t.Fatalf("got %d from %s, want 5000 from the unit rule", got.Amount.Amount, got.Source)
		}
	})

	t.Run("a lease under a closed engagement matches that engagement's rule", func(t *testing.T) {
		resolver := NewCommissionResolver(staticReader{pct(domain.CommissionScopeEngagement, &closedEngagement, 700), pct(domain.CommissionScopeTenant, nil, 1000)})
		got := resolveRentCommission(context.Background(), tenantID, invoice, rent, 0, time.Now(), scopeReader{leaseEng: &closedEngagement}, resolver, nil)
		if got.Amount.Amount != 7000 {
			t.Fatalf("got %d, want 7000 from the lease's engagement", got.Amount.Amount)
		}
	})
}
