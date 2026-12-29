package domain

import (
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// task_source.go — tasks a module opens and closes itself (property tax redesign P0.5a). The tax module opens a
// task when a record needs work (a statement without its file, a difference to review, a receipt to collect) and
// closes it when the record no longer needs it. People assign, start and snooze such a task as any other; they do
// not complete or cancel it, because the record decides when the work is done.

// SourcedTaskSpec is one task a source wants open.
type SourcedTaskSpec struct {
	// Key says what the task is about, unique per source among open tasks (for example
	// "statement_file_missing:<statement id>").
	Key               string
	Category          TaskCategory
	Title             string
	Params            map[string]interface{}
	Priority          TaskPriority
	RelatedEntityType string
	RelatedEntityID   *domain.ID
	DueAt             *time.Time
}

// IsSourced reports whether a module opens and closes the task.
func (t *Task) IsSourced() bool { return t.Source != "" }

// NewSourcedTask builds an open task owned by source, created by the system user.
func NewSourcedTask(tenantID domain.ID, source string, spec SourcedTaskSpec) (*Task, error) {
	source = strings.TrimSpace(source)
	key := strings.TrimSpace(spec.Key)
	if source == "" || key == "" {
		return nil, ErrInvalidSource
	}
	system, _ := domain.ParseID(domain.SystemUserID)
	t, err := NewTask(tenantID, system, spec.Category, spec.Title, "", spec.Priority, nil,
		spec.RelatedEntityType, spec.RelatedEntityID, spec.DueAt)
	if err != nil {
		return nil, err
	}
	t.Source, t.SourceKey = source, key
	t.SourceParams = spec.Params
	if t.SourceParams == nil {
		t.SourceParams = map[string]interface{}{}
	}
	return t, nil
}

// CloseBySource marks a sourced task done because its record no longer needs work.
func (t *Task) CloseBySource() error {
	if !t.IsSourced() {
		return ErrInvalidSource
	}
	if t.Status.IsTerminal() {
		return nil
	}
	system, _ := domain.ParseID(domain.SystemUserID)
	return t.complete(system)
}

// SetTimeSpent records the minutes an agent spent on the task (nil clears it). Allowed in any status, so the time
// can be entered after the source closed the task.
func (t *Task) SetTimeSpent(minutes *int) error {
	if minutes != nil && *minutes < 0 {
		return ErrInvalidTimeSpent
	}
	t.TimeSpentMinutes = minutes
	t.touch()
	return nil
}
