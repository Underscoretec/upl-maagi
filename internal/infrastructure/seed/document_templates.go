package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/lib/pq"
)

// documentTemplatesFile holds the base (is_system_template=true) document
// templates and their versions (documents.templates + documents.template_versions).
// Two scopes: 'global' (tenant_id NULL) and 'system' (the system org). Templates
// are editable (tenants clone/customize the base set), so the seeder is
// seed-once by (tenant_id, name) — a deploy never rewrites an existing version.
// A platform fix ships as a NEW version appended to the file: versions numbered
// above the template's highest are added and the file's current version becomes
// current (shipNewerTemplateVersions). Tenants' copies are separate templates.
//
// created_by/updated_by have no FK; they are set to the system sentinel id (the
// same convention as the live base templates). Ordered after the system-tenant
// seed so the system org exists for the system-scoped rows.
const documentTemplatesFile = "document_templates.json"

// systemSentinelID is the MAAGI System Administration tenant id, reused as the
// authoring user id for seeded base templates (no FK — a stable sentinel).
const systemSentinelID = "00000000-0000-0000-0000-000000000001"

type documentTemplateRow struct {
	TenantScope          string                       `json:"tenant_scope"` // "global" | "system"
	Name                 string                       `json:"name"`
	DocumentType         string                       `json:"document_type"`
	Description          *string                      `json:"description"`
	HTMLTemplate         string                       `json:"html_template"`
	CSSContent           *string                      `json:"css_content"`
	VersionNumber        int                          `json:"version_number"`
	IsDefault            bool                         `json:"is_default"`
	IsActive             bool                         `json:"is_active"`
	Category             *string                      `json:"category"`
	Variant              string                       `json:"variant"`
	SupportedLanguages   []string                     `json:"supported_languages"`
	CurrentVersionNumber *int                         `json:"current_version_number"`
	Versions             []documentTemplateVersionRow `json:"versions"`
}

type documentTemplateVersionRow struct {
	VersionNumber int     `json:"version_number"`
	HTMLTemplate  string  `json:"html_template"`
	CSSContent    *string `json:"css_content"`
	Changelog     *string `json:"changelog"`
	Status        *string `json:"status"`
	Published     bool    `json:"published"`
}

