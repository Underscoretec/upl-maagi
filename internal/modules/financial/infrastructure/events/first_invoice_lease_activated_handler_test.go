package events

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

type fakeActivationSvc struct {
	calls                     int
	lease, tenant, activatedBy domain.ID
}

func (f *fakeActivationSvc) OnLeaseActivated(_ context.Context, leaseID, tenantID, activatedBy domain.ID) error {
	f.calls++
	f.lease, f.tenant, f.activatedBy = leaseID, tenantID, activatedBy
	return nil
}

// fakeEvent implements domain.DomainEvent with a settable payload.
type fakeEvent struct{ payload interface{} }

func (fakeEvent) GetEventID() domain.ID       { return domain.ID{} }
func (fakeEvent) GetEventType() string        { return "rental.lease.activated" }
func (fakeEvent) GetAggregateID() domain.ID   { return domain.ID{} }
func (fakeEvent) GetAggregateType() string    { return "lease" }
func (fakeEvent) GetOccurredAt() time.Time    { return time.Time{} }
func (fakeEvent) GetUserID() domain.ID        { return domain.ID{} }
func (fakeEvent) GetTenantID() domain.ID      { return domain.ID{} }
func (e fakeEvent) GetPayload() interface{}   { return e.payload }

func TestFirstInvoiceOnLeaseActivatedHandler_ExtractsAndDelegates(t *testing.T) {
	svc := &fakeActivationSvc{}
	h := NewFirstInvoiceOnLeaseActivatedHandler(svc, nil)
	assert.Equal(t, "rental.lease.activated", h.GetEventType())

	lease, tenant, by := domain.NewID(), domain.NewID(), domain.NewID()
	ev := fakeEvent{payload: map[string]string{
		"lease_id":     lease.String(),
		"tenant_id":    tenant.String(),
		"activated_by": by.String(),
	}}

	require.NoError(t, h.Handle(context.Background(), ev))
	require.Equal(t, 1, svc.calls)
	assert.Equal(t, lease, svc.lease)
	assert.Equal(t, tenant, svc.tenant)
	assert.Equal(t, by, svc.activatedBy)
}

func TestFirstInvoiceOnLeaseActivatedHandler_SkipsEmptyLease(t *testing.T) {
	svc := &fakeActivationSvc{}
	h := NewFirstInvoiceOnLeaseActivatedHandler(svc, nil)
	// payload with no lease/tenant -> no delegation
	require.NoError(t, h.Handle(context.Background(), fakeEvent{payload: map[string]string{}}))
	assert.Equal(t, 0, svc.calls)
}
