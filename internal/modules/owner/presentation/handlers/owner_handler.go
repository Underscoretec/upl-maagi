package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	fileServices "maagi/internal/modules/files/application/services"
	"maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SensitiveDataServiceInterface defines the interface for sensitive data operations
type SensitiveDataServiceInterface interface {
	// Financial account operations
	GetFinancialAccountsMasked(ctx context.Context, accessCtx services.SensitiveDataAccessContext, ownerID domain.ID) ([]*services.OwnerFinancialAccountResponse, error)
	GetFinancialAccountsFull(ctx context.Context, accessCtx services.SensitiveDataAccessContext, ownerID domain.ID) ([]*services.FullBankAccountResponse, error)
	HasFullAccessPermission(ctx context.Context, accessCtx services.SensitiveDataAccessContext) bool
	// Owner profile operations
	GetOwnerMasked(ctx context.Context, accessCtx services.SensitiveDataAccessContext, ownerResponse *services.OwnerResponse) *services.RedactedOwnerResponse
	GetOwnerFull(ctx context.Context, accessCtx services.SensitiveDataAccessContext, ownerResponse *services.OwnerResponse) (*services.OwnerResponse, error)
}

// OwnerServiceInterface defines the interface that owner services must implement
type OwnerServiceInterface interface {
	CreateOwner(ctx context.Context, req services.CreateOwnerRequest, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	GetOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	UpdateOwner(ctx context.Context, ownerID domain.ID, req services.UpdateOwnerRequest, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	DeleteOwner(ctx context.Context, ownerID domain.ID, reason string, userID, tenantID domain.ID) error
	ListOwnersByType(ctx context.Context, tenantID domain.ID, limit, offset int, search, status, verificationStatus, idVerificationStatus, ownerType string) (*services.OwnersResponse, error)
	ListOwnerDirectory(ctx context.Context, tenantID domain.ID, q services.OwnerDirectoryQuery) (*services.OwnersResponse, error)
	OwnerSummary(ctx context.Context, tenantID domain.ID) (*ownerDomain.OwnerSummary, error)
	SendOwnerInvitation(ctx context.Context, ownerID, userID, tenantID domain.ID) error
	BulkUpdateStatus(ctx context.Context, req services.BulkStatusUpdateRequest, userID, tenantID domain.ID) (*services.BulkStatusUpdateResponse, error)
	FindOwnerByCode(ctx context.Context, ownerCode string, tenantID domain.ID) (*services.OwnerResponse, error)
	VerifyOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	RejectOwner(ctx context.Context, ownerID, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	VerifyOwnerIdentity(ctx context.Context, ownerID, userID, tenantID domain.ID) (*services.OwnerResponse, error)
	RejectOwnerIdentity(ctx context.Context, ownerID, userID, tenantID domain.ID) (*services.OwnerResponse, error)
}

// OwnerDocumentService defines the interface for owner document operations.
type OwnerDocumentService interface {
	CreateDocument(ctx context.Context, document *ownerDomain.Document) error
	GetDocuments(ctx context.Context, tenantID, ownerID domain.ID, documentType string) ([]ownerDomain.Document, error)
}

// BankAccountServiceInterface defines the interface for bank account operations
// Every method checks the owner belongs to the caller's agency (tenantID) and,
// for one account, that the account belongs to the owner; it returns
// services.ErrBankAccountNotFound otherwise.
type BankAccountServiceInterface interface {
	RequireOwner(ctx context.Context, tenantID, ownerID domain.ID) error
	CreateBankAccount(ctx context.Context, req services.CreateBankAccountRequest, ownerID, tenantID, userID domain.ID) (*services.BankAccountResponse, error)
	GetBankAccountsByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]*services.BankAccountResponse, error)
	GetBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) (*services.BankAccountResponse, error)
	UpdateBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID, req services.UpdateBankAccountRequest, userID domain.ID) (*services.BankAccountResponse, error)
	DeleteBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error
}

// OwnerAnalyticsProvider is the interface for fetching owner analytics (from the portal service).
type OwnerAnalyticsProvider interface {
	GetOwnerAnalytics(ctx context.Context, ownerID, tenantID domain.ID) (*ownerDomain.OwnerAnalytics, error)
}

// OwnerStatsProvider counts owners by status and type for the list's summary cards.
type OwnerStatsProvider interface {
	GetOwnerStatistics(ctx context.Context, tenantID domain.ID) (*services.OwnerStatistics, error)
}

// SetStatsProvider sets the owner statistics provider (the owner service).
func (h *OwnerHandler) SetStatsProvider(p OwnerStatsProvider) {
	h.statsProvider = p
}

// isNotFoundError checks if an error indicates a missing record.
func isNotFoundError(err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "no rows")
}

type OwnerHandler struct {
	ownerService         OwnerServiceInterface
	bankAccountService   BankAccountServiceInterface
	sensitiveDataService SensitiveDataServiceInterface
	analyticsProvider    OwnerAnalyticsProvider
	statsProvider        OwnerStatsProvider
	fileService          FileUploadService
	documentService      OwnerDocumentService
	pilotPool            *pgxpool.Pool
}

// SetPilotPool sets the RLS-fenced pgx pool used for direct queries (document listing).
func (h *OwnerHandler) SetPilotPool(pool *pgxpool.Pool) {
	h.pilotPool = pool
}

