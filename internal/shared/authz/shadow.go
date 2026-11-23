package authz

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/casbin/casbin/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/repositories"
)

// Phase 1 — LIVE SHADOW (log-only) + Phase 2 — ENFORCEMENT (Decide).
//
// The Shadow observer runs the Casbin enforcer alongside the real authorization
// decision on live requests and records where the two disagree (Observe). It
// never changes the observed outcome: Observe returns nothing, works
// asynchronously on a bounded queue, and drops observations rather than block or
// fail the request. Phase 2 adds Decide — a synchronous decision the request
// path uses when enforcement is on. If the Casbin path errors, the error is
// swallowed (counted) and treated as a non-decision.
//
// The enforcer is built ONCE from the live role/permission catalog
// (RepoCatalogLoader over app.list_role_permissions) and cached in process. It
// is a *casbin.SyncedEnforcer, whose Enforce takes an internal RLock, so the
// async worker and the synchronous Decide can Enforce concurrently and safely;
// Load swaps in a freshly built enforcer under a write lock (s.mu) for
// refresh/invalidation.

const (
	// shadowBufferSize bounds the async observation queue. When full, new
	// observations are dropped (counted) so the request path is never blocked.
	shadowBufferSize = 4096

	// shadowRoleLoadLimit caps how many roles the startup catalog load fetches.
	// Comfortably above the realistic tenant×role count.
	shadowRoleLoadLimit = 100000
)

var (
	// shadowChecksTotal counts every check the shadow evaluated (allow or deny,
	// diverging or not).
	shadowChecksTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "authz_shadow",
		Name:      "checks_total",
		Help:      "Total authorization checks evaluated by the non-enforcing Casbin shadow.",
	})

	// shadowDivergencesTotal counts checks where the Casbin decision differed
	// from the enforced (current) decision, labelled by both decisions.
	shadowDivergencesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "authz_shadow",
		Name:      "divergences_total",
		Help:      "Checks where the Casbin shadow decision differed from the enforced decision.",
	}, []string{"current", "casbin"})

	// shadowErrorsTotal counts swallowed Casbin enforce errors (never surfaced
	// to the request).
	shadowErrorsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "authz_shadow",
		Name:      "enforce_errors_total",
		Help:      "Casbin enforce errors observed by the shadow (swallowed, never enforced).",
	})

	// shadowDroppedTotal counts observations dropped because the async queue was
	// full — the load-shedding safety valve that keeps the hot path latency-free.
	shadowDroppedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "maagi",
		Subsystem: "authz_shadow",
		Name:      "dropped_total",
		Help:      "Shadow observations dropped because the async queue was full.",
	})
)

// observation is a single queued authorization check awaiting shadow evaluation.
type observation struct {
	roles    []string
	resource string
	action   string
	scope    string
	tenantID string
	current  bool
}

// Shadow is the live Casbin observer. Construct with NewShadow, populate with
// Load, and feed with Observe (async, non-enforcing). Phase 2 adds Decide — a
// synchronous decision used for enforcement when the enforcement flag is on.
// It is safe for concurrent Observe and Decide.
type Shadow struct {
	mu       sync.RWMutex // guards the enforcer pointer (swapped by Load)
	enforcer *casbin.SyncedEnforcer

	enabled atomic.Bool
	logger  domain.Logger

	ch       chan observation
	stopOnce sync.Once
	stop     chan struct{}
	wg       sync.WaitGroup
}

// NewShadow creates a Shadow with its async worker running. The observer stays
// disabled (a no-op) until Load succeeds.
func NewShadow(logger domain.Logger) *Shadow {
	s := &Shadow{
		logger: logger,
		ch:     make(chan observation, shadowBufferSize),
		stop:   make(chan struct{}),
	}
	s.wg.Add(1)
	go s.worker()
	return s
}

// Load builds a fresh Casbin enforcer from the flattened catalog and swaps it in
// atomically, then enables observation. Safe to call again to refresh/invalidate
// the cached policy (e.g. after role/permission changes).
func (s *Shadow) Load(policies []RolePolicy) error {
	e, err := NewEnforcer()
	if err != nil {
		return err
	}
	if err := LoadRolePolicies(e, policies); err != nil {
		return err
	}
	s.mu.Lock()
	s.enforcer = e
	s.mu.Unlock()
	s.enabled.Store(true)
	return nil
}

// Enabled reports whether the shadow is loaded and observing.
func (s *Shadow) Enabled() bool { return s != nil && s.enabled.Load() }

// Disable turns the shadow into a no-op without tearing down the worker. Used as
// a kill switch if the shadow proves noisy or costly at runtime.
func (s *Shadow) Disable() {
	if s != nil {
		s.enabled.Store(false)
	}
}

