package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwnerCountChangedEvent(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())

	event := NewOwnerCountChangedEvent(tenantID, 5, 6, 15, "created")

	assert.Equal(t, EventKPIOwnerCountChanged, event.EventName())
	assert.Equal(t, tenantID.String(), event.AggregateID())
	assert.Equal(t, 1, event.EventVersion())
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, 5, event.OldCount)
	assert.Equal(t, 6, event.NewCount)
	assert.Equal(t, 15, event.PropertiesCount)
	assert.Equal(t, "created", event.ChangeReason)
	assert.WithinDuration(t, time.Now(), event.CreatedAt, time.Second)
	assert.WithinDuration(t, time.Now(), event.OccurredAt(), time.Second)
}

func TestOwnerCountChangedEvent_JSONMarshaling(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	event := NewOwnerCountChangedEvent(tenantID, 5, 6, 15, "created")

	// Marshal to JSON
	data, err := json.Marshal(event)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Unmarshal back
	var unmarshaled OwnerCountChangedEvent
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, event.TenantID, unmarshaled.TenantID)
	assert.Equal(t, event.OldCount, unmarshaled.OldCount)
	assert.Equal(t, event.NewCount, unmarshaled.NewCount)
	assert.Equal(t, event.PropertiesCount, unmarshaled.PropertiesCount)
	assert.Equal(t, event.ChangeReason, unmarshaled.ChangeReason)
}

func TestPropertyCountChangedEvent(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	ownerID := IDFromUUID(uuid.New())

	event := NewPropertyCountChangedEvent(tenantID, 10, 11, &ownerID, "created")

	assert.Equal(t, EventKPIPropertyCountChanged, event.EventName())
	assert.Equal(t, tenantID.String(), event.AggregateID())
	assert.Equal(t, 1, event.EventVersion())
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, 10, event.OldCount)
	assert.Equal(t, 11, event.NewCount)
	assert.NotNil(t, event.OwnerID)
	assert.Equal(t, ownerID, *event.OwnerID)
	assert.Equal(t, "created", event.ChangeReason)
}

func TestPropertyCountChangedEvent_WithoutOwnerID(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())

	event := NewPropertyCountChangedEvent(tenantID, 10, 11, nil, "created")

	assert.Equal(t, EventKPIPropertyCountChanged, event.EventName())
	assert.Nil(t, event.OwnerID)
}

func TestPropertyCountChangedEvent_JSONMarshaling(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	ownerID := IDFromUUID(uuid.New())
	event := NewPropertyCountChangedEvent(tenantID, 10, 11, &ownerID, "created")

	// Marshal to JSON
	data, err := json.Marshal(event)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled PropertyCountChangedEvent
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, event.TenantID, unmarshaled.TenantID)
	assert.Equal(t, event.OldCount, unmarshaled.OldCount)
	assert.Equal(t, event.NewCount, unmarshaled.NewCount)
	assert.NotNil(t, unmarshaled.OwnerID)
	assert.Equal(t, *event.OwnerID, *unmarshaled.OwnerID)
}

func TestRenterCountChangedEvent(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	propertyID := IDFromUUID(uuid.New())

	event := NewRenterCountChangedEvent(tenantID, 20, 21, &propertyID, "lease_created")

	assert.Equal(t, EventKPIRenterCountChanged, event.EventName())
	assert.Equal(t, tenantID.String(), event.AggregateID())
	assert.Equal(t, 1, event.EventVersion())
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, 20, event.OldCount)
	assert.Equal(t, 21, event.NewCount)
	assert.NotNil(t, event.PropertyID)
	assert.Equal(t, propertyID, *event.PropertyID)
	assert.Equal(t, "lease_created", event.ChangeReason)
}

func TestRenterCountChangedEvent_JSONMarshaling(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	propertyID := IDFromUUID(uuid.New())
	event := NewRenterCountChangedEvent(tenantID, 20, 21, &propertyID, "lease_created")

	// Marshal to JSON
	data, err := json.Marshal(event)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled RenterCountChangedEvent
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, event.TenantID, unmarshaled.TenantID)
	assert.Equal(t, event.OldCount, unmarshaled.OldCount)
	assert.Equal(t, event.NewCount, unmarshaled.NewCount)
	assert.NotNil(t, unmarshaled.PropertyID)
	assert.Equal(t, *event.PropertyID, *unmarshaled.PropertyID)
}

