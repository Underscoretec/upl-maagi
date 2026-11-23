# Temporal Multi-Tenancy — Design Options

**Date:** 2026-06-07
**Status:** Draft for review
**Author:** Claude / sdeby

## Revision History

| Date | Change |
|---|---|
| 2026-06-07 | Initial draft. Three options compared; recommendation = Option A (single namespace) + search attribute upgrade for the pilot, with criteria for moving to B later. |

## TL;DR

**Recommendation:** keep the current "single namespace + `tenant_id` in payload" model for the pilot. Add a `TenantId` Temporal search attribute so the Web UI can filter by tenant (small, reversible win). Move to namespace-per-tenant only when a concrete trigger appears — currently none.

## Context

MAAGI is multi-tenant SaaS: each tenant (real-estate agency) has its own RLS-isolated slice of Postgres. The Temporal pilot ships with a single `default` namespace and the API-side starter carrying `tenant_id` inside every workflow's input payload. As we onboard more pilot tenants, the question is: should each tenant get its own Temporal namespace, its own task queue, or stay with the shared `default`?

## How `tenant_id` flows today

```
DB row (tenant_id)
   │
   ▼
LeaseActivatedEvent {tenant_id, lease_id, …}
   │  outbox → JetStream
   ▼
Workflow Starter Consumer (rental.lease.activated)
   │  ActivationInput {tenant_id: "…", lease_id: "…"}
   ▼
ExecuteWorkflow(default, "ActivationWorkflow", input)
   │
   ▼
ActivationWorkflow → ActivationActivities
   │  every activity input carries tenant_id; DB queries scope by it
   ▼
PostgreSQL (RLS scopes by app.current_tenant set per-tx)
```

Tenant isolation is enforced at the **data** layer (RLS + activity-level
`tenant_id` scoping). Temporal itself sees one namespace and is content
to run many tenants' workflows side by side.

## Option A — Single namespace + `tenant_id` in payload (status quo)

**What:** Stay on `default` namespace. Every workflow input carries `tenant_id`. Activities scope DB queries by it. No code change.

**Pros**
- Zero ops overhead. New tenants need no namespace bootstrap.
- Worker registration stays trivial (one worker, one namespace, one task queue).
- Workflow IDs are tenant-implicit via the aggregate-id prefix (`lease-activation:<lease-id>`).
- Smallest blast radius if we change our mind.

**Cons**
- Web UI lists all tenants' workflows in one view. Ops can filter with a search attribute (see "Phase A win" below) but no native UI separation.
- Per-tenant retention/archival/auth/quota are not settable — they're namespace-level Temporal knobs.
- Theoretical noisy-neighbor risk on the shared task queue. Not observed at pilot scale.

**Best for**
- Pilot phase (single tenant: KCRA).
- Early multi-tenant rollout (10s of tenants, similar workload profiles, no per-tenant compliance differentiation).

## Option B — Namespace-per-tenant

**What:** Each tenant gets its own Temporal namespace (`tenant-<uuid>` or `tenant-<slug>`). Workflows execute in that namespace. The starter routes per-event by looking up the tenant's namespace name.

**Pros**
- Hard isolation. A tenant's workflow history is unreachable from any other namespace.
- Per-tenant retention (`temporal operator namespace update -n tenant-X --retention 8760h` for compliance tenants needing 1y).
- Per-tenant archival policy (point KCRA's archive at one S3 bucket, another tenant's at another).
- Per-tenant auth (mTLS / OIDC namespace scoping) — only relevant if tenants directly access the Temporal UI.
- Clean Web UI: namespace dropdown gives instant per-tenant scoping.

**Cons**
- **Bootstrap cost.** Every new tenant requires a namespace creation. Either:
  - Eager: at tenant-provisioning time, call `temporal operator namespace create` (synchronous; can fail).
  - Lazy: on first workflow dispatch for a new tenant, the starter creates the namespace then retries. Adds a latency spike on the first event per tenant.
- **Worker complexity.** A worker is bound to one namespace. Options:
  - One worker process per namespace (process count grows with tenant count).
  - Multi-namespace worker (Temporal Go SDK supports this from 1.20+; one process polls many namespaces). Adds startup-time enumeration of all tenants.
