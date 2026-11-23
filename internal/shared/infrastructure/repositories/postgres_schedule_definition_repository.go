package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	schedulingdb "maagi/internal/shared/infrastructure/sqlc/scheduling/gen"
)

// PostgresScheduleDefinitionRepository implements scheduling.ScheduleDefinitionRepository
// on sqlc + pgx over the shared pilot pool.
//
// messaging.schedule_definitions is a GLOBAL table (no tenant_id, no RLS), so
// every query runs inside database.RunInSystemTx — matching the retired GORM
// path, which used the plain app.DB handle with no tenant predicate.
type PostgresScheduleDefinitionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresScheduleDefinitionRepository creates a new pgx-backed schedule
// definition repository.
func NewPostgresScheduleDefinitionRepository(pilotPool *pgxpool.Pool) scheduling.ScheduleDefinitionRepository {
	return &PostgresScheduleDefinitionRepository{pilotPool: pilotPool}
}

// ============================================================================
// CRUD Operations
// ============================================================================

// Create creates a new schedule definition.
func (r *PostgresScheduleDefinitionRepository) Create(ctx context.Context, definition *scheduling.ScheduleDefinition) error {
	if err := definition.IsValid(); err != nil {
		return fmt.Errorf("invalid schedule definition: %w", err)
	}
	return database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		if err := schedulingdb.New(tx).CreateScheduleDefinition(ctx, scheduleDefinitionToCreateParams(definition)); err != nil {
			return fmt.Errorf("failed to create schedule definition: %w", err)
		}
		return nil
	})
}

// FindByID retrieves a schedule definition by its ID.
func (r *PostgresScheduleDefinitionRepository) FindByID(ctx context.Context, id domain.ID) (*scheduling.ScheduleDefinition, error) {
	var result *scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := schedulingdb.New(tx).GetScheduleDefinitionByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		result = scheduleDefinitionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewDomainError("not_found", fmt.Sprintf("Schedule definition not found: %s", id))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule definition: %w", err)
	}
	return result, nil
}

// FindByScheduleType retrieves a schedule definition by its type.
func (r *PostgresScheduleDefinitionRepository) FindByScheduleType(ctx context.Context, scheduleType string) (*scheduling.ScheduleDefinition, error) {
	var result *scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := schedulingdb.New(tx).GetScheduleDefinitionByType(ctx, scheduleType)
		if err != nil {
			return err
		}
		result = scheduleDefinitionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NewDomainError("not_found", fmt.Sprintf("Schedule definition not found: %s", scheduleType))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule definition by type: %w", err)
	}
	return result, nil
}

// FindAll retrieves all schedule definitions with optional filtering.
func (r *PostgresScheduleDefinitionRepository) FindAll(ctx context.Context, filter *scheduling.ScheduleDefinitionFilter) ([]*scheduling.ScheduleDefinition, error) {
	params := listParamsFromFilter(filter)
	var out []*scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListScheduleDefinitions(ctx, params)
		if err != nil {
			return err
		}
		out = rowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule definitions: %w", err)
	}
	return out, nil
}

// Update updates an existing schedule definition (full-column rewrite).
func (r *PostgresScheduleDefinitionRepository) Update(ctx context.Context, definition *scheduling.ScheduleDefinition) error {
	if err := definition.IsValid(); err != nil {
		return fmt.Errorf("invalid schedule definition: %w", err)
	}
	definition.UpdatedAt = domain.NewTimestamp()

	var affected int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).UpdateScheduleDefinition(ctx, scheduleDefinitionToUpdateParams(definition))
		affected = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update schedule definition: %w", err)
	}
	if affected == 0 {
		return domain.NewDomainError("not_found", fmt.Sprintf("Schedule definition not found: %s", definition.ID))
	}
	return nil
}

// Delete deletes a schedule definition.
func (r *PostgresScheduleDefinitionRepository) Delete(ctx context.Context, id domain.ID) error {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).DeleteScheduleDefinition(ctx, idToPgUUID(id))
		affected = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to delete schedule definition: %w", err)
	}
	if affected == 0 {
		return domain.NewDomainError("not_found", fmt.Sprintf("Schedule definition not found: %s", id))
	}
	return nil
}

