package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// LocalDayWindowUTC — the sole timezone-conversion point in this module.
// ---------------------------------------------------------------------------

func TestLocalDayWindowUTC_DifferentZonesBucketDifferently(t *testing.T) {
	// 23:30 UTC on 2026-06-14. In a zone AHEAD of UTC (Asia/Dubai, UTC+4, no
	// DST) local wall-clock has already rolled over to 2026-06-15 03:30, so
	// "today" there is the 15th — a different calendar day than UTC's 14th.
	// This proves the boundary genuinely depends on the tenant's IANA
	// timezone, not a naive UTC-day comparison.
	at := time.Date(2026, 6, 14, 23, 30, 0, 0, time.UTC)

	startUTC, startDubai, err := func() (time.Time, time.Time, error) {
		s1, _, e1 := LocalDayWindowUTC(at, "UTC")
		s2, _, e2 := LocalDayWindowUTC(at, "Asia/Dubai")
		if e1 != nil {
			return s1, s2, e1
		}
		return s1, s2, e2
	}()
	if err != nil {
		t.Fatalf("LocalDayWindowUTC() error = %v", err)
	}

	if startUTC.Day() != 14 {
		t.Errorf("UTC day-window start = %v, want day 14", startUTC)
	}
	if startDubai.Day() != 14 {
		// The window is expressed as a UTC instant: 2026-06-15 00:00 Asia/Dubai
		// (UTC+4) converts back to 2026-06-14 20:00 UTC — still "day 14" in UTC
		// wall-clock terms, but it is a DIFFERENT instant than the UTC window's
		// start (2026-06-14 00:00 UTC). That difference is the proof the tz
		// boundary is being honoured; assert the instants differ below.
		t.Logf("Dubai window start (as UTC instant) = %v", startDubai)
	}
	if startUTC.Equal(startDubai) {
		t.Errorf("expected UTC and Asia/Dubai day-window starts to differ for the same instant, both = %v", startUTC)
	}

	// A task due at `at` (23:30 UTC on the 14th) falls OUTSIDE the UTC "today"
	// window that starts at 2026-06-14 00:00 UTC... actually it's within it
	// (same day). The meaningful boundary case is near midnight UTC:
	nearMidnight := time.Date(2026, 6, 14, 23, 0, 0, 0, time.UTC)
	utcStart, utcEnd, _ := LocalDayWindowUTC(nearMidnight, "UTC")
	dubaiStart, dubaiEnd, _ := LocalDayWindowUTC(nearMidnight, "Asia/Dubai")

	// A task due at 2026-06-15 01:00 UTC (= 05:00 in Dubai on the 15th) is:
	//   - tomorrow relative to UTC's "today" window (nearMidnight is 23:00 on the 14th)
	//   - but Dubai's "today" window (computed from the SAME nearMidnight
	//     instant, which is already 03:00 on the 15th locally) already covers it.
	dueAt := time.Date(2026, 6, 15, 1, 0, 0, 0, time.UTC)

	inUTCWindow := !dueAt.Before(utcStart) && dueAt.Before(utcEnd)
	inDubaiWindow := !dueAt.Before(dubaiStart) && dueAt.Before(dubaiEnd)

	if inUTCWindow {
		t.Errorf("expected dueAt (%v) to fall OUTSIDE the UTC 'today' window [%v,%v)", dueAt, utcStart, utcEnd)
	}
	if !inDubaiWindow {
		t.Errorf("expected dueAt (%v) to fall INSIDE the Asia/Dubai 'today' window [%v,%v) — proves tz-aware bucketing", dueAt, dubaiStart, dubaiEnd)
	}
}

func TestLocalDayWindowUTC_ZeroOffsetZoneMatchesUTC(t *testing.T) {
	// Africa/Dakar is a fixed UTC+0 zone (no DST) — a sanity check that a
	// zero-offset IANA zone produces the identical window to plain UTC.
	at := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)
	utcStart, utcEnd, err1 := LocalDayWindowUTC(at, "UTC")
	dakarStart, dakarEnd, err2 := LocalDayWindowUTC(at, "Africa/Dakar")
	if err1 != nil || err2 != nil {
		t.Fatalf("LocalDayWindowUTC() errors = %v, %v", err1, err2)
	}
	if !utcStart.Equal(dakarStart) || !utcEnd.Equal(dakarEnd) {
		t.Errorf("Africa/Dakar (UTC+0) window = [%v,%v), want identical to UTC window [%v,%v)", dakarStart, dakarEnd, utcStart, utcEnd)
	}
}

