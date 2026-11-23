package domain

import (
	"testing"
)

func TestEngagementStatus_IsValid(t *testing.T) {
	tests := []struct {
		input    EngagementStatus
		expected bool
	}{
		{EngagementStatusDraft, true},
		{EngagementStatusActive, true},
		{EngagementStatusPaused, true},
		{EngagementStatusClosed, true},
		{EngagementStatus("invalid"), false},
		{EngagementStatus(""), false},
	}

	for _, tt := range tests {
		if got := tt.input.IsValid(); got != tt.expected {
			t.Errorf("EngagementStatus(%q).IsValid() = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestEngagementStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		from     EngagementStatus
		to       EngagementStatus
		expected bool
	}{
		// Draft transitions
		{EngagementStatusDraft, EngagementStatusActive, true},
		{EngagementStatusDraft, EngagementStatusClosed, true},
		{EngagementStatusDraft, EngagementStatusPaused, false},
		{EngagementStatusDraft, EngagementStatusDraft, false},

		// Active transitions
		{EngagementStatusActive, EngagementStatusPaused, true},
		{EngagementStatusActive, EngagementStatusClosed, true},
		{EngagementStatusActive, EngagementStatusDraft, false},
		{EngagementStatusActive, EngagementStatusActive, false},

		// Paused transitions
		{EngagementStatusPaused, EngagementStatusActive, true},
		{EngagementStatusPaused, EngagementStatusClosed, true},
		{EngagementStatusPaused, EngagementStatusDraft, false},
		{EngagementStatusPaused, EngagementStatusPaused, false},

		// Closed transitions (terminal)
		{EngagementStatusClosed, EngagementStatusDraft, false},
		{EngagementStatusClosed, EngagementStatusActive, false},
		{EngagementStatusClosed, EngagementStatusPaused, false},
		{EngagementStatusClosed, EngagementStatusClosed, false},
	}

	for _, tt := range tests {
		if got := tt.from.CanTransitionTo(tt.to); got != tt.expected {
			t.Errorf("%s.CanTransitionTo(%s) = %v, want %v", tt.from, tt.to, got, tt.expected)
		}
	}
}

func TestParseEngagementStatus(t *testing.T) {
	t.Run("valid statuses", func(t *testing.T) {
		for _, s := range []string{"draft", "active", "paused", "closed"} {
			es, err := ParseEngagementStatus(s)
			if err != nil {
				t.Errorf("ParseEngagementStatus(%q) unexpected error: %v", s, err)
			}
			if es.String() != s {
				t.Errorf("ParseEngagementStatus(%q) = %q", s, es)
			}
		}
	})

	t.Run("invalid status", func(t *testing.T) {
		_, err := ParseEngagementStatus("invalid")
		if err == nil {
			t.Error("ParseEngagementStatus(\"invalid\") expected error, got nil")
		}
	})
}