func TestMaintenanceCountChangedEvent(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())

	event := NewMaintenanceCountChangedEvent(tenantID, 3, 4, "pending", "created")

	assert.Equal(t, EventKPIMaintenanceCountChanged, event.EventName())
	assert.Equal(t, tenantID.String(), event.AggregateID())
	assert.Equal(t, 1, event.EventVersion())
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, 3, event.OldCount)
	assert.Equal(t, 4, event.NewCount)
	assert.Equal(t, "pending", event.Status)
	assert.Equal(t, "created", event.ChangeReason)
}

func TestMaintenanceCountChangedEvent_JSONMarshaling(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	event := NewMaintenanceCountChangedEvent(tenantID, 3, 4, "pending", "created")

	// Marshal to JSON
	data, err := json.Marshal(event)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled MaintenanceCountChangedEvent
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, event.TenantID, unmarshaled.TenantID)
	assert.Equal(t, event.OldCount, unmarshaled.OldCount)
	assert.Equal(t, event.NewCount, unmarshaled.NewCount)
	assert.Equal(t, event.Status, unmarshaled.Status)
	assert.Equal(t, event.ChangeReason, unmarshaled.ChangeReason)
}

func TestRevenueChangedEvent(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	invoiceID := IDFromUUID(uuid.New())
	oldRevenue := Money{Amount: 100000, Currency: "XOF"}
	newRevenue := Money{Amount: 125000, Currency: "XOF"}

	event := NewRevenueChangedEvent(tenantID, oldRevenue, newRevenue, "2025-03", &invoiceID, "invoice_created")

	assert.Equal(t, EventKPIRevenueChanged, event.EventName())
	assert.Equal(t, tenantID.String(), event.AggregateID())
	assert.Equal(t, 1, event.EventVersion())
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, oldRevenue.Amount, event.OldRevenue.Amount)
	assert.Equal(t, newRevenue.Amount, event.NewRevenue.Amount)
	assert.Equal(t, "2025-03", event.Month)
	assert.NotNil(t, event.InvoiceID)
	assert.Equal(t, invoiceID, *event.InvoiceID)
	assert.Equal(t, "invoice_created", event.ChangeReason)
}

func TestRevenueChangedEvent_JSONMarshaling(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	invoiceID := IDFromUUID(uuid.New())
	oldRevenue := Money{Amount: 100000, Currency: "XOF"}
	newRevenue := Money{Amount: 125000, Currency: "XOF"}

	event := NewRevenueChangedEvent(tenantID, oldRevenue, newRevenue, "2025-03", &invoiceID, "invoice_created")

	// Marshal to JSON
	data, err := json.Marshal(event)
	require.NoError(t, err)

	// Unmarshal back
	var unmarshaled RevenueChangedEvent
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, event.TenantID, unmarshaled.TenantID)
	assert.Equal(t, event.OldRevenue.Amount, unmarshaled.OldRevenue.Amount)
	assert.Equal(t, event.OldRevenue.Currency, unmarshaled.OldRevenue.Currency)
	assert.Equal(t, event.NewRevenue.Amount, unmarshaled.NewRevenue.Amount)
	assert.Equal(t, event.NewRevenue.Currency, unmarshaled.NewRevenue.Currency)
	assert.Equal(t, event.Month, unmarshaled.Month)
	assert.NotNil(t, unmarshaled.InvoiceID)
	assert.Equal(t, *event.InvoiceID, *unmarshaled.InvoiceID)
}

func TestRevenueChangedEvent_WithoutInvoiceID(t *testing.T) {
	tenantID := IDFromUUID(uuid.New())
	oldRevenue := Money{Amount: 100000, Currency: "XOF"}
	newRevenue := Money{Amount: 125000, Currency: "XOF"}

	event := NewRevenueChangedEvent(tenantID, oldRevenue, newRevenue, "2025-03", nil, "payment_received")

	assert.Equal(t, EventKPIRevenueChanged, event.EventName())
	assert.Nil(t, event.InvoiceID)
	assert.Equal(t, "payment_received", event.ChangeReason)
}
