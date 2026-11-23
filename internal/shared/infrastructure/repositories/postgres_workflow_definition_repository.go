package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedcfgdb "maagi/internal/shared/infrastructure/sqlc/sharedcfg/gen"
)

// workflowDefinitionConfig mirrors the JSONB payload stored in the config column
// — the stage-graph fields that live as individual fields on the domain type.
type workflowDefinitionConfig struct {
	Stages               []domain.StageConfig `json:"stages"`
	UniversalTransitions []string             `json:"universal_transitions"`
	TerminalStates       []string             `json:"terminal_states"`
	ReopenableStates     []string             `json:"reopenable_states,omitempty"`
	SuspendableStates    []string             `json:"suspendable_states,omitempty"`
}

// PostgresWorkflowDefinitionRepository implements domain.WorkflowDefinitionRepository
// on sqlc/pgx. tenant.workflow_definitions has no RLS (GLOBAL), so every query
// runs inside database.RunInSystemTx.
type PostgresWorkflowDefinitionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresWorkflowDefinitionRepository creates a pgx-backed
// WorkflowDefinitionRepository.
func NewPostgresWorkflowDefinitionRepository(pilotPool *pgxpool.Pool) domain.WorkflowDefinitionRepository {
	return &PostgresWorkflowDefinitionRepository{pilotPool: pilotPool}
}

// GetByWorkflowType returns the definition for the given workflow type.
// Returns a not_found DomainError when no matching row exists.
func (r *PostgresWorkflowDefinitionRepository) GetByWorkflowType(ctx context.Context, workflowType string) (*domain.WorkflowDefinition, error) {
	var out *domain.WorkflowDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := sharedcfgdb.New(tx).GetWorkflowDefinitionByType(ctx, workflowType)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewDomainError("not_found",
					fmt.Sprintf("workflow definition not found: %s", workflowType))
			}
			return fmt.Errorf("failed to get workflow definition by type: %w", err)
		}
		out, err = workflowRowToDomain(row)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetByID returns the workflow definition with the given UUID primary key.
// Returns a not_found DomainError when no matching row exists.
func (r *PostgresWorkflowDefinitionRepository) GetByID(ctx context.Context, id domain.ID) (*domain.WorkflowDefinition, error) {
	var out *domain.WorkflowDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := sharedcfgdb.New(tx).GetWorkflowDefinitionByID(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewDomainError("not_found",
					fmt.Sprintf("workflow definition not found: %s", id))
			}
			return fmt.Errorf("failed to get workflow definition by id: %w", err)
		}
		out, err = workflowRowToDomain(row)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List returns all active workflow definitions ordered by module and workflow type.
func (r *PostgresWorkflowDefinitionRepository) List(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	return r.list(ctx, true)
}

// ListAll returns all workflow definitions (active and inactive) ordered by module and workflow type.
func (r *PostgresWorkflowDefinitionRepository) ListAll(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	return r.list(ctx, false)
}

