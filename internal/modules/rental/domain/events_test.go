package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type ProspectPipelineEventsTestSuite struct {
	suite.Suite
	prospectID domain.ID
	tenantID   domain.ID
	userID     domain.ID
	propertyID domain.ID
	leaseID    domain.ID
	now        time.Time
}

func (suite *ProspectPipelineEventsTestSuite) SetupTest() {
	suite.prospectID = domain.NewID()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.leaseID = domain.NewID()
	suite.now = time.Now().UTC()
}

func TestProspectPipelineEventsSuite(t *testing.T) {
	suite.Run(t, new(ProspectPipelineEventsTestSuite))
}

// ===== LeaseCreatedForProspectEvent tests =====

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_EventName() {
	event := LeaseCreatedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		CreatedBy:  suite.userID,
		CreatedAt:  suite.now,
	}
	assert.Equal(suite.T(), "rental.prospect.lease_created", event.EventName())
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_AggregateID() {
	event := LeaseCreatedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		CreatedBy:  suite.userID,
		CreatedAt:  suite.now,
	}
	assert.Equal(suite.T(), suite.prospectID.String(), event.AggregateID())
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_EventVersion() {
	event := LeaseCreatedForProspectEvent{}
	assert.Equal(suite.T(), 1, event.EventVersion())
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_OccurredAt() {
	event := LeaseCreatedForProspectEvent{
		CreatedAt: suite.now,
	}
	assert.Equal(suite.T(), suite.now, event.OccurredAt())
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_DomainEventInterface() {
	event := LeaseCreatedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		CreatedBy:  suite.userID,
		CreatedAt:  suite.now,
	}

	assert.Equal(suite.T(), "rental.prospect.lease_created", event.GetEventType())
	assert.Equal(suite.T(), suite.prospectID, event.GetAggregateID())
	assert.Equal(suite.T(), "prospect", event.GetAggregateType())
	assert.Equal(suite.T(), suite.now, event.GetOccurredAt())
	assert.Equal(suite.T(), suite.userID, event.GetUserID())
	assert.Equal(suite.T(), suite.tenantID, event.GetTenantID())
	assert.NotNil(suite.T(), event.GetPayload())
	// GetEventID returns a newly generated ID on each call — just verify it is non-zero
	assert.False(suite.T(), event.GetEventID().IsZero())
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_WithOptionalLeaseID() {
	event := LeaseCreatedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		LeaseID:    &suite.leaseID,
		CreatedBy:  suite.userID,
		CreatedAt:  suite.now,
	}

	assert.NotNil(suite.T(), event.LeaseID)
	assert.Equal(suite.T(), suite.leaseID, *event.LeaseID)
}

func (suite *ProspectPipelineEventsTestSuite) TestLeaseCreatedForProspectEvent_WithoutOptionalLeaseID() {
	event := LeaseCreatedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		CreatedBy:  suite.userID,
		CreatedAt:  suite.now,
	}

	assert.Nil(suite.T(), event.LeaseID)
}

