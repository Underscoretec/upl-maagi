package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// template_repository.go — sqlc/pgx implementation of domain.TemplateRepository.
// The templates RLS policy (tenant_isolation) permits rows where tenant_id is
// the caller's tenant, the system tenant, or legacy NULL — so under InTenantTx
// the caller sees its own + system templates, exactly as the GORM path did.

type templateRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewTemplateRepository creates a new template repository over the pgx pool.
func NewTemplateRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.TemplateRepository {
	return &templateRepository{pool: pool, logger: logger}
}

// templateTxTenant returns the tenant to scope a write tx to: the template's own
// tenant, or the system tenant when the template carries no tenant (legacy NULL
// / system template). RunInTenantTx refuses an empty tenant, and the RLS WITH
// CHECK admits the system tenant, so this keeps NULL/system template writes working.
func templateTxTenant(t *domain.Template) string {
	if t.TenantID.IsEmpty() {
		return sharedDomain.SystemTenantID
	}
	return t.TenantID.String()
}

// Create creates a new template.
func (r *templateRepository) Create(ctx context.Context, template *domain.Template) error {
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, templateTxTenant(template), role,
		func(ctx context.Context, tx pgx.Tx) error {
			return documentssqlc.NewQuerier(tx).CreateTemplate(ctx, templateToCreateParams(template))
		})
	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}
	return nil
}

// Update updates an existing template. System templates are updated by ID only
// (no tenant filter), mirroring the GORM path.
func (r *templateRepository) Update(ctx context.Context, template *domain.Template) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, templateTxTenant(template), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			var err error
			if template.IsSystemTemplate {
				rows, err = q.UpdateTemplateByID(ctx, templateToUpdateByIDParams(template))
			} else {
				rows, err = q.UpdateTemplate(ctx, templateToUpdateParams(template))
			}
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("template", template.ID.String())
	}
	return nil
}

// FindByID retrieves a template by ID (own tenant, system tenant, or legacy NULL).
func (r *templateRepository) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Template, error) {
	role := database.UserRoleFromContext(ctx)
	var tmpl *domain.Template
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := documentssqlc.NewQuerier(tx).FindTemplateByID(ctx, documentsdb.FindTemplateByIDParams{
				ID:         idToPgUUID(id),
				TenantID:   idToPgUUID(tenantID),
				TenantID_2: systemTenantPgUUID(),
			})
			if err != nil {
				return err
			}
			tmpl = templateRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("template", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find template: %w", err)
	}
	return tmpl, nil
}

// GetDefault gets the default template for a document type (tenant default first,
// then system default).
func (r *templateRepository) GetDefault(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType) (*domain.Template, error) {
	role := database.UserRoleFromContext(ctx)
	var tmpl *domain.Template
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			row, err := q.GetTenantDefaultTemplate(ctx, documentsdb.GetTenantDefaultTemplateParams{
				TenantID:     idToPgUUID(tenantID),
				DocumentType: string(documentType),
			})
			if err == nil {
				tmpl = templateRowToDomain(row)
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			// Fall back to the system default.
			sysRow, sysErr := q.GetSystemDefaultTemplate(ctx, documentsdb.GetSystemDefaultTemplateParams{
				TenantID:     systemTenantPgUUID(),
				DocumentType: string(documentType),
			})
			if sysErr != nil {
				return sysErr
			}
			tmpl = templateRowToDomain(sysRow)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("default template", string(documentType))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find default template: %w", err)
	}
	return tmpl, nil
}

// GetByVariant gets a template by document type and variant, falling back to the
// system template with that variant.
func (r *templateRepository) GetByVariant(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, variant string) (*domain.Template, error) {
	role := database.UserRoleFromContext(ctx)
	var tmpl *domain.Template
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			row, err := q.GetTenantTemplateByVariant(ctx, documentsdb.GetTenantTemplateByVariantParams{
				TenantID:     idToPgUUID(tenantID),
				DocumentType: string(documentType),
				Variant:      variant,
			})
			if err == nil {
				tmpl = templateRowToDomain(row)
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			sysRow, sysErr := q.GetSystemTemplateByVariant(ctx, documentsdb.GetSystemTemplateByVariantParams{
				TenantID:     systemTenantPgUUID(),
				DocumentType: string(documentType),
				Variant:      variant,
			})
			if sysErr != nil {
				return sysErr
			}
			tmpl = templateRowToDomain(sysRow)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("template", string(documentType)+"/"+variant)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find template by variant: %w", err)
	}
	return tmpl, nil
}

// templateSortColumns whitelists List's sort columns (see documentSortColumns).
var templateSortColumns = map[string]string{
	"name":          "name",
	"is_default":    "is_default",
	"created_at":    "created_at",
	"updated_at":    "updated_at",
	"document_type": "document_type",
}

