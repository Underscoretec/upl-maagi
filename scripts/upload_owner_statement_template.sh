#!/usr/bin/env bash
# Uploads the canonical owner-account-statement template into a tenant's
# documents.templates row, exactly mirroring how the receipt
# template was set up (POST /api/v1/documents/setup with a HTML body).
#
# Use this when the DB-stored template has drifted from the .hbs source —
# e.g. after the 2026-05-27 portrait orientation fix where we changed
# the .hbs from "A4 landscape" to "A4 portrait" and need to reflect that
# in every environment.
#
# Usage:
#   export MAAGI_API_URL=http://localhost:8080   # or prod URL
#   export MAAGI_JWT=eyJhbG...                   # admin JWT for the tenant
#   ./scripts/upload_owner_statement_template.sh
#
# Verify result:
#   psql "$PG_DSN" -c "
#     SELECT id, name,
#            html_template ~* 'size\s*:\s*A4\s+landscape' AS still_landscape,
#            updated_at
#     FROM documents.templates
#     WHERE name ILIKE '%owner_account_statement%';"

set -euo pipefail

: "${MAAGI_API_URL:?Set MAAGI_API_URL (e.g. http://localhost:8080)}"
: "${MAAGI_JWT:?Set MAAGI_JWT to an admin token for the target tenant}"

HBS_PATH="$(dirname "$0")/../docs/proposals/agency/templates/owner_account_statement_modern.hbs"

if [[ ! -f "$HBS_PATH" ]]; then
  echo "ERROR: $HBS_PATH not found" >&2
  exit 1
fi

PAYLOAD=$(jq -n \
  --arg html "$(cat "$HBS_PATH")" \
  '{
    document_type: "statement",
    name: "owner_account_statement_modern",
    description: "Owner monthly account statement (canonical .hbs source)",
    category: "owner",
    html_template: $html,
    supported_languages: ["fr"],
    set_default: true
  }')

curl -sS -X POST "$MAAGI_API_URL/api/v1/documents/setup" \
  -H "Authorization: Bearer $MAAGI_JWT" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD" \
  | jq .
