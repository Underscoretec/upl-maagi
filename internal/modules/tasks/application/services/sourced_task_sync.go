package services

import (
	"context"
	"reflect"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// sourced_task_sync.go — the tasks a module opens and closes itself (property tax redesign P0.5a). The module
// computes, from its own records, every task it wants open; SyncSourcedTasks opens the missing ones, refreshes the
// wording values of those already open, and closes the open ones no longer wanted. Running it twice changes nothing,
// and two runs at once cannot open a task twice (unique index on the open tasks' source and key).

// SyncResult counts what a sync changed.
type SyncResult struct {
	Opened  int
	Updated int
	Closed  int
}

// SyncSourcedTasks makes the open tasks of source match wanted for one agency.
func (s *TaskService) SyncSourcedTasks(ctx context.Context, tenantID sharedDomain.ID, source string, wanted []domain.SourcedTaskSpec) (SyncResult, error) {
	var res SyncResult
	open, err := s.repo.ListOpenBySource(ctx, tenantID, source)
	if err != nil {
		return res, err
	}
	byKey := make(map[string]*domain.Task, len(open))
	for _, t := range open {
		byKey[t.SourceKey] = t
	}
	want := make(map[string]bool, len(wanted))
	for _, spec := range wanted {
		if want[spec.Key] {
			continue
		}
		want[spec.Key] = true
		if t, ok := byKey[spec.Key]; ok {
			if !sameParams(t.SourceParams, spec.Params) {
				t.SourceParams = spec.Params
				if err := s.repo.Update(ctx, t); err != nil {
					return res, err
				}
				res.Updated++
			}
			continue
		}
		t, err := domain.NewSourcedTask(tenantID, source, spec)
		if err != nil {
			return res, err
		}
		if err := s.repo.Create(ctx, t); err != nil {
			return res, err
		}
		res.Opened++
	}
	for key, t := range byKey {
		if want[key] {
			continue
		}
		if err := t.CloseBySource(); err != nil {
			return res, err
		}
		if err := s.repo.Update(ctx, t); err != nil {
			return res, err
		}
		res.Closed++
	}
	return res, nil
}

// SetTimeSpent records the minutes an agent spent on a task.
func (s *TaskService) SetTimeSpent(ctx context.Context, id, tenantID sharedDomain.ID, minutes *int) (*domain.Task, error) {
	task, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := task.SetTimeSpent(minutes); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// sameParams compares wording values after a JSON round trip would have normalised them (numbers become
// float64 when read back), so an unchanged task is not rewritten on every sync.
func sameParams(stored, wanted map[string]interface{}) bool {
	if len(stored) == 0 && len(wanted) == 0 {
		return true
	}
	if len(stored) != len(wanted) {
		return false
	}
	for k, v := range wanted {
		sv, ok := stored[k]
		if !ok {
			return false
		}
		if !reflect.DeepEqual(normalizeParam(sv), normalizeParam(v)) {
			return false
		}
	}
	return true
}

func normalizeParam(v interface{}) interface{} {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	case float32:
		return float64(n)
	}
	return v
}
