//go:build integration

package seed

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// documentTemplatesDDL mirrors documents.templates + template_versions incl. the
// circular current_version_id FK (added after both tables exist).
const documentTemplatesDDL = `
CREATE SCHEMA IF NOT EXISTS documents;
CREATE TABLE documents.templates (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            uuid,
    name                 varchar NOT NULL,
    document_type        varchar NOT NULL,
    description          text,
    html_template        text NOT NULL,
    css_content          text,
    version_number       integer DEFAULT 0,
    is_default           boolean DEFAULT false,
    is_active            boolean DEFAULT true,
    created_at           timestamp DEFAULT now(),
    updated_at           timestamp DEFAULT now(),
    created_by           uuid NOT NULL,
    based_on_template_id uuid REFERENCES documents.templates(id) ON DELETE SET NULL,
    category             varchar,
    is_system_template   boolean DEFAULT false,
    supported_languages  text[] DEFAULT ARRAY['en'::text],
    updated_by           uuid,
    current_version_id   uuid,
    variant              varchar NOT NULL DEFAULT 'default',
    UNIQUE (tenant_id, name)
);
CREATE TABLE documents.template_versions (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id    uuid NOT NULL REFERENCES documents.templates(id) ON DELETE CASCADE,
    version_number integer NOT NULL,
    html_template  text NOT NULL,
    css_content    text,
    changelog      text,
    status         varchar,
    published_at   timestamptz,
    deprecated_at  timestamptz,
    created_at     timestamptz DEFAULT now(),
    created_by     uuid NOT NULL
);
ALTER TABLE documents.templates
    ADD CONSTRAINT templates_current_version_id_fkey
    FOREIGN KEY (current_version_id) REFERENCES documents.template_versions(id) ON DELETE SET NULL;`

func freshDocumentTemplatesDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), documentTemplatesDDL)
	require.NoError(t, err)
	return db
}

