package domain

import "fmt"

// EngagementStatus represents the lifecycle status of an engagement.
type EngagementStatus string

const (
	EngagementStatusDraft  EngagementStatus = "draft"
	EngagementStatusActive EngagementStatus = "active"
	EngagementStatusPaused EngagementStatus = "paused"
	EngagementStatusClosed EngagementStatus = "closed"
)

// IsValid returns true if the status is a recognized value.
func (s EngagementStatus) IsValid() bool {
	switch s {
	case EngagementStatusDraft, EngagementStatusActive, EngagementStatusPaused, EngagementStatusClosed:
		return true
	}
	return false
}

// String returns the string representation of the status.
func (s EngagementStatus) String() string {
	return string(s)
}

// CanTransitionTo returns true if the current status can transition to the target status.
func (s EngagementStatus) CanTransitionTo(target EngagementStatus) bool {
	switch s {
	case EngagementStatusDraft:
		return target == EngagementStatusActive || target == EngagementStatusClosed
	case EngagementStatusActive:
		return target == EngagementStatusPaused || target == EngagementStatusClosed
	case EngagementStatusPaused:
		return target == EngagementStatusActive || target == EngagementStatusClosed
	case EngagementStatusClosed:
		return false // terminal state
	}
	return false
}

// ParseEngagementStatus parses a string into an EngagementStatus.
func ParseEngagementStatus(s string) (EngagementStatus, error) {
	status := EngagementStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid engagement status: %s", s)
	}
	return status, nil
}
