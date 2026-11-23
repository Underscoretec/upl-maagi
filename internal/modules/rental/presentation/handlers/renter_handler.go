package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	authServices "maagi/internal/modules/auth/application/services"
	documentsServices "maagi/internal/modules/documents/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	rentalInterfaces "maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/query"
	sharedRepos "maagi/internal/shared/repositories"
)

type RenterProfileHandler struct {
	renterProfileService *services.RenterProfileService
	invitationService    services.RenterInvitationService
	invoiceService       *financialServices.InvoiceService
	propertyService      rentalInterfaces.PropertyServiceInterface

	// Dependencies for public invitation acceptance (user account creation).
	// These are optional and set via SetPublicInvitationDeps.
	pool        *pgxpool.Pool                        // for tenant-scoped raw reads + invitation RLS tx
	renterRepo  rentalDomain.RenterProfileRepository // for LookupInvitationTenant (RLS bypass)
	userRepo    sharedRepos.UserRepository           // nil if not configured
	roleRepo    sharedRepos.RoleRepository           // nil if not configured
	authService *authServices.AuthenticationService  // nil if not configured
	logger      domain.Logger

	// statementService backs GET /renters/:id/account-statement (Renter
	// Account Statement, build-order step 2). Optional — nil when not wired
	// (the endpoint then 500s rather than silently degrading, matching the
	// "fail loud on missing module deps" convention).
	statementService *services.RenterAccountStatementService

	// documentService backs GET /renters/:id/account-statement/preview — the
	// no-persist HTML preview of the Renter Account Statement. Optional —
	// nil when not wired (the endpoint then 503s rather than silently
	// degrading).
	documentService *documentsServices.DocumentGenerationService
}

// SetAccountStatementService wires the computed Renter Account Statement
// service (docs/proposals/agency/renter-statements-and-document-culture.md
// §4/§6, build order step 2) onto the agency renter-profile endpoints.
func (h *RenterProfileHandler) SetAccountStatementService(svc *services.RenterAccountStatementService) {
	h.statementService = svc
}

// SetDocumentService wires the DocumentGenerationService used to render the
// no-persist HTML preview of the Renter Account Statement
// (GET /renters/:id/account-statement/preview). Mirrors how InvoiceService
// holds its own documentService for invoice previews.
func (h *RenterProfileHandler) SetDocumentService(svc *documentsServices.DocumentGenerationService) {
	h.documentService = svc
}

func getTenantIDFromContext(c *gin.Context) (domain.ID, error) {
	tenantVal, ok := c.Get("tenant_id")
	if !ok {
		return domain.ID{}, fmt.Errorf("tenant_id not found in context")
	}
	return presentation.ParseIDFromContext(tenantVal)
}

func getUserIDFromContext(c *gin.Context) (domain.ID, error) {
	userVal, ok := c.Get("user_id")
	if !ok {
		return domain.ID{}, fmt.Errorf("user_id not found in context")
	}
	return presentation.ParseIDFromContext(userVal)
}

// rebindPositional rewrites `?` placeholders to pgx's $N positional form.
func rebindPositional(sql string) string {
	out := ""
	n := 0
	for _, r := range sql {
		if r == '?' {
			n++
			out += fmt.Sprintf("$%d", n)
		} else {
			out += string(r)
		}
	}
	return out
}

func NewRenterProfileHandler(renterProfileService *services.RenterProfileService, invoiceService *financialServices.InvoiceService, propertyService rentalInterfaces.PropertyServiceInterface) *RenterProfileHandler {
	return &RenterProfileHandler{
		renterProfileService: renterProfileService,
		invoiceService:       invoiceService,
		propertyService:      propertyService,
	}
}

// SetInvitationService sets the invitation service for handling renter portal invitations
// This is optional and can be configured after handler creation
func (h *RenterProfileHandler) SetInvitationService(invitationService services.RenterInvitationService) {
	h.invitationService = invitationService
}

// SetPublicInvitationDeps configures the dependencies required to serve the public
// renter invitation accept endpoint (user account creation + JWT issuance).
func (h *RenterProfileHandler) SetPublicInvitationDeps(
	pool *pgxpool.Pool,
	renterRepo rentalDomain.RenterProfileRepository,
	userRepo sharedRepos.UserRepository,
	roleRepo sharedRepos.RoleRepository,
	authService *authServices.AuthenticationService,
	logger domain.Logger,
) {
	h.pool = pool
	h.renterRepo = renterRepo
	h.userRepo = userRepo
	h.roleRepo = roleRepo
	h.authService = authService
	h.logger = logger
}

// ListRenterProfiles lists renter profiles with pagination
// @Summary List renter profiles
// @Description Get a paginated list of renter profiles
// @Tags Renter Profiles
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} services.RenterProfilesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters [get]
// renterFilterConfig is the allowlist for GET /renters, parsed by the shared
// generic query framework (internal/shared/query, API simplification item 9).
// It covers exactly what the ListWithFilters repo path supports: equality
// filters + free-text search. The richer criteria that POST /renters/search
// accepts (income/date ranges, name parts) land on the GET when needed — no
// client uses the POST. See docs/proposals/api-simplification/generic-query-filtering.md.
var renterFilterConfig = query.FilterConfig{
	Fields: map[string]query.FieldConfig{
		"status":                 {Column: "status", Type: query.TypeString, Ops: []query.Operator{query.OpEq}},
		"type":                   {Column: "renter_type", Type: query.TypeEnum, Ops: []query.Operator{query.OpEq}, EnumValues: []string{"individual", "company", "association", "government"}},
		"verification_status":    {Column: "verification_status", Type: query.TypeString, Ops: []query.Operator{query.OpEq}},
		"id_verification_status": {Column: "id_verification_status", Type: query.TypeString, Ops: []query.Operator{query.OpEq}},
	},
	// Free-text search columns are documented here; the repo owns the ILIKE. Non-empty so `q` is accepted.
	SearchColumns: []string{"first_name", "last_name", "company_name", "email", "phone", "renter_code"},
	// No Sortable: the list is always ordered created_at DESC (parity with the prior GORM path).
	DefaultSort: "created_at DESC",
}

// renterFiltersFromQuery translates the parsed generic query into the typed
// RenterListFilters the service/repo expects. Values are already validated by
// query.Parse against renterFilterConfig.
func renterFiltersFromQuery(q query.ListQuery) *rentalDomain.RenterListFilters {
	filters := &rentalDomain.RenterListFilters{Search: q.Search}
	for _, f := range q.Filters {
		v := fmt.Sprintf("%v", f.Value)
		switch f.Column {
		case "status":
			filters.Status = v
		case "renter_type":
			filters.Type = v
		case "verification_status":
			filters.VerificationStatus = v
		case "id_verification_status":
			filters.IDVerificationStatus = v
		}
	}
	return filters
}

// derefStr safely dereferences a *string, returning "" if nil.
func derefStr(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

// ===== INVITATION ENDPOINTS =====

// AcceptRenterInvitationRequest represents the request body for accepting an invitation
type AcceptRenterInvitationRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// PublicAcceptRenterInvitationRequest is the request body for the public
// renter invitation accept endpoint.
type PublicAcceptRenterInvitationRequest struct {
	Token             string `json:"token" binding:"required"`
	FirstName         string `json:"first_name" binding:"required"`
	LastName          string `json:"last_name" binding:"required"`
	Password          string `json:"password" binding:"required"`
	PreferredLanguage string `json:"preferred_language"`
}
