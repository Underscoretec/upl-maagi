package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// my_work_items_service.go — Home/My Work, unified work-queue (P1 quick win of
// docs/proposals/agency/home-and-leasing/my-work-unified-work-queue-design.md).
//
// The board previously read only the `tasks` table, so maintenance cases (a
// separate module) never appeared on it — "My files → Maintenance: N" could sit
// above an Agency Queue reading 0. GetMyWorkItems is the read-time aggregator
// (Option C): it unions open `tasks` with non-terminal `maintenance` cases into
// one normalized WorkItem list and computes the mine/agency/unassigned counts
// from a SINGLE fetch, so the board, its tab counts, and the KPI tile can no
// longer disagree.
//
// Additive by design: two NEW consumer-owned ports (WorkItemTasksReader,
// WorkItemCaseReader) return item lists rather than counts, leaving the existing
// count-only ports (TasksReader, AssignedCaseReader) and their mocks untouched.
// Adapters live in cmd/api/bootstrap (no cross-module /domain import), exactly
// like the Phase 3/4 readers.

// WorkItem is one normalized row of My Work's unified queue — a task or a
// maintenance case, presented uniformly. FE presentation (chip colour, deep
// link) derives from Source + WorkType, so the backend stays presentation-free.
type WorkItem struct {
	ID             string     `json:"id"`
	Source         string     `json:"source"`    // "task" | "maintenance"
	WorkType       string     `json:"work_type"` // task category, or "maintenance"
	Title          string     `json:"title"`
	Subtitle       string     `json:"subtitle,omitempty"`
	Status         string     `json:"status"`
	Priority       string     `json:"priority"` // low | medium | high | critical
	DueAt          *time.Time `json:"due_at,omitempty"`
	AssigneeUserID string     `json:"assignee_user_id,omitempty"`
	IsUnassigned   bool       `json:"is_unassigned"`
	// Editable is true when the row can be acted on inline (task rows); false for
	// module-owned overlay rows that link out (maintenance, in P1).
	Editable bool `json:"editable"`
	// LinkEntityType/ID let the FE deep-link a module-owned row into its module.
	LinkEntityType string `json:"link_entity_type,omitempty"`
	LinkEntityID   string `json:"link_entity_id,omitempty"`
	// UnitLabel is the unit's number (e.g. "B-204"), resolved for rows that carry
	// a unit. Property-name resolution is a later phase.
	UnitLabel string `json:"unit_label,omitempty"`
	// unitID carries the unit reference for label resolution; not serialized.
	unitID string
}

// WorkItemCounts are the per-scope totals over the SAME union the board renders,
// so the scope tabs and any "Agency Queue" KPI tile reconcile by construction.
type WorkItemCounts struct {
	Mine       int `json:"mine"`       // owned by the caller
	Agency     int `json:"agency"`     // every open item (agency-wide)
	Unassigned int `json:"unassigned"` // no owner yet
}

// WorkItemsResponse is the response for GET /api/v1/reporting/my-work/items.
type WorkItemsResponse struct {
	Items  []WorkItem     `json:"items"`
	Total  int            `json:"total"`
	Counts WorkItemCounts `json:"counts"`
	Scope  string         `json:"scope"`
}

// WorkTaskItem is the narrow projection the tasks adapter returns (no tasks
// /domain types leak across the port).
type WorkTaskItem struct {
	ID             string
	Title          string
	Subtitle       string
	Category       string
	Status         string
	Priority       string
	AssigneeUserID string // "" when unassigned
	DueAt          *time.Time
}

// WorkMaintenanceItem is the narrow projection the maintenance adapter returns.
type WorkMaintenanceItem struct {
	ID         string
	Title      string
	Subtitle   string
	Status     string
	Priority   string // already normalized to low|medium|high|critical
	AssignedTo string // staff OR contractor id; "" when unassigned
	UnitID     string // "" for whole-property requests
	DueAt      *time.Time
}

// WorkApprovalItem is the narrow projection the approvals adapter returns: a decision waiting on an
// approver (e.g. a proforma whose terms differ from the agency defaults).
type WorkApprovalItem struct {
	ID         string // the approval subject's id
	Kind       string // e.g. "lease_terms_approval"
	Title      string
	Subtitle   string
	LinkEntity string     // entity to open (e.g. "prospect")
	LinkID     string     // its id
	DueAt      *time.Time // decide before (e.g. the proforma's validity)
	// AssigneeUserID is set when someone was given the item; otherwise it sits in the agency queue.
	AssigneeUserID string
}

// WorkItemApprovalReader lists the tenant's pending approvals as normalized items.
type WorkItemApprovalReader interface {
	ListPendingApprovals(ctx context.Context, tenantID domain.ID, limit int) ([]WorkApprovalItem, error)
}

// WorkItemTasksReader lists the tenant's open tasks as normalized items.
type WorkItemTasksReader interface {
	ListOpenTasks(ctx context.Context, tenantID domain.ID, limit int) ([]WorkTaskItem, error)
}

// WorkItemCaseReader lists the tenant's non-terminal maintenance cases as
// normalized items.
type WorkItemCaseReader interface {
	ListOpenCases(ctx context.Context, tenantID domain.ID, limit int) ([]WorkMaintenanceItem, error)
}

// myWorkItemsFetchLimit bounds each source scan for one aggregation.
const myWorkItemsFetchLimit = 300

