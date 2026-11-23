# Workflow Versioning — `GetVersion` conventions

Temporal workflows are deterministic Go functions. When you change a
workflow's logic between deploys, in-flight executions REPLAY the old
recorded history against the new code; any divergence crashes the
worker on the offending workflow with a `non-deterministic workflow`
error. `workflow.GetVersion(ctx, changeID, minSupported, maxSupported)`
is the official escape hatch: it records the chosen branch on first
execution and replays the same branch on every subsequent replay.

This file is the team convention for naming and retiring change IDs.

## Change ID format

`<workflow-name>.<short-summary-slug>`

Examples:
- `lease-activation.add-credit-check`
- `lease-activation.swap-portal-invite-channel`
- `payment-matcher.reject-out-of-bounds`

Rules:
- Lowercase, hyphens only, no spaces or underscores.
- `<workflow-name>` matches the file basename (e.g. `lease-activation`
  for `internal/workflows/lease/activation.go`).
- `<short-summary-slug>` is 3-6 words describing the change. Past tense
  for additions (`add-credit-check`), present tense for swaps
  (`swap-portal-invite-channel`).

## Pattern

```go
v := workflow.GetVersion(ctx, "lease-activation.add-credit-check",
    workflow.DefaultVersion, // legacy executions take this branch
    1)                       // new executions take this branch

if v >= 1 {
    // new behaviour
    if err := workflow.ExecuteActivity(ctx, "RunCreditCheck", in).Get(ctx, nil); err != nil {
        return out, err
    }
}
// pre-existing behaviour continues unchanged below
```

## Retiring a change ID

Once you're certain no in-flight workflows are still on the legacy
branch — typically after a workflow execution timeout window has passed
(see `WorkflowExecutionTimeout` in the workflow registration) — you can
remove the `GetVersion` gate and keep only the new branch. The change ID
must NOT be reused for a different change later; pick a fresh ID even
if the new change is in the same area.

A short retirement note in this file is recommended:

```
- lease-activation.add-credit-check — retired 2026-09-15 (after Phase 0
  pilot completed; no legacy executions outstanding)
```

## Active change IDs

(none yet — added as workflow evolution requires)

## Retired change IDs

(none yet)
