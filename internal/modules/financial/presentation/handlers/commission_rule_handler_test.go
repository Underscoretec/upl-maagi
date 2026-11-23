package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// memRuleStore is a minimal in-memory CommissionRuleStore.
type memRuleStore struct{ rules map[sharedDomain.ID]*domain.CommissionRule }

func (m *memRuleStore) Create(_ context.Context, r *domain.CommissionRule) error {
	if r.ID.IsEmpty() {
		r.ID = sharedDomain.NewID()
	}
	cp := *r
	m.rules[r.ID] = &cp
	return nil
}

func (m *memRuleStore) GetByID(_ context.Context, id, _ sharedDomain.ID) (*domain.CommissionRule, error) {
	if r, ok := m.rules[id]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, nil
}

func (m *memRuleStore) List(context.Context, sharedDomain.ID, domain.CommissionRuleFilter) ([]*domain.CommissionRule, error) {
	return nil, nil
}

func (m *memRuleStore) Update(_ context.Context, r *domain.CommissionRule) error {
	cp := *r
	m.rules[r.ID] = &cp
	return nil
}

func (m *memRuleStore) Delete(_ context.Context, id, _ sharedDomain.ID) error {
	delete(m.rules, id)
	return nil
}

// Only the agency administrator sets the agency default; other staff set the
// commission of a lease (the route requires lease/commission write for them).
func TestCommissionRuleHandler_AgencyDefaultIsAdminOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	cases := []struct {
		name  string
		roles []string
		body  string
		want  int
	}{
		{"staff sets a lease rate", []string{"agency_staff"}, `{"scope":"lease","scope_id":"` + leaseID.String() + `","calc_type":"percentage","rate_percent":8}`, http.StatusCreated},
		{"staff sets the agency default", []string{"agency_staff"}, `{"scope":"tenant","calc_type":"percentage","rate_percent":10}`, http.StatusForbidden},
		{"admin sets the agency default", []string{"agency_admin"}, `{"scope":"tenant","calc_type":"percentage","rate_percent":10}`, http.StatusCreated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memRuleStore{rules: map[sharedDomain.ID]*domain.CommissionRule{}}
			h := NewCommissionRuleHandler(financialServices.NewCommissionRuleService(store, nil))

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/commission-rules", bytes.NewBufferString(tc.body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set("tenant_id", tenantID.String())
			c.Set("user_roles", tc.roles)

			h.Create(c)

			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d (body %s)", w.Code, tc.want, w.Body.String())
			}
			if tc.want == http.StatusForbidden && len(store.rules) != 0 {
				t.Error("refused request must not write a rule")
			}
		})
	}
}