// Observe records one enforced decision for shadow comparison. It is
// non-blocking and never affects the caller: when the queue is full it drops the
// observation (counted) instead of waiting. current is the decision that
// actually governed the request.
func (s *Shadow) Observe(current bool, roles []string, resource, action, scope, tenantID string) {
	if !s.Enabled() {
		return
	}
	// Copy the roles slice: the caller's slice (e.g. gin context value) may be
	// mutated or reused after this call returns.
	rolesCopy := make([]string, len(roles))
	copy(rolesCopy, roles)
	o := observation{
		roles:    rolesCopy,
		resource: resource,
		action:   action,
		scope:    scope,
		tenantID: tenantID,
		current:  current,
	}
	select {
	case s.ch <- o:
	default:
		shadowDroppedTotal.Inc()
	}
}

// Close stops the worker goroutine. Intended for tests and graceful shutdown.
func (s *Shadow) Close() {
	if s == nil {
		return
	}
	s.enabled.Store(false)
	s.stopOnce.Do(func() { close(s.stop) })
	s.wg.Wait()
}

func (s *Shadow) worker() {
	defer s.wg.Done()
	for {
		select {
		case <-s.stop:
			return
		case o := <-s.ch:
			s.evaluate(o)
		}
	}
}

// evaluate computes the Casbin decision for one observation and records any
// divergence from the enforced decision. Runs only on the single worker
// goroutine, so the cached enforcer is never Enforced concurrently.
func (s *Shadow) evaluate(o observation) {
	casbinDecision := s.casbinAllows(o.roles, o.resource, o.action, o.scope, o.tenantID)
	shadowChecksTotal.Inc()
	if casbinDecision == o.current {
		return
	}
	shadowDivergencesTotal.
		WithLabelValues(strconv.FormatBool(o.current), strconv.FormatBool(casbinDecision)).
		Inc()
	if s.logger != nil {
		s.logger.Warn("authz shadow divergence: Casbin decision differs from enforced decision",
			domain.Field{Key: "roles", Value: o.roles},
			domain.Field{Key: "resource", Value: o.resource},
			domain.Field{Key: "action", Value: o.action},
			domain.Field{Key: "scope", Value: o.scope},
			domain.Field{Key: "tenant", Value: o.tenantID},
			domain.Field{Key: "current", Value: o.current},
			domain.Field{Key: "casbin", Value: casbinDecision},
		)
	}
}

// casbinAllows ORs Enforce over the user's roles, mirroring casbinDecision in the
// comparator. Enforce errors are swallowed and counted — never enforced.
func (s *Shadow) casbinAllows(roles []string, resource, action, scope, tenantID string) bool {
	allow, _ := s.enforce(roles, resource, action, scope, tenantID)
	return allow
}

// Decide computes the Casbin decision synchronously, for enforcement. Unlike
// Observe (async, log-only), it returns the decision to the caller. ok=false
// means "no decision" — no enforcer is loaded, no roles were supplied, or every
// Enforce errored — so the caller must fall back to the current decision rather
// than treating a non-decision as a deny. Safe for concurrent use.
func (s *Shadow) Decide(roles []string, resource, action, scope, tenantID string) (allow bool, ok bool) {
	return s.enforce(roles, resource, action, scope, tenantID)
}

// enforce is the shared Enforce loop for both the async shadow and synchronous
// Decide. It ORs Enforce over the roles. The enforcer is a *casbin.SyncedEnforcer
// whose Enforce takes an internal RLock, so concurrent callers (the async worker
// and request-path Decide) are safe without external serialisation. Returns
// ok=false when there is no loaded enforcer or every role's Enforce errored, so
// callers can distinguish "denied" from "couldn't decide".
func (s *Shadow) enforce(roles []string, resource, action, scope, tenantID string) (allow bool, ok bool) {
	if s == nil {
		return false, false
	}
	dom := tenantID
	if dom == "" {
		dom = GlobalDomain
	}
	s.mu.RLock()
	e := s.enforcer
	s.mu.RUnlock()
	if e == nil {
		return false, false
	}

	decided := false
	for _, r := range roles {
		got, err := e.Enforce(r, dom, resource, action, scope)
		if err != nil {
			shadowErrorsTotal.Inc()
			continue
		}
		decided = true
		if got {
			return true, true
		}
	}
	// A clean deny only counts as a decision if at least one Enforce succeeded.
	return false, decided
}

// --- Global observer -------------------------------------------------------
//
// The shadow is installed as a process-global so the request-time middleware can
// observe without threading a dependency through every NewAuthMiddleware call
// site. ObserveGlobal is a cheap no-op until a Shadow is installed and enabled.

var globalShadow atomic.Pointer[Shadow]

// SetGlobalShadow installs the process-wide shadow observer.
func SetGlobalShadow(s *Shadow) { globalShadow.Store(s) }

