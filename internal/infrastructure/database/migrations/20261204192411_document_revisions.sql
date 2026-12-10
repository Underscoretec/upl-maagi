-- Migration: document revisions
-- Purpose: an issued document is immutable. Each render of a document is a
--   revision with its own PDF, and records what produced it: the template
--   version, the engine and renderer, a hash of the branding, the data the
--   renderer received and a hash of the PDF. Regenerate adds a revision and
--   keeps the earlier ones. documents.current_revision points to the revision
--   that downloads serve.
--   Documents issued before this migration have no revision; the first time
--   one is rendered again, its existing PDF is recorded as revision 1
--   (reason 'existing'), so no backfill runs here.
-- Date: 2026-12-04
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS documents.document_revisions (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           uuid NOT NULL,
    document_id         uuid NOT NULL REFERENCES documents.documents(id) ON DELETE CASCADE,
    revision            integer NOT NULL,
    status              text NOT NULL DEFAULT 'ready'
                        CHECK (status IN ('rendering', 'ready', 'failed')),
    reason              text NOT NULL
                        CHECK (reason IN ('first_issue', 'regenerate', 'existing')),
    template_id         uuid,
    template_version_id uuid,
    template_version    integer NOT NULL DEFAULT 0,
    engine              text NOT NULL DEFAULT 'html',
    renderer            text NOT NULL DEFAULT '',
    branding_hash       text NOT NULL DEFAULT '',
    render_input        jsonb,
    pdf_path            text NOT NULL DEFAULT '',
    pdf_sha256          text NOT NULL DEFAULT '',
    pdf_size            bigint NOT NULL DEFAULT 0,
    failure_code        text NOT NULL DEFAULT '',
    created_by          uuid,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_document_revisions_revision UNIQUE (document_id, revision)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_document_revisions_tenant_document
    ON documents.document_revisions (tenant_id, document_id, revision DESC);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE documents.document_revisions ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE documents.document_revisions FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON documents.document_revisions;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON documents.document_revisions
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON documents.document_revisions TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON documents.document_revisions TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE documents.documents ADD COLUMN IF NOT EXISTS current_revision integer;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN documents.documents.current_revision IS
    'Revision (documents.document_revisions.revision) that downloads serve. NULL for a document issued before revisions existed.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE documents.documents DROP COLUMN IF EXISTS current_revision;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS documents.document_revisions;
-- +goose StatementEnd
