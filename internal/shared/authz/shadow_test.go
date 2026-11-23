package authz

import (
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"maagi/internal/shared/domain"
)

// captureLogger is a minimal domain.Logger that records Warn calls so the test
// can assert a divergence was logged.
type captureLogger struct {
	mu    sync.Mutex
	warns []string
}

func (l *captureLogger) record(dst *[]string, msg string) {
	l.mu.Lock()
	*dst = append(*dst, msg)
	l.mu.Unlock()
}
func (l *captureLogger) Debug(string, ...domain.Field) {}
func (l *captureLogger) Info(string, ...domain.Field)  {}
func (l *captureLogger) Warn(msg string, _ ...domain.Field) {
	l.record(&l.warns, msg)
}
func (l *captureLogger) Error(string, ...domain.Field)      {}
func (l *captureLogger) Fatal(string, ...domain.Field)      {}
func (l *captureLogger) With(...domain.Field) domain.Logger { return l }

func (l *captureLogger) warnCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.warns)
}

// testCatalog is a tiny flattened catalog: an agency_admin holding two grants in
// tenant T1, and a renter holding one.
func testCatalog() []RolePolicy {
	return []RolePolicy{
		{RoleSlug: "agency_admin", Domain: "T1", PermissionSlugs: []string{"properties:read", "expenses:read"}},
		{RoleSlug: "renter", Domain: "T1", PermissionSlugs: []string{"leases:read"}},
	}
}

func newLoadedShadow(t *testing.T, logger domain.Logger) *Shadow {
	t.Helper()
	s := NewShadow(logger)
	if err := s.Load(testCatalog()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !s.Enabled() {
		t.Fatal("shadow should be enabled after Load")
	}
	return s
}

// TestShadow_EvaluateParity_NoDivergence: when the enforced decision matches the
// Casbin decision, nothing is logged or counted as a divergence.
func TestShadow_EvaluateParity_NoDivergence(t *testing.T) {
	logger := &captureLogger{}
	s := newLoadedShadow(t, logger)
	defer s.Close()

	beforeFalseTrue := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true"))
	beforeTrueFalse := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("true", "false"))
	beforeChecks := testutil.ToFloat64(shadowChecksTotal)

	// agency_admin in T1 genuinely holds properties:read -> current allow, casbin allow.
	s.evaluate(observation{roles: []string{"agency_admin"}, resource: "properties", action: "read", tenantID: "T1", current: true})
	// agency_admin does NOT hold billing:write -> current deny, casbin deny.
	s.evaluate(observation{roles: []string{"agency_admin"}, resource: "billing", action: "write", tenantID: "T1", current: false})

	if got := testutil.ToFloat64(shadowChecksTotal); got != beforeChecks+2 {
		t.Fatalf("expected 2 checks evaluated, delta=%v", got-beforeChecks)
	}
	if got := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true")); got != beforeFalseTrue {
		t.Fatalf("expected no false-deny divergences, delta=%v", got-beforeFalseTrue)
	}
	if got := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("true", "false")); got != beforeTrueFalse {
		t.Fatalf("expected no false-allow divergences, delta=%v", got-beforeTrueFalse)
	}
	if logger.warnCount() != 0 {
		t.Fatalf("expected no divergence logs, got %d", logger.warnCount())
	}
}

// TestShadow_EvaluateDivergence_FalseDeny: an injected divergence where the
// enforced decision denied but Casbin would allow is logged and counted.
func TestShadow_EvaluateDivergence_FalseDeny(t *testing.T) {
	logger := &captureLogger{}
	s := newLoadedShadow(t, logger)
	defer s.Close()

	before := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true"))

	// Casbin allows agency_admin -> properties:read in T1, but we inject
	// current=false to simulate the enforced path disagreeing.
	s.evaluate(observation{roles: []string{"agency_admin"}, resource: "properties", action: "read", tenantID: "T1", current: false})

	if got := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true")); got != before+1 {
		t.Fatalf("expected divergence counter +1, delta=%v", got-before)
	}
	if logger.warnCount() != 1 {
		t.Fatalf("expected 1 divergence log, got %d", logger.warnCount())
	}
}

// TestShadow_EvaluateDivergence_FalseAllow: enforced allowed but Casbin denies
// (cross-tenant: agency_admin acting in a foreign tenant).
func TestShadow_EvaluateDivergence_FalseAllow(t *testing.T) {
	logger := &captureLogger{}
	s := newLoadedShadow(t, logger)
	defer s.Close()

	before := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("true", "false"))

	// Casbin denies agency_admin in tenant T2 (no g/p rows there); inject current=true.
	s.evaluate(observation{roles: []string{"agency_admin"}, resource: "properties", action: "read", tenantID: "T2", current: true})

	if got := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("true", "false")); got != before+1 {
		t.Fatalf("expected divergence counter +1, delta=%v", got-before)
	}
}

// TestShadow_ObserveAsync_ProcessesDivergence proves the async Observe path
// (queue + worker) records a divergence, and that Observe returns without a
// decision — it cannot change the enforced outcome.
func TestShadow_ObserveAsync_ProcessesDivergence(t *testing.T) {
	logger := &captureLogger{}
	s := newLoadedShadow(t, logger)
	defer s.Close()

	before := testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true"))

	s.Observe(false, []string{"agency_admin"}, "properties", "read", "", "T1")

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if testutil.ToFloat64(shadowDivergencesTotal.WithLabelValues("false", "true")) == before+1 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("async divergence not recorded within deadline")
}

// TestShadow_DisabledAndGlobalAreNoOps: a disabled shadow and an unset global
// observer never touch metrics or logs.
func TestShadow_DisabledAndGlobalAreNoOps(t *testing.T) {
	logger := &captureLogger{}
	s := newLoadedShadow(t, logger)
	s.Disable()

	beforeChecks := testutil.ToFloat64(shadowChecksTotal)
	s.Observe(false, []string{"agency_admin"}, "properties", "read", "", "T1")
	time.Sleep(20 * time.Millisecond)
	if got := testutil.ToFloat64(shadowChecksTotal); got != beforeChecks {
		t.Fatalf("disabled shadow should not evaluate; delta=%v", got-beforeChecks)
	}
	s.Close()

	// ObserveGlobal with no installed shadow must be a safe no-op.
	SetGlobalShadow(nil)
	ObserveGlobal(false, []string{"agency_admin"}, "properties", "read", "", "T1")
}
