package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/query"
)

type LeaseHandler struct {
	leaseService *services.LeaseService
	pool         *pgxpool.Pool                      // optional; required for ExportLeasesCSV raw-SQL join
	authzService *authServices.AuthorizationService // optional; powers the real tenant:bulk_import permission check
	// New Lease orchestration deps (optional; wired in bootstrap). renterService
	// creates the inline party (new-party-inline); prospectService converts an
	// approved prospect (approved-prospect). existing-renter needs neither.
	renterService   *services.RenterProfileService
	prospectService *services.ProspectService
}

func NewLeaseHandler(leaseService *services.LeaseService) *LeaseHandler {
	return &LeaseHandler{
		leaseService: leaseService,
	}
}

// SetPool wires the pilot pgx pool so ExportLeasesCSV can run its multi-table
// JOIN query directly. Call this from the bootstrap module after construction.
func (h *LeaseHandler) SetPool(pool *pgxpool.Pool) {
	h.pool = pool
}

// SetRenterService wires the renter service for the New-Lease "new-party-inline"
// context (create the renter, then the lease). Call from bootstrap.
func (h *LeaseHandler) SetRenterService(s *services.RenterProfileService) {
	h.renterService = s
}

// SetProspectService wires the prospect service for the New-Lease
// "approved-prospect" context (convert the prospect, reusing its draft lease).
// Call from bootstrap.
func (h *LeaseHandler) SetProspectService(s *services.ProspectService) {
	h.prospectService = s
}

// SetAuthzService wires the authorization service so userHasBulkImportPermission
// can do a proper RBAC check against the tenant:bulk_import permission instead
// of the legacy role-slug allowlist (Bug #461 Step C). When unset the handler
// falls back to the slug allowlist for backward compatibility with tests.
func (h *LeaseHandler) SetAuthzService(authzService *authServices.AuthorizationService) {
	h.authzService = authzService
}

// leaseExportRow holds one row of the denormalised lease export CSV.
// Field names intentionally mirror the CSV column headers.
type leaseExportRow struct {
	// Core lease
	LeaseID             string
	LeaseNumber         string
	Status              string
	LeaseType           string
	StartDate           string
	EndDate             string
	SignedDate          string
	MoveInDate          string
	MonthlyRent         string
	Currency            string
	SecurityDeposit     string
	TotalMonthlyCharges string
	PaymentDay          string
	PaymentFrequency    string
	GracePeriodDays     string
	LateFeePercentage   string
	AutoRenewal         string
	TerminationDate     string
	TerminationReason   string
	CreatedAt           string
	// Renter
	RenterID    string
	RenterCode  string
	RenterName  string
	RenterEmail string
	RenterPhone string
	RenterType  string
	// Property
	PropertyID      string
	PropertyCode    string
	PropertyName    string
	PropertyAddress string
	UnitID          string
	UnitNumber      string
	// Owner (optional)
	OwnerID    string
	OwnerCode  string
	OwnerName  string
	OwnerEmail string
	OwnerType  string
	// Legacy IDs (optional, gated on tenant.bulk_import)
	LegacyLeaseID     string
	LegacyLeaseNumber string
	LegacyRenterID    string
	LegacyPropertyID  string
	LegacyUnitID      string
	LegacyOwnerID     string
}

// hasBulkImportSlug is a legacy role-slug allowlist kept ONLY as a fallback
// when SetAuthzService has not been called (test harnesses). Production code
// goes through the RBAC path in userHasBulkImportPermission instead. New code
// must not depend on this — see Bug #461 Step C for the migration to a real
// tenant:bulk_import permission.
func hasBulkImportSlug(slug string) bool {
	switch slug {
	case "sysadmin", "admin",
		"agency_owner",
		"agency_admin", "agency_administrator",
		"platform_administrator", "platform_admin":
		return true
	}
	return false
}

