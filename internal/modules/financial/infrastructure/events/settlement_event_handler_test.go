package events

import (
	"encoding/json"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettlementEventHandler_GetEventType(t *testing.T) {
	handler := &SettlementEventHandler{}

	assert.Equal(t, "rental.lease.settlement_calculated", handler.GetEventType())
}

func TestSettlementEventHandler_GetHandlerName(t *testing.T) {
	handler := &SettlementEventHandler{}

	assert.Equal(t, "SettlementEventHandler", handler.GetHandlerName())
}

func TestConvertToSettlementRequest_Success(t *testing.T) {
	handler := &SettlementEventHandler{}

	leaseID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	unitID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()
	terminationDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	deposit := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")
	deductionsTotal := sharedDomain.NewMoneyFromMinorUnits(200000, "XOF")
	netBalance := sharedDomain.NewMoneyFromMinorUnits(-300000, "XOF")
	deductionAmount := sharedDomain.NewMoneyFromMinorUnits(200000, "XOF")

	// Build payload map matching what LeaseSettlementCalculatedEvent produces
	payload := map[string]interface{}{
		"lease_id":              leaseID,
		"renter_id":             renterID,
		"owner_id":              ownerID,
		"property_id":           propertyID,
		"unit_id":               unitID,
		"tenant_id":             tenantID,
		"termination_date":      terminationDate,
		"security_deposit_held": deposit,
		"deductions": []map[string]interface{}{
			{
				"type":        "unpaid_rent",
				"description": "March 2026 rent",
				"amount":      deductionAmount,
				"reference":   "INV-001",
			},
		},
		"deductions_total": deductionsTotal,
		"net_balance":      netBalance,
		"calculated_by":    calculatedBy,
		"notes":            "Test settlement",
	}

	// Create a mock event with the payload
	event := sharedDomain.NewBaseDomainEvent(
		"rental.lease.settlement_calculated",
		leaseID,
		"lease",
		calculatedBy,
		tenantID,
	)
	event.Payload = payload

	// Convert
	req, err := handler.convertToSettlementRequest(event)
	require.NoError(t, err)

	assert.Equal(t, leaseID, req.LeaseID)
	assert.Equal(t, renterID, req.RenterID)
	assert.Equal(t, ownerID, req.OwnerID)
	assert.Equal(t, propertyID, req.PropertyID)
	assert.NotNil(t, req.UnitID)
	assert.Equal(t, unitID, *req.UnitID)
	assert.Equal(t, tenantID, req.TenantID)
	assert.Equal(t, calculatedBy, req.CalculatedBy)
	assert.Equal(t, "Test settlement", req.Notes)
	assert.Len(t, req.Deductions, 1)
	assert.Equal(t, "unpaid_rent", req.Deductions[0].Type)
	assert.Equal(t, "March 2026 rent", req.Deductions[0].Description)
	assert.Equal(t, "INV-001", req.Deductions[0].Reference)
}

func TestConvertToSettlementRequest_NoDeductions(t *testing.T) {
	handler := &SettlementEventHandler{}

	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()

	deposit := sharedDomain.NewMoneyFromMinorUnits(500000, "XOF")
	zero := sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
	negDeposit := sharedDomain.NewMoneyFromMinorUnits(-500000, "XOF")

	payload := map[string]interface{}{
		"lease_id":              leaseID,
		"renter_id":             sharedDomain.NewID(),
		"owner_id":              sharedDomain.NewID(),
		"property_id":           sharedDomain.NewID(),
		"tenant_id":             tenantID,
		"termination_date":      time.Now().UTC(),
		"security_deposit_held": deposit,
		"deductions":            []map[string]interface{}{},
		"deductions_total":      zero,
		"net_balance":           negDeposit,
		"calculated_by":         calculatedBy,
	}

	event := sharedDomain.NewBaseDomainEvent(
		"rental.lease.settlement_calculated",
		leaseID,
		"lease",
		calculatedBy,
		tenantID,
	)
	event.Payload = payload

	req, err := handler.convertToSettlementRequest(event)
	require.NoError(t, err)

	assert.Empty(t, req.Deductions)
	assert.Equal(t, "", req.Notes)
}

func TestConvertToSettlementRequest_WithoutUnitID(t *testing.T) {
	handler := &SettlementEventHandler{}

	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()

	payload := map[string]interface{}{
		"lease_id":              leaseID,
		"renter_id":             sharedDomain.NewID(),
		"owner_id":              sharedDomain.NewID(),
		"property_id":           sharedDomain.NewID(),
		"tenant_id":             tenantID,
		"termination_date":      time.Now().UTC(),
		"security_deposit_held": sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		"deductions":            []map[string]interface{}{},
		"deductions_total":      sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		"net_balance":           sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		"calculated_by":         calculatedBy,
	}

	event := sharedDomain.NewBaseDomainEvent(
		"rental.lease.settlement_calculated",
		leaseID,
		"lease",
		calculatedBy,
		tenantID,
	)
	event.Payload = payload

	req, err := handler.convertToSettlementRequest(event)
	require.NoError(t, err)

	// UnitID should be nil when not provided
	assert.Nil(t, req.UnitID)
}

func TestConvertToSettlementRequest_MultipleDeductions(t *testing.T) {
	handler := &SettlementEventHandler{}

	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()

	deductions := []map[string]interface{}{
		{
			"type":        "unpaid_rent",
			"description": "March 2026",
			"amount":      sharedDomain.NewMoneyFromMinorUnits(100000, "XOF"),
		},
		{
			"type":        "late_fees",
			"description": "Late fee March",
			"amount":      sharedDomain.NewMoneyFromMinorUnits(5000, "XOF"),
		},
		{
			"type":        "repair_cost",
			"description": "Wall repair",
			"amount":      sharedDomain.NewMoneyFromMinorUnits(50000, "XOF"),
			"reference":   "MNT-042",
		},
	}

	payload := map[string]interface{}{
		"lease_id":              leaseID,
		"renter_id":             sharedDomain.NewID(),
		"owner_id":              sharedDomain.NewID(),
		"property_id":           sharedDomain.NewID(),
		"tenant_id":             tenantID,
		"termination_date":      time.Now().UTC(),
		"security_deposit_held": sharedDomain.NewMoneyFromMinorUnits(500000, "XOF"),
		"deductions":            deductions,
		"deductions_total":      sharedDomain.NewMoneyFromMinorUnits(155000, "XOF"),
		"net_balance":           sharedDomain.NewMoneyFromMinorUnits(-345000, "XOF"),
		"calculated_by":         calculatedBy,
	}

	event := sharedDomain.NewBaseDomainEvent(
		"rental.lease.settlement_calculated",
		leaseID,
		"lease",
		calculatedBy,
		tenantID,
	)
	event.Payload = payload

	req, err := handler.convertToSettlementRequest(event)
	require.NoError(t, err)

	require.Len(t, req.Deductions, 3)
	assert.Equal(t, "unpaid_rent", req.Deductions[0].Type)
	assert.Equal(t, "late_fees", req.Deductions[1].Type)
	assert.Equal(t, "repair_cost", req.Deductions[2].Type)
	assert.Equal(t, "MNT-042", req.Deductions[2].Reference)
	assert.Equal(t, "", req.Deductions[0].Reference)
}

func TestConvertToSettlementRequest_PayloadRoundTrip(t *testing.T) {
	// Verify that the payload survives JSON marshal/unmarshal (simulating event bus transit)
	handler := &SettlementEventHandler{}

	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	calculatedBy := sharedDomain.NewID()
	terminationDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

	originalPayload := map[string]interface{}{
		"lease_id":              leaseID,
		"renter_id":             sharedDomain.NewID(),
		"owner_id":              sharedDomain.NewID(),
		"property_id":           sharedDomain.NewID(),
		"tenant_id":             tenantID,
		"termination_date":      terminationDate,
		"security_deposit_held": sharedDomain.NewMoneyFromMinorUnits(300000, "XOF"),
		"deductions": []map[string]interface{}{
			{
				"type":        "cleaning_fee",
				"description": "Deep cleaning",
				"amount":      sharedDomain.NewMoneyFromMinorUnits(25000, "XOF"),
			},
		},
		"deductions_total": sharedDomain.NewMoneyFromMinorUnits(25000, "XOF"),
		"net_balance":      sharedDomain.NewMoneyFromMinorUnits(-275000, "XOF"),
		"calculated_by":    calculatedBy,
		"notes":            "Round trip test",
	}

	// Simulate event bus round-trip: marshal then unmarshal the payload
	payloadBytes, err := json.Marshal(originalPayload)
	require.NoError(t, err)

	var roundTripped map[string]interface{}
	err = json.Unmarshal(payloadBytes, &roundTripped)
	require.NoError(t, err)

	event := sharedDomain.NewBaseDomainEvent(
		"rental.lease.settlement_calculated",
		leaseID,
		"lease",
		calculatedBy,
		tenantID,
	)
	event.Payload = roundTripped

	req, err := handler.convertToSettlementRequest(event)
	require.NoError(t, err)

	assert.Equal(t, "Round trip test", req.Notes)
	assert.Len(t, req.Deductions, 1)
	assert.Equal(t, "cleaning_fee", req.Deductions[0].Type)
}
