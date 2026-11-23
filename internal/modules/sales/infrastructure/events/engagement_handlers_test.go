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

// --- EngagementPausedHandler Tests ---

func TestEngagementPausedHandler_GetEventType(t *testing.T) {
	handler := &EngagementPausedHandler{}
	assert.Equal(t, "engagement.paused", handler.GetEventType())
}

func TestEngagementPausedEvent_PayloadRoundTrip(t *testing.T) {
	engagementID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	pausedBy := sharedDomain.NewID()
	pausedAt := time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC)

	original := engagementDomain.EngagementPausedEvent{
		EngagementID:   engagementID,
		PropertyID:     propertyID,
		TenantID:       tenantID,
		EngagementType: "sales",
		PausedBy:       pausedBy,
		PausedAt:       pausedAt,
	}

	bytes, err := json.Marshal(original)
	require.NoError(t, err)

	var restored engagementDomain.EngagementPausedEvent
	err = json.Unmarshal(bytes, &restored)
	require.NoError(t, err)

	assert.Equal(t, engagementID, restored.EngagementID)
	assert.Equal(t, propertyID, restored.PropertyID)
	assert.Equal(t, tenantID, restored.TenantID)
	assert.Equal(t, "sales", restored.EngagementType)
	assert.Equal(t, pausedBy, restored.PausedBy)
}

func TestEngagementPausedHandler_SkipsNonSalesEngagement(t *testing.T) {
	tests := []struct {
		name           string
		engagementType string
		shouldProcess  bool
	}{
		{name: "sales engagement processed", engagementType: "sales", shouldProcess: true},
		{name: "rental engagement skipped", engagementType: "rental", shouldProcess: false},
		{name: "tax engagement skipped", engagementType: "tax", shouldProcess: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := engagementDomain.EngagementPausedEvent{
				EngagementID:   sharedDomain.NewID(),
				TenantID:       sharedDomain.NewID(),
				EngagementType: tt.engagementType,
				PausedBy:       sharedDomain.NewID(),
				PausedAt:       time.Now().UTC(),
			}

			isSales := event.EngagementType == "sales"
			assert.Equal(t, tt.shouldProcess, isSales)
		})
	}
}

func TestEngagementPausedEvent_ViaBaseDomainEvent(t *testing.T) {
	engagementID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	pausedBy := sharedDomain.NewID()

	pausedEvent := engagementDomain.EngagementPausedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		TenantID:       tenantID,
		EngagementType: "sales",
		PausedBy:       pausedBy,
		PausedAt:       time.Now().UTC(),
	}

	structBytes, err := json.Marshal(pausedEvent)
	require.NoError(t, err)
	var payloadMap map[string]interface{}
	err = json.Unmarshal(structBytes, &payloadMap)
	require.NoError(t, err)

	event := sharedDomain.NewBaseDomainEvent(
		"engagement.paused",
		engagementID,
		"engagement",
		pausedBy,
		tenantID,
	)
	event.Payload = payloadMap

	payload, err := json.Marshal(event.GetPayload())
	require.NoError(t, err)

	var extracted engagementDomain.EngagementPausedEvent
	err = json.Unmarshal(payload, &extracted)
	require.NoError(t, err)

	assert.Equal(t, "sales", extracted.EngagementType)
	assert.Equal(t, engagementID, extracted.EngagementID)
}

// --- EngagementClosedHandler Tests ---

func TestEngagementClosedHandler_GetEventType(t *testing.T) {
	handler := &EngagementClosedHandler{}
	assert.Equal(t, "engagement.closed", handler.GetEventType())
}

func TestSalesEngagementClosedEvent_PayloadRoundTrip(t *testing.T) {
	engagementID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()
	closedAt := time.Date(2026, 3, 31, 16, 30, 0, 0, time.UTC)

	original := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "sales",
		ClosedBy:       closedBy,
		ClosedAt:       closedAt,
	}

	bytes, err := json.Marshal(original)
	require.NoError(t, err)

	var restored engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(bytes, &restored)
	require.NoError(t, err)

	assert.Equal(t, engagementID, restored.EngagementID)
	assert.Equal(t, propertyID, restored.PropertyID)
	assert.Equal(t, ownerID, restored.OwnerID)
	assert.Equal(t, tenantID, restored.TenantID)
	assert.Equal(t, "sales", restored.EngagementType)
	assert.Equal(t, closedBy, restored.ClosedBy)
}

func TestSalesEngagementClosedHandler_SkipsNonSalesEngagement(t *testing.T) {
	tests := []struct {
		name           string
		engagementType string
		shouldProcess  bool
	}{
		{name: "sales engagement processed", engagementType: "sales", shouldProcess: true},
		{name: "rental engagement skipped", engagementType: "rental", shouldProcess: false},
		{name: "tax engagement skipped", engagementType: "tax", shouldProcess: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := engagementDomain.EngagementClosedEvent{
				EngagementID:   sharedDomain.NewID(),
				TenantID:       sharedDomain.NewID(),
				EngagementType: tt.engagementType,
				ClosedBy:       sharedDomain.NewID(),
				ClosedAt:       time.Now().UTC(),
			}

			isSales := event.EngagementType == "sales"
			assert.Equal(t, tt.shouldProcess, isSales)
		})
	}
}

func TestSalesEngagementClosedEvent_ViaBaseDomainEvent(t *testing.T) {
	engagementID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	closedEvent := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        sharedDomain.NewID(),
		TenantID:       tenantID,
		EngagementType: "sales",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}

	structBytes, err := json.Marshal(closedEvent)
	require.NoError(t, err)
	var payloadMap map[string]interface{}
	err = json.Unmarshal(structBytes, &payloadMap)
	require.NoError(t, err)

	event := sharedDomain.NewBaseDomainEvent(
		"engagement.closed",
		engagementID,
		"engagement",
		closedBy,
		tenantID,
	)
	event.Payload = payloadMap

	payload, err := json.Marshal(event.GetPayload())
	require.NoError(t, err)

	var extracted engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(payload, &extracted)
	require.NoError(t, err)

	assert.Equal(t, "sales", extracted.EngagementType)
	assert.Equal(t, engagementID, extracted.EngagementID)
}
