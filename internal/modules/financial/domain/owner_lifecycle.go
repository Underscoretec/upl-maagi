package domain

// OwnerLifecycle is the RELATIONSHIP axis of the owner (Model B two-axis status
// model). It answers "is this owner still a client?" and is a PROJECTION of the
// owner's engagement portfolio — never stored on the account aggregate (so it
// cannot drift from engagement reality the way owner.owners.status did; see the
// 92-vs-91 drift in the design note).
//
// Derivation (ProjectOwnerLifecycle), highest-precedence rule first:
//   - ≥1 active engagement                         -> active
//   - no active, but ≥1 paused engagement          -> dormant
//   - only draft engagement(s), or NO engagement   -> draft
//   - engagements exist but all are closed         -> inactive
type OwnerLifecycle string

const (
	// OwnerLifecycleDraft — onboarding / prospective: no engagement yet, or only
	// draft engagements. (An incompletely-onboarded owner, e.g. SCI Cotes D'Or.)
	OwnerLifecycleDraft OwnerLifecycle = "draft"
	// OwnerLifecycleActive — at least one active engagement.
	OwnerLifecycleActive OwnerLifecycle = "active"
	// OwnerLifecycleDormant — has engagements but none active, at least one paused.
	// Temporary: the mandate is intact, no money should move (account frozen).
	OwnerLifecycleDormant OwnerLifecycle = "dormant"
	// OwnerLifecycleInactive — had engagements, all now closed (relationship wound down).
	OwnerLifecycleInactive OwnerLifecycle = "inactive"
)

// EngagementPortfolioCounts summarises an owner's engagements by status for the
// lifecycle projection. Callers fill it from a single grouped query over the
// engagement module (owner_id, status) rather than loading each engagement.
type EngagementPortfolioCounts struct {
	Active int
	Paused int
	Draft  int
	Closed int
}

// Total returns the number of engagements of any status.
func (c EngagementPortfolioCounts) Total() int {
	return c.Active + c.Paused + c.Draft + c.Closed
}

// ProjectOwnerLifecycle derives the owner relationship lifecycle from the
// engagement portfolio. Pure function — the single source of truth for "active
// owner", consumed by the owner-account reader and the dashboard KPI so they
// cannot disagree.
func ProjectOwnerLifecycle(c EngagementPortfolioCounts) OwnerLifecycle {
	switch {
	case c.Active > 0:
		return OwnerLifecycleActive
	case c.Paused > 0:
		return OwnerLifecycleDormant
	case c.Draft > 0 || c.Total() == 0:
		return OwnerLifecycleDraft
	default:
		// engagements exist but all closed
		return OwnerLifecycleInactive
	}
}
