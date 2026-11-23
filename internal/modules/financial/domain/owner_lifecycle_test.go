package domain

import "testing"

// Covers the §7.2 derivation table of the status-model design note.
func TestProjectOwnerLifecycle(t *testing.T) {
	cases := []struct {
		name string
		in   EngagementPortfolioCounts
		want OwnerLifecycle
	}{
		{"active wins over everything", EngagementPortfolioCounts{Active: 1, Paused: 2, Draft: 3, Closed: 4}, OwnerLifecycleActive},
		{"one active", EngagementPortfolioCounts{Active: 1}, OwnerLifecycleActive},
		{"paused, no active -> dormant", EngagementPortfolioCounts{Paused: 1, Closed: 2}, OwnerLifecycleDormant},
		{"draft only -> draft", EngagementPortfolioCounts{Draft: 2}, OwnerLifecycleDraft},
		{"no engagements at all -> draft", EngagementPortfolioCounts{}, OwnerLifecycleDraft},
		{"draft + closed, no active/paused -> draft", EngagementPortfolioCounts{Draft: 1, Closed: 3}, OwnerLifecycleDraft},
		{"all closed -> inactive", EngagementPortfolioCounts{Closed: 5}, OwnerLifecycleInactive},
		{"paused beats draft", EngagementPortfolioCounts{Paused: 1, Draft: 1}, OwnerLifecycleDormant},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ProjectOwnerLifecycle(c.in); got != c.want {
				t.Fatalf("ProjectOwnerLifecycle(%+v) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestOwnerAccountState_AcceptsPostings(t *testing.T) {
	postable := []OwnerAccountState{
		OwnerAccountStateGoodStanding, OwnerAccountStatePendingPayout,
		OwnerAccountStatePayoutProcessing, OwnerAccountStateOverpaid,
	}
	for _, s := range postable {
		if !s.AcceptsPostings() {
			t.Errorf("%q should accept postings", s)
		}
	}
	for _, s := range []OwnerAccountState{OwnerAccountStateFrozen, OwnerAccountStateClosed} {
		if s.AcceptsPostings() {
			t.Errorf("%q must NOT accept postings", s)
		}
	}
}

func TestAccountStateFromLegacyStatus(t *testing.T) {
	cases := map[OwnerAccountStatus]OwnerAccountState{
		OwnerAccountStatusActive:           OwnerAccountStateGoodStanding,
		OwnerAccountStatusPendingPayout:    OwnerAccountStatePendingPayout,
		OwnerAccountStatusPayoutProcessing: OwnerAccountStatePayoutProcessing,
		OwnerAccountStatusOverpaid:         OwnerAccountStateOverpaid,
		OwnerAccountStatusSuspended:        OwnerAccountStateFrozen,
		OwnerAccountStatusClosed:           OwnerAccountStateClosed,
	}
	for legacy, want := range cases {
		if got := AccountStateFromLegacyStatus(legacy); got != want {
			t.Errorf("AccountStateFromLegacyStatus(%q) = %q, want %q", legacy, got, want)
		}
	}
	for _, s := range []OwnerAccountState{
		OwnerAccountStateGoodStanding, OwnerAccountStatePendingPayout,
		OwnerAccountStatePayoutProcessing, OwnerAccountStateOverpaid,
		OwnerAccountStateFrozen, OwnerAccountStateClosed,
	} {
		if err := s.Validate(); err != nil {
			t.Errorf("Validate(%q) unexpected error: %v", s, err)
		}
	}
	if err := OwnerAccountState("bogus").Validate(); err == nil {
		t.Error("Validate(bogus) should error")
	}
}
