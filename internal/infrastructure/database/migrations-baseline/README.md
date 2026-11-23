# migrations-baseline/

A **generated** Goose baseline that collapses the full pre-baseline migration history
into one starting point (post-schema-rename + public hygiene). See the plan:
`docs/proposals/architecture/config-schema-consolidation/schema-rename-init-and-baseline-plan.md`.

The baseline file (`<ts>_baseline_schema.sql`) is **NOT committed** — it is regenerated
from the current migrations at cutover time (migrations keep landing until then, so a
committed baseline would go stale). Generate + verify it with:

    bash scripts/ops/baseline-build-and-verify.sh

That script (a) replays all migrations + applies `scripts/ops/baseline-public-hygiene.sql`
into a throwaway Postgres, (b) writes the baseline here, (c) bootstraps a second DB
(roles+extensions as superuser) and applies the baseline **as migration_role**, then
(d) proves EQUIVALENCE: identical object inventory + identical app grants
(app_user/app_readonly/maagi_app). Residual raw-dump text diffs are cosmetic
(CHECK-constraint cast rendering, public extension-fn grants, ADP role-merge).

At cutover: generate the baseline, move the pre-baseline migrations to
`migrations/archive/pre-baseline-<date>/` (the non-recursive `//go:embed migrations/*.sql`
then stops shipping them), place the baseline in `migrations/`, and version-stamp it as
applied on already-migrated envs (dev/staging/prod) so they never run it.
