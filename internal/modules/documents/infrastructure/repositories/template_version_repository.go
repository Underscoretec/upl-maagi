package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// template_version_repository.go — sqlc/pgx implementation of
// domain.TemplateVersionRepository. This table has no tenant_id column and no
// RLS policy (scoped via its template_id FK), and the interface carries no
// tenantID, so operations run through inAmbientOrSystemTx (ambient tx when
// inside a service unit-of-work, otherwise RunInSystemTx for SET LOCAL ROLE).
// header_template/footer_template/published_by are not DB columns — the GORM
// path left them in-memory only, and templateVersionRowToDomain reproduces that.

type templateVersionRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewTemplateVersionRepository creates a new template version repository.
func NewTemplateVersionRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.TemplateVersionRepository {
	return &templateVersionRepository{pool: pool, logger: logger}
}

// Create creates a new template version.
func (r *templateVersionRepository) Create(ctx context.Context, version *domain.TemplateVersion) error {
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return documentssqlc.NewQuerier(tx).CreateTemplateVersion(ctx, documentsdb.CreateTemplateVersionParams{
			ID:            idToPgUUID(version.ID),
			TemplateID:    idToPgUUID(version.TemplateID),
			VersionNumber: int32(version.VersionNumber),
			HtmlTemplate:  version.HTMLTemplate,
			CssContent:    pgText(version.CSSContent),
			Changelog:     pgText(version.ChangeLog),
			Status:        pgText(string(version.Status)),
			PublishedAt:   pgTimestampFromPtr(version.PublishedAt),
			CreatedAt:     pgTimestamp(version.CreatedAt),
			CreatedBy:     idToPgUUID(version.CreatedBy),
			Engine:        string(version.EngineOrDefault()),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to create template version: %w", err)
	}
	return nil
}

// Update updates an existing template version.
func (r *templateVersionRepository) Update(ctx context.Context, version *domain.TemplateVersion) error {
	var rows int64
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).UpdateTemplateVersion(ctx, documentsdb.UpdateTemplateVersionParams{
			ID:            idToPgUUID(version.ID),
			VersionNumber: int32(version.VersionNumber),
			HtmlTemplate:  version.HTMLTemplate,
			CssContent:    pgText(version.CSSContent),
			Changelog:     pgText(version.ChangeLog),
			Status:        pgText(string(version.Status)),
			PublishedAt:   pgTimestampFromPtr(version.PublishedAt),
			CreatedBy:     idToPgUUID(version.CreatedBy),
			Engine:        string(version.EngineOrDefault()),
		})
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update template version: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("template version", version.ID.String())
	}
	return nil
}

// FindByID retrieves a version by ID.
func (r *templateVersionRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TemplateVersion, error) {
	var v *domain.TemplateVersion
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).FindTemplateVersionByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		v = templateVersionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("template version", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find template version: %w", err)
	}
	return v, nil
}

// FindByTemplateID retrieves all versions for a template (version_number DESC).
func (r *templateVersionRepository) FindByTemplateID(ctx context.Context, templateID sharedDomain.ID) ([]*domain.TemplateVersion, error) {
	var versions []*domain.TemplateVersion
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).FindTemplateVersionsByTemplateID(ctx, idToPgUUID(templateID))
		if err != nil {
			return err
		}
		versions = make([]*domain.TemplateVersion, len(rows))
		for i := range rows {
			versions[i] = templateVersionRowToDomain(rows[i])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find template versions: %w", err)
	}
	return versions, nil
}

// FindByTemplateAndVersion retrieves a specific version.
func (r *templateVersionRepository) FindByTemplateAndVersion(ctx context.Context, templateID sharedDomain.ID, versionNumber int) (*domain.TemplateVersion, error) {
	var v *domain.TemplateVersion
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).FindTemplateVersionByTemplateAndVersion(ctx, documentsdb.FindTemplateVersionByTemplateAndVersionParams{
			TemplateID:    idToPgUUID(templateID),
			VersionNumber: int32(versionNumber),
		})
		if err != nil {
			return err
		}
		v = templateVersionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("template version", fmt.Sprintf("%s v%d", templateID.String(), versionNumber))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find template version: %w", err)
	}
	return v, nil
}

// GetLatestPublished gets the latest published version.
func (r *templateVersionRepository) GetLatestPublished(ctx context.Context, templateID sharedDomain.ID) (*domain.TemplateVersion, error) {
	var v *domain.TemplateVersion
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).GetLatestPublishedTemplateVersion(ctx, idToPgUUID(templateID))
		if err != nil {
			return err
		}
		v = templateVersionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("published template version", templateID.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find latest published version: %w", err)
	}
	return v, nil
}

// Delete deletes a draft template version.
func (r *templateVersionRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	var rows int64
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).DeleteTemplateVersion(ctx, idToPgUUID(id))
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to delete template version: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("cannot delete published version or version not found")
	}
	return nil
}

func templateVersionRowToDomain(row documentsdb.DocumentsTemplateVersion) *domain.TemplateVersion {
	return &domain.TemplateVersion{
		ID:            pgUUIDToID(row.ID),
		TemplateID:    pgUUIDToID(row.TemplateID),
		VersionNumber: int(row.VersionNumber),
		HTMLTemplate:  row.HtmlTemplate,
		CSSContent:    textVal(row.CssContent),
		Engine:        domain.TemplateEngine(row.Engine),
		// header_template/footer_template are not DB columns — in-memory only.
		HeaderTemplate: "",
		FooterTemplate: "",
		ChangeLog:      textVal(row.Changelog),
		Status:         domain.VersionStatus(textVal(row.Status)),
		PublishedAt:    tsToTimePtr(row.PublishedAt),
		// published_by is not a DB column — zero ID (matching the GORM path).
		PublishedBy: sharedDomain.ID{},
		CreatedAt:   tsToTime(row.CreatedAt),
		CreatedBy:   pgUUIDToID(row.CreatedBy),
	}
}
