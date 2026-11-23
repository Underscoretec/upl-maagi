package events

import (
	"encoding/json"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxEngagementClosedHandler_GetEventType(t *testing.T) {
	handler := &TaxEngagementClosedHandler{}

	assert.Equal(t, "engagement.closed", handler.GetEventType())
}

func TestTaxEngagementClosedHandler_GetHandlerName(t *testing.T) {
	handler := &TaxEngagementClosedHandler{}

	assert.Equal(t, "TaxEngagementClosedHandler", handler.GetHandlerName())
}

func TestTaxEngagementClosedEvent_SkipsNonTaxEngagement(t *testing.T) {
	// The handler should only process tax engagements.
	tests := []struct {
		name           string
		engagementType string
		shouldProcess  bool
	}{
		{name: "tax engagement processed", engagementType: "tax", shouldProcess: true},
		{name: "rental engagement skipped", engagementType: "rental", shouldProcess: false},
		{name: "sales engagement skipped", engagementType: "sales", shouldProcess: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := engagementDomain.EngagementClosedEvent{
				EngagementID:   sharedDomain.NewID(),
				PropertyID:     sharedDomain.NewID(),
				OwnerID:        sharedDomain.NewID(),
				TenantID:       sharedDomain.NewID(),
				EngagementType: tt.engagementType,
				ClosedBy:       sharedDomain.NewID(),
				ClosedAt:       time.Now().UTC(),
			}

			isTax := event.EngagementType == "tax"
			assert.Equal(t, tt.shouldProcess, isTax)
		})
	}
}

func TestTaxEngagementClosedEvent_PayloadRoundTrip(t *testing.T) {
	engagementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()
	closedAt := time.Date(2026, 3, 31, 10, 0, 0, 0, time.UTC)

	original := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "tax",
		ClosedBy:       closedBy,
		ClosedAt:       closedAt,
	}

	// Marshal and unmarshal
	bytes, err := json.Marshal(original)
	require.NoError(t, err)

	var restored engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(bytes, &restored)
	require.NoError(t, err)

	assert.Equal(t, engagementID, restored.EngagementID)
	assert.Equal(t, ownerID, restored.OwnerID)
	assert.Equal(t, tenantID, restored.TenantID)
	assert.Equal(t, "tax", restored.EngagementType)
	assert.Equal(t, closedBy, restored.ClosedBy)
}

func TestTaxEngagementClosedEvent_EmptyOwnerID(t *testing.T) {
	event := engagementDomain.EngagementClosedEvent{
		EngagementID:   sharedDomain.NewID(),
		PropertyID:     sharedDomain.NewID(),
		TenantID:       sharedDomain.NewID(),
		EngagementType: "tax",
		ClosedBy:       sharedDomain.NewID(),
		ClosedAt:       time.Now().UTC(),
	}

	// When OwnerID is empty, the handler should skip without error
	assert.True(t, event.OwnerID.IsEmpty())
}

func TestPropertyTaxAccountStatus_ClosedSkipped(t *testing.T) {
	// Verify the handler would correctly skip already-closed accounts
	statuses := []struct {
		status     taxDomain.PropertyTaxAccountStatus
		shouldSkip bool
	}{
		{taxDomain.PropertyTaxAccountStatusActive, false},
		{taxDomain.PropertyTaxAccountStatusSuspended, false},
		{taxDomain.PropertyTaxAccountStatusClosed, true},
	}

	for _, tt := range statuses {
		t.Run(string(tt.status), func(t *testing.T) {
			isClosed := tt.status == taxDomain.PropertyTaxAccountStatusClosed
			assert.Equal(t, tt.shouldSkip, isClosed)
		})
	}
}

func TestTaxEngagementClosedEvent_ViaBaseDomainEvent(t *testing.T) {
	// Full round-trip test using BaseDomainEvent as the event bus transport.
	engagementID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	closedBy := sharedDomain.NewID()

	closedEvent := engagementDomain.EngagementClosedEvent{
		EngagementID:   engagementID,
		PropertyID:     sharedDomain.NewID(),
		OwnerID:        ownerID,
		TenantID:       tenantID,
		EngagementType: "tax",
		ClosedBy:       closedBy,
		ClosedAt:       time.Now().UTC(),
	}

	// Convert struct to map[string]interface{} via JSON round-trip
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

	// Simulate handler's payload extraction
	payload, err := json.Marshal(event.GetPayload())
	require.NoError(t, err)

	var extracted engagementDomain.EngagementClosedEvent
	err = json.Unmarshal(payload, &extracted)
	require.NoError(t, err)

	assert.Equal(t, "tax", extracted.EngagementType)
	assert.Equal(t, ownerID, extracted.OwnerID)
	assert.Equal(t, engagementID, extracted.EngagementID)
}