func (r *PostgresWorkflowDefinitionRepository) list(ctx context.Context, activeOnly bool) ([]domain.WorkflowDefinition, error) {
	var defs []domain.WorkflowDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := sharedcfgdb.New(tx)
		var rows []sharedcfgdb.TenantWorkflowDefinition
		var err error
		if activeOnly {
			rows, err = q.ListActiveWorkflowDefinitions(ctx)
		} else {
			rows, err = q.ListAllWorkflowDefinitions(ctx)
		}
		if err != nil {
			return fmt.Errorf("failed to list workflow definitions: %w", err)
		}
		defs = make([]domain.WorkflowDefinition, 0, len(rows))
		for i := range rows {
			def, convErr := workflowRowToDomain(rows[i])
			if convErr != nil {
				return fmt.Errorf("failed to convert workflow definition %s: %w", rows[i].WorkflowType, convErr)
			}
			defs = append(defs, *def)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return defs, nil
}

// Create inserts a new workflow definition row. The caller is responsible for
// setting a valid ID and WorkflowType before calling Create.
func (r *PostgresWorkflowDefinitionRepository) Create(ctx context.Context, def *domain.WorkflowDefinition) error {
	if def.WorkflowType == "" {
		return fmt.Errorf("workflow_type is required")
	}
	if def.Name == "" {
		return fmt.Errorf("name is required")
	}
	configJSON, err := marshalWorkflowConfig(def)
	if err != nil {
		return err
	}
	return database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		if err := sharedcfgdb.New(tx).CreateWorkflowDefinition(ctx, sharedcfgdb.CreateWorkflowDefinitionParams{
			ID:           idToPgUUID(def.ID),
			WorkflowType: def.WorkflowType,
			Name:         def.Name,
			Module:       def.Module,
			Version:      int32(def.Version),
			Config:       configJSON,
			IsActive:     def.IsActive,
			CreatedAt:    pgTimestamptzFromTime(def.CreatedAt),
			UpdatedAt:    pgTimestamptzFromTime(def.UpdatedAt),
		}); err != nil {
			return fmt.Errorf("failed to create workflow definition: %w", err)
		}
		return nil
	})
}

// Update persists changes to an existing workflow definition. Only the mutable
// fields (name, version, config, is_active, updated_at) are written.
func (r *PostgresWorkflowDefinitionRepository) Update(ctx context.Context, def *domain.WorkflowDefinition) error {
	if def.ID.IsEmpty() {
		return fmt.Errorf("id is required for update")
	}
	configJSON, err := marshalWorkflowConfig(def)
	if err != nil {
		return err
	}
	return database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := sharedcfgdb.New(tx).UpdateWorkflowDefinition(ctx, sharedcfgdb.UpdateWorkflowDefinitionParams{
			ID:        idToPgUUID(def.ID),
			Name:      def.Name,
			Version:   int32(def.Version),
			Config:    configJSON,
			IsActive:  def.IsActive,
			UpdatedAt: pgTimestamptzFromTime(time.Now().UTC()),
		})
		if err != nil {
			return fmt.Errorf("failed to update workflow definition: %w", err)
		}
		if rows == 0 {
			return domain.NewDomainError("not_found",
				fmt.Sprintf("workflow definition not found: %s", def.ID))
		}
		return nil
	})
}

// ============================================================================
// Conversion helpers
// ============================================================================

func marshalWorkflowConfig(def *domain.WorkflowDefinition) (json.RawMessage, error) {
	cfg := workflowDefinitionConfig{
		Stages:               def.Stages,
		UniversalTransitions: def.UniversalTransitions,
		TerminalStates:       def.TerminalStates,
		ReopenableStates:     def.ReopenableStates,
		SuspendableStates:    def.SuspendableStates,
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal workflow config: %w", err)
	}
	return b, nil
}

func workflowRowToDomain(row sharedcfgdb.TenantWorkflowDefinition) (*domain.WorkflowDefinition, error) {
	var cfg workflowDefinitionConfig
	if len(row.Config) > 0 {
		if err := json.Unmarshal(row.Config, &cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal workflow config for type %s: %w", row.WorkflowType, err)
		}
	}
	return &domain.WorkflowDefinition{
		ID:                   pgUUIDToID(row.ID),
		WorkflowType:         row.WorkflowType,
		Name:                 row.Name,
		Module:               row.Module,
		Version:              int(row.Version),
		Stages:               cfg.Stages,
		UniversalTransitions: cfg.UniversalTransitions,
		TerminalStates:       cfg.TerminalStates,
		ReopenableStates:     cfg.ReopenableStates,
		SuspendableStates:    cfg.SuspendableStates,
		IsActive:             row.IsActive,
		CreatedAt:            timeFromPg(row.CreatedAt),
		UpdatedAt:            timeFromPg(row.UpdatedAt),
	}, nil
}