func TestSeedDocumentTemplates_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshDocumentTemplatesDB(t)
	require.FileExists(t, filepath.Join(repoRoot(t), "configs", "reference", "document_templates.json"))

	s := NewReferenceSeeder(db, filepath.Join(repoRoot(t), "configs", "reference"))
	n, err := s.seedDocumentTemplates(ctx)
	require.NoError(t, err)
	assert.Equal(t, 42, n)
	assert.Equal(t, 42, count(t, db, "SELECT count(*) FROM documents.templates WHERE is_system_template"))
	// 8 templates carry a fix as version 2 (PDF PoC fixes, agency legal line and payment details),
	// 3 of them a version 3 (payment reference); the lease, rent notice and receipt
	// templates carry one more version printing the party's civility (salutation).
	// The owner statement default carries a third version: the complete generic statement (English and French).
	// The three payout notice templates and the three withholding proof request templates (email, SMS,
	// WhatsApp) have one version each, as do the owner's tax payment and tax receipt notices, the tax document
	// request and reminder, the tax authorization request and the tax report notice. The tax statement carries a
	// version 2 and a version 3: the owner's property tax report, then with the catch-up payment.
	assert.Equal(t, 64, count(t, db, "SELECT count(*) FROM documents.template_versions"))
	// The owner account statement and the tax statement have their own document types; the platform's owner
	// statement is the system default of `statement`, the tax statement of `tax_statement`.
	assert.Equal(t, 1, count(t, db, `SELECT count(*) FROM documents.templates WHERE document_type='statement' AND is_default AND name='Default Owner Statement Template'`))
	assert.Equal(t, 1, count(t, db, `SELECT count(*) FROM documents.templates WHERE document_type='statement'`))
	assert.Equal(t, 1, count(t, db, `SELECT count(*) FROM documents.templates WHERE document_type='tax_statement' AND is_default AND name='Tax Statement - Default'`))
	// Every template can render: each has a published version.
	assert.Equal(t, 0, count(t, db, `SELECT count(*) FROM documents.templates t WHERE NOT EXISTS
	    (SELECT 1 FROM documents.template_versions v WHERE v.template_id=t.id AND v.status='published')`))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM documents.templates WHERE tenant_id IS NULL AND is_system_template"))
	assert.Equal(t, 40, count(t, db, "SELECT count(*) FROM documents.templates WHERE tenant_id='"+systemSentinelID+"'"))
	assert.Equal(t, 39, count(t, db, "SELECT count(*) FROM documents.templates WHERE current_version_id IS NOT NULL"))

	// current_version_id resolves to one of the template's own versions.
	var mismatched int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM documents.templates t
	    JOIN documents.template_versions v ON t.current_version_id=v.id
	    WHERE v.template_id <> t.id`).Scan(&mismatched))
	assert.Equal(t, 0, mismatched, "every current_version_id belongs to its own template")

	// created_by is the sentinel on every seeded row.
	assert.Equal(t, 0, count(t, db, "SELECT count(*) FROM documents.templates WHERE created_by <> '"+systemSentinelID+"'"))

	// Idempotent: reseed inserts nothing.
	_, err = s.seedDocumentTemplates(ctx)
	require.NoError(t, err)
	assert.Equal(t, 42, count(t, db, "SELECT count(*) FROM documents.templates"))
	assert.Equal(t, 64, count(t, db, "SELECT count(*) FROM documents.template_versions"))

	// A template seeded without versions (older environments: the rent notice and
	// renter account statement defaults) gets the file's versions on the next seed;
	// templates that have versions are left alone.
	_, err = db.ExecContext(ctx, `DELETE FROM documents.template_versions v USING documents.templates t
	    WHERE v.template_id=t.id AND t.document_type='rent_notice' AND t.is_system_template`)
	require.NoError(t, err)
	assert.Equal(t, 59, count(t, db, "SELECT count(*) FROM documents.template_versions"))
	_, err = s.seedDocumentTemplates(ctx)
	require.NoError(t, err)
	assert.Equal(t, 64, count(t, db, "SELECT count(*) FROM documents.template_versions"))
	assert.Equal(t, 5, count(t, db, `SELECT count(*) FROM documents.template_versions v JOIN documents.templates t ON t.id=v.template_id
	    WHERE t.document_type='rent_notice' AND v.status='published'`))
}

// TestSeedDocumentTemplates_SeedOncePreservesEdit proves a reseed never rewrites
// an edited base template, and verifies the circular-FK linkage on a fixture.
func TestSeedDocumentTemplates_SeedOncePreservesEdit(t *testing.T) {
	ctx := context.Background()
	db := freshDocumentTemplatesDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "document_templates.json"), []byte(json), 0o644))
	}
	write(`[
      {"tenant_scope":"global","name":"Default Invoice","document_type":"invoice","description":null,
       "html_template":"<h1>v1</h1>","css_content":null,"version_number":1,"is_default":true,"is_active":true,
       "category":"financial","variant":"default","supported_languages":["en","fr"],"current_version_number":1,
       "versions":[{"version_number":1,"html_template":"<h1>v1</h1>","css_content":null,"changelog":"init","status":"published","published":true}]}
    ]`)

	s := NewReferenceSeeder(db, dir)
	_, err := s.seedDocumentTemplates(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM documents.templates"))
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM documents.template_versions"))

	// current_version_id points at the v1 version; published_at set.
	var curHTML string
	var pubSet bool
	require.NoError(t, db.QueryRow(`SELECT v.html_template, v.published_at IS NOT NULL
	    FROM documents.templates t JOIN documents.template_versions v ON t.current_version_id=v.id`).Scan(&curHTML, &pubSet))
	assert.Equal(t, "<h1>v1</h1>", curHTML)
	assert.True(t, pubSet, "published:true → published_at set")

	// supported_languages array round-trips.
	var langs int
	require.NoError(t, db.QueryRow("SELECT cardinality(supported_languages) FROM documents.templates").Scan(&langs))
	assert.Equal(t, 2, langs)

	// Edit the template, then reseed with a changed file — seed-once must not touch it.
	_, err = db.ExecContext(ctx, `UPDATE documents.templates SET html_template='<h1>EDITED</h1>'`)
	require.NoError(t, err)
	write(`[
      {"tenant_scope":"global","name":"Default Invoice","document_type":"invoice","description":null,
       "html_template":"<h1>v2-from-file</h1>","css_content":null,"version_number":2,"is_default":true,"is_active":true,
       "category":"financial","variant":"default","supported_languages":["en"],"current_version_number":1,
       "versions":[{"version_number":1,"html_template":"x","css_content":null,"changelog":"init","status":"published","published":true}]}
    ]`)
	_, err = s.seedDocumentTemplates(ctx)
	require.NoError(t, err)

	var html string
	require.NoError(t, db.QueryRow("SELECT html_template FROM documents.templates").Scan(&html))
	assert.Equal(t, "<h1>EDITED</h1>", html, "seed-once must preserve the edited template")
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM documents.templates"), "no duplicate inserted")
}

// TestSeedDocumentTemplates_ShipsNewerVersion proves a fix appended to the file
// as a new version reaches an existing database, becomes current, and is not
// added twice; the shipped version 1 is never rewritten.
func TestSeedDocumentTemplates_ShipsNewerVersion(t *testing.T) {
	ctx := context.Background()
	db := freshDocumentTemplatesDB(t)
	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "document_templates.json"), []byte(json), 0o644))
	}
	const v1 = `{"version_number":1,"html_template":"<h1>v1</h1>","css_content":null,"changelog":"init","status":"published","published":true}`
	write(`[{"tenant_scope":"system","name":"Default Receipt","document_type":"receipt","description":null,
	   "html_template":"<h1>v1</h1>","css_content":null,"version_number":1,"is_default":true,"is_active":true,
	   "category":"financial","variant":"default","supported_languages":["fr"],"current_version_number":1,"versions":[` + v1 + `]}]`)
	s := NewReferenceSeeder(db, dir)
	_, err := s.seedDocumentTemplates(ctx)
	require.NoError(t, err)

	write(`[{"tenant_scope":"system","name":"Default Receipt","document_type":"receipt","description":null,
	   "html_template":"<h1>v2</h1>","css_content":null,"version_number":2,"is_default":true,"is_active":true,
	   "category":"financial","variant":"default","supported_languages":["fr"],"current_version_number":2,"versions":[` + v1 + `,
	   {"version_number":2,"html_template":"<h1>v2</h1>","css_content":null,"changelog":"agency legal details","status":"published","published":true}]}]`)
	for i := 0; i < 2; i++ {
		_, err = s.seedDocumentTemplates(ctx)
		require.NoError(t, err)
	}

	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM documents.template_versions"), "v2 added once")
	var curHTML, tplHTML string
	var curNumber int
	require.NoError(t, db.QueryRow(`SELECT v.html_template, v.version_number, t.html_template
	    FROM documents.templates t JOIN documents.template_versions v ON t.current_version_id=v.id`).Scan(&curHTML, &curNumber, &tplHTML))
	assert.Equal(t, "<h1>v2</h1>", curHTML)
	assert.Equal(t, 2, curNumber)
	assert.Equal(t, "<h1>v2</h1>", tplHTML)
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM documents.template_versions WHERE version_number=1 AND html_template='<h1>v1</h1>'"),
		"the shipped v1 is never rewritten")
}