// GetMyWorkItems assembles the unified work queue for one scope. Scope is one of
// "mine" (owned by the caller), "all" (agency-wide, every open item), or
// "unassigned" (no owner). Both source reads are nil-safe and non-blocking: a
// missing reader or a failing read contributes nothing rather than failing the
// whole queue (mirroring GetMyWork). Counts always reflect the full union,
// independent of the scope filter applied to Items.
func (s *KPITrackerService) GetMyWorkItems(ctx context.Context, tenantID, userID domain.ID, scope string, limit int) (*WorkItemsResponse, error) {
	scope = normalizeWorkScope(scope)
	if limit <= 0 || limit > 200 {
		limit = 100
	}

	all := make([]WorkItem, 0, 64)

	if s.workItemTasksReader != nil {
		if tasks, err := s.workItemTasksReader.ListOpenTasks(ctx, tenantID, myWorkItemsFetchLimit); err == nil {
			for _, t := range tasks {
				all = append(all, WorkItem{
					ID:             t.ID,
					Source:         "task",
					WorkType:       t.Category,
					Title:          t.Title,
					Subtitle:       t.Subtitle,
					Status:         t.Status,
					Priority:       t.Priority,
					DueAt:          t.DueAt,
					AssigneeUserID: t.AssigneeUserID,
					IsUnassigned:   t.AssigneeUserID == "",
					Editable:       true,
				})
			}
		}
	}

	if s.workItemCaseReader != nil {
		if cases, err := s.workItemCaseReader.ListOpenCases(ctx, tenantID, myWorkItemsFetchLimit); err == nil {
			for _, c := range cases {
				all = append(all, WorkItem{
					ID:             c.ID,
					Source:         "maintenance",
					WorkType:       "maintenance",
					Title:          c.Title,
					Subtitle:       c.Subtitle,
					Status:         c.Status,
					Priority:       c.Priority,
					DueAt:          c.DueAt,
					AssigneeUserID: c.AssignedTo,
					IsUnassigned:   c.AssignedTo == "",
					Editable:       false,
					LinkEntityType: "maintenance_request",
					LinkEntityID:   c.ID,
					unitID:         c.UnitID,
				})
			}
		}
	}

	for _, reader := range s.workItemApprovalReaders {
		approvals, err := reader.ListPendingApprovals(ctx, tenantID, myWorkItemsFetchLimit)
		if err != nil {
			continue
		}
		for _, a := range approvals {
			// Addressed to the approver role unless someone was given it: then it is theirs.
			all = append(all, WorkItem{
				ID:             a.ID,
				Source:         "approval",
				WorkType:       a.Kind,
				Title:          a.Title,
				Subtitle:       a.Subtitle,
				Status:         "pending_approval",
				Priority:       "high",
				DueAt:          a.DueAt,
				AssigneeUserID: a.AssigneeUserID,
				IsUnassigned:   a.AssigneeUserID == "",
				Editable:       false,
				LinkEntityType: a.LinkEntity,
				LinkEntityID:   a.LinkID,
			})
		}
	}

	me := userID.String()
	counts := WorkItemCounts{}
	for _, it := range all {
		counts.Agency++
		if it.IsUnassigned {
			counts.Unassigned++
		}
		if me != "" && it.AssigneeUserID == me {
			counts.Mine++
		}
	}

	filtered := make([]WorkItem, 0, len(all))
	for _, it := range all {
		switch scope {
		case "mine":
			if me != "" && it.AssigneeUserID == me {
				filtered = append(filtered, it)
			}
		case "unassigned":
			if it.IsUnassigned {
				filtered = append(filtered, it)
			}
		default: // "all"
			filtered = append(filtered, it)
		}
	}

	sortWorkItems(filtered)
	total := len(filtered)
	if total > limit {
		filtered = filtered[:limit]
	}

	// Resolve unit labels for the returned page only (bounded, deduped), so the
	// board can show "Unit B-204" without an N+1 scan over the whole union.
	s.resolveWorkItemLocations(ctx, filtered)

	return &WorkItemsResponse{
		Items:  filtered,
		Total:  total,
		Counts: counts,
		Scope:  scope,
	}, nil
}

// resolveWorkItemLocations fills UnitLabel for items that carry a unit, via the
// unit repository (nil-safe, deduped per unit id). Errors degrade to a blank
// label rather than failing the queue. Property-name resolution is a later phase.
func (s *KPITrackerService) resolveWorkItemLocations(ctx context.Context, items []WorkItem) {
	if s.unitRepo == nil {
		return
	}
	cache := map[string]string{}
	for i := range items {
		uid := items[i].unitID
		if uid == "" {
			continue
		}
		label, seen := cache[uid]
		if !seen {
			if id, err := domain.ParseID(uid); err == nil {
				if unit, err := s.unitRepo.FindByID(ctx, id); err == nil && unit != nil {
					label = unit.UnitNumber
				}
			}
			cache[uid] = label
		}
		if label != "" {
			items[i].UnitLabel = label
		}
	}
}

// normalizeWorkScope maps request scope aliases to the canonical set, defaulting
// to "mine".
func normalizeWorkScope(scope string) string {
	switch scope {
	case "all", "agency":
		return "all"
	case "unassigned":
		return "unassigned"
	default:
		return "mine"
	}
}

// sortWorkItems orders the queue so the most pressing work is first: items with
// a due date (soonest first) ahead of undated ones, ties broken by priority.
func sortWorkItems(items []WorkItem) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if (a.DueAt == nil) != (b.DueAt == nil) {
			return a.DueAt != nil // dated before undated
		}
		if a.DueAt != nil && b.DueAt != nil && !a.DueAt.Equal(*b.DueAt) {
			return a.DueAt.Before(*b.DueAt)
		}
		return workPriorityRank(a.Priority) > workPriorityRank(b.Priority)
	})
}

func workPriorityRank(p string) int {
	switch p {
	case "critical":
		return 3
	case "high":
		return 2
	case "medium":
		return 1
	default:
		return 0
	}
}
