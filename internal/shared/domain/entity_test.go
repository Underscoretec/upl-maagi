package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type EntityTestSuite struct {
	suite.Suite
	tenantID  ID
	createdBy ID
}

func (suite *EntityTestSuite) SetupTest() {
	suite.tenantID = NewID()
	suite.createdBy = NewID()
}

func (suite *EntityTestSuite) TestNewEntity() {
	// Test with empty ID (should generate new one)
	entity := NewEntity(ID{}, suite.tenantID, suite.createdBy)
	
	assert.False(suite.T(), entity.ID.IsEmpty())
	assert.Equal(suite.T(), suite.tenantID, entity.TenantID)
	assert.Equal(suite.T(), suite.createdBy, entity.CreatedBy)
	assert.Equal(suite.T(), suite.createdBy, entity.UpdatedBy)
	assert.WithinDuration(suite.T(), time.Now().UTC(), entity.CreatedAt, time.Second)
	assert.WithinDuration(suite.T(), time.Now().UTC(), entity.UpdatedAt, time.Second)
}

func (suite *EntityTestSuite) TestNewEntityWithSpecificID() {
	// Test with specific ID
	specificID := NewID()
	entity := NewEntity(specificID, suite.tenantID, suite.createdBy)
	
	assert.Equal(suite.T(), specificID, entity.ID)
	assert.Equal(suite.T(), suite.tenantID, entity.TenantID)
	assert.Equal(suite.T(), suite.createdBy, entity.CreatedBy)
}

func (suite *EntityTestSuite) TestEntityGetID() {
	entity := NewEntity(ID{}, suite.tenantID, suite.createdBy)
	
	assert.Equal(suite.T(), entity.ID, entity.GetID())
}

func (suite *EntityTestSuite) TestEntitySetID() {
	entity := NewEntity(ID{}, suite.tenantID, suite.createdBy)
	newID := NewID()
	
	entity.SetID(newID)
	assert.Equal(suite.T(), newID, entity.ID)
}

func (suite *EntityTestSuite) TestEntityIsNew() {
	// Test with empty ID
	emptyEntity := Entity{}
	assert.True(suite.T(), emptyEntity.IsNew())
	
	// Test with valid ID
	entity := NewEntity(ID{}, suite.tenantID, suite.createdBy)
	assert.False(suite.T(), entity.IsNew())
}

func (suite *EntityTestSuite) TestNewAggregateRoot() {
	// Test with empty ID
	aggRoot := NewAggregateRoot(ID{}, suite.tenantID, suite.createdBy)
	
	assert.False(suite.T(), aggRoot.ID.IsEmpty())
	assert.Equal(suite.T(), suite.tenantID, aggRoot.TenantID)
	assert.Equal(suite.T(), suite.createdBy, aggRoot.CreatedBy)
	assert.Equal(suite.T(), suite.createdBy, aggRoot.UpdatedBy)
	assert.Equal(suite.T(), 0, aggRoot.Version)
	assert.NotNil(suite.T(), aggRoot.events)
	assert.Empty(suite.T(), aggRoot.events)
}

func (suite *EntityTestSuite) TestNewAggregateRootWithSpecificID() {
	// Test with specific ID
	specificID := NewID()
	aggRoot := NewAggregateRoot(specificID, suite.tenantID, suite.createdBy)
	
	assert.Equal(suite.T(), specificID, aggRoot.ID)
	assert.Equal(suite.T(), suite.tenantID, aggRoot.TenantID)
}

func (suite *EntityTestSuite) TestAggregateRootVersionManagement() {
	aggRoot := NewAggregateRoot(ID{}, suite.tenantID, suite.createdBy)
	
	// Test initial version
	assert.Equal(suite.T(), 0, aggRoot.GetVersion())
	
	// Test increment version
	aggRoot.IncrementVersion()
	assert.Equal(suite.T(), 1, aggRoot.GetVersion())
	
	aggRoot.IncrementVersion()
	assert.Equal(suite.T(), 2, aggRoot.GetVersion())
}

func (suite *EntityTestSuite) TestAggregateRootTenantManagement() {
	aggRoot := NewAggregateRoot(ID{}, suite.tenantID, suite.createdBy)
	
	// Test get tenant ID
	assert.Equal(suite.T(), suite.tenantID, aggRoot.GetTenantID())
	
	// Test set tenant ID
	newTenantID := NewID()
	aggRoot.SetTenantID(newTenantID)
	assert.Equal(suite.T(), newTenantID, aggRoot.GetTenantID())
	assert.Equal(suite.T(), newTenantID, aggRoot.Entity.TenantID)
}

func (suite *EntityTestSuite) TestAggregateRootEventManagement() {
	aggRoot := NewAggregateRoot(ID{}, suite.tenantID, suite.createdBy)
	
	// Test initial events
	assert.Empty(suite.T(), aggRoot.GetEvents())
	
	// Create mock domain event
	mockEvent := NewBaseDomainEvent("TestEvent", aggRoot.ID, "TestAggregate", suite.createdBy, suite.tenantID)
	
	// Test add event
	aggRoot.AddEvent(mockEvent)
	events := aggRoot.GetEvents()
	assert.Len(suite.T(), events, 1)
	assert.Equal(suite.T(), mockEvent, events[0])
	
	// Test add multiple events
	mockEvent2 := NewBaseDomainEvent("TestEvent2", aggRoot.ID, "TestAggregate", suite.createdBy, suite.tenantID)
	aggRoot.AddEvent(mockEvent2)
	events = aggRoot.GetEvents()
	assert.Len(suite.T(), events, 2)
	
	// Test clear events
	aggRoot.ClearEvents()
	assert.Empty(suite.T(), aggRoot.GetEvents())
}

func (suite *EntityTestSuite) TestBaseDomainEvent() {
	aggregateID := NewID()
	eventType := "TestEvent"
	aggregateType := "TestAggregate"
	
	event := NewBaseDomainEvent(eventType, aggregateID, aggregateType, suite.createdBy, suite.tenantID)
	
	// Test event properties
	assert.False(suite.T(), event.EventID.IsEmpty())
	assert.Equal(suite.T(), eventType, event.EventType)
	assert.Equal(suite.T(), aggregateID, event.AggregateID)
	assert.Equal(suite.T(), aggregateType, event.AggregateType)
	assert.Equal(suite.T(), suite.createdBy, event.UserID)
	assert.Equal(suite.T(), suite.tenantID, event.TenantID)
	assert.WithinDuration(suite.T(), time.Now().UTC(), event.OccurredAt, time.Second)
	assert.NotNil(suite.T(), event.Payload)
	assert.NotNil(suite.T(), event.Metadata)
	
	// Test getter methods
	assert.Equal(suite.T(), event.EventID, event.GetEventID())
	assert.Equal(suite.T(), eventType, event.GetEventType())
	assert.Equal(suite.T(), aggregateID, event.GetAggregateID())
	assert.Equal(suite.T(), aggregateType, event.GetAggregateType())
	assert.Equal(suite.T(), suite.createdBy, event.GetUserID())
	assert.Equal(suite.T(), suite.tenantID, event.GetTenantID())
	assert.Equal(suite.T(), event.OccurredAt, event.GetOccurredAt())
	assert.Equal(suite.T(), event.Payload, event.GetPayload())
}

func TestEntityTestSuite(t *testing.T) {
	suite.Run(t, new(EntityTestSuite))
}