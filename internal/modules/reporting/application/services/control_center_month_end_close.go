package services

import (
	"context"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// control_center_month_end_close.go — Financial Control Center, Increment 3
// (month-end close checklist). The one net-new entity of this task: a
// per-tenant, per-month checklist with completion tracking, persisted in
// reporting.period_close (migration
// internal/infrastructure/database/migrations/..._create_reporting_period_close.sql).
//
// Each task is either:
//   - AUTO: its done-state is DERIVED, at read time, from the Control
//     Center's own already-assembled blocks (exceptions, payables,
//     receivables, expected income) — never persisted, so it can never drift
//     from the live cockpit;
//   - MANUAL: an operator toggle, persisted in reporting.period_close's
//     task_states JSONB via PATCH /api/v1/reporting/control-center/close.
//
// The standard task set below (StandardCloseTasks) is the fixed, ORDERED
// universe of possible tasks. Fix 3 (finance-control-center-and-clearance.md)
// makes the checklist configurable PER AGENCY on top of that universe: a
// tenant can disable the whole checklist, or restrict it to a subset of
// StandardCloseTasks' keys (always rendered in the standard order) — see
// CloseConfigReader/ControlCenterCloseConfig below and
// buildControlCenterMonthEndClose. The per-agency override itself is stored
// in tenant.organizations.settings->'control_center_close' (mirrors
// DisbursementClearanceGateEnabled's settings-JSONB mechanism — see
// tenantDomain.TenantSettings.ControlCenterClose) and is set via PATCH
// /api/v1/tenants/current/control-center-close.

// ControlCenterCloseTask is one row of the month-end close checklist. Key is
// always the BARE standard-task key (e.g. "receipts_reconciled") — the FE
// localizes via controlCenter.monthEndClose.tasks.<key>, not LabelKey.
type ControlCenterCloseTask struct {
	Key      string     `json:"key"`
	LabelKey string     `json:"label_key"`
	Done     bool       `json:"done"`
	Auto     bool       `json:"auto"`
	DoneBy   *domain.ID `json:"done_by,omitempty"`
	DoneAt   *time.Time `json:"done_at,omitempty"`
}

// ControlCenterMonthEndClose is the Control Center's month-end close block.
// Enabled reports this tenant's resolved control_center_close.enabled
// override (default true — see CloseConfigReader). When false, Tasks is
// empty and PercentComplete is 0 — the FE hides the whole card rather than
// rendering an empty checklist.
type ControlCenterMonthEndClose struct {
	Enabled         bool                     `json:"enabled"`
	PeriodMonth     time.Time                `json:"period_month"`
	PercentComplete float64                  `json:"percent_complete"`
	Tasks           []ControlCenterCloseTask `json:"tasks"`
}

// closeTaskDef is one entry of the standard task set: its i18n label key and
// whether it is AUTO-derived (vs MANUAL/operator-toggled).
type closeTaskDef struct {
	Key      string
	LabelKey string
	Auto     bool
}

// StandardCloseTasks is the fixed month-end close checklist for every
// tenant this increment. TODO(control-center): make this tenant-configurable
// (custom task lists/labels per agency) — explicitly deferred, see this
// file's header comment.
var StandardCloseTasks = []closeTaskDef{
	{Key: "receipts_reconciled", LabelKey: "control_center.close.receipts_reconciled", Auto: true},
	{Key: "statements_sent", LabelKey: "control_center.close.statements_sent", Auto: false},
	{Key: "payouts_prepared", LabelKey: "control_center.close.payouts_prepared", Auto: true},
	{Key: "exceptions_cleared", LabelKey: "control_center.close.exceptions_cleared", Auto: true},
	{Key: "invoices_issued", LabelKey: "control_center.close.invoices_issued", Auto: true},
}

func findCloseTaskDef(key string) (closeTaskDef, bool) {
	for _, def := range StandardCloseTasks {
		if def.Key == key {
			return def, true
		}
	}
	return closeTaskDef{}, false
}

// autoCloseTaskDone derives an AUTO task's done-state from the
// already-assembled ControlCenterResponse blocks. Mirrors (and deliberately
// reuses the same thresholds as) buildControlCenterCycleStepper/
// buildControlCenterExceptions so the checklist never disagrees with the
// cockpit it summarizes.
func autoCloseTaskDone(taskKey string, r *ControlCenterResponse) bool {
	switch taskKey {
	case "receipts_reconciled":
		return r.Receivables.ToMatch.Count == 0
	case "payouts_prepared":
		return r.Payables.Ready.Count == 0
	case "exceptions_cleared":
		return r.ExceptionsCount == 0
	case "invoices_issued":
		return r.ExpectedIncome.Amount > 0
	default:
		return false
	}
}

// PeriodCloseTaskState is one task's persisted state (MANUAL tasks only —
// AUTO tasks are never persisted).
type PeriodCloseTaskState struct {
	Done   bool
	DoneBy *domain.ID
	DoneAt *time.Time
}

// PeriodCloseRecord is the persisted per-tenant, per-month close row.
type PeriodCloseRecord struct {
	TenantID    domain.ID
	PeriodMonth time.Time
	TaskStates  map[string]PeriodCloseTaskState
	Version     int
}

// PeriodCloseStore is the Control Center's consumer-owned port over the
// month-end close checklist's persistence (reporting.period_close).
// Satisfied by infrastructure/repositories.PgxPeriodCloseStore.
type PeriodCloseStore interface {
	// GetOrCreate returns the tenant's close row for periodMonth, creating an
	// empty one (idempotently) if it does not exist yet.
	GetOrCreate(ctx context.Context, tenantID domain.ID, periodMonth time.Time) (PeriodCloseRecord, error)
	// ToggleTask upserts one task's persisted state, creating the close row
	// if needed. Callers MUST reject AUTO task keys before calling this (see
	// ToggleMonthEndCloseTask) — the store itself has no notion of auto/manual.
	ToggleTask(ctx context.Context, tenantID domain.ID, periodMonth time.Time, taskKey string, done bool, doneBy domain.ID) (PeriodCloseRecord, error)
}

// SetPeriodCloseStore sets the month-end close checklist's persistence.
// Optional — if nil, MonthEndClose still reports AUTO tasks (derived live)
// but every MANUAL task reports done=false, and ToggleMonthEndCloseTask
// errors.
func (s *KPITrackerService) SetPeriodCloseStore(store PeriodCloseStore) {
	s.periodCloseStore = store
}

// ControlCenterCloseConfig is this tenant's RESOLVED month-end-close
// override (Fix 3, finance-control-center-and-clearance.md): Enabled
// defaults true, TaskKeys defaults to "all StandardCloseTasks" when empty.
// CloseConfigReader implementations are responsible for applying these
// defaults when the tenant has not set an override — callers never need to
// special-case "unset" themselves.
type ControlCenterCloseConfig struct {
	Enabled bool
	// TaskKeys, when non-empty, restricts the checklist to this subset of
	// StandardCloseTasks' keys (still rendered in the standard order).
	// Empty means "all standard tasks" — the default.
	TaskKeys []string
}

// CloseConfigReader is the Control Center's consumer-owned port over the
// tenant's month-end-close override
// (tenant.organizations.settings->'control_center_close' — see
// tenantDomain.TenantSettings.ControlCenterClose). Satisfied by an adapter
// mirroring the disbursement-clearance-gate TTL-cached settings reader
// (cmd/api/bootstrap/modules/disbursement_gate_flag_provider.go), wired here
// in reporting_routes.go (reporting-owned, no cross-module dependency — same
// reasoning as PeriodCloseStore above).
type CloseConfigReader interface {
	GetCloseConfig(ctx context.Context, tenantID domain.ID) (ControlCenterCloseConfig, error)
}

// SetCloseConfigReader sets the per-agency month-end-close override source.
// Optional — if nil (or a read fails), buildControlCenterMonthEndClose falls
// back to the default: enabled=true, all StandardCloseTasks.
func (s *KPITrackerService) SetCloseConfigReader(reader CloseConfigReader) {
	s.closeConfigReader = reader
}

// currentCloseMonth resolves the current calendar month (UTC, first-of-month)
// the close checklist applies to.
func currentCloseMonth() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// defaultControlCenterCloseConfig is the "no tenant override" resolved
// config: enabled, every StandardCloseTasks key (empty TaskKeys means "all" —
// see ControlCenterCloseConfig's doc comment).
func defaultControlCenterCloseConfig() ControlCenterCloseConfig {
	return ControlCenterCloseConfig{Enabled: true}
}

// resolveControlCenterCloseConfig reads this tenant's close-config override,
// nil-safe/best-effort: an unwired reader or a failing read falls back to
// defaultControlCenterCloseConfig (enabled, all tasks) — Fix 3's explicit
// "unset → default all tasks enabled" requirement.
func (s *KPITrackerService) resolveControlCenterCloseConfig(ctx context.Context, tenantID domain.ID) ControlCenterCloseConfig {
	if s.closeConfigReader == nil {
		return defaultControlCenterCloseConfig()
	}
	cfg, err := s.closeConfigReader.GetCloseConfig(ctx, tenantID)
	if err != nil {
		return defaultControlCenterCloseConfig()
	}
	return cfg
}

// controlCenterCloseTaskUniverse returns the StandardCloseTasks subset this
// tenant's config restricts the checklist to, in the standard order. An
// empty/nil TaskKeys (the default) means "no restriction" — every standard
// task.
func controlCenterCloseTaskUniverse(cfg ControlCenterCloseConfig) []closeTaskDef {
	if len(cfg.TaskKeys) == 0 {
		return StandardCloseTasks
	}
	allowed := make(map[string]bool, len(cfg.TaskKeys))
	for _, k := range cfg.TaskKeys {
		allowed[k] = true
	}
	tasks := make([]closeTaskDef, 0, len(cfg.TaskKeys))
	for _, def := range StandardCloseTasks {
		if allowed[def.Key] {
			tasks = append(tasks, def)
		}
	}
	return tasks
}

// buildControlCenterMonthEndClose assembles the month-end close block for
// period (first-of-month UTC — GetControlCenter passes the SAME
// resolveControlCenterMonth-resolved month used for reconciled_receipts/
// expected_income/statements, so the checklist tracks the requested
// ?month=, not always "today"). AUTO tasks are derived from `response`
// (already fully assembled at this point — see GetControlCenter's call-site
// comment); MANUAL tasks are read from the persisted PeriodCloseRecord for
// period. Nil-safe: an unwired store or a failing read still returns every
// AUTO task's live state, with MANUAL tasks reporting done=false.
//
// Fix 3 (finance-control-center-and-clearance.md): this tenant's
// ControlCenterCloseConfig (resolveControlCenterCloseConfig) is consulted
// first. When disabled, the whole block degrades to {Enabled:false} with no
// tasks/0% — the FE hides the card. When enabled, only the configured
// TaskKeys subset (controlCenterCloseTaskUniverse) is rendered, in the
// standard order, with auto/manual + percent computed over that subset.
func (s *KPITrackerService) buildControlCenterMonthEndClose(ctx context.Context, tenantID domain.ID, period time.Time, response *ControlCenterResponse) ControlCenterMonthEndClose {
	cfg := s.resolveControlCenterCloseConfig(ctx, tenantID)
	if !cfg.Enabled {
		return ControlCenterMonthEndClose{Enabled: false, PeriodMonth: period, Tasks: []ControlCenterCloseTask{}}
	}

	taskUniverse := controlCenterCloseTaskUniverse(cfg)
	result := ControlCenterMonthEndClose{Enabled: true, PeriodMonth: period, Tasks: make([]ControlCenterCloseTask, 0, len(taskUniverse))}

	var record PeriodCloseRecord
	haveRecord := false
	if s.periodCloseStore != nil {
		if rec, err := s.periodCloseStore.GetOrCreate(ctx, tenantID, period); err == nil {
			record = rec
			haveRecord = true
		}
	}

	doneCount := 0
	for _, def := range taskUniverse {
		task := ControlCenterCloseTask{Key: def.Key, LabelKey: def.LabelKey, Auto: def.Auto}
		if def.Auto {
			task.Done = autoCloseTaskDone(def.Key, response)
		} else if haveRecord {
			if state, ok := record.TaskStates[def.Key]; ok {
				task.Done = state.Done
				task.DoneBy = state.DoneBy
				task.DoneAt = state.DoneAt
			}
		}
		if task.Done {
			doneCount++
		}
		result.Tasks = append(result.Tasks, task)
	}
	if len(result.Tasks) > 0 {
		result.PercentComplete = float64(doneCount) / float64(len(result.Tasks)) * 100
	}
	return result
}

// ErrCloseTaskIsAuto is returned by ToggleMonthEndCloseTask when the caller
// tries to toggle an AUTO-derived task — those can only change by the
// underlying cockpit counts changing, never by direct operator action.
var ErrCloseTaskIsAuto = errors.New("control center: cannot toggle an auto-derived close task")

// ErrUnknownCloseTask is returned by ToggleMonthEndCloseTask for a task_key
// outside StandardCloseTasks.
var ErrUnknownCloseTask = errors.New("control center: unknown close task key")

// ErrPeriodCloseStoreUnavailable is returned by ToggleMonthEndCloseTask when
// no PeriodCloseStore is wired.
var ErrPeriodCloseStoreUnavailable = errors.New("control center: period close store not available")

// ToggleMonthEndCloseTask flips one MANUAL close task for the CURRENT month
// and returns the refreshed MonthEndClose block (recomputed via
// GetControlCenter so AUTO tasks reflect the live cockpit). Gated on
// financial:view, matching GetControlCenter's whole-response gate — there is
// no separate "manage" permission for this increment (reuses financial:view
// per the task's "reuse financial:read/view" guidance).
func (s *KPITrackerService) ToggleMonthEndCloseTask(ctx context.Context, tenantID, userID domain.ID, taskKey string, done bool) (*ControlCenterMonthEndClose, error) {
	if s.financialViewChecker == nil || !s.financialViewChecker.CanViewFinancials(ctx, userID) {
		return nil, ErrControlCenterAccessDenied
	}
	def, ok := findCloseTaskDef(taskKey)
	if !ok {
		return nil, ErrUnknownCloseTask
	}
	if def.Auto {
		return nil, ErrCloseTaskIsAuto
	}
	if s.periodCloseStore == nil {
		return nil, ErrPeriodCloseStoreUnavailable
	}

	if _, err := s.periodCloseStore.ToggleTask(ctx, tenantID, currentCloseMonth(), taskKey, done, userID); err != nil {
		return nil, err
	}

	// ToggleMonthEndCloseTask always operates on the CURRENT month's
	// checklist (it has no ?month= of its own — that's a GetControlCenter
	// read-only concern) — the zero time.Time below defaults GetControlCenter
	// back to the current month, matching currentCloseMonth() above.
	cc, err := s.GetControlCenter(ctx, tenantID, userID, time.Time{})
	if err != nil {
		return nil, err
	}
	return &cc.MonthEndClose, nil
}