- **Namespace count limits.** Temporal recommends ≤ ~1000 namespaces per single-cluster deployment. MAAGI's SaaS roadmap (hundreds of agencies) fits well, but it's a real ceiling.
- **State proliferation.** Search attributes, schedules, policies all live per-namespace. Cross-tenant analytics (e.g. "how many lease activations across all tenants last week") need to fan out.

**Best for**
- Compliance-driven differentiation (some tenants need 7y retention; others 90d).
- Tenant-facing Temporal UI (tenants self-serve their workflow history).
- Tenant-tier SLAs (different rate limits / archival).

## Option C — Single namespace + task-queue-per-tenant

**What:** Stay on `default` namespace, but route workflows to per-tenant task queues (`lease-activation-<tenant_id>`). Workers register one consumer per active tenant's queue.

**Pros**
- Lighter than B (no namespace count growth).
- Lets you split workers across hosts to absorb a single tenant's spike without affecting others.

**Cons**
- Worker fleet logic scales with tenant count (subscribe/unsubscribe on tenant lifecycle).
- Doesn't unlock per-tenant retention/archival/auth — still single namespace.
- Routing complexity in the starter (compute task queue name per event).
- Operational pattern is less common in the Temporal community → fewer references when debugging.

**Best for**
- Workload-isolation problems without compliance-isolation needs.
- Rarely the right answer. Usually A or B.

## Phase A win — `TenantId` search attribute

Regardless of which option we eventually pick, registering `TenantId` as a search attribute on the `default` namespace is a free upgrade:

```bash
# [App Server] — one-shot, idempotent
docker run --rm --network maagi-network temporalio/admin-tools:1.31.0 \
  temporal operator search-attribute create \
    --name TenantId --type Keyword \
    --namespace default --address temporal:7233
```

Then in the starter, set the attribute when calling `ExecuteWorkflow`:

```go
opts := client.StartWorkflowOptions{
    ID:                       wfID,
    TaskQueue:                h.route.TaskQueue,
    WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
    WorkflowExecutionTimeout: h.route.WorkflowExecutionTimeout,
    SearchAttributes: map[string]any{
        "TenantId": event.GetTenantID().String(),
    },
}
```

Result: the Web UI gains a `TenantId` filter (`TenantId="d0cfb0c3-…"`). Ops can finally answer "show me all in-flight workflows for KCRA" without grepping payloads. Reversible — drop the attribute or stop setting it and nothing breaks.

This stays in Option A but pays off in Options B/C too (per-tenant search across namespaces — Temporal cluster-wide query).

## Decision criteria — when to move to Option B

Stay on A until **at least one** of these triggers:

1. **Compliance differentiation.** A tenant signs a contract requiring N-year workflow history retention different from the cluster default.
2. **Tenant-facing UI.** Product decides tenants self-serve their workflow status (not the case today — ops is the only audience).
3. **Noisy neighbor incident.** A single tenant's burst (e.g. bulk lease activation during data import) measurably degrades other tenants' workflow latency. Concrete monitoring: per-tenant p99 activity duration via the search attribute.
4. **Namespace count budget.** Cluster operator decision (e.g. moving Temporal off the App Server into its own host) makes per-namespace overhead negligible.

Migration path A → B is non-trivial: in-flight workflows in `default` complete on `default`; new workflows route to the per-tenant namespace. About 4 weeks of cohort drift before `default` is empty and can be removed. Plan accordingly.

## Recommendation

1. **Pilot + early rollout: Option A**, with the `TenantId` search attribute added now.
2. **Re-evaluate** at one of these checkpoints:
   - End of KCRA pilot (4 weeks post first successful production workflow).
   - Onboarding tenant #25.
   - First retention-policy ask from compliance.
3. **If we move to B**, do it for new tenants only — old tenants stay in `default` until their leases churn out (cheaper than backfilling history into a new namespace).

## Out of scope (for this proposal)

- Temporal UI tenant-aware authentication (per-tenant OIDC, RBAC on namespaces). Only relevant in Option B with tenant-facing UI.
- Cross-cluster replication for DR. Tracked separately under the disaster recovery section of `docs/operations/temporal.md`.
- Per-tenant rate limiting at the API layer (independent of Temporal — handled by the tenant feature-flag + per-tenant quota system).
