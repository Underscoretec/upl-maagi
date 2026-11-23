package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

func TestPaymentScheduledEvent_InterfaceShape(t *testing.T) {
	now := time.Now().UTC()
	evt := PaymentScheduledEvent{
		PaymentID: domain.NewID(),
		LeaseID:   domain.NewID(),
		TenantID:  domain.NewID(),
		AmountDue: domain.Money{Amount: 150000, Currency: "XOF"},
		DueDate:   now.AddDate(0, 1, 0),
		CreatedAt: now,
		CreatedBy: domain.NewID(),
	}

	// The DomainEvent interface — the starter consumer + outbox need
	// every method to return non-zero values for routing to work.
	assert.Equal(t, "rental.payment.scheduled", evt.GetEventType(),
		"event type drives the starter's WorkflowRoute matching")
	assert.Equal(t, "payment", evt.GetAggregateType())
	assert.Equal(t, evt.PaymentID, evt.GetAggregateID(),
		"aggregate id MUST be the payment id — the workflow's deterministic ID is derived from it")
	assert.Equal(t, evt.TenantID, evt.GetTenantID(),
		"tenant id MUST flow through — the starter's per-tenant opt-out gate reads it")
	assert.Equal(t, evt.CreatedBy, evt.GetUserID())
	assert.Equal(t, evt.CreatedAt, evt.GetOccurredAt())
	assert.NotNil(t, evt.GetPayload())
	assert.False(t, evt.GetEventID().IsEmpty())
}

func TestPaymentScheduledEvent_LegacyAPI(t *testing.T) {
	evt := PaymentScheduledEvent{
		PaymentID: domain.NewID(),
		CreatedAt: time.Now().UTC(),
	}
	assert.Equal(t, "rental.payment.scheduled", evt.EventName())
	assert.Equal(t, evt.PaymentID.String(), evt.AggregateID())
	assert.Equal(t, 1, evt.EventVersion())
	assert.Equal(t, evt.CreatedAt, evt.OccurredAt())
}