// GlobalShadow returns the installed shadow, or nil.
func GlobalShadow() *Shadow { return globalShadow.Load() }

// ObserveGlobal forwards one enforced decision to the installed shadow, if any.
// Safe to call unconditionally from the request path.
func ObserveGlobal(current bool, roles []string, resource, action, scope, tenantID string) {
	if s := globalShadow.Load(); s != nil {
		s.Observe(current, roles, resource, action, scope, tenantID)
	}
}

// --- Phase 2: enforcement --------------------------------------------------
//
// enforceEnabled is the process-wide kill switch for Casbin ENFORCEMENT (as
// opposed to the log-only shadow). Wired from EnforceEnabledFromEnv at startup,
// which defaults ON (opt-out): enforcement is authoritative unless
// AUTHZ_CASBIN_ENFORCE_ENABLED is explicitly falsey. The raw atomic.Bool zero
// value is false, so until SetEnforceEnabled runs (or if it's turned off),
// DecideGlobal returns ok=false and the request path keeps its legacy decision
// — the fail-safe fallback, never a deny on a non-decision.

var enforceEnabled atomic.Bool

// SetEnforceEnabled toggles Casbin enforcement process-wide. Wired from
// EnforceEnabledFromEnv at startup; also usable as a runtime kill switch.
func SetEnforceEnabled(v bool) { enforceEnabled.Store(v) }

// EnforceEnabledGlobal reports whether Casbin enforcement is currently on.
func EnforceEnabledGlobal() bool { return enforceEnabled.Load() }

// DecideGlobal returns the Casbin enforcement decision iff enforcement is
// enabled AND a global enforcer is loaded AND the check could be decided.
// ok=false means "not decided" — enforcement off, enforcer not yet built, or
// every Enforce errored — and the caller MUST fall back to its current decision.
// This is the single fail-safe seam the request path uses: it can never turn a
// non-decision into a deny.
func DecideGlobal(roles []string, resource, action, scope, tenantID string) (allow bool, ok bool) {
	if !enforceEnabled.Load() {
		return false, false
	}
	// Platform-admin short-circuit: superusers (platform_admin/system_admin) are
	// allowed everything cross-tenant, matching the enforced CanAccessResource path
	// and comparator.currentDecision. These system roles have no rows in the Casbin
	// policy catalog (they are not in the role templates), so without this the
	// enforcement flip would deny them — a superuser lock-out. Decide it here, before
	// consulting the enforcer, so it holds even if the enforcer isn't loaded.
	for _, r := range roles {
		if IsSuperuserRole(r) {
			return true, true
		}
	}
	s := globalShadow.Load()
	if s == nil {
		return false, false
	}
	return s.Decide(roles, resource, action, scope, tenantID)
}

// StartShadow builds the live-catalog shadow off the request path and installs
// it as the global observer. It returns immediately; the (potentially many)
// per-role catalog reads happen on a background goroutine so startup is never
// blocked. On any failure it logs once and leaves the shadow uninstalled — the
// request path then simply skips observation. Never returns an error and never
// blocks startup or requests.
func StartShadow(repo repositories.RoleRepository, logger domain.Logger) {
	if repo == nil || logger == nil {
		return
	}
	go func() {
		ctx := context.Background()
		roles, err := repo.List(ctx, shadowRoleLoadLimit, 0)
		if err != nil {
			logger.Warn("authz shadow: failed to load roles; shadow disabled",
				domain.Field{Key: "error", Value: err.Error()})
			return
		}
		loader := &RepoCatalogLoader{Repo: repo, Roles: roles}
		policies, err := loader.Load()
		if err != nil {
			logger.Warn("authz shadow: failed to load policy catalog; shadow disabled",
				domain.Field{Key: "error", Value: err.Error()})
			return
		}
		s := NewShadow(logger)
		if err := s.Load(policies); err != nil {
			logger.Warn("authz shadow: failed to build enforcer; shadow disabled",
				domain.Field{Key: "error", Value: err.Error()})
			s.Close()
			return
		}
		SetGlobalShadow(s)
		// The same enforcer backs both the log-only shadow comparison and (when
		// enforcement is enabled) the authoritative RequirePermission decision —
		// report which, so the log doesn't read as "non-enforcing" while Casbin is
		// in fact the authoritative decision.
		mode := "shadow-only (non-enforcing)"
		if EnforceEnabledGlobal() {
			mode = "enforcing (authoritative at RequirePermission)"
		}
		logger.Info("authz: live Casbin enforcer built and installed",
			domain.Field{Key: "mode", Value: mode},
			domain.Field{Key: "roles", Value: len(roles)},
			domain.Field{Key: "policies", Value: len(policies)})
	}()
}
