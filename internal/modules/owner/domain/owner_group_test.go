package domain

import (
	"testing"

	"maagi/internal/shared/domain"
)

func TestNewOwnerGroup_Success(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	group, err := NewOwnerGroup(tenantID, "VIP Owners", "High-value clients", OwnerGroupTypeManual, userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if group.Name != "VIP Owners" {
		t.Errorf("expected name 'VIP Owners', got '%s'", group.Name)
	}
	if group.Description != "High-value clients" {
		t.Errorf("expected description 'High-value clients', got '%s'", group.Description)
	}
	if group.GroupType != OwnerGroupTypeManual {
		t.Errorf("expected group type manual, got '%s'", group.GroupType)
	}
	if group.Status != OwnerGroupStatusActive {
		t.Errorf("expected status active, got '%s'", group.Status)
	}
	if group.IsSystem {
		t.Error("expected IsSystem to be false")
	}
	if group.TenantID != tenantID {
		t.Error("tenant ID mismatch")
	}
	if group.CreatedBy != userID {
		t.Error("created by mismatch")
	}
	if len(group.GetEvents()) != 1 {
		t.Errorf("expected 1 event, got %d", len(group.GetEvents()))
	}
}

func TestNewOwnerGroup_EmptyName(t *testing.T) {
	_, err := NewOwnerGroup(domain.NewID(), "", "desc", OwnerGroupTypeManual, domain.NewID())
	if err != ErrOwnerGroupNameRequired {
		t.Errorf("expected ErrOwnerGroupNameRequired, got %v", err)
	}
}

func TestNewOwnerGroup_WhitespaceName(t *testing.T) {
	_, err := NewOwnerGroup(domain.NewID(), "   ", "desc", OwnerGroupTypeManual, domain.NewID())
	if err != ErrOwnerGroupNameRequired {
		t.Errorf("expected ErrOwnerGroupNameRequired, got %v", err)
	}
}

func TestNewOwnerGroup_NameTooLong(t *testing.T) {
	longName := make([]byte, 256)
	for i := range longName {
		longName[i] = 'a'
	}
	_, err := NewOwnerGroup(domain.NewID(), string(longName), "desc", OwnerGroupTypeManual, domain.NewID())
	if err != ErrOwnerGroupNameTooLong {
		t.Errorf("expected ErrOwnerGroupNameTooLong, got %v", err)
	}
}

func TestNewOwnerGroup_InvalidType(t *testing.T) {
	_, err := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupType("invalid"), domain.NewID())
	if err != ErrOwnerGroupInvalidType {
		t.Errorf("expected ErrOwnerGroupInvalidType, got %v", err)
	}
}

func TestNewOwnerGroup_AllTypes(t *testing.T) {
	types := []OwnerGroupType{OwnerGroupTypeManual, OwnerGroupTypeRuleBased, OwnerGroupTypeHybrid}
	for _, gt := range types {
		group, err := NewOwnerGroup(domain.NewID(), "Test", "desc", gt, domain.NewID())
		if err != nil {
			t.Errorf("expected no error for type %s, got %v", gt, err)
		}
		if group.GroupType != gt {
			t.Errorf("expected type %s, got %s", gt, group.GroupType)
		}
	}
}

func TestOwnerGroup_Update(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Original", "desc", OwnerGroupTypeManual, domain.NewID())
	userID := domain.NewID()

	err := group.Update("Updated Name", "New description", userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if group.Name != "Updated Name" {
		t.Errorf("expected 'Updated Name', got '%s'", group.Name)
	}
	if group.Description != "New description" {
		t.Errorf("expected 'New description', got '%s'", group.Description)
	}
	if group.UpdatedBy != userID {
		t.Error("updated by mismatch")
	}
}

func TestOwnerGroup_Update_EmptyName(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Original", "desc", OwnerGroupTypeManual, domain.NewID())
	err := group.Update("", "desc", domain.NewID())
	if err != ErrOwnerGroupNameRequired {
		t.Errorf("expected ErrOwnerGroupNameRequired, got %v", err)
	}
}

func TestOwnerGroup_Archive(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupTypeManual, domain.NewID())
	userID := domain.NewID()

	err := group.Archive(userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if group.Status != OwnerGroupStatusArchived {
		t.Errorf("expected archived status, got '%s'", group.Status)
	}
}

func TestOwnerGroup_Archive_SystemGroup(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "System", "desc", OwnerGroupTypeManual, domain.NewID())
	group.IsSystem = true

	err := group.Archive(domain.NewID())
	if err != ErrOwnerGroupSystemDelete {
		t.Errorf("expected ErrOwnerGroupSystemDelete, got %v", err)
	}
}

func TestOwnerGroup_AddMember(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupTypeManual, domain.NewID())
	group.ClearEvents() // clear creation event

	ownerID := domain.NewID()
	userID := domain.NewID()

	member, err := group.AddMember(ownerID, userID, MembershipTypeManual)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if member.OwnerID != ownerID {
		t.Error("owner ID mismatch")
	}
	if member.GroupID != group.ID {
		t.Error("group ID mismatch")
	}
	if len(group.Members) != 1 {
		t.Errorf("expected 1 member, got %d", len(group.Members))
	}
	if len(group.GetEvents()) != 1 {
		t.Errorf("expected 1 event (member_added), got %d", len(group.GetEvents()))
	}
}

func TestOwnerGroup_AddMember_Duplicate(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupTypeManual, domain.NewID())
	ownerID := domain.NewID()
	userID := domain.NewID()

	_, _ = group.AddMember(ownerID, userID, MembershipTypeManual)
	_, err := group.AddMember(ownerID, userID, MembershipTypeManual)
	if err != ErrOwnerGroupAlreadyMember {
		t.Errorf("expected ErrOwnerGroupAlreadyMember, got %v", err)
	}
}

func TestOwnerGroup_RemoveMember(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupTypeManual, domain.NewID())
	ownerID := domain.NewID()
	userID := domain.NewID()

	_, _ = group.AddMember(ownerID, userID, MembershipTypeManual)
	group.ClearEvents()

	err := group.RemoveMember(ownerID, userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(group.Members) != 0 {
		t.Errorf("expected 0 members, got %d", len(group.Members))
	}
	if len(group.GetEvents()) != 1 {
		t.Errorf("expected 1 event (member_removed), got %d", len(group.GetEvents()))
	}
}

func TestOwnerGroup_RemoveMember_NotFound(t *testing.T) {
	group, _ := NewOwnerGroup(domain.NewID(), "Test", "desc", OwnerGroupTypeManual, domain.NewID())
	err := group.RemoveMember(domain.NewID(), domain.NewID())
	if err != ErrOwnerGroupMemberNotFound {
		t.Errorf("expected ErrOwnerGroupMemberNotFound, got %v", err)
	}
}