// userHasBulkImportPermission checks whether the authenticated user has the
// tenant:bulk_import permission.
//
// Preferred path (Bug #461 Step C): delegate to AuthorizationService.CanAccessResource
// which walks role_permissions and honours wildcards consistently with the
// rest of the codebase. Falls back to the legacy role-slug allowlist
// (hasBulkImportSlug) only when authzService isn't wired — used by tests and
// transitional environments.
func (h *LeaseHandler) userHasBulkImportPermission(c *gin.Context) bool {
	if h.authzService != nil {
		if userVal, ok := c.Get("user_id"); ok {
			if userID, err := presentation.ParseIDFromContext(userVal); err == nil {
				allowed, checkErr := h.authzService.CanAccessResource(
					c.Request.Context(), userID, "tenant", "bulk_import",
				)
				if checkErr == nil {
					return allowed
				}
				// Fall through to slug-based check on RBAC error so a transient
				// DB failure doesn't surprise-block a legitimate ops user.
			}
		}
	}

	// Fallback: legacy slug allowlist (test contexts + unwired environments).
	if role, ok := c.Get("role"); ok {
		if roleStr, ok := role.(string); ok && hasBulkImportSlug(roleStr) {
			return true
		}
	}
	if rolesAny, ok := c.Get("roles"); ok {
		switch v := rolesAny.(type) {
		case []string:
			for _, r := range v {
				if hasBulkImportSlug(r) {
					return true
				}
			}
		case []interface{}:
			for _, r := range v {
				if rs, ok := r.(string); ok && hasBulkImportSlug(rs) {
					return true
				}
			}
		}
	}
	return false
}

// strVal converts any interface{} column value returned by GORM Raw to a string.
func strVal(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	default:
		return fmt.Sprintf("%v", s)
	}
}

// joinStrings joins strings with sep (avoids importing strings package
// when we already have it in the import; this avoids an unused import if caller
// has it — but since we do have it imported here, just use strings.Join below).
func joinStrings(parts []string, sep string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}

