package domain

import (
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewEngagement_Success(t *testing.T) {
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	eng, err := NewEngagement(propertyID, ownerID, EngagementTypeRental, tenantID, createdBy)
	if err != nil {
		t.Fatalf("NewEngagement() unexpected error: %v", err)
	}

	if eng.PropertyID != propertyID {
		t.Errorf("PropertyID = %v, want %v", eng.PropertyID, propertyID)
	}
	if eng.OwnerID != ownerID {
		t.Errorf("OwnerID = %v, want %v", eng.OwnerID, ownerID)
	}
	if eng.EngagementType != EngagementTypeRental {
		t.Errorf("EngagementType = %v, want %v", eng.EngagementType, EngagementTypeRental)
	}
	if eng.Status != EngagementStatusDraft {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusDraft)
	}
	if eng.TenantID != tenantID {
		t.Errorf("TenantID = %v, want %v", eng.TenantID, tenantID)
	}
	if eng.CreatedBy != createdBy {
		t.Errorf("CreatedBy = %v, want %v", eng.CreatedBy, createdBy)
	}
	if eng.ID.IsEmpty() {
		t.Error("ID should not be empty")
	}

	// Should emit EngagementCreatedEvent
	events := eng.GetEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].GetEventType() != "engagement.created" {
		t.Errorf("event type = %q, want %q", events[0].GetEventType(), "engagement.created")
	}
}

func TestNewEngagement_AllTypes(t *testing.T) {
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	for _, engType := range []EngagementType{EngagementTypeRental, EngagementTypeSales, EngagementTypeTax} {
		eng, err := NewEngagement(propertyID, ownerID, engType, tenantID, createdBy)
		if err != nil {
			t.Errorf("NewEngagement(%s) unexpected error: %v", engType, err)
			continue
		}
		if eng.EngagementType != engType {
			t.Errorf("EngagementType = %v, want %v", eng.EngagementType, engType)
		}
	}
}

func TestNewEngagement_ValidationErrors(t *testing.T) {
	validProperty := sharedDomain.NewID()
	validOwner := sharedDomain.NewID()
	validTenant := sharedDomain.NewID()
	validUser := sharedDomain.NewID()
	emptyID := sharedDomain.ID{}

	tests := []struct {
		name       string
		propertyID sharedDomain.ID
		ownerID    sharedDomain.ID
		engType    EngagementType
		tenantID   sharedDomain.ID
		createdBy  sharedDomain.ID
	}{
		{"empty property ID", emptyID, validOwner, EngagementTypeRental, validTenant, validUser},
		{"empty owner ID", validProperty, emptyID, EngagementTypeRental, validTenant, validUser},
		{"invalid engagement type", validProperty, validOwner, EngagementType("invalid"), validTenant, validUser},
		{"empty engagement type", validProperty, validOwner, EngagementType(""), validTenant, validUser},
		{"empty tenant ID", validProperty, validOwner, EngagementTypeRental, emptyID, validUser},
		{"empty created by", validProperty, validOwner, EngagementTypeRental, validTenant, emptyID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewEngagement(tt.propertyID, tt.ownerID, tt.engType, tt.tenantID, tt.createdBy)
			if err == nil {
				t.Errorf("NewEngagement() expected error for %s, got nil", tt.name)
			}
		})
	}
}

func TestEngagement_TableName(t *testing.T) {
	eng := Engagement{}
	if got := eng.TableName(); got != "engagement.engagements" {
		t.Errorf("TableName() = %q, want %q", got, "engagement.engagements")
	}
}

func TestEngagement_Activate(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()
	eng.ClearEvents() // clear the creation event

	if err := eng.Activate(userID); err != nil {
		t.Fatalf("Activate() unexpected error: %v", err)
	}

	if eng.Status != EngagementStatusActive {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusActive)
	}
	if eng.UpdatedBy != userID {
		t.Errorf("UpdatedBy = %v, want %v", eng.UpdatedBy, userID)
	}
	if eng.Version != 1 {
		t.Errorf("Version = %d, want 1", eng.Version)
	}

	events := eng.GetEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].GetEventType() != "engagement.activated" {
		t.Errorf("event type = %q, want %q", events[0].GetEventType(), "engagement.activated")
	}
}