func TestLocalDayWindowUTC_InvalidTimezoneFallsBackToUTC(t *testing.T) {
	at := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)
	start, end, err := LocalDayWindowUTC(at, "Not/A_Real_Zone")
	if err == nil {
		t.Error("expected an error for an invalid tz name")
	}
	wantStart, wantEnd, _ := LocalDayWindowUTC(at, "UTC")
	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Errorf("invalid tz window = [%v,%v), want UTC fallback [%v,%v)", start, end, wantStart, wantEnd)
	}
}

// ---------------------------------------------------------------------------
// ReminderSweepService.SweepAllTenants
// ---------------------------------------------------------------------------

type fakeTenantLister struct {
	ids []sharedDomain.ID
	err error
}

func (f *fakeTenantLister) ListActiveTenantIDs(_ context.Context) ([]sharedDomain.ID, error) {
	return f.ids, f.err
}

type fakeTenantTimezoneReader struct {
	byTenant map[string]string
}

func (f *fakeTenantTimezoneReader) GetTenantTimezone(_ context.Context, tenantID sharedDomain.ID) (string, error) {
	if tz, ok := f.byTenant[tenantID.String()]; ok {
		return tz, nil
	}
	return "UTC", nil
}

type recordedNotification struct {
	kind     string // "reminder" | "overdue"
	tenantID sharedDomain.ID
	userID   sharedDomain.ID
	taskID   sharedDomain.ID
}

type fakeTaskNotifier struct {
	sent []recordedNotification
}

func (f *fakeTaskNotifier) NotifyReminder(_ context.Context, tenantID, userID sharedDomain.ID, task *domain.Task) error {
	f.sent = append(f.sent, recordedNotification{kind: "reminder", tenantID: tenantID, userID: userID, taskID: task.ID})
	return nil
}

func (f *fakeTaskNotifier) NotifyOverdue(_ context.Context, tenantID, userID sharedDomain.ID, task *domain.Task) error {
	f.sent = append(f.sent, recordedNotification{kind: "overdue", tenantID: tenantID, userID: userID, taskID: task.ID})
	return nil
}

func TestReminderSweepService_SendsReminderForTaskDueTodayInTenantTZ(t *testing.T) {
	repo := newFakeTaskRepository()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	taskSvc := NewTaskService(repo, nil)

	// "now" is 23:00 UTC on the 14th. In Asia/Dubai that's already 03:00 on
	// the 15th, so a task due at 01:00 UTC on the 15th is "due today" in
	// Dubai but NOT in plain UTC terms — this is the case the tenant-tz sweep
	// must catch and a naive UTC sweep would miss.
	now := time.Date(2026, 6, 14, 23, 0, 0, 0, time.UTC)
	dueAt := time.Date(2026, 6, 15, 1, 0, 0, 0, time.UTC)

	task, err := taskSvc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category:       domain.TaskCategoryCollection,
		Title:          "Call renter about overdue rent",
		AssigneeUserID: &userID,
		DueAt:          &dueAt,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	notifier := &fakeTaskNotifier{}
	sweep := NewReminderSweepService(
		repo,
		&fakeTenantLister{ids: []sharedDomain.ID{tenantID}},
		&fakeTenantTimezoneReader{byTenant: map[string]string{tenantID.String(): "Asia/Dubai"}},
		notifier,
		nil,
	)
	sweep.clock = func() time.Time { return now }

	result, err := sweep.SweepAllTenants(context.Background())
	if err != nil {
		t.Fatalf("SweepAllTenants() error = %v", err)
	}
	if result.RemindersSent != 1 {
		t.Fatalf("RemindersSent = %d, want 1", result.RemindersSent)
	}
	if len(notifier.sent) != 1 || notifier.sent[0].kind != "reminder" || notifier.sent[0].taskID != task.ID {
		t.Fatalf("unexpected notifications sent: %+v", notifier.sent)
	}

	// Idempotent: a second sweep pass must not re-send.
	notifier.sent = nil
	result2, err := sweep.SweepAllTenants(context.Background())
	if err != nil {
		t.Fatalf("SweepAllTenants() second pass error = %v", err)
	}
	if result2.RemindersSent != 0 {
		t.Errorf("second pass RemindersSent = %d, want 0 (idempotent)", result2.RemindersSent)
	}
	if len(notifier.sent) != 0 {
		t.Errorf("second pass should not send duplicate notifications, got %+v", notifier.sent)
	}
}

