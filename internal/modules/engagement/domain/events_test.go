package domain

import (
	"encoding/json"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- EngagementCreatedEvent Tests ---

func TestEngagementCreatedEvent_Fields(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeRental,
	}

	event := NewEngagementCreatedEvent(engagement, sharedDomain.NewID())

	assert.Equal(t, "engagement.created", event.GetEventType())
	assert.Equal(t, engagement.ID, event.EngagementID)
	assert.Equal(t, engagement.PropertyID, event.PropertyID)
	assert.Equal(t, engagement.OwnerID, event.OwnerID)
	assert.Equal(t, engagement.TenantID, event.TenantID)
	assert.Equal(t, "rental", event.EngagementType)
	assert.False(t, event.GetEventID().IsEmpty())
}

// --- EngagementActivatedEvent Tests ---

func TestEngagementActivatedEvent_Fields(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeSales,
	}

	userID := sharedDomain.NewID()
	event := NewEngagementActivatedEvent(engagement, userID)

	assert.Equal(t, "engagement.activated", event.GetEventType())
	assert.Equal(t, engagement.OwnerID, event.OwnerID)
	assert.Equal(t, userID, event.ActivatedBy)
	assert.Equal(t, "sales", event.EngagementType)
}

// --- EngagementPausedEvent Tests ---

func TestEngagementPausedEvent_Fields(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeSales,
	}

	userID := sharedDomain.NewID()
	event := NewEngagementPausedEvent(engagement, userID)

	assert.Equal(t, "engagement.paused", event.GetEventType())
	assert.Equal(t, engagement.PropertyID, event.PropertyID)
	assert.Equal(t, userID, event.PausedBy)
	assert.Equal(t, "sales", event.EngagementType)
}

// --- EngagementClosedEvent Tests ---

func TestEngagementClosedEvent_Fields(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeRental,
	}

	userID := sharedDomain.NewID()
	event := NewEngagementClosedEvent(engagement, userID)

	assert.Equal(t, "engagement.closed", event.GetEventType())
	assert.Equal(t, engagement.ID, event.EngagementID)
	assert.Equal(t, engagement.PropertyID, event.PropertyID)
	assert.Equal(t, engagement.OwnerID, event.OwnerID, "OwnerID should be populated from engagement")
	assert.Equal(t, engagement.TenantID, event.TenantID)
	assert.Equal(t, "rental", event.EngagementType)
	assert.Equal(t, userID, event.ClosedBy)
	assert.False(t, event.GetEventID().IsEmpty())
}

func TestEngagementClosedEvent_OwnerID_Consistency(t *testing.T) {
	// Verify OwnerID is consistently available on all lifecycle events.
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeTax,
	}
	userID := sharedDomain.NewID()

	created := NewEngagementCreatedEvent(engagement, userID)
	activated := NewEngagementActivatedEvent(engagement, userID)
	closed := NewEngagementClosedEvent(engagement, userID)

	// All three events should carry the same OwnerID.
	assert.Equal(t, engagement.OwnerID, created.OwnerID)
	assert.Equal(t, engagement.OwnerID, activated.OwnerID)
	assert.Equal(t, engagement.OwnerID, closed.OwnerID)
}

func TestEngagementClosedEvent_JSONRoundTrip(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeRental,
	}

	original := NewEngagementClosedEvent(engagement, sharedDomain.NewID())

	bytes, err := json.Marshal(original)
	require.NoError(t, err)

	var restored EngagementClosedEvent
	err = json.Unmarshal(bytes, &restored)
	require.NoError(t, err)

	assert.Equal(t, original.EngagementID, restored.EngagementID)
	assert.Equal(t, original.PropertyID, restored.PropertyID)
	assert.Equal(t, original.OwnerID, restored.OwnerID)
	assert.Equal(t, original.TenantID, restored.TenantID)
	assert.Equal(t, original.EngagementType, restored.EngagementType)
	assert.Equal(t, original.ClosedBy, restored.ClosedBy)
}

func TestEngagementClosedEvent_DomainEventInterface(t *testing.T) {
	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeTax,
	}

	userID := sharedDomain.NewID()
	event := NewEngagementClosedEvent(engagement, userID)

	// Verify the DomainEvent interface is satisfied
	assert.Equal(t, "engagement.closed", event.GetEventType())
	assert.Equal(t, engagement.ID, event.GetAggregateID())
	assert.Equal(t, "engagement", event.GetAggregateType())
	assert.Equal(t, engagement.TenantID, event.GetTenantID())
	assert.Equal(t, userID, event.GetUserID())
	assert.False(t, event.GetOccurredAt().IsZero())
	assert.NotNil(t, event.GetPayload())
}

func TestEngagementClosedEvent_AllEngagementTypes(t *testing.T) {
	// Verify the event carries the correct engagement type for all variants.
	types := []struct {
		engType  EngagementType
		expected string
	}{
		{EngagementTypeRental, "rental"},
		{EngagementTypeSales, "sales"},
		{EngagementTypeTax, "tax"},
	}

	for _, tt := range types {
		t.Run(tt.expected, func(t *testing.T) {
			engagement := &Engagement{
				AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
				PropertyID:     sharedDomain.NewID(),
				OwnerID:        sharedDomain.NewID(),
				EngagementType: tt.engType,
			}

			event := NewEngagementClosedEvent(engagement, sharedDomain.NewID())
			assert.Equal(t, tt.expected, event.EngagementType)
		})
	}
}

// --- Event Time Tests ---

func TestEngagementEvents_OccurredAtPopulated(t *testing.T) {
	before := time.Now().UTC().Add(-time.Second)

	engagement := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		EngagementType: EngagementTypeRental,
	}
	userID := sharedDomain.NewID()

	created := NewEngagementCreatedEvent(engagement, userID)
	activated := NewEngagementActivatedEvent(engagement, userID)
	paused := NewEngagementPausedEvent(engagement, userID)
	closed := NewEngagementClosedEvent(engagement, userID)

	after := time.Now().UTC().Add(time.Second)

	assert.True(t, created.GetOccurredAt().After(before) && created.GetOccurredAt().Before(after))
	assert.True(t, activated.GetOccurredAt().After(before) && activated.GetOccurredAt().Before(after))
	assert.True(t, paused.GetOccurredAt().After(before) && paused.GetOccurredAt().Before(after))
	assert.True(t, closed.GetOccurredAt().After(before) && closed.GetOccurredAt().Before(after))
}
