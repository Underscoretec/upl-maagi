package adapters

import (
	"context"
	"fmt"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentDomain "maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// systemUserID is the well-known system user used as GeneratedBy for auto-generated documents.
var systemUserID = sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")

// ReceiptGeneratorAdapter implements rental/application/interfaces.ReceiptGenerator
// by calling the DocumentGenerationService.
//
// Because it may be called from a background goroutine (no HTTP request context),
// it seeds the tenant into the context so the ctx-only pgx repositories/services it
// calls (which each open their own tenant-scoped tx on the RLS-fenced pilot pool)
// resolve the right tenant.
type ReceiptGeneratorAdapter struct {
	genService     *documentsServices.DocumentGenerationService
	automationRepo documentDomain.AutomationSettingsRepository
	pilotPool      *pgxpool.Pool
	logger         sharedDomain.Logger
}

// NewReceiptGeneratorAdapter creates a new adapter.
func NewReceiptGeneratorAdapter(
	genService *documentsServices.DocumentGenerationService,
	automationRepo documentDomain.AutomationSettingsRepository,
	pilotPool *pgxpool.Pool,
	logger sharedDomain.Logger,
) *ReceiptGeneratorAdapter {
	return &ReceiptGeneratorAdapter{
		genService:     genService,
		automationRepo: automationRepo,
		pilotPool:      pilotPool,
		logger:         logger,
	}
}

// GenerateReceipt generates a receipt for the given payment, respecting automation settings.
func (a *ReceiptGeneratorAdapter) GenerateReceipt(ctx context.Context, tenantID, leaseID, paymentID sharedDomain.ID) error {
	// Seed the tenant into context so ctx-only repos/services resolve it when called
	// from a background goroutine (context.Background()) with no HTTP RLS context.
	rlsCtx := a.tenantContext(ctx, tenantID.String())

	// Check automation settings
	settings, err := a.automationRepo.GetByTenantID(rlsCtx, tenantID)
	if err != nil {
		a.logger.Error("ReceiptGeneratorAdapter: failed to get automation settings",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil // Non-fatal
	}

	if !settings.AutoReceiptOnPayment {
		a.logger.Info("ReceiptGeneratorAdapter: auto receipt on payment disabled",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})
		return nil
	}

	// EntityRef stays as "lease:{id}" so the LeaseReceiptAssembler can look up
	// lease/payment data. RelatedEntity may be overridden to "prospect:{id}" so the
	// receipt is linked alongside the prospect's other documents.
	leaseEntityRef := fmt.Sprintf("lease:%s", leaseID.String())
	relatedEntity := leaseEntityRef

	// Look up prospect linked to this lease for naming and entity reference.
	// Best-effort: any lookup failure (incl. no matching prospect) falls back to
	// the lease entity ref.
	data := map[string]interface{}{
		"paymentID": paymentID.String(),
	}
	var prospectFirstName, prospectLastName string
	var prospectIDStr string
	role := database.UserRoleFromContext(rlsCtx)
	if lookupErr := database.RunInTenantTx(rlsCtx, a.pilotPool, tenantID.String(), role,
		func(txCtx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(txCtx,
				"SELECT first_name, last_name, id::text FROM rental.prospects WHERE lease_id = $1 LIMIT 1",
				leaseID.String(),
			).Scan(&prospectFirstName, &prospectLastName, &prospectIDStr)
		}); lookupErr != nil {
		a.logger.Warn("ReceiptGeneratorAdapter: prospect lookup failed, falling back to lease entity ref",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "error", Value: lookupErr.Error()})
	}
	if prospectFirstName != "" && prospectLastName != "" && prospectIDStr != "" {
		// Build entity code: initials + first 4 hex chars of UUID (same as proforma assembler)
		idHex := ""
		for _, c := range prospectIDStr {
			if c != '-' {
				idHex += string(c)
			}
			if len(idHex) >= 4 {
				break
			}
		}
		data["prospect_entity_code"] = fmt.Sprintf("%c%c-%s", prospectFirstName[0], prospectLastName[0], idHex)

		// Link the receipt to the prospect so it shows alongside proforma/invoice
		relatedEntity = fmt.Sprintf("prospect:%s", prospectIDStr)
	}

	_, err = a.genService.GenerateDocument(rlsCtx, documentsServices.GenerateDocumentRequest{
		// Nobody waits: the PDF renders as a background job.
		RenderInBackground: true,
		TenantID:           tenantID,
		DocumentType:       documentDomain.TypeReceipt,
		Language:           settings.DefaultDocumentLanguage,
		EntityRef:          &leaseEntityRef,
		RelatedEntity:      relatedEntity,
		GeneratedBy:        systemUserID,
		Data:               data,
	})
	if err != nil {
		a.logger.Error("ReceiptGeneratorAdapter: failed to generate receipt",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("receipt generation failed: %w", err)
	}

	a.logger.Info("ReceiptGeneratorAdapter: receipt generated for payment",
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// tenantContext seeds the tenant into ctx when absent (background goroutine).
// The ctx-only pgx repositories/services this adapter calls each open their own
// tenant-scoped tx on the RLS-fenced pilot pool, so no explicit DB tx boundary is
// set up here.
func (a *ReceiptGeneratorAdapter) tenantContext(ctx context.Context, tenantID string) context.Context {
	if database.TenantFromContext(ctx) != "" {
		return ctx
	}
	return database.ContextWithTenant(ctx, tenantID)
}
