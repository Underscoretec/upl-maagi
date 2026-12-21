package services

import (
	"context"
	"fmt"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

func (o *ImportOrchestrator) convertJobTypeToEntityType(jobType importDomain.ImportJobType) importDomain.EntityType {
	switch jobType {
	case importDomain.ImportJobType("prospects"):
		return importDomain.EntityTypeProspect
	case importDomain.ImportJobType("owners"):
		return importDomain.EntityTypeOwner
	case importDomain.ImportJobType("properties"):
		return importDomain.EntityTypeProperty
	case importDomain.ImportJobType("renters"):
		return importDomain.EntityTypeRenter
	case importDomain.ImportJobTypeLeases:
		return importDomain.EntityTypeLease
	case importDomain.ImportJobType("lease_onboarding"):
		return importDomain.EntityTypeLeaseOnboarding
	case importDomain.ImportJobType("properties_with_units"):
		return importDomain.EntityTypePropertyWithUnits
	case importDomain.ImportJobType("tax_records"):
		return importDomain.EntityTypeTaxRecords
	case importDomain.ImportJobType("legacy_combo"):
		return importDomain.EntityTypeLegacyCombo
	case importDomain.ImportJobType("documents"):
		return importDomain.EntityTypeDocuments
	case importDomain.ImportJobType("renter_payments"):
		return importDomain.EntityTypeRenterPayments
	case importDomain.ImportJobType("renter_payments_invoice"):
		return importDomain.EntityTypeRenterPaymentsInvoice
	case importDomain.ImportJobType("owner_disbursements"):
		return importDomain.EntityTypeOwnerDisbursements
	case importDomain.ImportJobType("expenses"):
		return importDomain.EntityTypeExpenses
	case importDomain.ImportJobType("invoices"):
		return importDomain.EntityTypeInvoices
	case importDomain.ImportJobType("renter_opening_balances"):
		return importDomain.EntityTypeRenterOpeningBalances
	case importDomain.ImportJobType("owner_opening_balances"):
		return importDomain.EntityTypeOwnerOpeningBalances
	case importDomain.ImportJobType("review_items"):
		return importDomain.EntityTypeReviewItems
	case importDomain.ImportJobType("owner_advances"):
		return importDomain.EntityTypeOwnerAdvances
	default:
		return importDomain.EntityType("")
	}
}

func (o *ImportOrchestrator) publishStatusChangedEvent(ctx context.Context, job *importDomain.ImportJob, oldStatus, newStatus importDomain.ImportStatus) {
	entityType := o.convertJobTypeToEntityType(job.Type)

	event := importDomain.ImportJobStatusChangedEvent{
		JobID:           job.ID,
		TenantID:        job.TenantID,
		EntityType:      entityType,
		OldStatus:       oldStatus,
		NewStatus:       newStatus,
		Message:         fmt.Sprintf("Job status changed from %s to %s", oldStatus, newStatus),
		UpdatedAt:       time.Now(),
		TotalRows:       job.TotalRecords,
		ProcessedRows:   job.ProcessedRecords,
		SuccessCount:    job.SuccessfulRecords,
		FailedCount:     job.FailedRecords,
		ProgressPercent: job.GetProgress(),
	}

	if err := o.eventPublisher.Publish(ctx, event); err != nil {
		o.logger.Error("Failed to publish status changed event",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

func (o *ImportOrchestrator) publishProgressEvent(ctx context.Context, job *importDomain.ImportJob) {
	entityType := o.convertJobTypeToEntityType(job.Type)

	event := importDomain.ImportJobStatusChangedEvent{
		JobID:           job.ID,
		TenantID:        job.TenantID,
		EntityType:      entityType,
		OldStatus:       importDomain.ImportStatusProcessing,
		NewStatus:       importDomain.ImportStatusProcessing,
		Message:         fmt.Sprintf("Progress: %d/%d records processed", job.ProcessedRecords, job.TotalRecords),
		UpdatedAt:       time.Now(),
		TotalRows:       job.TotalRecords,
		ProcessedRows:   job.ProcessedRecords,
		SuccessCount:    job.SuccessfulRecords,
		FailedCount:     job.FailedRecords,
		ProgressPercent: job.GetProgress(),
	}

	if err := o.eventPublisher.Publish(ctx, event); err != nil {
		o.logger.Error("Failed to publish progress event",
			domain.Field{Key: "job_id", Value: job.ID.String()})
	}
}

func (o *ImportOrchestrator) publishCompletedEvent(ctx context.Context, job *importDomain.ImportJob, entityType importDomain.EntityType, duration time.Duration) {
	event := importDomain.ImportJobCompletedEvent{
		JobID:        job.ID,
		TenantID:     job.TenantID,
		EntityType:   entityType,
		Status:       importDomain.ImportStatusCompleted,
		TotalRows:    job.TotalRecords,
		SuccessCount: job.SuccessfulRecords,
		FailedCount:  job.FailedRecords,
		SkippedCount: 0, // TODO: Track skipped count
		Duration:     duration.Milliseconds(),
		CompletedAt:  time.Now(),
	}

	if err := o.eventPublisher.Publish(ctx, event); err != nil {
		o.logger.Error("Failed to publish completed event",
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

// simulateCSVRecords simulates CSV records for testing
// TODO: Replace with actual CSV parsing from file storage
func (o *ImportOrchestrator) simulateCSVRecords(job *importDomain.ImportJob) []map[string]string {
	// Return empty for now - in real implementation, read from file storage
	return []map[string]string{}
}