// List retrieves templates (own tenant + system) with filtering and pagination.
func (r *templateRepository) List(ctx context.Context, filter domain.TemplateFilter) ([]*domain.Template, int64, error) {
	args := []any{idToPgUUID(filter.TenantID), systemTenantPgUUID()}
	where := "WHERE (tenant_id = $1 OR tenant_id = $2 OR tenant_id IS NULL)"
	add := func(clause string, val any) {
		args = append(args, val)
		where += fmt.Sprintf(" AND "+clause, len(args))
	}
	if filter.DocumentType != nil {
		add("document_type = $%d", string(*filter.DocumentType))
	}
	if filter.IsActive != nil {
		add("is_active = $%d", *filter.IsActive)
	}
	if filter.IsDefault != nil {
		add("is_default = $%d", *filter.IsDefault)
	}
	if filter.SearchQuery != nil && *filter.SearchQuery != "" {
		args = append(args, *filter.SearchQuery)
		where += " AND " + searchsql.AnyContains([]string{"name", "description"}, fmt.Sprintf("$%d", len(args)))
	}

	orderBy := "is_default DESC, name ASC"
	if col, ok := templateSortColumns[strings.ToLower(strings.TrimSpace(filter.SortBy))]; ok {
		dir := "ASC"
		if strings.EqualFold(strings.TrimSpace(filter.SortOrder), "DESC") {
			dir = "DESC"
		}
		orderBy = col + " " + dir
	}

	listSQL := "SELECT * FROM documents.templates " + where + " ORDER BY " + orderBy
	whereArgCount := len(args)
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		listSQL += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		listSQL += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	countSQL := "SELECT COUNT(*) FROM documents.templates " + where

	role := database.UserRoleFromContext(ctx)
	var templates []*domain.Template
	var total int64
	err := database.InTenantTx(ctx, r.pool, filter.TenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, countSQL, args[:whereArgCount]...).Scan(&total); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, listSQL, args...)
			if err != nil {
				return err
			}
			models, err := pgx.CollectRows(rows, pgx.RowToStructByPos[documentsdb.DocumentsTemplate])
			if err != nil {
				return err
			}
			templates = make([]*domain.Template, len(models))
			for i := range models {
				templates[i] = templateRowToDomain(models[i])
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list templates: %w", err)
	}
	return templates, total, nil
}

// SetAsDefault atomically sets a tenant template as the default for its document type.
func (r *templateRepository) SetAsDefault(ctx context.Context, templateID sharedDomain.ID, tenantID sharedDomain.ID, updatedBy sharedDomain.ID) error {
	if templateID.IsEmpty() || tenantID.IsEmpty() || updatedBy.IsEmpty() {
		return fmt.Errorf("template_id, tenant_id, and updated_by are required")
	}
	role := database.UserRoleFromContext(ctx)
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			q := documentssqlc.NewQuerier(tx)
			tmpl, err := q.GetTemplateByIDAndTenant(ctx, documentsdb.GetTemplateByIDAndTenantParams{
				ID:       idToPgUUID(templateID),
				TenantID: idToPgUUID(tenantID),
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return sharedDomain.NewNotFoundError("template", templateID.String())
			}
			if err != nil {
				return fmt.Errorf("failed to load template: %w", err)
			}
			if err := q.UnsetOtherTemplateDefaults(ctx, documentsdb.UnsetOtherTemplateDefaultsParams{
				TenantID:     idToPgUUID(tenantID),
				DocumentType: tmpl.DocumentType,
				UpdatedBy:    idToPgUUID(updatedBy),
				ID:           idToPgUUID(templateID),
			}); err != nil {
				return fmt.Errorf("failed to unset other defaults: %w", err)
			}
			if err := q.SetTemplateAsDefault(ctx, documentsdb.SetTemplateAsDefaultParams{
				ID:        idToPgUUID(templateID),
				TenantID:  idToPgUUID(tenantID),
				UpdatedBy: idToPgUUID(updatedBy),
			}); err != nil {
				return fmt.Errorf("failed to set template as default: %w", err)
			}
			return nil
		})
}

// Delete deletes a (non-system) template.
func (r *templateRepository) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error {
	role := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := documentssqlc.NewQuerier(tx).DeleteTemplate(ctx, documentsdb.DeleteTemplateParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("template", id.String())
	}
	return nil
}

// --- mapping ----------------------------------------------------------------

// systemTenantPgUUID returns the system tenant UUID as a pgtype.UUID for the
// "system template" predicates/params.
func systemTenantPgUUID() pgtype.UUID {
	id, err := sharedDomain.ParseID(sharedDomain.SystemTenantID)
	if err != nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(id)
}

func templateToCreateParams(t *domain.Template) documentsdb.CreateTemplateParams {
	return documentsdb.CreateTemplateParams{
		ID:                 idToPgUUID(t.ID),
		TenantID:           idOrNilToPgUUID(t.TenantID),
		DocumentType:       string(t.DocumentType),
		Name:               t.Name,
		Description:        pgText(t.Description),
		Category:           templateCategoryParam(t.Category),
		Variant:            templateVariantValue(t.Variant),
		IsDefault:          pgBool(t.IsDefault),
		IsActive:           pgBool(t.IsActive),
		HtmlTemplate:       t.HTMLTemplate,
		CssContent:         pgText(t.CSSContent),
		IsSystemTemplate:   pgBool(t.IsSystemTemplate),
		VersionNumber:      pgInt4(t.VersionNumber),
		SupportedLanguages: templateSupportedLanguages(t.SupportedLanguages),
		CreatedAt:          pgTimestamp(t.CreatedAt),
		UpdatedAt:          pgTimestamp(t.UpdatedAt),
		CreatedBy:          idToPgUUID(t.CreatedBy),
		UpdatedBy:          idOrNilToPgUUID(t.UpdatedBy),
		CurrentVersionID:   idPtrToPgUUID(t.CurrentVersionID),
		BasedOnTemplateID:  idPtrToPgUUID(t.BasedOnTemplateID),
	}
}