// FileUploadService is the interface for uploading files to object storage.
type FileUploadService interface {
	UploadFile(ctx context.Context, req fileServices.UploadFileRequest) (*fileServices.UploadFileResponse, error)
}

// SetFileService sets the file upload service for document uploads.
func (h *OwnerHandler) SetFileService(fs FileUploadService) {
	h.fileService = fs
}

// SetDocumentService sets the owner document service.
func (h *OwnerHandler) SetDocumentService(ds OwnerDocumentService) {
	h.documentService = ds
}

func NewOwnerHandler(ownerService OwnerServiceInterface) *OwnerHandler {
	return &OwnerHandler{
		ownerService: ownerService,
	}
}

func NewOwnerHandlerWithBankAccount(ownerService OwnerServiceInterface, bankAccountService BankAccountServiceInterface) *OwnerHandler {
	return &OwnerHandler{
		ownerService:       ownerService,
		bankAccountService: bankAccountService,
	}
}

// SetAnalyticsProvider sets the analytics provider (owner portal service).
func (h *OwnerHandler) SetAnalyticsProvider(provider OwnerAnalyticsProvider) {
	h.analyticsProvider = provider
}

// NewOwnerHandlerWithSensitiveData creates a handler with sensitive data service for masked responses
func NewOwnerHandlerWithSensitiveData(
	ownerService OwnerServiceInterface,
	bankAccountService BankAccountServiceInterface,
	sensitiveDataService SensitiveDataServiceInterface,
) *OwnerHandler {
	return &OwnerHandler{
		ownerService:         ownerService,
		bankAccountService:   bankAccountService,
		sensitiveDataService: sensitiveDataService,
	}
}

// writeOwnersCSV walks the full filtered owner list and streams a CSV body.
// Header:
//
//	id, owner_code, owner_name, email, phone, owner_type, status,
//	verification_status, id_verification_status, legacy_owner_id
//
// legacy_owner_id is read from owners.metadata (set by the legacy combo
// importer) — same JSONB path the properties export uses. Paginates in
// 500-row chunks because the underlying service caps page size at 500.
func (h *OwnerHandler) writeOwnersCSV(c *gin.Context, tenantID domain.ID, search, status, verificationStatus, idVerificationStatus, ownerType string) {
	const pageSize = 500
	var csv strings.Builder
	csv.WriteString("id,owner_code,owner_name,email,phone,owner_type,status,verification_status,id_verification_status,legacy_owner_id\n")

	offset := 0
	for {
		page, err := h.ownerService.ListOwnersByType(c.Request.Context(), tenantID, pageSize, offset, search, status, verificationStatus, idVerificationStatus, ownerType)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list owners", err)
			return
		}
		if len(page.Owners) == 0 {
			break
		}
		for _, o := range page.Owners {
			ownerCode := ""
			if o.OwnerCode != nil {
				ownerCode = *o.OwnerCode
			}
			name := o.CompanyName
			if name == "" {
				name = strings.TrimSpace(o.FirstName + " " + o.LastName)
			}
			legacyOwnerID := ""
			if o.Metadata != nil {
				if v, ok := o.Metadata["legacy_owner_id"]; ok {
					if s, ok := v.(string); ok {
						legacyOwnerID = s
					}
				}
			}
			csv.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
				csvEscape(o.ID.String()),
				csvEscape(ownerCode),
				csvEscape(name),
				csvEscape(o.Email),
				csvEscape(o.Phone),
				csvEscape(o.OwnerType),
				csvEscape(o.Status),
				csvEscape(o.VerificationStatus),
				csvEscape(o.IDVerificationStatus),
				csvEscape(legacyOwnerID),
			))
		}
		// Stop when the page is short — last page reached.
		if len(page.Owners) < pageSize {
			break
		}
		offset += pageSize
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="owners.csv"`)
	c.String(http.StatusOK, csv.String())
}

// csvEscape quotes the field when it contains a comma, quote, or newline.
// Minimal RFC 4180 implementation — sufficient for the migration bundle.
func csvEscape(v string) string {
	if !strings.ContainsAny(v, ",\"\n\r") {
		return v
	}
	return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
}

// ========== Document Management ==========

// buildSensitiveDataAccessContext creates an access context from the Gin context
func (h *OwnerHandler) buildSensitiveDataAccessContext(c *gin.Context) (services.SensitiveDataAccessContext, error) {
	var accessCtx services.SensitiveDataAccessContext

	// Get tenant ID
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		return accessCtx, domain.NewValidationError("tenant_id", "Tenant not found")
	}
	tenantIDParsed, tenantParseErr := presentation.ParseIDFromContext(tenantID)
	if tenantParseErr != nil {
		return accessCtx, domain.NewValidationError("tenant_id", "Invalid tenant ID")
	}

	// Get user ID
	userID, exists := c.Get("user_id")
	if !exists {
		return accessCtx, domain.NewValidationError("user_id", "User not authenticated")
	}
	userIDParsed, userParseErr := presentation.ParseIDFromContext(userID)
	if userParseErr != nil {
		return accessCtx, domain.NewValidationError("user_id", "Invalid user ID")
	}

	// Get user roles
	var userRoles []string
	if roles, exists := c.Get("user_roles"); exists {
		if rolesList, ok := roles.([]string); ok {
			userRoles = rolesList
		}
	}

	accessCtx = services.SensitiveDataAccessContext{
		TenantID:  tenantIDParsed,
		UserID:    userIDParsed,
		UserRoles: userRoles,
	}

	return accessCtx, nil
}