// dispatchLeaseTransition routes an action-bearing PATCH to the appropriate
// service method. Caller has already validated the request and resolved
// tenant + user. Mixed transition+edit bodies are rejected here so the
// service layer doesn't have to worry about it.
func (h *LeaseHandler) dispatchLeaseTransition(c *gin.Context, leaseID domain.ID, req services.PatchLeaseRequest, tenantID, userID domain.ID) {
	if req.HasFieldEdits() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"LEASE_BODY_MIXES_TRANSITION_AND_EDIT",
			"PATCH body must not mix `action` with field-update fields. Use one request per concern.",
			nil)
		return
	}

	ctx := c.Request.Context()
	var (
		response *services.LeaseResponse
		err      error
	)

	switch *req.Action {
	case "sign":
		if req.SignedContractURL == nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"LEASE_SIGN_MISSING_URL",
				"`signed_contract_url` is required for action=sign", nil)
			return
		}
		response, err = h.leaseService.SignLease(ctx, leaseID, services.SignLeaseRequest{
			SignedContractURL: *req.SignedContractURL,
		}, tenantID, userID)

	case "activate":
		response, err = h.leaseService.ActivateLease(ctx, leaseID, tenantID, userID)

	case "terminate":
		if req.Reason == nil || *req.Reason == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"LEASE_TERMINATE_MISSING_REASON",
				"`reason` is required for action=terminate", nil)
			return
		}
		if req.TerminationDate == nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"LEASE_TERMINATE_MISSING_DATE",
				"`termination_date` is required for action=terminate", nil)
			return
		}
		noticeDays := 0
		if req.NoticeDays != nil {
			noticeDays = *req.NoticeDays
		}
		response, err = h.leaseService.TerminateLease(ctx, leaseID, services.TerminateLeaseRequest{
			Reason:          *req.Reason,
			TerminationDate: *req.TerminationDate,
			NoticeDays:      noticeDays,
		}, tenantID, userID)

	case "cancel":
		if req.Reason == nil || *req.Reason == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"LEASE_CANCEL_MISSING_REASON",
				"`reason` is required for action=cancel", nil)
			return
		}
		response, err = h.leaseService.CancelLease(ctx, leaseID, services.CancelLeaseRequest{
			Reason: *req.Reason,
		}, tenantID, userID)

	case "renew":
		if req.NewEndDate == nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"LEASE_RENEW_MISSING_END_DATE",
				"`new_end_date` is required for action=renew", nil)
			return
		}
		response, err = h.leaseService.RenewLease(ctx, leaseID, services.RenewLeaseRequest{
			NewEndDate:     *req.NewEndDate,
			NewMonthlyRent: req.NewMonthlyRent,
			UpdatedTerms:   req.UpdatedTerms,
		}, tenantID, userID)

	case "convert_to_invoice_billing":
		response, err = h.leaseService.ConvertToInvoiceBilling(ctx, leaseID, tenantID, userID, req.BillingAnchorDate, req.OpeningBalance)

	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"LEASE_ACTION_UNKNOWN",
			fmt.Sprintf("Unknown action %q. Valid: sign | activate | terminate | cancel | renew | convert_to_invoice_billing", *req.Action),
			nil)
		return
	}

	if err != nil {
		if err == services.ErrLeaseNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		}
		// Same coded 409 as the legacy activate route: the UI explains that the first invoice must be paid.
		if errors.Is(err, rentalDomain.ErrLeaseFirstPaymentNotCollected) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"LEASE_FIRST_PAYMENT_NOT_COLLECTED",
				"Lease activation blocked by uncollected first payment", err)
			return
		}
		// Renewal needs the property's active rental engagement, like creation.
		switch {
		case errors.Is(err, services.ErrNoRentalEngagement):
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "NO_RENTAL_ENGAGEMENT",
				"The property has no rental engagement", err)
			return
		case errors.Is(err, services.ErrCannotAttachLiveLeaseToClosedEngagement):
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "LEASE_ENGAGEMENT_STATE_MISMATCH",
				"The property's rental engagement is not active", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("Failed to %s lease", *req.Action), err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK,
		fmt.Sprintf("Lease %s successful", *req.Action), response)
}

// coerceID is a small helper to handle the existing pattern where
// context values are sometimes domain.ID and sometimes string (depending
// on which middleware populated the context). Mirrors the inline switch
// used in UpdateLease/SignLease/etc. but centralised — eventually those
// should call this too.
func coerceID(v interface{}) (domain.ID, error) {
	switch t := v.(type) {
	case domain.ID:
		return t, nil
	case string:
		return domain.ParseID(t)
	default:
		return domain.ID{}, fmt.Errorf("unexpected context ID type %T", v)
	}
}

