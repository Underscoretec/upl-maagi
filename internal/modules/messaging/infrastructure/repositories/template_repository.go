package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/messaging/domain"
	messagingsqlc "maagi/internal/modules/messaging/infrastructure/sqlc"
	messagingdb "maagi/internal/modules/messaging/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// TemplateRepository implements domain.TemplateRepository via sqlc on the pgx pilot pool.
type TemplateRepository struct {
	pool *pgxpool.Pool
}

// NewTemplateRepository creates a new sqlc/pgx-backed TemplateRepository.
func NewTemplateRepository(pool *pgxpool.Pool) domain.TemplateRepository {
	return &TemplateRepository{pool: pool}
}

func tplToDomain(r messagingdb.MessagingMessageTemplate) (*domain.Template, error) {
	t := &domain.Template{
		Name:        r.Name,
		Slug:        r.Slug,
		Category:    domain.TemplateCategory(r.Category),
		Description: pgconv.PgTextVal(r.Description),
		Subject:     pgconv.PgTextVal(r.Subject),
		Content:     r.Content,
		ContentType: domain.TemplateContentType(r.ContentType),
		IsActive:    r.IsActive,
		IsSystem:    r.IsSystem,
		UsageCount:  int(r.UsageCount),
		Version:     int(r.Version),
	}
	t.ID = pgconv.PgUUIDToID(r.ID)
	t.TenantID = pgconv.PgUUIDToID(r.TenantID)
	t.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	t.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	t.DeletedAt = pgconv.TimePtrFromTz(r.DeletedAt)
	t.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	t.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	if err := jsonbUnmarshal(r.Variables, &t.Variables); err != nil {
		return nil, fmt.Errorf("unmarshal variables: %w", err)
	}
	if err := jsonbUnmarshal(r.Tags, &t.Tags); err != nil {
		return nil, fmt.Errorf("unmarshal tags: %w", err)
	}
	if err := jsonbUnmarshal(r.Metadata, &t.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal template metadata: %w", err)
	}
	return t, nil
}

// Create inserts a new template.
func (r *TemplateRepository) Create(ctx context.Context, tpl *domain.Template) error {
	now := time.Now().UTC()
	if tpl.CreatedAt.IsZero() {
		tpl.CreatedAt = now
	}
	tpl.UpdatedAt = now
	if tpl.Version == 0 {
		tpl.Version = 1
	}
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			vars, tags, meta, err := templateJSONB(tpl)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).CreateTemplate(ctx, messagingdb.CreateTemplateParams{
				ID:          pgconv.IDToPgUUID(tpl.ID),
				TenantID:    pgconv.IDToPgUUID(tpl.TenantID),
				Name:        tpl.Name,
				Slug:        tpl.Slug,
				Category:    string(tpl.Category),
				Description: pgconv.PgText(tpl.Description),
				Subject:     pgconv.PgText(tpl.Subject),
				Content:     tpl.Content,
				ContentType: string(tpl.ContentType),
				Variables:   vars,
				IsActive:    tpl.IsActive,
				IsSystem:    tpl.IsSystem,
				UsageCount:  int32(tpl.UsageCount),
				Tags:        tags,
				Metadata:    meta,
				CreatedAt:   pgconv.PgTimestamptz(tpl.CreatedAt),
				UpdatedAt:   pgconv.PgTimestamptz(tpl.UpdatedAt),
				DeletedAt:   pgconv.PgTimestamptzPtr(tpl.DeletedAt),
				CreatedBy:   pgconv.IDToPgUUID(tpl.CreatedBy),
				UpdatedBy:   pgconv.IDOrNull(tpl.UpdatedBy),
				Version:     int32(tpl.Version),
			}); err != nil {
				return fmt.Errorf("failed to create template: %w", err)
			}
			return nil
		})
}