func templateToUpdateParams(t *domain.Template) documentsdb.UpdateTemplateParams {
	return documentsdb.UpdateTemplateParams{
		ID:                 idToPgUUID(t.ID),
		TenantID:           idToPgUUID(t.TenantID),
		DocumentType:       string(t.DocumentType),
		Name:               t.Name,
		Description:        pgText(t.Description),
		Category:           templateCategoryParam(t.Category),
		Variant:            templateVariantValue(t.Variant),
		IsDefault:          pgBool(t.IsDefault),
		IsActive:           pgBool(t.IsActive),
		HtmlTemplate:       t.HTMLTemplate,
		CssContent:         pgText(t.CSSContent),
		IsSystemTemplate:   pgBool(t.IsSystemTemplate),
		VersionNumber:      pgInt4(t.VersionNumber),
		SupportedLanguages: templateSupportedLanguages(t.SupportedLanguages),
		UpdatedAt:          pgTimestamp(t.UpdatedAt),
		UpdatedBy:          idOrNilToPgUUID(t.UpdatedBy),
		CurrentVersionID:   idPtrToPgUUID(t.CurrentVersionID),
		BasedOnTemplateID:  idPtrToPgUUID(t.BasedOnTemplateID),
	}
}

func templateToUpdateByIDParams(t *domain.Template) documentsdb.UpdateTemplateByIDParams {
	return documentsdb.UpdateTemplateByIDParams{
		ID:                 idToPgUUID(t.ID),
		DocumentType:       string(t.DocumentType),
		Name:               t.Name,
		Description:        pgText(t.Description),
		Category:           templateCategoryParam(t.Category),
		Variant:            templateVariantValue(t.Variant),
		IsDefault:          pgBool(t.IsDefault),
		IsActive:           pgBool(t.IsActive),
		HtmlTemplate:       t.HTMLTemplate,
		CssContent:         pgText(t.CSSContent),
		IsSystemTemplate:   pgBool(t.IsSystemTemplate),
		VersionNumber:      pgInt4(t.VersionNumber),
		SupportedLanguages: templateSupportedLanguages(t.SupportedLanguages),
		UpdatedAt:          pgTimestamp(t.UpdatedAt),
		UpdatedBy:          idOrNilToPgUUID(t.UpdatedBy),
		CurrentVersionID:   idPtrToPgUUID(t.CurrentVersionID),
		BasedOnTemplateID:  idPtrToPgUUID(t.BasedOnTemplateID),
	}
}

// templateCategoryParam mirrors the GORM toModel: an empty Category ⇒ SQL NULL.
func templateCategoryParam(category string) pgtype.Text {
	if category == "" {
		return pgtype.Text{}
	}
	return pgText(category)
}

// templateVariantValue defaults an empty variant to "default" (GORM toModel).
func templateVariantValue(variant string) string {
	if variant == "" {
		return "default"
	}
	return variant
}

// templateSupportedLanguages defaults an empty slice to ["en"] (GORM toModel).
func templateSupportedLanguages(langs []string) []string {
	if len(langs) == 0 {
		return []string{"en"}
	}
	return langs
}

func templateRowToDomain(row documentsdb.DocumentsTemplate) *domain.Template {
	t := &domain.Template{
		ID:                 pgUUIDToID(row.ID),
		TenantID:           pgUUIDToID(row.TenantID),
		DocumentType:       domain.DocumentType(row.DocumentType),
		Name:               row.Name,
		Description:        textVal(row.Description),
		Category:           textVal(row.Category),
		Variant:            templateVariantValue(row.Variant),
		IsDefault:          boolVal(row.IsDefault),
		IsActive:           boolVal(row.IsActive),
		HTMLTemplate:       row.HtmlTemplate,
		CSSContent:         textVal(row.CssContent),
		IsSystemTemplate:   boolVal(row.IsSystemTemplate),
		VersionNumber:      int4ToInt(row.VersionNumber),
		CurrentVersionID:   pgUUIDToIDPtr(row.CurrentVersionID),
		BasedOnTemplateID:  pgUUIDToIDPtr(row.BasedOnTemplateID),
		SupportedLanguages: templateSupportedLanguages(row.SupportedLanguages),
		CreatedAt:          tsToTime(row.CreatedAt),
		UpdatedAt:          tsToTime(row.UpdatedAt),
		CreatedBy:          pgUUIDToID(row.CreatedBy),
		UpdatedBy:          pgUUIDToID(row.UpdatedBy),
	}
	return t
}
