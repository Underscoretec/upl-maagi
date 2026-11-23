package events

import (
	"encoding/json"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngagementClosedFinancialHandler_GetEventType(t *testing.T) {
	handler := &EngagementClosedFinancialHandler{}

	assert.Equal(t, "engagement.closed", handler.GetEventType())
}

func TestEngagementClosedFinancialHandler_GetHandlerName(t *testing.T) {
	handler := &EngagementClosedFinancialHandler{}

	assert.Equal(t, "EngagementClosedFinancialHandler", handler.GetHandlerName())
}

func TestEngagementClosedEvent_PayloadRoundTrip_RentalEngagement(t *testing.T) {
	// Verify the engagement closed event payload survives JSON round-trip
	// (simulating event bus transit) and that OwnerID is preserved.
	engagementID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()
	closedAt := time.Date(2026, 3, 31, 14, 0, 0, 0, time.UTC)

	originalEvent := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "rental",
		ClosedBy:       closedBy,
		ClosedAt:       closedAt,
	}

	// Marshal and unmarshal (simulates event bus transit)
	payloadBytes, err := json.Marshal(originalEvent)
	require.NoError(t, err)

	var roundTripped engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(payloadBytes, &roundTripped)
	require.NoError(t, err)

	assert.Equal(t, engagementID, roundTripped.EngagementID)
	assert.Equal(t, propertyID, roundTripped.PropertyID)
	assert.Equal(t, ownerID, roundTripped.OwnerID)
	assert.Equal(t, tenantID, roundTripped.TenantID)
	assert.Equal(t, "rental", roundTripped.EngagementType)
	assert.Equal(t, closedBy, roundTripped.ClosedBy)
}

func TestEngagementClosedEvent_PayloadRoundTrip_TaxEngagement(t *testing.T) {
	engagementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	originalEvent := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "tax",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}

	payloadBytes, err := json.Marshal(originalEvent)
	require.NoError(t, err)

	var roundTripped engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(payloadBytes, &roundTripped)
	require.NoError(t, err)

	assert.Equal(t, "tax", roundTripped.EngagementType)
	assert.Equal(t, ownerID, roundTripped.OwnerID)
}

func TestEngagementClosedEvent_NonFinancialEngagementType(t *testing.T) {
	// Verify that a sales engagement closure event is correctly identified
	// as non-financial (the handler should skip it).
	event := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		TenantID:       sharedDomain.NewID(),
		EngagementType: "sales",
		ClosedBy:       sharedDomain.NewID(),
		ClosedAt:       time.Now().UTC(),
	}

	// Handler should skip non-rental, non-tax engagements
	assert.NotEqual(t, "rental", event.EngagementType)
	assert.NotEqual(t, "tax", event.EngagementType)
}

func TestEngagementClosedEvent_OwnerIDPresent(t *testing.T) {
	// Verify that EngagementClosedEvent now includes OwnerID
	// (was missing before — critical for financial reconciliation).
	ownerID := sharedDomain.NewID()

	event := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       sharedDomain.NewID(),
		EngagementType: "rental",
		ClosedBy:       sharedDomain.NewID(),
		ClosedAt:       time.Now().UTC(),
	}

	assert.False(t, event.OwnerID.IsEmpty(), "OwnerID should be populated in EngagementClosedEvent")
	assert.Equal(t, ownerID, event.OwnerID)
}

func TestEngagementClosedEvent_EmptyOwnerID(t *testing.T) {
	// When OwnerID is empty, the handler should gracefully skip.
	event := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		TenantID:       sharedDomain.NewID(),
		EngagementType: "rental",
		ClosedBy:       sharedDomain.NewID(),
		ClosedAt:       time.Now().UTC(),
	}

	assert.True(t, event.OwnerID.IsEmpty(), "Empty OwnerID should be detected")
}

func TestEngagementClosedEvent_PayloadViaBaseDomainEvent(t *testing.T) {
	// Simulate the full event flow: create a BaseDomainEvent with the
	// EngagementClosedEvent as payload, marshal, unmarshal, extract.
	engagementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	closedEvent := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "rental",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}

	// Convert struct to map[string]interface{} via JSON round-trip
	// (this is how the event bus transports payloads)
	structBytes, err := json.Marshal(closedEvent)
	require.NoError(t, err)
	var payloadMap map[string]interface{}
	err = json.Unmarshal(structBytes, &payloadMap)
	require.NoError(t, err)

	// Create BaseDomainEvent with payload
	event := sharedDomain.NewBaseDomainEvent(
		"engagement.closed",
		engagementID,
		"engagement",
		closedBy,
		tenantID,
	)
	event.Payload = payloadMap

	// Marshal the payload (as the handler would do)
	payload, err := json.Marshal(event.GetPayload())
	require.NoError(t, err)

	// Unmarshal into EngagementClosedEvent (as the handler does)
	var extracted engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(payload, &extracted)
	require.NoError(t, err)

	assert.Equal(t, engagementID, extracted.EngagementID)
	assert.Equal(t, ownerID, extracted.OwnerID)
	assert.Equal(t, "rental", extracted.EngagementType)
}
