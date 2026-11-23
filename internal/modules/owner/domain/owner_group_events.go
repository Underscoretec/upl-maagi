package domain

import (
	"maagi/internal/shared/domain"
)

// Owner group domain events
const (
	OwnerGroupCreatedEventType       = "owner_group.created"
	OwnerGroupMemberAddedEventType   = "owner_group.member_added"
	OwnerGroupMemberRemovedEventType = "owner_group.member_removed"
)

// OwnerGroupCreatedEvent is fired when a new owner group is created
type OwnerGroupCreatedEvent struct {
	domain.BaseDomainEvent
	GroupName string         `json:"group_name"`
	GroupType OwnerGroupType `json:"group_type"`
}

func NewOwnerGroupCreatedEvent(groupID, tenantID, userID domain.ID, name string, groupType OwnerGroupType) OwnerGroupCreatedEvent {
	event := OwnerGroupCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerGroupCreatedEventType, groupID, "owner_group", userID, tenantID),
		GroupName:       name,
		GroupType:       groupType,
	}
	event.Payload["group_name"] = name
	event.Payload["group_type"] = string(groupType)
	return event
}

// OwnerGroupMemberAddedEvent is fired when an owner is added to a group
type OwnerGroupMemberAddedEvent struct {
	domain.BaseDomainEvent
	OwnerID domain.ID `json:"owner_id"`
}

func NewOwnerGroupMemberAddedEvent(groupID, tenantID, userID, ownerID domain.ID) OwnerGroupMemberAddedEvent {
	event := OwnerGroupMemberAddedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerGroupMemberAddedEventType, groupID, "owner_group", userID, tenantID),
		OwnerID:         ownerID,
	}
	event.Payload["owner_id"] = ownerID.String()
	return event
}

// OwnerGroupMemberRemovedEvent is fired when an owner is removed from a group
type OwnerGroupMemberRemovedEvent struct {
	domain.BaseDomainEvent
	OwnerID domain.ID `json:"owner_id"`
}

func NewOwnerGroupMemberRemovedEvent(groupID, tenantID, userID, ownerID domain.ID) OwnerGroupMemberRemovedEvent {
	event := OwnerGroupMemberRemovedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerGroupMemberRemovedEventType, groupID, "owner_group", userID, tenantID),
		OwnerID:         ownerID,
	}
	event.Payload["owner_id"] = ownerID.String()
	return event
}