// ============================================================================
// Query Operations
// ============================================================================

// Count returns the total count of schedule definitions matching the filter.
func (r *PostgresScheduleDefinitionRepository) Count(ctx context.Context, filter *scheduling.ScheduleDefinitionFilter) (int64, error) {
	var count int64
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := schedulingdb.New(tx).CountScheduleDefinitions(ctx, countParamsFromFilter(filter))
		count = n
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count schedule definitions: %w", err)
	}
	return count, nil
}

// ExistsByScheduleType checks if a schedule definition exists with the given type.
func (r *PostgresScheduleDefinitionRepository) ExistsByScheduleType(ctx context.Context, scheduleType string) (bool, error) {
	var exists bool
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		got, err := schedulingdb.New(tx).ExistsScheduleDefinitionByType(ctx, scheduleType)
		exists = got
		return err
	})
	if err != nil {
		return false, fmt.Errorf("failed to check schedule definition existence: %w", err)
	}
	return exists, nil
}

// ============================================================================
// Batch Operations (concrete-type extensions, not on the domain interface)
// ============================================================================

// FindByIDs retrieves multiple schedule definitions by their IDs.
func (r *PostgresScheduleDefinitionRepository) FindByIDs(ctx context.Context, ids []domain.ID) ([]*scheduling.ScheduleDefinition, error) {
	if len(ids) == 0 {
		return []*scheduling.ScheduleDefinition{}, nil
	}
	var out []*scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListScheduleDefinitionsByIDs(ctx, idsToPgUUIDs(ids))
		if err != nil {
			return err
		}
		out = rowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule definitions by IDs: %w", err)
	}
	return out, nil
}

// FindByCategory retrieves all active schedule definitions in a specific category.
func (r *PostgresScheduleDefinitionRepository) FindByCategory(ctx context.Context, category scheduling.ScheduleCategory) ([]*scheduling.ScheduleDefinition, error) {
	var out []*scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListScheduleDefinitionsByCategory(ctx, string(category))
		if err != nil {
			return err
		}
		out = rowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find schedule definitions by category: %w", err)
	}
	return out, nil
}

// FindActiveDefinitions retrieves all active schedule definitions.
func (r *PostgresScheduleDefinitionRepository) FindActiveDefinitions(ctx context.Context) ([]*scheduling.ScheduleDefinition, error) {
	var out []*scheduling.ScheduleDefinition
	err := database.RunInSystemTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := schedulingdb.New(tx).ListActiveScheduleDefinitions(ctx)
		if err != nil {
			return err
		}
		out = rowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find active schedule definitions: %w", err)
	}
	return out, nil
}

// ============================================================================
// Mappers
// ============================================================================

func scheduleDefinitionRowToDomain(row schedulingdb.MessagingScheduleDefinition) *scheduling.ScheduleDefinition {
	return &scheduling.ScheduleDefinition{
		ID:                    pgUUIDToID(row.ID),
		ScheduleType:          row.ScheduleType,
		Name:                  row.Name,
		Description:           pgTextValue(row.Description),
		Category:              row.Category,
		EventType:             row.EventType,
		EventStream:           row.EventStream,
		DefaultCronExpression: pgTextValue(row.DefaultCronExpression),
		DefaultConfig:         json.RawMessage(row.DefaultConfig),
		AvailableChannels:     json.RawMessage(row.AvailableChannels),
		ConfigurableFields:    json.RawMessage(row.ConfigurableFields),
		IsSystemSchedule:      row.IsSystemSchedule,
		IsActive:              row.IsActive,
		Tags:                  json.RawMessage(row.Tags),
		Metadata:              json.RawMessage(row.Metadata),
		CreatedAt:             timestampFromPg(row.CreatedAt),
		UpdatedAt:             timestampFromPg(row.UpdatedAt),
	}
}