// leaseFilterConfig is the allowlist for GET /leases, parsed by the shared
// generic query framework (internal/shared/query, API simplification item 9).
// It intentionally covers exactly what the enriched ListWithFilters repo path
// supports today (equality filters + free-text + single-column sort); the richer
// range/landlord criteria that POST /leases/search accepts land on the GET when
// the leases repository moves to pgx. See
// docs/proposals/api-simplification/generic-query-filtering.md.
var leaseFilterConfig = query.FilterConfig{
	Fields: map[string]query.FieldConfig{
		"status": {
			Column: "status", Type: query.TypeEnum, Ops: []query.Operator{query.OpEq},
			EnumValues: []string{"draft", "pending", "active", "terminated", "expired", "renewed"},
		},
		"property_id":   {Column: "property_id", Type: query.TypeUUID, Ops: []query.Operator{query.OpEq}},
		"renter_id":     {Column: "renter_id", Type: query.TypeUUID, Ops: []query.Operator{query.OpEq}},
		"engagement_id": {Column: "engagement_id", Type: query.TypeUUID, Ops: []query.Operator{query.OpEq}},
		"renter_code":   {Column: "renter_code", Type: query.TypeString, Ops: []query.Operator{query.OpEq}},
		// expiring_in_days / needs_attention are dedicated int/bool params rather
		// than extending "status" (which is single-value OpEq/enum-only — it
		// can't express a date-bounded OR-with-draft predicate, and stuffing a
		// fake "expiring_soon"/"needs_attention" value into the status enum is
		// exactly the bug this replaces: the FE used to send status=expiring_soon,
		// a value no lease ever actually has). See leaseFiltersFromQuery and
		// buildLeaseWhere (lease_pgx_reader.go) for how these compose with
		// tenant scoping + pagination.
		"expiring_in_days": {Column: "expiring_in_days", Type: query.TypeInt, Ops: []query.Operator{query.OpEq}},
		"needs_attention":  {Column: "needs_attention", Type: query.TypeBool, Ops: []query.Operator{query.OpEq}},
	},
	// Sortable values are the tokens ListWithFilters understands (snake_case).
	Sortable: map[string]string{
		"lease_number":  "lease_number",
		"start_date":    "start_date",
		"end_date":      "end_date",
		"rent_amount":   "rent_amount",
		"status":        "status",
		"property_name": "property_name",
		"renter_name":   "renter_name",
		"created_at":    "created_at",
	},
	// Free-text search columns are documented here; the repo owns the actual
	// (multi-expression) ILIKE. Non-empty so `q` is accepted by the parser.
	SearchColumns: []string{"lease_number", "property_name", "property_code", "renter_name", "renter_email"},
	DefaultSort:   "created_at DESC",
}

// leaseFiltersFromQuery translates the parsed generic query into the typed
// LeaseListFilters the (still-GORM) service/repo expects. Returns nil when no
// filters/search/sort were supplied so the repo takes its default path. Every
// field/value here is already validated by query.Parse against leaseFilterConfig.
func leaseFiltersFromQuery(q query.ListQuery) *rentalDomain.LeaseListFilters {
	if len(q.Filters) == 0 && q.Search == "" && len(q.Sorts) == 0 {
		return nil
	}
	filters := &rentalDomain.LeaseListFilters{}
	if q.Search != "" {
		s := q.Search
		filters.Search = &s
	}
	if len(q.Sorts) > 0 {
		filters.SortBy = q.Sorts[0].Column
		if q.Sorts[0].Dir == "ASC" {
			filters.SortOrder = "asc"
		} else {
			filters.SortOrder = "desc"
		}
	}
	for _, f := range q.Filters {
		switch f.Column {
		case "status":
			v := fmt.Sprintf("%v", f.Value)
			filters.Status = &v
		case "property_id":
			if id, err := domain.ParseID(fmt.Sprintf("%v", f.Value)); err == nil {
				filters.PropertyID = &id
			}
		case "renter_id":
			if id, err := domain.ParseID(fmt.Sprintf("%v", f.Value)); err == nil {
				filters.RenterID = &id
			}
		case "engagement_id":
			if id, err := domain.ParseID(fmt.Sprintf("%v", f.Value)); err == nil {
				filters.EngagementID = &id
			}
		case "renter_code":
			v := fmt.Sprintf("%v", f.Value)
			filters.RenterCode = &v
		case "expiring_in_days":
			// query.Parse's TypeInt yields int64.
			if v, ok := f.Value.(int64); ok {
				n := int(v)
				filters.ExpiringInDays = &n
			}
		case "needs_attention":
			// query.Parse's TypeBool yields bool.
			if v, ok := f.Value.(bool); ok {
				filters.NeedsAttention = &v
			}
		}
	}
	return filters
}

// =====================================
// LeaseParty Management Handlers
// =====================================