// GetByID retrieves a template by ID with tenant isolation.
func (r *TemplateRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Template, error) {
	return r.getOne(ctx, tenantID, func(q *messagingdb.Queries) (messagingdb.MessagingMessageTemplate, error) {
		return q.GetTemplateByID(ctx, messagingdb.GetTemplateByIDParams{
			ID: pgconv.IDToPgUUID(id), TenantID: pgconv.IDToPgUUID(tenantID),
		})
	})
}

// GetBySlug retrieves a template by slug with tenant isolation.
func (r *TemplateRepository) GetBySlug(ctx context.Context, slug string, tenantID sharedDomain.ID) (*domain.Template, error) {
	return r.getOne(ctx, tenantID, func(q *messagingdb.Queries) (messagingdb.MessagingMessageTemplate, error) {
		return q.GetTemplateBySlug(ctx, messagingdb.GetTemplateBySlugParams{
			Slug: slug, TenantID: pgconv.IDToPgUUID(tenantID),
		})
	})
}

func (r *TemplateRepository) getOne(ctx context.Context, tenantID sharedDomain.ID, get func(*messagingdb.Queries) (messagingdb.MessagingMessageTemplate, error)) (*domain.Template, error) {
	var out *domain.Template
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(messagingsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("template_not_found", "Template not found")
				}
				return fmt.Errorf("failed to get template: %w", err)
			}
			t, err := tplToDomain(row)
			if err != nil {
				return err
			}
			out = t
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List retrieves templates with filters and tenant isolation.
func (r *TemplateRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters domain.TemplateFilters) ([]domain.Template, int64, error) {
	tags := filters.Tags
	if tags == nil {
		tags = []string{}
	}
	category := nargTemplateCategory(filters.Category)
	isActive := pgconv.PgBoolPtr(filters.IsActive)
	search := nargSearch(filters.Search)

	var templates []domain.Template
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountTemplates(ctx, messagingdb.CountTemplatesParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				Category: category,
				IsActive: isActive,
				Search:   search,
				Tags:     tags,
			})
			if err != nil {
				return fmt.Errorf("failed to count templates: %w", err)
			}
			offset := (filters.Page - 1) * filters.Limit
			if offset < 0 {
				offset = 0
			}
			rows, err := q.ListTemplates(ctx, messagingdb.ListTemplatesParams{
				TenantID: pgconv.IDToPgUUID(tenantID),
				Category: category,
				IsActive: isActive,
				Search:   search,
				Tags:     tags,
				Lim:      int32(filters.Limit),
				Off:      int32(offset),
			})
			if err != nil {
				return fmt.Errorf("failed to list templates: %w", err)
			}
			templates, err = tplsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return templates, total, nil
}

// Update saves a template's mutable fields.
func (r *TemplateRepository) Update(ctx context.Context, tpl *domain.Template) error {
	tpl.UpdatedAt = time.Now().UTC()
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			vars, tags, meta, err := templateJSONB(tpl)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).UpdateTemplate(ctx, messagingdb.UpdateTemplateParams{
				ID:          pgconv.IDToPgUUID(tpl.ID),
				Name:        tpl.Name,
				Slug:        tpl.Slug,
				Category:    string(tpl.Category),
				Description: pgconv.PgText(tpl.Description),
				Subject:     pgconv.PgText(tpl.Subject),
				Content:     tpl.Content,
				ContentType: string(tpl.ContentType),
				Variables:   vars,
				IsActive:    tpl.IsActive,
				IsSystem:    tpl.IsSystem,
				UsageCount:  int32(tpl.UsageCount),
				Tags:        tags,
				Metadata:    meta,
				UpdatedAt:   pgconv.PgTimestamptz(tpl.UpdatedAt),
				UpdatedBy:   pgconv.IDOrNull(tpl.UpdatedBy),
				Version:     int32(tpl.Version),
			}); err != nil {
				return fmt.Errorf("failed to update template: %w", err)
			}
			return nil
		})
}

