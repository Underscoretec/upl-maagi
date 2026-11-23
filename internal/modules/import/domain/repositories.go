package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// ImportJobRepository defines the interface for import job data access
type ImportJobRepository interface {
	Create(ctx context.Context, job *ImportJob) error
	FindByID(ctx context.Context, id, tenantID domain.ID) (*ImportJob, error)
	List(ctx context.Context, tenantID domain.ID, filters ImportJobFilters) ([]*ImportJob, error)
	Update(ctx context.Context, job *ImportJob) error
	Save(ctx context.Context, job *ImportJob) error // Upsert with outbox pattern for domain events
	Delete(ctx context.Context, id, tenantID domain.ID) error
	GetByStatus(ctx context.Context, tenantID domain.ID, status ImportJobStatus) ([]*ImportJob, error)
	GetByType(ctx context.Context, tenantID domain.ID, importType ImportJobType) ([]*ImportJob, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
}

// ImportJobFilters represents filters for listing import jobs
type ImportJobFilters struct {
	Status     *ImportJobStatus
	Type       *ImportJobType
	CreatedBy  *domain.ID
	DateFrom   *string
	DateTo     *string
	Limit      int
	Offset     int
}