// ===== PaymentReceivedForProspectEvent tests =====

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_EventName() {
	event := PaymentReceivedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		ReceivedBy: suite.userID,
		ReceivedAt: suite.now,
	}
	assert.Equal(suite.T(), "rental.prospect.payment_received", event.EventName())
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_AggregateID() {
	event := PaymentReceivedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		ReceivedBy: suite.userID,
		ReceivedAt: suite.now,
	}
	assert.Equal(suite.T(), suite.prospectID.String(), event.AggregateID())
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_EventVersion() {
	event := PaymentReceivedForProspectEvent{}
	assert.Equal(suite.T(), 1, event.EventVersion())
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_OccurredAt() {
	event := PaymentReceivedForProspectEvent{
		ReceivedAt: suite.now,
	}
	assert.Equal(suite.T(), suite.now, event.OccurredAt())
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_DomainEventInterface() {
	event := PaymentReceivedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		ReceivedBy: suite.userID,
		ReceivedAt: suite.now,
	}

	assert.Equal(suite.T(), "rental.prospect.payment_received", event.GetEventType())
	assert.Equal(suite.T(), suite.prospectID, event.GetAggregateID())
	assert.Equal(suite.T(), "prospect", event.GetAggregateType())
	assert.Equal(suite.T(), suite.now, event.GetOccurredAt())
	assert.Equal(suite.T(), suite.userID, event.GetUserID())
	assert.Equal(suite.T(), suite.tenantID, event.GetTenantID())
	assert.NotNil(suite.T(), event.GetPayload())
	assert.False(suite.T(), event.GetEventID().IsZero())
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_WithOptionalAmount() {
	amount := domain.Money{Amount: 500000, Currency: "XOF"}
	event := PaymentReceivedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		Amount:     &amount,
		ReceivedBy: suite.userID,
		ReceivedAt: suite.now,
	}

	assert.NotNil(suite.T(), event.Amount)
	assert.Equal(suite.T(), int64(500000), event.Amount.Amount)
	assert.Equal(suite.T(), "XOF", event.Amount.Currency)
}

func (suite *ProspectPipelineEventsTestSuite) TestPaymentReceivedForProspectEvent_WithoutOptionalAmount() {
	event := PaymentReceivedForProspectEvent{
		ProspectID: suite.prospectID,
		TenantID:   suite.tenantID,
		ReceivedBy: suite.userID,
		ReceivedAt: suite.now,
	}

	assert.Nil(suite.T(), event.Amount)
}

// ===== KeysHandedOverEvent tests =====

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_EventName() {
	event := KeysHandedOverEvent{
		ProspectID:   suite.prospectID,
		TenantID:     suite.tenantID,
		HandedOverBy: suite.userID,
		HandedOverAt: suite.now,
	}
	assert.Equal(suite.T(), "rental.prospect.keys_handed_over", event.EventName())
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_AggregateID() {
	event := KeysHandedOverEvent{
		ProspectID:   suite.prospectID,
		TenantID:     suite.tenantID,
		HandedOverBy: suite.userID,
		HandedOverAt: suite.now,
	}
	assert.Equal(suite.T(), suite.prospectID.String(), event.AggregateID())
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_EventVersion() {
	event := KeysHandedOverEvent{}
	assert.Equal(suite.T(), 1, event.EventVersion())
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_OccurredAt() {
	event := KeysHandedOverEvent{
		HandedOverAt: suite.now,
	}
	assert.Equal(suite.T(), suite.now, event.OccurredAt())
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_DomainEventInterface() {
	event := KeysHandedOverEvent{
		ProspectID:   suite.prospectID,
		TenantID:     suite.tenantID,
		HandedOverBy: suite.userID,
		HandedOverAt: suite.now,
	}

	assert.Equal(suite.T(), "rental.prospect.keys_handed_over", event.GetEventType())
	assert.Equal(suite.T(), suite.prospectID, event.GetAggregateID())
	assert.Equal(suite.T(), "prospect", event.GetAggregateType())
	assert.Equal(suite.T(), suite.now, event.GetOccurredAt())
	assert.Equal(suite.T(), suite.userID, event.GetUserID())
	assert.Equal(suite.T(), suite.tenantID, event.GetTenantID())
	assert.NotNil(suite.T(), event.GetPayload())
	assert.False(suite.T(), event.GetEventID().IsZero())
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_WithOptionalPropertyID() {
	event := KeysHandedOverEvent{
		ProspectID:   suite.prospectID,
		TenantID:     suite.tenantID,
		PropertyID:   &suite.propertyID,
		HandedOverBy: suite.userID,
		HandedOverAt: suite.now,
	}

	assert.NotNil(suite.T(), event.PropertyID)
	assert.Equal(suite.T(), suite.propertyID, *event.PropertyID)
}

func (suite *ProspectPipelineEventsTestSuite) TestKeysHandedOverEvent_WithoutOptionalPropertyID() {
	event := KeysHandedOverEvent{
		ProspectID:   suite.prospectID,
		TenantID:     suite.tenantID,
		HandedOverBy: suite.userID,
		HandedOverAt: suite.now,
	}

	assert.Nil(suite.T(), event.PropertyID)
}
