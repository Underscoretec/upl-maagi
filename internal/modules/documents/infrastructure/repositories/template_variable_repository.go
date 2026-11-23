package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/documents/domain"
	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// template_variable_repository.go — sqlc/pgx implementation of
// domain.TemplateVariableRepository.
//
// NOTE (non-mechanical): the retired GORM model referenced columns that do NOT
// exist on documents.template_variables (name/display_name/
// min_length/max_length/validation_pattern/parent_id/…). The real columns are
// variable_name, variable_type, description, is_required, default_value and a
// validation_rules jsonb. The GORM impl was therefore already broken against the
// live schema AND is never wired into bootstrap (dead code). This sqlc impl maps
// the domain's core fields onto the real columns and round-trips the remaining
// domain fields (display_name/parent_id/pattern/min*/max*/format) through the
// validation_rules JSON so no domain data is lost. No tenant_id / RLS on this
// table (scoped via template_id FK) — same tx posture as template_versions.

// templateVariableExtras carries the domain fields that have no dedicated column;
// they are persisted inside the validation_rules jsonb.
type templateVariableExtras struct {
	DisplayName string   `json:"display_name,omitempty"`
	ParentID    string   `json:"parent_id,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	MinLength   *int     `json:"min_length,omitempty"`
	MaxLength   *int     `json:"max_length,omitempty"`
	MinValue    *float64 `json:"min_value,omitempty"`
	MaxValue    *float64 `json:"max_value,omitempty"`
	Format      string   `json:"format,omitempty"`
}

type templateVariableRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewTemplateVariableRepository creates a new template variable repository.
func NewTemplateVariableRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) domain.TemplateVariableRepository {
	return &templateVariableRepository{pool: pool, logger: logger}
}

// Create creates a new template variable.
func (r *templateVariableRepository) Create(ctx context.Context, variable *domain.TemplateVariable) error {
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return documentssqlc.NewQuerier(tx).CreateTemplateVariable(ctx, documentsdb.CreateTemplateVariableParams{
			ID:              idToPgUUID(variable.ID),
			TemplateID:      idToPgUUID(variable.TemplateID),
			VariableName:    variable.Name,
			VariableType:    string(variable.Type),
			Description:     pgText(variable.Description),
			IsRequired:      pgBool(variable.Required),
			DefaultValue:    pgText(variable.DefaultValue),
			ValidationRules: templateVariableExtrasToBytes(variable),
			CreatedAt:       pgTimestamp(time.Now().UTC()),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to create template variable: %w", err)
	}
	return nil
}

// Update updates an existing template variable.
func (r *templateVariableRepository) Update(ctx context.Context, variable *domain.TemplateVariable) error {
	var rows int64
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).UpdateTemplateVariable(ctx, documentsdb.UpdateTemplateVariableParams{
			ID:              idToPgUUID(variable.ID),
			VariableName:    variable.Name,
			VariableType:    string(variable.Type),
			Description:     pgText(variable.Description),
			IsRequired:      pgBool(variable.Required),
			DefaultValue:    pgText(variable.DefaultValue),
			ValidationRules: templateVariableExtrasToBytes(variable),
		})
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update template variable: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("template variable", variable.ID.String())
	}
	return nil
}

// FindByID retrieves a variable by ID.
func (r *templateVariableRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TemplateVariable, error) {
	var v *domain.TemplateVariable
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).FindTemplateVariableByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		v = templateVariableRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("template variable", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find template variable: %w", err)
	}
	return v, nil
}

// FindByTemplateID retrieves all variables for a template (variable_name ASC).
func (r *templateVariableRepository) FindByTemplateID(ctx context.Context, templateID sharedDomain.ID) ([]*domain.TemplateVariable, error) {
	var variables []*domain.TemplateVariable
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).FindTemplateVariablesByTemplateID(ctx, idToPgUUID(templateID))
		if err != nil {
			return err
		}
		variables = make([]*domain.TemplateVariable, len(rows))
		for i := range rows {
			variables[i] = templateVariableRowToDomain(rows[i])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find template variables: %w", err)
	}
	return variables, nil
}

// Delete deletes a template variable.
func (r *templateVariableRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	var rows int64
	err := inAmbientOrSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).DeleteTemplateVariable(ctx, idToPgUUID(id))
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to delete template variable: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("template variable", id.String())
	}
	return nil
}

func templateVariableExtrasToBytes(v *domain.TemplateVariable) []byte {
	extras := templateVariableExtras{
		DisplayName: v.DisplayName,
		Pattern:     v.Pattern,
		MinLength:   v.MinLength,
		MaxLength:   v.MaxLength,
		MinValue:    v.MinValue,
		MaxValue:    v.MaxValue,
		Format:      v.Format,
	}
	if v.ParentID != nil && !v.ParentID.IsEmpty() {
		extras.ParentID = v.ParentID.String()
	}
	b, err := json.Marshal(extras)
	if err != nil {
		return nil
	}
	return b
}

func templateVariableRowToDomain(row documentsdb.DocumentsTemplateVariable) *domain.TemplateVariable {
	v := &domain.TemplateVariable{
		ID:           pgUUIDToID(row.ID),
		TemplateID:   pgUUIDToID(row.TemplateID),
		Name:         row.VariableName,
		Type:         domain.VariableType(row.VariableType),
		Description:  textVal(row.Description),
		DefaultValue: textVal(row.DefaultValue),
		Required:     boolVal(row.IsRequired),
	}
	if len(row.ValidationRules) > 0 && string(row.ValidationRules) != "null" {
		var extras templateVariableExtras
		if err := json.Unmarshal(row.ValidationRules, &extras); err == nil {
			v.DisplayName = extras.DisplayName
			v.Pattern = extras.Pattern
			v.MinLength = extras.MinLength
			v.MaxLength = extras.MaxLength
			v.MinValue = extras.MinValue
			v.MaxValue = extras.MaxValue
			v.Format = extras.Format
			if extras.ParentID != "" {
				if pid, err := sharedDomain.ParseID(extras.ParentID); err == nil {
					v.ParentID = &pid
				}
			}
		}
	}
	return v
}
