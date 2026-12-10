package autogen

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	docServices "maagi/internal/modules/documents/application/services"
	docDomain "maagi/internal/modules/documents/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// Schedule types for batch document generation
const (
	ScheduleTypeMonthlyOwnerStatements = "monthly_owner_statements"
	ScheduleTypeMonthlyRentalInvoices  = "monthly_rental_invoices"
)

// systemUserID is the well-known system user for automated generation.

// BatchDocumentGenerationHandler bridges scheduling executions to the Documents
// module for batch (cron-triggered) document generation. Unlike the existing
// DocumentScheduleActionHandler which works with explicit items in config, this
// handler dynamically queries entities from the database.
//
// Supported schedule types:
//   - monthly_owner_statements: queries all owners, generates TypeStatement per owner
//   - monthly_rental_invoices: queries all active leases, generates TypeInvoice per lease
//
// Expected schedule.Config structure:
//
//	{
//	  "language": "fr",         // "en" or "fr" (default: "fr")
//	  "period": "2026-01"       // optional YYYY-MM (default: previous month)
//	}
type BatchDocumentGenerationHandler struct {
	genService *docServices.DocumentGenerationService
	ownerRepo  ownerDomain.OwnerRepository
	leaseRepo  rentalDomain.LeaseRepository
	logger     domain.Logger
}

// NewBatchDocumentGenerationHandler creates a new batch document generation handler.
func NewBatchDocumentGenerationHandler(
	genService *docServices.DocumentGenerationService,
	ownerRepo ownerDomain.OwnerRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger domain.Logger,
) *BatchDocumentGenerationHandler {
	return &BatchDocumentGenerationHandler{
		genService: genService,
		ownerRepo:  ownerRepo,
		leaseRepo:  leaseRepo,
		logger:     logger,
	}
}

// Handle implements scheduler.ScheduleActionHandler.
func (h *BatchDocumentGenerationHandler) Handle(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	definition *scheduling.ScheduleDefinition,
	execution *scheduling.ScheduleExecution,
) error {
	if h.genService == nil {
		return fmt.Errorf("document generation service not available")
	}

	cfg, err := h.parseConfig(schedule)
	if err != nil {
		return fmt.Errorf("invalid schedule config: %w", err)
	}

	h.logger.Info("Executing batch document generation",
		domain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		domain.Field{Key: "schedule_type", Value: definition.ScheduleType},
		domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()},
		domain.Field{Key: "language", Value: cfg.Language},
		domain.Field{Key: "period", Value: cfg.Period},
	)

	switch definition.ScheduleType {
	case ScheduleTypeMonthlyOwnerStatements:
		return h.handleOwnerStatements(ctx, schedule, cfg, execution)
	case ScheduleTypeMonthlyRentalInvoices:
		return h.handleRentalInvoices(ctx, schedule, cfg, execution)
	default:
		return fmt.Errorf("unsupported schedule type: %s", definition.ScheduleType)
	}
}

// handleOwnerStatements generates a statement for each active owner.
func (h *BatchDocumentGenerationHandler) handleOwnerStatements(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	cfg batchConfig,
	execution *scheduling.ScheduleExecution,
) error {
	// Query all active owners for the tenant
	filters := ownerDomain.OwnerFilters{
		Status: "active",
		Page:   1,
		Limit:  10000, // High limit to get all owners in one call
	}

	result, err := h.ownerRepo.List(ctx, schedule.TenantID, filters)
	if err != nil {
		return fmt.Errorf("failed to list owners: %w", err)
	}

	if len(result.Owners) == 0 {
		h.logger.Info("No active owners found for tenant, skipping batch",
			domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()})
		return nil
	}

	h.logger.Info("Processing owner statements batch",
		domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()},
		domain.Field{Key: "owner_count", Value: len(result.Owners)},
	)

	successCount := 0
	failCount := 0

	for _, owner := range result.Owners {
		entityRef := fmt.Sprintf("owner:%s", owner.ID.String())
		title := fmt.Sprintf("Owner Statement - %s - %s", owner.GetFullName(), cfg.Period)

		genErr := h.generateDocument(ctx, schedule.TenantID, docDomain.TypeStatement, entityRef, title, cfg.Language)
		if genErr != nil {
			failCount++
			execution.IncrementFailed()
			_ = execution.AddError(scheduling.NewExecutionError(
				owner.ID.String(), "owner", genErr.Error(), "document_generation", true,
			))
			h.logger.Error("Failed to generate owner statement",
				domain.Field{Key: "owner_id", Value: owner.ID.String()},
				domain.Field{Key: "error", Value: genErr.Error()},
			)
			continue
		}

		successCount++
		execution.IncrementSuccessful()
	}

	h.logger.Info("Completed owner statements batch",
		domain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		domain.Field{Key: "success", Value: successCount},
		domain.Field{Key: "failed", Value: failCount},
		domain.Field{Key: "total", Value: len(result.Owners)},
	)

	if failCount > 0 && successCount == 0 {
		return fmt.Errorf("all %d owner statement generations failed", failCount)
	}

	return nil
}

