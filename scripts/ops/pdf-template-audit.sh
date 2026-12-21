#!/usr/bin/env bash
# Read-only check of the document templates stored in a database before the
# PDF renderer switches from Chromium to WeasyPrint (PDF_RENDERER=weasyprint).
#
# For each active template it reads the HTML and CSS that generation uses (the
# current version when there is one, else the template row) and reports:
#   external      loads something from outside (http(s)://, //host, @import);
#                 the renderer refuses outside loads, so it would print without it
#   inline_flex   display: inline-flex, which WeasyPrint sizes too narrow
#                 (fixed by rewriting to inline-block + nowrap)
#   writing_mode  writing-mode, which WeasyPrint ignores (vertical text prints
#                 horizontally; use transform: rotate(-90deg))
#   block_helper  {{#eq}}-style block helpers, which print true/false since the
#                 helper fix
#   css_column    CSS kept in css_content, which generation ignores
#
# Comments are ignored. Only templates with at least one finding are listed.
#
# Where to run it:
#   [DB Server]  production:  bash pdf-template-audit.sh
#   [any laptop] staging:     DB_SSH=<user>@<staging-host> bash scripts/ops/pdf-template-audit.sh
#   [any laptop] dev:         DB_CONTAINER=maagi-postgres-dev DOCKER=podman bash scripts/ops/pdf-template-audit.sh
#
# Environment (defaults are production's):
#   DB_CONTAINER  database container (maagi-postgres)
#   DB_USER       database user (maagi_user)
#   DB_NAME       database (maagi_db)
#   DOCKER        container CLI (docker)
#   DB_SSH        run on this host over ssh instead of locally
set -euo pipefail

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres}"
DB_USER="${DB_USER:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
DOCKER="${DOCKER:-docker}"

read -r -d '' SQL <<'EOF' || true
SET default_transaction_read_only = on;
WITH used AS (
    SELECT t.id,
           COALESCE(o.name, CASE WHEN t.tenant_id IS NULL THEN '(platform)' ELSE t.tenant_id::text END) AS agency,
           t.name,
           t.document_type,
           COALESCE(v.version_number, t.version_number) AS version,
           -- comments removed: a note about a property is not a use of it
           regexp_replace(regexp_replace(COALESCE(v.html_template, t.html_template),
                          '/\*.*?\*/', '', 'g'), '<!--.*?-->', '', 'g') AS html,
           COALESCE(v.css_content, t.css_content)       AS css
    FROM documents.templates t
    LEFT JOIN documents.template_versions v ON v.id = t.current_version_id
    LEFT JOIN tenant.organizations o ON o.id = t.tenant_id
    WHERE t.is_active
      AND COALESCE(v.engine, 'html') = 'html'
), checked AS (
    SELECT agency, name, document_type, version,
           (html ~* '(src|href)\s*=\s*["'']?\s*(https?:)?//' OR html ~* 'url\(\s*["'']?\s*(https?:)?//' OR html ~* '@import') AS external,
           html ~* 'display\s*:\s*inline-flex'                         AS inline_flex,
           html ~* 'writing-mode'                                      AS writing_mode,
           html ~ '\{\{#(eq|ne|gt|gte|lt|lte)\s'                       AS block_helper,
           COALESCE(btrim(css), '') <> ''                              AS css_column
    FROM used
)
SELECT agency, name, document_type AS type, version,
       CASE WHEN external     THEN 'x' ELSE '' END AS external,
       CASE WHEN inline_flex  THEN 'x' ELSE '' END AS inline_flex,
       CASE WHEN writing_mode THEN 'x' ELSE '' END AS writing_mode,
       CASE WHEN block_helper THEN 'x' ELSE '' END AS block_helper,
       CASE WHEN css_column   THEN 'x' ELSE '' END AS css_column
FROM checked
WHERE external OR inline_flex OR writing_mode OR block_helper OR css_column
ORDER BY agency = '(platform)' DESC, agency, type, name;

SELECT count(*) FILTER (WHERE t.tenant_id IS NULL)     AS platform_templates,
       count(*) FILTER (WHERE t.tenant_id IS NOT NULL) AS agency_templates
FROM documents.templates t
WHERE t.is_active;
EOF

PSQL=("$DOCKER" exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -P pager=off)

if [[ -n "${DB_SSH:-}" ]]; then
    printf '%s\n' "$SQL" | ssh "$DB_SSH" "$(printf '%q ' "${PSQL[@]}")"
else
    printf '%s\n' "$SQL" | "${PSQL[@]}"
fi
