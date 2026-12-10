package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeSessionRevoker struct {
	tenants []sharedDomain.ID
	err     error
}

func (f *fakeSessionRevoker) DeleteByTenantID(_ context.Context, tenantID sharedDomain.ID) (int64, error) {
	f.tenants = append(f.tenants, tenantID)
	return 3, f.err
}

type silentLogger struct{ sharedDomain.Logger }

func (silentLogger) Info(string, ...sharedDomain.Field) {}

func tenantEvent(eventType string, tenantID sharedDomain.ID) sharedDomain.DomainEvent {
	e := sharedDomain.NewBaseDomainEvent(eventType, tenantID, "tenant", sharedDomain.ID{}, tenantID)
	return &e
}

func TestTenantSessionRevocation_EndsTheTenantsSessions(t *testing.T) {
	tenantID := sharedDomain.NewID()
	revoker := &fakeSessionRevoker{}
	h := NewTenantSessionRevocationHandler(TenantSuspendedEventType, revoker, silentLogger{}, nil)

	require.NoError(t, h.Handle(context.Background(), tenantEvent(TenantSuspendedEventType, tenantID)))

	assert.Equal(t, []sharedDomain.ID{tenantID}, revoker.tenants)
	assert.Equal(t, TenantSuspendedEventType, h.GetEventType())
}

func TestTenantSessionRevocation_ReportsFailure(t *testing.T) {
	revoker := &fakeSessionRevoker{err: errors.New("db down")}
	h := NewTenantSessionRevocationHandler(TenantDeletedEventType, revoker, silentLogger{}, nil)

	err := h.Handle(context.Background(), tenantEvent(TenantDeletedEventType, sharedDomain.NewID()))

	assert.ErrorContains(t, err, "db down")
}