func TestEngagement_Activate_FromPaused(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	// Draft -> Active -> Paused -> Active
	if err := eng.Activate(userID); err != nil {
		t.Fatalf("Activate() unexpected error: %v", err)
	}
	if err := eng.Pause(userID); err != nil {
		t.Fatalf("Pause() unexpected error: %v", err)
	}
	eng.ClearEvents()

	if err := eng.Activate(userID); err != nil {
		t.Fatalf("Activate() from paused unexpected error: %v", err)
	}
	if eng.Status != EngagementStatusActive {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusActive)
	}
}

func TestEngagement_Activate_InvalidTransitions(t *testing.T) {
	userID := sharedDomain.NewID()

	// Cannot activate from active
	eng := mustCreateEngagement(t, EngagementTypeRental)
	_ = eng.Activate(userID)
	if err := eng.Activate(userID); err == nil {
		t.Error("Activate() from active expected error, got nil")
	}

	// Cannot activate from closed
	eng2 := mustCreateEngagement(t, EngagementTypeRental)
	_ = eng2.Activate(userID)
	_ = eng2.Close(userID)
	if err := eng2.Activate(userID); err == nil {
		t.Error("Activate() from closed expected error, got nil")
	}
}

func TestEngagement_Pause(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeSales)
	userID := sharedDomain.NewID()

	_ = eng.Activate(userID)
	eng.ClearEvents()

	if err := eng.Pause(userID); err != nil {
		t.Fatalf("Pause() unexpected error: %v", err)
	}

	if eng.Status != EngagementStatusPaused {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusPaused)
	}

	events := eng.GetEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].GetEventType() != "engagement.paused" {
		t.Errorf("event type = %q, want %q", events[0].GetEventType(), "engagement.paused")
	}
}

func TestEngagement_Pause_InvalidTransitions(t *testing.T) {
	userID := sharedDomain.NewID()

	// Cannot pause from draft
	eng := mustCreateEngagement(t, EngagementTypeRental)
	if err := eng.Pause(userID); err == nil {
		t.Error("Pause() from draft expected error, got nil")
	}

	// Cannot pause from closed
	eng2 := mustCreateEngagement(t, EngagementTypeRental)
	_ = eng2.Activate(userID)
	_ = eng2.Close(userID)
	if err := eng2.Pause(userID); err == nil {
		t.Error("Pause() from closed expected error, got nil")
	}
}

func TestEngagement_Close(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeTax)
	userID := sharedDomain.NewID()

	_ = eng.Activate(userID)
	eng.ClearEvents()

	if err := eng.Close(userID); err != nil {
		t.Fatalf("Close() unexpected error: %v", err)
	}

	if eng.Status != EngagementStatusClosed {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusClosed)
	}

	events := eng.GetEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].GetEventType() != "engagement.closed" {
		t.Errorf("event type = %q, want %q", events[0].GetEventType(), "engagement.closed")
	}
}

func TestEngagement_Close_FromDraft(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	if err := eng.Close(userID); err != nil {
		t.Fatalf("Close() from draft unexpected error: %v", err)
	}
	if eng.Status != EngagementStatusClosed {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusClosed)
	}
}

func TestEngagement_Close_FromPaused(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	_ = eng.Activate(userID)
	_ = eng.Pause(userID)

	if err := eng.Close(userID); err != nil {
		t.Fatalf("Close() from paused unexpected error: %v", err)
	}
	if eng.Status != EngagementStatusClosed {
		t.Errorf("Status = %v, want %v", eng.Status, EngagementStatusClosed)
	}
}

func TestEngagement_Close_InvalidTransition(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	_ = eng.Activate(userID)
	_ = eng.Close(userID)

	if err := eng.Close(userID); err == nil {
		t.Error("Close() from closed expected error, got nil")
	}
}

func TestEngagement_IsActive(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	if eng.IsActive() {
		t.Error("draft engagement should not be active")
	}

	_ = eng.Activate(userID)
	if !eng.IsActive() {
		t.Error("activated engagement should be active")
	}

	_ = eng.Pause(userID)
	if eng.IsActive() {
		t.Error("paused engagement should not be active")
	}
}