// handleRentalInvoices generates an invoice for each active lease.
func (h *BatchDocumentGenerationHandler) handleRentalInvoices(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	cfg batchConfig,
	execution *scheduling.ScheduleExecution,
) error {
	// Query all active leases for the tenant
	leases, err := h.leaseRepo.FindActiveLeases(ctx, schedule.TenantID)
	if err != nil {
		return fmt.Errorf("failed to find active leases: %w", err)
	}

	if len(leases) == 0 {
		h.logger.Info("No active leases found for tenant, skipping batch",
			domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()})
		return nil
	}

	h.logger.Info("Processing rental invoices batch",
		domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()},
		domain.Field{Key: "lease_count", Value: len(leases)},
	)

	successCount := 0
	failCount := 0

	for _, lease := range leases {
		entityRef := fmt.Sprintf("rental_invoice:%s", lease.ID.String())
		title := fmt.Sprintf("Rental Invoice - %s - %s", lease.LeaseNumber, cfg.Period)

		genErr := h.generateDocument(ctx, schedule.TenantID, docDomain.TypeInvoice, entityRef, title, cfg.Language)
		if genErr != nil {
			failCount++
			execution.IncrementFailed()
			_ = execution.AddError(scheduling.NewExecutionError(
				lease.ID.String(), "lease", genErr.Error(), "document_generation", true,
			))
			h.logger.Error("Failed to generate rental invoice",
				domain.Field{Key: "lease_id", Value: lease.ID.String()},
				domain.Field{Key: "error", Value: genErr.Error()},
			)
			continue
		}

		successCount++
		execution.IncrementSuccessful()
	}

	h.logger.Info("Completed rental invoices batch",
		domain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		domain.Field{Key: "success", Value: successCount},
		domain.Field{Key: "failed", Value: failCount},
		domain.Field{Key: "total", Value: len(leases)},
	)

	if failCount > 0 && successCount == 0 {
		return fmt.Errorf("all %d rental invoice generations failed", failCount)
	}

	return nil
}

// generateDocument generates a single document via the DocumentGenerationService.
func (h *BatchDocumentGenerationHandler) generateDocument(
	ctx context.Context,
	tenantID domain.ID,
	docType docDomain.DocumentType,
	entityRef string,
	title string,
	language string,
) error {
	req := docServices.GenerateDocumentRequest{
		// Nobody waits: the PDF renders as a background job.
		RenderInBackground: true,
		TenantID:           tenantID,
		DocumentType:       docType,
		Title:              title,
		Description:        "Generated by scheduled batch",
		Language:           language,
		EntityRef:          &entityRef,
		RelatedEntity:      entityRef,
		GeneratedBy:        systemUserID,
	}

	_, err := h.genService.GenerateDocument(ctx, req)
	return err
}

// batchConfig holds parsed schedule configuration.
type batchConfig struct {
	Language string
	Period   string
}

// parseConfig extracts language and period from the schedule config.
func (h *BatchDocumentGenerationHandler) parseConfig(schedule *scheduling.TenantSchedule) (batchConfig, error) {
	cfg := batchConfig{
		Language: "fr",
		Period:   previousMonthPeriod(),
	}

	if len(schedule.Config) == 0 {
		return cfg, nil
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(schedule.Config, &raw); err != nil {
		return cfg, fmt.Errorf("failed to parse schedule config: %w", err)
	}

	if v, ok := raw["language"].(string); ok && (v == "en" || v == "fr") {
		cfg.Language = v
	}

	if v, ok := raw["period"].(string); ok && v != "" {
		cfg.Period = v
	}

	return cfg, nil
}

// previousMonthPeriod returns the YYYY-MM string for the previous month.
func previousMonthPeriod() string {
	now := time.Now()
	prev := now.AddDate(0, -1, 0)
	return prev.Format("2006-01")
}