// seedDocumentTemplates seed-once-inserts the base templates + versions.
// Returns the number of templates in the file; absent file → (0, nil).
func (s *ReferenceSeeder) seedDocumentTemplates(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, documentTemplatesFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping document templates", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var templates []documentTemplateRow
	if err := json.Unmarshal(data, &templates); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(templates) == 0 {
		return 0, fmt.Errorf("%s contains no templates", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	inserted := 0
	for _, t := range templates {
		if t.Name == "" {
			return 0, fmt.Errorf("document template missing name: %+v", t.DocumentType)
		}
		var tenantID any // NULL for global, the sentinel for system
		switch t.TenantScope {
		case "global":
			tenantID = nil
		case "system":
			tenantID = systemSentinelID
		default:
			return 0, fmt.Errorf("template %q has invalid tenant_scope %q", t.Name, t.TenantScope)
		}

		// Seed-once by (tenant_id, name) among the base templates.
		var existingID string
		err := tx.QueryRowContext(ctx,
			`SELECT id::text FROM documents.templates
			   WHERE tenant_id IS NOT DISTINCT FROM $1 AND name=$2 AND is_system_template=true
			   ORDER BY created_at LIMIT 1`,
			tenantID, t.Name).Scan(&existingID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("template existence check %q: %w", t.Name, err)
		}
		if existingID != "" {
			// Already seeded. Heal one gap only: a template seeded without any
			// version cannot render ("no published version"); give it the file's
			// versions. A template that has versions is never touched.
			if err := s.seedMissingTemplateVersions(ctx, tx, existingID, t); err != nil {
				return 0, err
			}
			if err := s.shipNewerTemplateVersions(ctx, tx, existingID, t); err != nil {
				return 0, err
			}
			continue
		}

		// 1. Insert the template with current_version_id NULL (circular FK deferred).
		var templateID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO documents.templates
			   (tenant_id, name, document_type, description, html_template, css_content, version_number,
			    is_default, is_active, category, is_system_template, supported_languages, variant, created_by)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,true,$11,$12,$13) RETURNING id`,
			tenantID, t.Name, t.DocumentType, t.Description, t.HTMLTemplate, t.CSSContent, t.VersionNumber,
			t.IsDefault, t.IsActive, t.Category, pq.Array(t.SupportedLanguages), t.Variant, systemSentinelID).Scan(&templateID); err != nil {
			return 0, fmt.Errorf("insert template %q: %w", t.Name, err)
		}

		// 2. Insert its versions, tracking version_number → id.
		versionIDByNumber, err := insertTemplateVersions(ctx, tx, templateID, t)
		if err != nil {
			return 0, err
		}

		// 3. Link current_version_id if the file names a current version.
		if t.CurrentVersionNumber != nil {
			cvID, ok := versionIDByNumber[*t.CurrentVersionNumber]
			if !ok {
				return 0, fmt.Errorf("template %q current_version_number %d has no matching version", t.Name, *t.CurrentVersionNumber)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE documents.templates SET current_version_id=$1 WHERE id=$2`, cvID, templateID); err != nil {
				return 0, fmt.Errorf("link current version for %q: %w", t.Name, err)
			}
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	log.Printf("🌱 reference seed: document_templates — %d inserted, %d already present (seed-once)", inserted, len(templates)-inserted)
	return len(templates), nil
}

// insertTemplateVersions inserts a template's versions from the seed file and
// returns their ids by version number.
func insertTemplateVersions(ctx context.Context, tx *sql.Tx, templateID string, t documentTemplateRow) (map[int]string, error) {
	versionIDByNumber := make(map[int]string, len(t.Versions))
	for _, v := range t.Versions {
		var versionID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO documents.template_versions
			   (template_id, version_number, html_template, css_content, changelog, status, published_at, created_by)
			 VALUES ($1,$2,$3,$4,$5,$6, CASE WHEN $7::bool THEN now() ELSE NULL END, $8) RETURNING id`,
			templateID, v.VersionNumber, v.HTMLTemplate, v.CSSContent, v.Changelog, v.Status, v.Published, systemSentinelID).Scan(&versionID); err != nil {
			return nil, fmt.Errorf("insert template version %q v%d: %w", t.Name, v.VersionNumber, err)
		}
		versionIDByNumber[v.VersionNumber] = versionID
	}
	return versionIDByNumber, nil
}

// seedMissingTemplateVersions gives an already-seeded template the file's
// versions when it has none at all (it was seeded without them and cannot
// render). Links current_version_id when the template has none and the file
// names one, else leaves the generator's "latest published" fallback.
func (s *ReferenceSeeder) seedMissingTemplateVersions(ctx context.Context, tx *sql.Tx, templateID string, t documentTemplateRow) error {
	if len(t.Versions) == 0 {
		return nil
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM documents.template_versions WHERE template_id=$1`, templateID).Scan(&count); err != nil {
		return fmt.Errorf("count versions of %q: %w", t.Name, err)
	}
	if count > 0 {
		return nil
	}
	ids, err := insertTemplateVersions(ctx, tx, templateID, t)
	if err != nil {
		return err
	}
	if t.CurrentVersionNumber != nil {
		if cvID, ok := ids[*t.CurrentVersionNumber]; ok {
			if _, err := tx.ExecContext(ctx,
				`UPDATE documents.templates SET current_version_id=$1 WHERE id=$2 AND current_version_id IS NULL`, cvID, templateID); err != nil {
				return fmt.Errorf("link current version for %q: %w", t.Name, err)
			}
		}
	}
	log.Printf("🩹 reference seed: template %q had no version; seeded %d", t.Name, len(ids))
	return nil
}

// shipNewerTemplateVersions adds the file's versions numbered above the
// template's highest version and makes the file's current version (else the
// newest published one added) current, updating the template's own HTML/CSS
// copy. This is how a fix to a base template reaches existing databases:
// append a version to the file, never edit a shipped one.
func (s *ReferenceSeeder) shipNewerTemplateVersions(ctx context.Context, tx *sql.Tx, templateID string, t documentTemplateRow) error {
	var highest int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(max(version_number), 0) FROM documents.template_versions WHERE template_id=$1`, templateID).Scan(&highest); err != nil {
		return fmt.Errorf("highest version of %q: %w", t.Name, err)
	}
	newer := t
	newer.Versions = nil
	for _, v := range t.Versions {
		if v.VersionNumber > highest {
			newer.Versions = append(newer.Versions, v)
		}
	}
	if len(newer.Versions) == 0 {
		return nil
	}
	ids, err := insertTemplateVersions(ctx, tx, templateID, newer)
	if err != nil {
		return err
	}

	var current *documentTemplateVersionRow
	for i, v := range newer.Versions {
		switch {
		case t.CurrentVersionNumber != nil:
			if v.VersionNumber == *t.CurrentVersionNumber {
				current = &newer.Versions[i]
			}
		case v.Published && (current == nil || v.VersionNumber > current.VersionNumber):
			current = &newer.Versions[i]
		}
	}
	if current != nil {
		if _, err := tx.ExecContext(ctx,
			`UPDATE documents.templates
			    SET current_version_id=$1, html_template=$2, css_content=$3, version_number=$4, updated_at=now()
			  WHERE id=$5`,
			ids[current.VersionNumber], current.HTMLTemplate, current.CSSContent, current.VersionNumber, templateID); err != nil {
			return fmt.Errorf("make v%d current for %q: %w", current.VersionNumber, t.Name, err)
		}
	}
	log.Printf("🆕 reference seed: template %q gained %d version(s) above v%d", t.Name, len(ids), highest)
	return nil
}
