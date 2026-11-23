package jobs

import (
	"testing"
	"time"

	"github.com/riverqueue/river"
)

// River's default job timeout (one minute) cut an imported agency's
// reconciliation in its credit-drain stage; the worker must allow minutes.
func TestReconcileWorker_TimeoutAllowsALongReconciliation(t *testing.T) {
	w := &ReconcileWorker{}
	if got := w.Timeout(&river.Job[ReconcileJobArgs]{}); got < 10*time.Minute {
		t.Fatalf("Timeout = %v, want at least 10 minutes", got)
	}
}