func TestEngagement_FullLifecycle(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	// draft -> active -> paused -> active -> closed
	if err := eng.Activate(userID); err != nil {
		t.Fatalf("step 1 (activate): %v", err)
	}
	if err := eng.Pause(userID); err != nil {
		t.Fatalf("step 2 (pause): %v", err)
	}
	if err := eng.Activate(userID); err != nil {
		t.Fatalf("step 3 (reactivate): %v", err)
	}
	if err := eng.Close(userID); err != nil {
		t.Fatalf("step 4 (close): %v", err)
	}

	if eng.Status != EngagementStatusClosed {
		t.Errorf("final status = %v, want %v", eng.Status, EngagementStatusClosed)
	}
	if eng.Version != 4 {
		t.Errorf("final version = %d, want 4", eng.Version)
	}

	// Should have 5 events total (1 created + 4 transitions)
	events := eng.GetEvents()
	if len(events) != 5 {
		t.Errorf("expected 5 events, got %d", len(events))
	}
}

func TestEngagement_VersionIncrements(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()

	if eng.Version != 0 {
		t.Errorf("initial version = %d, want 0", eng.Version)
	}

	_ = eng.Activate(userID)
	if eng.Version != 1 {
		t.Errorf("after activate version = %d, want 1", eng.Version)
	}

	_ = eng.Pause(userID)
	if eng.Version != 2 {
		t.Errorf("after pause version = %d, want 2", eng.Version)
	}
}

// mustCreateEngagement is a test helper that creates a valid engagement or fails the test.
func mustCreateEngagement(t *testing.T, engType EngagementType) *Engagement {
	t.Helper()
	eng, err := NewEngagement(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		engType,
		sharedDomain.NewID(),
		sharedDomain.NewID(),
	)
	if err != nil {
		t.Fatalf("mustCreateEngagement() failed: %v", err)
	}
	return eng
}

func TestEngagement_CloseOn(t *testing.T) {
	day := func(s string) *time.Time {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	today := *day("2026-11-27")
	cases := []struct {
		name    string
		start   *time.Time
		endHave *time.Time
		endArg  *time.Time
		want    string
		code    string
	}{
		{"default is today", day("2026-01-01"), nil, nil, "2026-11-27", ""},
		{"chosen past date", day("2026-01-01"), nil, day("2026-06-30"), "2026-06-30", ""},
		{"today explicit", day("2026-01-01"), nil, day("2026-11-27"), "2026-11-27", ""},
		{"same as start", day("2026-06-30"), nil, day("2026-06-30"), "2026-06-30", ""},
		{"earlier end date kept", day("2026-01-01"), day("2026-03-31"), nil, "2026-03-31", ""},
		{"future end date replaced by today", day("2026-01-01"), day("2027-01-31"), nil, "2026-11-27", ""},
		{"explicit overrides earlier", day("2026-01-01"), day("2026-03-31"), day("2026-05-01"), "2026-05-01", ""},
		{"not started yet ends at start", day("2026-12-15"), nil, nil, "2026-12-15", ""},
		{"no start date", nil, nil, nil, "2026-11-27", ""},
		{"before start", day("2026-06-01"), nil, day("2026-05-31"), "", "ENGAGEMENT_END_BEFORE_START"},
		{"tomorrow allowed (time-zone slack)", day("2026-01-01"), nil, day("2026-11-28"), "2026-11-28", ""},
		{"in the future", day("2026-01-01"), nil, day("2026-11-29"), "", "ENGAGEMENT_CLOSE_DATE_IN_FUTURE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eng := mustCreateEngagement(t, EngagementTypeRental)
			userID := sharedDomain.NewID()
			_ = eng.Activate(userID)
			eng.StartDate, eng.EndDate = tc.start, tc.endHave
			err := eng.CloseOn(userID, tc.endArg, today.Add(15*time.Hour))
			if tc.code != "" {
				var de *sharedDomain.DomainError
				if !errors.As(err, &de) || de.Type != tc.code {
					t.Fatalf("err = %v, want %s", err, tc.code)
				}
				if eng.Status == EngagementStatusClosed {
					t.Fatal("engagement closed despite error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if eng.Status != EngagementStatusClosed || eng.EndDate == nil || eng.EndDate.Format("2006-01-02") != tc.want {
				t.Fatalf("status %s end %v, want closed %s", eng.Status, eng.EndDate, tc.want)
			}
		})
	}
}

func TestEngagement_CloseOn_NotCloseable(t *testing.T) {
	eng := mustCreateEngagement(t, EngagementTypeRental)
	userID := sharedDomain.NewID()
	_ = eng.Activate(userID)
	_ = eng.Close(userID)
	if err := eng.CloseOn(userID, nil, time.Now()); err == nil {
		t.Fatal("expected error closing a closed engagement")
	}
}