func TestReminderSweepService_DoesNotReminderTaskDueTodayOnlyInUTCNotTenantTZ(t *testing.T) {
	// Mirror case: a task due at a UTC instant that IS "today" in plain UTC
	// terms but is NOT "today" in the tenant's timezone must NOT fire yet.
	repo := newFakeTaskRepository()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	taskSvc := NewTaskService(repo, nil)

	now := time.Date(2026, 6, 14, 1, 0, 0, 0, time.UTC) // 05:00 in Dubai on the 14th
	// Due at 22:00 UTC on the 14th = 02:00 on the 15th in Dubai -> "tomorrow" there.
	dueAt := time.Date(2026, 6, 14, 22, 0, 0, 0, time.UTC)

	_, err := taskSvc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category:       domain.TaskCategoryCollection,
		Title:          "Call renter",
		AssigneeUserID: &userID,
		DueAt:          &dueAt,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	notifier := &fakeTaskNotifier{}
	sweep := NewReminderSweepService(
		repo,
		&fakeTenantLister{ids: []sharedDomain.ID{tenantID}},
		&fakeTenantTimezoneReader{byTenant: map[string]string{tenantID.String(): "Asia/Dubai"}},
		notifier,
		nil,
	)
	sweep.clock = func() time.Time { return now }

	result, err := sweep.SweepAllTenants(context.Background())
	if err != nil {
		t.Fatalf("SweepAllTenants() error = %v", err)
	}
	if result.RemindersSent != 0 {
		t.Errorf("RemindersSent = %d, want 0 (task is due tomorrow in the tenant's timezone)", result.RemindersSent)
	}
}

func TestReminderSweepService_OverdueIsPlainInstantComparison(t *testing.T) {
	repo := newFakeTaskRepository()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	taskSvc := NewTaskService(repo, nil)

	now := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)
	// A full day in the past so it falls OUTSIDE today's reminder window too
	// (isolating this test to the overdue path only).
	past := now.AddDate(0, 0, -3)

	task, err := taskSvc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category:       domain.TaskCategoryMaintenance,
		Title:          "Fix leak",
		AssigneeUserID: &userID,
		DueAt:          &past,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	notifier := &fakeTaskNotifier{}
	sweep := NewReminderSweepService(
		repo,
		&fakeTenantLister{ids: []sharedDomain.ID{tenantID}},
		&fakeTenantTimezoneReader{},
		notifier,
		nil,
	)
	sweep.clock = func() time.Time { return now }

	result, err := sweep.SweepAllTenants(context.Background())
	if err != nil {
		t.Fatalf("SweepAllTenants() error = %v", err)
	}
	if result.OverdueAlerted != 1 {
		t.Fatalf("OverdueAlerted = %d, want 1", result.OverdueAlerted)
	}
	if len(notifier.sent) != 1 || notifier.sent[0].kind != "overdue" || notifier.sent[0].taskID != task.ID {
		t.Fatalf("unexpected notifications sent: %+v", notifier.sent)
	}
}

func TestReminderSweepService_NoNotifierStillMarksNothing(t *testing.T) {
	// notifier == nil means the sweep does not mark anything as sent (it only
	// marks after a successful notify), so a later real notifier wiring will
	// still pick up the pending task rather than silently losing it.
	repo := newFakeTaskRepository()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	taskSvc := NewTaskService(repo, nil)

	now := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)

	_, err := taskSvc.CreateTask(context.Background(), tenantID, createdBy, CreateTaskRequest{
		Category:       domain.TaskCategoryMaintenance,
		Title:          "Fix leak",
		AssigneeUserID: &userID,
		DueAt:          &past,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	sweep := NewReminderSweepService(
		repo,
		&fakeTenantLister{ids: []sharedDomain.ID{tenantID}},
		&fakeTenantTimezoneReader{},
		nil,
		nil,
	)
	sweep.clock = func() time.Time { return now }

	result, err := sweep.SweepAllTenants(context.Background())
	if err != nil {
		t.Fatalf("SweepAllTenants() error = %v", err)
	}
	if result.OverdueAlerted != 0 {
		t.Errorf("OverdueAlerted = %d, want 0 when notifier is nil (no-notifier degrade should NOT mark-as-sent)", result.OverdueAlerted)
	}
}