func rowsToDomain(rows []schedulingdb.MessagingScheduleDefinition) []*scheduling.ScheduleDefinition {
	out := make([]*scheduling.ScheduleDefinition, 0, len(rows))
	for i := range rows {
		out = append(out, scheduleDefinitionRowToDomain(rows[i]))
	}
	return out
}

func scheduleDefinitionToCreateParams(sd *scheduling.ScheduleDefinition) schedulingdb.CreateScheduleDefinitionParams {
	return schedulingdb.CreateScheduleDefinitionParams{
		ID:                    idToPgUUID(sd.ID),
		ScheduleType:          sd.ScheduleType,
		Name:                  sd.Name,
		Description:           pgText(sd.Description),
		Category:              sd.Category,
		EventType:             sd.EventType,
		EventStream:           sd.EventStream,
		DefaultCronExpression: pgText(sd.DefaultCronExpression),
		DefaultConfig:         []byte(sd.DefaultConfig),
		AvailableChannels:     []byte(sd.AvailableChannels),
		ConfigurableFields:    []byte(sd.ConfigurableFields),
		IsSystemSchedule:      sd.IsSystemSchedule,
		IsActive:              sd.IsActive,
		Tags:                  []byte(sd.Tags),
		Metadata:              []byte(sd.Metadata),
		CreatedAt:             pgTimestamptzFromTime(sd.CreatedAt.Time()),
		UpdatedAt:             pgTimestamptzFromTime(sd.UpdatedAt.Time()),
	}
}

func scheduleDefinitionToUpdateParams(sd *scheduling.ScheduleDefinition) schedulingdb.UpdateScheduleDefinitionParams {
	return schedulingdb.UpdateScheduleDefinitionParams{
		ID:                    idToPgUUID(sd.ID),
		ScheduleType:          sd.ScheduleType,
		Name:                  sd.Name,
		Description:           pgText(sd.Description),
		Category:              sd.Category,
		EventType:             sd.EventType,
		EventStream:           sd.EventStream,
		DefaultCronExpression: pgText(sd.DefaultCronExpression),
		DefaultConfig:         []byte(sd.DefaultConfig),
		AvailableChannels:     []byte(sd.AvailableChannels),
		ConfigurableFields:    []byte(sd.ConfigurableFields),
		IsSystemSchedule:      sd.IsSystemSchedule,
		IsActive:              sd.IsActive,
		Tags:                  []byte(sd.Tags),
		Metadata:              []byte(sd.Metadata),
		UpdatedAt:             pgTimestamptzFromTime(sd.UpdatedAt.Time()),
	}
}

func listParamsFromFilter(filter *scheduling.ScheduleDefinitionFilter) schedulingdb.ListScheduleDefinitionsParams {
	params := schedulingdb.ListScheduleDefinitionsParams{}
	if filter == nil {
		return params
	}
	if filter.Category != nil {
		params.Category = pgText(string(*filter.Category))
	}
	if filter.IsActive != nil {
		params.IsActive = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}
	if filter.IsSystem != nil {
		params.IsSystem = pgtype.Bool{Bool: *filter.IsSystem, Valid: true}
	}
	params.Search = pgTextNullable(filter.SearchTerm)
	params.SortBy = filter.SortBy
	params.SortOrder = filter.SortOrder
	if filter.Limit > 0 {
		params.Lim = pgtype.Int4{Int32: int32(filter.Limit), Valid: true}
	}
	if filter.Offset > 0 {
		params.Off = pgtype.Int4{Int32: int32(filter.Offset), Valid: true}
	}
	return params
}

func countParamsFromFilter(filter *scheduling.ScheduleDefinitionFilter) schedulingdb.CountScheduleDefinitionsParams {
	params := schedulingdb.CountScheduleDefinitionsParams{}
	if filter == nil {
		return params
	}
	if filter.Category != nil {
		params.Category = pgText(string(*filter.Category))
	}
	if filter.IsActive != nil {
		params.IsActive = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}
	if filter.IsSystem != nil {
		params.IsSystem = pgtype.Bool{Bool: *filter.IsSystem, Valid: true}
	}
	params.Search = pgTextNullable(filter.SearchTerm)
	return params
}