// Delete soft-deletes a non-system template with tenant isolation.
func (r *TemplateRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).SoftDeleteTemplate(ctx, messagingdb.SoftDeleteTemplateParams{
				Ts: pgconv.PgTimestamptz(time.Now().UTC()), ID: pgconv.IDToPgUUID(id), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete template: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("template_not_found", "Template not found, already deleted, or is a system template")
			}
			return nil
		})
}

// IncrementUsage increments a template's usage count.
func (r *TemplateRepository) IncrementUsage(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := messagingsqlc.NewQuerier(tx).IncrementTemplateUsage(ctx, pgconv.IDToPgUUID(id)); err != nil {
				return fmt.Errorf("failed to increment usage: %w", err)
			}
			return nil
		})
}

// GetByCategory retrieves active templates by category with tenant isolation.
func (r *TemplateRepository) GetByCategory(ctx context.Context, tenantID sharedDomain.ID, category domain.TemplateCategory) ([]domain.Template, error) {
	return r.getMany(ctx, tenantID, func(q *messagingdb.Queries) ([]messagingdb.MessagingMessageTemplate, error) {
		return q.GetTemplatesByCategory(ctx, messagingdb.GetTemplatesByCategoryParams{
			TenantID: pgconv.IDToPgUUID(tenantID), Category: string(category),
		})
	})
}

// GetActive retrieves all active templates with tenant isolation.
func (r *TemplateRepository) GetActive(ctx context.Context, tenantID sharedDomain.ID) ([]domain.Template, error) {
	return r.getMany(ctx, tenantID, func(q *messagingdb.Queries) ([]messagingdb.MessagingMessageTemplate, error) {
		return q.GetActiveTemplates(ctx, pgconv.IDToPgUUID(tenantID))
	})
}

func (r *TemplateRepository) getMany(ctx context.Context, tenantID sharedDomain.ID, list func(*messagingdb.Queries) ([]messagingdb.MessagingMessageTemplate, error)) ([]domain.Template, error) {
	var templates []domain.Template
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(messagingsqlc.NewQuerier(tx))
			if err != nil {
				return fmt.Errorf("failed to get templates: %w", err)
			}
			templates, err = tplsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, err
	}
	return templates, nil
}

// SlugExists reports whether a slug already exists for the tenant (optionally excluding an ID).
func (r *TemplateRepository) SlugExists(ctx context.Context, slug string, tenantID sharedDomain.ID, excludeID *sharedDomain.ID) (bool, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			count, err = messagingsqlc.NewQuerier(tx).CountTemplateSlug(ctx, messagingdb.CountTemplateSlugParams{
				Slug:      slug,
				TenantID:  pgconv.IDToPgUUID(tenantID),
				ExcludeID: pgconv.IDPtrToPgUUID(excludeID),
			})
			return err
		})
	if err != nil {
		return false, fmt.Errorf("failed to check slug existence: %w", err)
	}
	return count > 0, nil
}

// --- mappers / helpers ------------------------------------------------------------

func tplsToDomain(rows []messagingdb.MessagingMessageTemplate) ([]domain.Template, error) {
	out := make([]domain.Template, 0, len(rows))
	for _, row := range rows {
		t, err := tplToDomain(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

// templateJSONB marshals the three jsonb-backed template fields (nil/empty ⇒ nil ⇒ COALESCE default).
func templateJSONB(t *domain.Template) (vars, tags, meta []byte, err error) {
	if vars, err = jsonbMarshal(len(t.Variables) == 0, t.Variables); err != nil {
		return
	}
	if tags, err = jsonbMarshal(len(t.Tags) == 0, t.Tags); err != nil {
		return
	}
	meta, err = jsonbMarshal(len(t.Metadata) == 0, t.Metadata)
	return
}

func nargTemplateCategory(c *domain.TemplateCategory) pgtype.Text {
	if c == nil {
		return pgtype.Text{}
	}
	return pgconv.PgText(string(*c))
}

func nargSearch(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgconv.PgText(*s)
}