// decodePatchLeaseRequest reads the request body into a PatchLeaseRequest with
// json.Decoder.DisallowUnknownFields() so unknown keys produce a helpful 400
// instead of a silent no-op. Translates the two failure modes operators
// actually hit (unknown field, wrong type) into messages that don't leak
// Go-internal type names; defers the full schema to the OpenAPI spec.
func decodePatchLeaseRequest(body interface{ Read(p []byte) (int, error) }) (services.PatchLeaseRequest, error) {
	var req services.PatchLeaseRequest
	raw, err := io.ReadAll(body)
	if err != nil {
		return req, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &typeErr):
			field := typeErr.Field
			if field == "" {
				// A type's own UnmarshalJSON (domain.Money) reports the error without the field it sits in.
				field = failingPatchField(raw)
			}
			// Prefer the field-name lookup — it knows about types whose
			// UnmarshalJSON uses anonymous structs (e.g. domain.Money) and
			// for which reflect.Type.Name() returns the empty string.
			expected := expectedShapeForField(field)
			if expected == "" {
				expected = friendlyTypeName(typeErr.Type)
			}
			return req, fmt.Errorf("field %q must be %s, got %s — see PATCH /rental/leases/{id} in the OpenAPI docs",
				field, expected, typeErr.Value)
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return req, fmt.Errorf("unknown field %q — see PATCH /rental/leases/{id} in the OpenAPI docs", field)
		case strings.Contains(err.Error(), "Time.UnmarshalJSON"):
			// time.Time's own UnmarshalJSON wraps its error so the decoder
			// never knows which field tripped. We can still hide the
			// Go-internal wording. Date fields on PatchLeaseRequest:
			// start_date, end_date, move_in_date, termination_date, new_end_date.
			return req, fmt.Errorf("date field must be an RFC3339 timestamp string (e.g. \"2026-06-12T00:00:00Z\") — see PATCH /rental/leases/{id} in the OpenAPI docs")
		default:
			return req, err
		}
	}
	return req, nil
}

// failingPatchField returns the top-level key of a PATCH body whose value does not decode, by decoding each key
// on its own; empty when none can be singled out.
func failingPatchField(raw []byte) string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return ""
	}
	for key, value := range fields {
		one, err := json.Marshal(map[string]json.RawMessage{key: value})
		if err != nil {
			continue
		}
		var probe services.PatchLeaseRequest
		var typeErr *json.UnmarshalTypeError
		if err := json.Unmarshal(one, &probe); errors.As(err, &typeErr) {
			return key
		}
	}
	return ""
}

// expectedShapeForField returns a human description of the expected JSON shape
// for a given PatchLeaseRequest field. Used when reflect can't tell us the
// type name — e.g. domain.Money decodes through an anonymous struct in its
// custom UnmarshalJSON, so json.UnmarshalTypeError.Type.Name() is empty.
// Empty return falls back to friendlyTypeName.
func expectedShapeForField(field string) string {
	switch field {
	case "monthly_rent", "security_deposit", "new_monthly_rent":
		return `a Money object {"amount": int64, "currency": "ISO 4217 code"}`
	case "property_id", "unit_id", "renter_id":
		return "a UUID string"
	case "start_date", "end_date", "move_in_date", "termination_date", "new_end_date":
		return "an RFC3339 timestamp string"
	case "lease_terms", "rental_conditions", "settings", "updated_terms":
		return "an object (see schema in OpenAPI docs)"
	case "notice_days":
		return "an integer"
	case "send_portal_invite":
		return "a boolean"
	case "action", "lease_type", "signed_contract_url", "reason", "contract_url":
		return "a string"
	}
	return ""
}

// friendlyTypeName returns a human-readable description of a Go type for use
// in JSON-decode error messages. Falls back to the lowercased type name for
// anything not explicitly recognised.
func friendlyTypeName(t reflect.Type) string {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch t.Name() {
	case "Money":
		return `a Money object {"amount": int64, "currency": "ISO 4217 code"}`
	case "ID":
		return "a UUID string"
	case "Time":
		return "an RFC3339 timestamp string"
	case "LeaseTerms", "RentalConditions", "LeaseSettings":
		return "an object (see schema in OpenAPI docs)"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "a number"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Slice, reflect.Array:
		return "an array"
	case reflect.Struct, reflect.Map:
		return "an object"
	}
	return strings.ToLower(t.Name())
}
