package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	sharedDB "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/query"
)

// ExportLeasesCSV exports leases as a denormalised CSV bundle.
// Supports include_owner, include_legacy_ids (permission-gated), active_only, status, property_id.
// @Summary Export leases to CSV
// @Description Export all leases as a denormalised CSV bundle (lease + renter + property + unit + optional owner + optional legacy IDs).
// @Tags Leases
// @Produce text/csv
// @Param status query string false "Filter by status (draft, active, expired, terminated, renewed)"
// @Param active_only query bool false "Shorthand for status=active; ignored if status is set"
// @Param property_id query string false "Filter by property UUID"
// @Param include_renter query bool false "Include renter columns (default true)"
// @Param include_property query bool false "Include property + unit columns (default true)"
// @Param include_owner query bool false "Include owner columns via properties.owner_id (default false)"
// @Param include_legacy_ids query bool false "Include legacy_*_id columns; requires tenant.bulk_import permission (default false)"
// @Success 200 {file} file "CSV file download"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/export [get]
func (h *LeaseHandler) ExportLeasesCSV(c *gin.Context) {
	// 1. Tenant context
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}
	tenantID, err := presentation.ParseIDFromContext(tenantIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid tenant ID", err)
		return
	}

	// 2. Query params — read early so permission check can inspect include_legacy_ids
	statusParam := c.Query("status")
	activeOnly := c.DefaultQuery("active_only", "false") == "true"
	propertyIDParam := c.Query("property_id")
	includeRenter := c.DefaultQuery("include_renter", "true") == "true"
	includeProperty := c.DefaultQuery("include_property", "true") == "true"
	includeOwner := c.DefaultQuery("include_owner", "false") == "true"
	includeLegacyIDs := c.DefaultQuery("include_legacy_ids", "false") == "true"

	// 3. Permission gate: include_legacy_ids requires tenant.bulk_import.
	// Checked BEFORE the db-nil guard so 403 always takes precedence over 500.
	if includeLegacyIDs {
		hasBulkImport := h.userHasBulkImportPermission(c)
		if !hasBulkImport {
			presentation.SendErrorResponse(c, http.StatusForbidden,
				"include_legacy_ids requires the tenant.bulk_import permission", nil)
			return
		}
	}

	if h.pool == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Export database not available", nil)
		return
	}

	// 4. Resolve status filter: status wins over active_only if both are set
	effectiveStatus := statusParam
	if effectiveStatus == "" && activeOnly {
		effectiveStatus = "active"
	}

	// 5. Build query args
	args := []interface{}{tenantID.String()}
	whereClauses := []string{"l.tenant_id = ?", "l.deleted_at IS NULL"}

	if effectiveStatus != "" {
		// Only bind the enum column when the caller actually supplied a status value.
		// Binding an empty string against rental.lease_status causes a Postgres enum
		// error: "invalid input value for enum rental.lease_status: \"\"".
		whereClauses = append(whereClauses, "l.status::text = ?")
		args = append(args, effectiveStatus)
	}
	if propertyIDParam != "" {
		// Same guard: skip the clause entirely when the caller didn't supply a value.
		whereClauses = append(whereClauses, "l.property_id::text = ?")
		args = append(args, propertyIDParam)
	}

	whereSQL := "WHERE " + joinStrings(whereClauses, " AND ")

	// 6. Owner JOIN (only materialised when include_owner=true to avoid unnecessary cost)
	ownerJoin := ""
	ownerSelectCols := ""
	if includeOwner || includeLegacyIDs {
		// We always JOIN owner when legacy IDs are requested because legacy_owner_id lives there
		ownerJoin = "LEFT JOIN owner.owners o ON o.id = p.owner_id"
		ownerSelectCols = `,
			COALESCE(o.id::text, '')   AS owner_id,
			COALESCE(o.owner_code, '') AS owner_code,
			CASE
				WHEN o.owner_type IN ('individual', 'individual_enterprise')
				THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
				ELSE COALESCE(o.company_name, '')
			END                        AS owner_name,
			COALESCE(o.email, '')      AS owner_email,
			COALESCE(o.owner_type, '') AS owner_type`
	}

	// 7. Legacy ID expressions (only when include_legacy_ids=true)
	legacySelectCols := ""
	if includeLegacyIDs {
		// legacy_unit_id is read from the LEASE (not the unit) because the
		// legacy data has many-to-one relationships between legacy unit IDs and
		// physical units — see legacy_combo_import_processor.persistLeaseMetadata.
		legacySelectCols = `,
			COALESCE(l.metadata->>'legacy_lease_id', '')           AS legacy_lease_id,
			COALESCE(l.metadata->>'legacy_lease_number', '')       AS legacy_lease_number,
			COALESCE(r.metadata->>'legacy_renter_id', '')          AS legacy_renter_id,
			COALESCE(p.import_metadata->>'legacy_property_id', '') AS legacy_property_id,
			COALESCE(l.metadata->>'legacy_unit_id', '')            AS legacy_unit_id,
			COALESCE(o.metadata->>'legacy_owner_id', '')           AS legacy_owner_id`
	}

	querySQL := fmt.Sprintf(`
SELECT
    l.id::text                                           AS lease_id,
    COALESCE(l.lease_number, '')                         AS lease_number,
    COALESCE(l.status::text, '')                         AS status,
    COALESCE(l.lease_type::text, '')                     AS lease_type,
    COALESCE(l.start_date::text, '')                     AS start_date,
    COALESCE(l.end_date::text, '')                       AS end_date,
    COALESCE(l.signed_at::text, '')                      AS signed_date,
    COALESCE(l.move_in_date::text, '')                   AS move_in_date,
    COALESCE((l.monthly_rent->>'amount'), '0')           AS monthly_rent,
    COALESCE(l.monthly_rent->>'currency', 'XOF')         AS currency,
    COALESCE((l.security_deposit->>'amount'), '0')       AS security_deposit,
    COALESCE(l.created_at::text, '')                     AS created_at,
    -- Renter
    COALESCE(r.id::text, '')         AS renter_id,
    COALESCE(r.renter_code, '')      AS renter_code,
    TRIM(BOTH ' ' FROM
        CASE
            WHEN r.renter_type NOT IN ('individual', 'individual_enterprise')
            THEN COALESCE(r.company_name, '')
            ELSE COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')
        END
    )                                AS renter_name,
    COALESCE(r.email, '')            AS renter_email,
    COALESCE(r.phone, '')            AS renter_phone,
    COALESCE(r.renter_type, '')      AS renter_type,
    -- Property + Unit
    COALESCE(p.id::text, '')         AS property_id,
    COALESCE(p.property_code, '')    AS property_code,
    COALESCE(p.title, '')            AS property_name,
    COALESCE(p.address->>'street', '') AS property_address,
    COALESCE(u.id::text, '')         AS unit_id,
    COALESCE(u.unit_number, '')      AS unit_number
    %s
    %s
FROM rental.leases l
LEFT JOIN rental.renters r        ON r.id = l.renter_id
LEFT JOIN property.properties p   ON p.id = l.property_id
LEFT JOIN property.units u        ON u.id = l.unit_id
%s
%s
ORDER BY l.created_at DESC
LIMIT 10000`,
		ownerSelectCols,
		legacySelectCols,
		ownerJoin,
		whereSQL,
	)

	// 8. Execute raw query via sql.Rows so we can scan dynamic columns into maps.
	// GORM v2 cannot Scan() into []map[string]interface{} — it requires concrete structs.
	// Using db.Raw(...).Rows() gives us a *sql.Rows that supports column-name-driven scanning.
	// Runs inside a tenant-scoped pgx tx (RLS); every column is cast to ::text.
	// Execute via pgx on the pilot pool inside a tenant-scoped tx (RLS). Every
	// selected column is cast to ::text in the query, so pgx returns strings —
	// scanned dynamically via Values()/FieldDescriptions() into column maps.
	type rawRow map[string]interface{}
	var rawRows []rawRow
	if err := sharedDB.RunInTenantTx(c.Request.Context(), h.pool, tenantID.String(), "", func(ctx context.Context, tx pgx.Tx) error {
		pgxRows, qErr := tx.Query(ctx, rebindPositional(querySQL), args...)
		if qErr != nil {
			return qErr
		}
		defer pgxRows.Close()
		fds := pgxRows.FieldDescriptions()
		for pgxRows.Next() {
			vals, vErr := pgxRows.Values()
			if vErr != nil {
				return vErr
			}
			row := make(rawRow, len(fds))
			for i, fd := range fds {
				row[fd.Name] = vals[i]
			}
			rawRows = append(rawRows, row)
		}
		return pgxRows.Err()
	}); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to export leases", err)
		return
	}

	// 9. Build CSV
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Headers — assembled in the same order as the SELECT
	headers := []string{
		"lease_id", "lease_number", "status", "lease_type",
		"start_date", "end_date", "signed_date", "move_in_date",
		"monthly_rent", "currency", "security_deposit", "created_at",
	}
	if includeRenter {
		headers = append(headers, "renter_id", "renter_code", "renter_name",
			"renter_email", "renter_phone", "renter_type")
	}
	if includeProperty {
		headers = append(headers, "property_id", "property_code", "property_name",
			"property_address", "unit_id", "unit_number")
	}
	if includeOwner {
		headers = append(headers, "owner_id", "owner_code", "owner_name",
			"owner_email", "owner_type")
	}
	if includeLegacyIDs {
		headers = append(headers, "legacy_lease_id", "legacy_lease_number",
			"legacy_renter_id", "legacy_property_id", "legacy_unit_id", "legacy_owner_id")
	}
	_ = w.Write(headers)

	// Data rows
	for _, row := range rawRows {
		cols := []string{
			strVal(row["lease_id"]),
			strVal(row["lease_number"]),
			strVal(row["status"]),
			strVal(row["lease_type"]),
			strVal(row["start_date"]),
			strVal(row["end_date"]),
			strVal(row["signed_date"]),
			strVal(row["move_in_date"]),
			strVal(row["monthly_rent"]),
			strVal(row["currency"]),
			strVal(row["security_deposit"]),
			strVal(row["created_at"]),
		}
		if includeRenter {
			cols = append(cols,
				strVal(row["renter_id"]),
				strVal(row["renter_code"]),
				strVal(row["renter_name"]),
				strVal(row["renter_email"]),
				strVal(row["renter_phone"]),
				strVal(row["renter_type"]),
			)
		}
		if includeProperty {
			cols = append(cols,
				strVal(row["property_id"]),
				strVal(row["property_code"]),
				strVal(row["property_name"]),
				strVal(row["property_address"]),
				strVal(row["unit_id"]),
				strVal(row["unit_number"]),
			)
		}
		if includeOwner {
			cols = append(cols,
				strVal(row["owner_id"]),
				strVal(row["owner_code"]),
				strVal(row["owner_name"]),
				strVal(row["owner_email"]),
				strVal(row["owner_type"]),
			)
		}
		if includeLegacyIDs {
			cols = append(cols,
				strVal(row["legacy_lease_id"]),
				strVal(row["legacy_lease_number"]),
				strVal(row["legacy_renter_id"]),
				strVal(row["legacy_property_id"]),
				strVal(row["legacy_unit_id"]),
				strVal(row["legacy_owner_id"]),
			)
		}
		_ = w.Write(cols)
	}
	w.Flush()

	filename := fmt.Sprintf("leases_export_%s.csv", time.Now().Format("2006-01-02"))
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "text/csv", buf.Bytes())
}

// CreateLease creates a new lease
// @Summary Create a new lease
// @Description Create a new lease agreement in the system
// @Tags Leases
// @Accept json
// @Produce json
// @Param lease body services.CreateLeaseRequest true "Lease data"
// @Success 201 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases [post]
func (h *LeaseHandler) CreateLease(c *gin.Context) {
	var req services.CreateLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// --- New Lease party orchestration ---
	// Mutually-exclusive party contexts. existing-renter (RenterID) flows straight
	// through to CreateLease; new-party-inline creates the renter first; approved-
	// prospect converts the prospect (reusing its draft lease, or a fresh one).
	modes := 0
	if req.RenterID != nil {
		modes++
	}
	if req.NewRenter != nil {
		modes++
	}
	if req.ProspectID != nil {
		modes++
	}
	if modes > 1 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Provide only one of renter_id, new_renter, or prospect_id", nil)
		return
	}

	if req.ProspectID != nil {
		resp, pErr := h.createLeaseFromProspect(c.Request.Context(), req, tenantIDParsed, userIDParsed)
		if pErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to create lease from prospect", pErr)
			return
		}
		presentation.SendSuccessResponse(c, http.StatusCreated, "Lease created", resp)
		return
	}

	if req.NewRenter != nil {
		if h.renterService == nil {
			presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Inline renter creation is not available", nil)
			return
		}
		newRenterReq := *req.NewRenter
		// Born Upcoming unless the lease is being created already-active (e.g.
		// grandfathered imports explicitly set status=active). Conversion ≠
		// activation: RenterStatusEventHandler promotes to Active on
		// rental.lease.activated (see §8.5 of the lease-activation-flow design).
		newRenterReq.BornUpcoming = req.Status != rentalDomain.LeaseStatusActive
		rp, rErr := h.renterService.CreateRenterProfile(c.Request.Context(), newRenterReq, tenantIDParsed, userIDParsed)
		if rErr != nil {
			// A category, legal form or tax number the agency's country refuses answers with its code.
			if sendRenterInputError(c, rErr) {
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to create renter", rErr)
			return
		}
		rid := rp.RenterProfile.ID
		req.RenterID = &rid
		req.NewRenter = nil
	}

	response, err := h.leaseService.CreateLease(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to create lease"

		// Handle specific business logic errors
		switch err {
		case services.ErrPropertyAlreadyLeased:
			statusCode = http.StatusConflict
			message = "Property is already leased"
		case services.ErrInvalidLeaseData:
			statusCode = http.StatusBadRequest
			message = "Invalid lease data"
		case services.ErrNoRentalEngagement:
			statusCode = http.StatusBadRequest
			message = "no_rental_engagement"
		case services.ErrCannotAttachLiveLeaseToClosedEngagement:
			statusCode = http.StatusBadRequest
			message = "lease_engagement_state_mismatch"
		case services.ErrLeaseEngagementNotForProperty:
			statusCode = http.StatusBadRequest
			message = "lease_engagement_property_mismatch"
		// Kept for any other code path that may still surface the deprecated sentinel.
		case services.ErrNoActiveRentalEngagement:
			statusCode = http.StatusBadRequest
			message = "no_rental_engagement"
		}

		if sendFirstPaymentInputsError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Lease created successfully", response)
}

// GetLease retrieves a lease by ID
// @Summary Get lease by ID
// @Description Get a specific lease by its ID
// @Tags Leases
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id} [get]
func (h *LeaseHandler) GetLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.GetLease(c.Request.Context(), leaseID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve lease"

		if err == services.ErrLeaseNotFound {
			statusCode = http.StatusNotFound
			message = "Lease not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateLease updates a lease
// @Summary Update lease
// @Description Update lease details
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param lease body services.UpdateLeaseRequest true "Updated lease data"
// @Failure 410 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id} [put]
// Deprecated: Removed. This endpoint silently dropped most editable fields
// (F6 in docs/implementation/agency/workflows/temporal-io-pilot/FOLLOW-UPS.md).
// It now returns 410 Gone — use PATCH /rental/leases/{id} (partial update with
// full field coverage) instead. Sunset was 2026-08-07.
func (h *LeaseHandler) UpdateLease(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    "Fri, 07 Aug 2026 00:00:00 GMT",
		Successor: "/api/v1/rental/leases/:id",
		Message:   "Use PATCH /api/v1/rental/leases/:id (partial update with full field coverage)",
	})
}

// PatchLease applies a partial update OR state transition to a lease.
//
// Two modes, mutually exclusive within a single request:
//
//  1. Field update — body has no `action`. Any non-nil field is applied.
//  2. State transition — body has `action: "sign|activate|terminate|cancel|renew"`.
//     Action-specific payload fields are consumed; field-update fields rejected.
//
// Replaces the broken PUT (F6) AND the 5 legacy per-action POSTs (F7).
//
// @Summary Partial-update a lease OR apply a state transition
// @Description Single PATCH dispatcher replacing the legacy PUT + per-action POSTs.
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param lease body services.PatchLeaseRequest true "Field updates OR { action: ... } transition payload"
// @Success 200 {object} presentation.SuccessResponse{data=services.LeaseResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id} [patch]
func (h *LeaseHandler) PatchLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	// Bind with DisallowUnknownFields so callers get a useful error instead
	// of a silent no-op when they typo a key (e.g. {"rent":12345} when the
	// real field is "monthly_rent"). Gin's default ShouldBindJSON tolerates
	// unknown keys, which produced "Lease updated successfully" responses
	// that didn't actually update anything.
	req, decodeErr := decodePatchLeaseRequest(c.Request.Body)
	if decodeErr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"LEASE_INVALID_PAYLOAD", decodeErr.Error(), decodeErr)
		return
	}

	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := coerceID(tenantIDValue)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID, err := coerceID(userIDValue)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	// Dispatch — transition path takes precedence; field-update path is the
	// fallback when no `action` is present.
	if req.Action != nil {
		h.dispatchLeaseTransition(c, leaseID, req, tenantID, userID)
		return
	}

	response, err := h.leaseService.PatchLease(c.Request.Context(), leaseID, req, tenantID, userID)
	if err != nil {
		if err == services.ErrLeaseNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
			return
		}
		if sendFirstPaymentInputsError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to update lease", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Lease updated successfully", response)
}

// ListLeases lists leases with pagination and filtering
// @Summary List leases
// @Description Get paginated list of leases with optional filters (shared generic query framework). Returns enriched lease data including property_name, property_code, and renter_name.
// @Tags Leases
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Filter by status, e.g. status=active or status=in:active,pending"
// @Param property_id query string false "Filter by property ID (UUID)"
// @Param renter_id query string false "Filter by renter ID (includes lease parties)"
// @Param renter_code query string false "Filter by renter code (includes lease parties)"
// @Param expiring_in_days query int false "Filter to active leases ending within the next N days (end_date >= today AND end_date <= today+N, bounded — excludes already-expired leases)"
// @Param needs_attention query bool false "Filter to leases needing attention: (status=active AND ending within 60 days) OR status=draft"
// @Param q query string false "Free-text search across lease number, property name/code, renter name/email"
// @Param sort query string false "Sort, e.g. sort=start_date:desc,created_at (fields: lease_number,start_date,end_date,rent_amount,status,property_name,renter_name,created_at)"
// @Success 200 {object} services.LeasesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases [get]
func (h *LeaseHandler) ListLeases(c *gin.Context) {
	q, err := query.Parse(c, leaseFilterConfig)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_QUERY", err.Error(), nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	filters := leaseFiltersFromQuery(q)

	response, err := h.leaseService.ListLeasesWithFilters(c.Request.Context(), tenantIDParsed, filters, q.Pagination.Page, q.Pagination.PageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list leases", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Leases retrieved successfully", response.Leases, response.Total, q.Pagination.Page, q.Pagination.PageSize)
}

// GetActiveLeases retrieves all active leases
// @Summary Get active leases
// @Description Get all active leases for the tenant
// @Tags Leases
// @Produce json
// @Success 200 {object} services.LeasesResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/active [get]
func (h *LeaseHandler) GetActiveLeases(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.GetActiveLeases(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get active leases", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetLeaseStats returns tenant-wide lease KPI counts, independent of
// pagination: total, active, draft, expiring_soon (active leases ending
// within the next 60 days — the same bounded window as
// GET /leases?expiring_in_days=60 and ?needs_attention=true), expired,
// terminated.
// @Summary Get lease KPI counts
// @Description Tenant-wide lease counts (total/active/draft/expiring_soon/expired/terminated). expiring_soon uses a bounded 60-day window (end_date >= today AND end_date <= today+60d, status=active), matching the expiring_in_days/needs_attention list filters.
// @Tags Leases
// @Produce json
// @Success 200 {object} rentalDomain.LeaseStats
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/stats [get]
func (h *LeaseHandler) GetLeaseStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	stats, err := h.leaseService.GetLeaseStats(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get lease stats", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease stats retrieved successfully", stats)
}

// GetExpiringLeases retrieves leases expiring within specified days
// @Summary Get expiring leases
// @Description Get leases expiring within specified number of days
// @Tags Leases
// @Produce json
// @Param days query int false "Days within which leases expire" default(30)
// @Success 200 {object} services.LeasesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/expiring [get]
func (h *LeaseHandler) GetExpiringLeases(c *gin.Context) {
	// Parse days parameter
	days := 30
	if daysStr := c.Query("days"); daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.GetExpiringLeases(c.Request.Context(), tenantIDParsed, days)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get expiring leases", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SearchLeases searches leases based on criteria
// @Summary Search leases
// @Description Search leases using various criteria
// @Tags Leases
// @Accept json
// @Produce json
// @Param criteria body rentalDomain.LeaseSearchCriteria true "Search criteria"
// @Success 200 {object} services.LeasesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/search [post]
func (h *LeaseHandler) SearchLeases(c *gin.Context) {
	var criteria rentalDomain.LeaseSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	response, err := h.leaseService.SearchLeases(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search leases", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// sendFirstPaymentInputsError maps an INVALID_FIRST_PAYMENT_INPUTS domain error, a renter withholding one
// or an unknown new renter category to a coded 400 (the UI localizes the code). Reports whether it
// responded.
func sendFirstPaymentInputsError(c *gin.Context, err error) bool {
	var de *domain.DomainError
	if errors.As(err, &de) && (de.Type == "INVALID_FIRST_PAYMENT_INPUTS" ||
		de.Type == rentalDomain.ErrCodeRentWithholdingNotAllowed || de.Type == rentalDomain.ErrCodeRentWithholdingInvalidDate ||
		de.Type == rentalDomain.ErrCodeRentWithholdingNeedsTaxNumber ||
		de.Type == domain.ErrCodeInvalidPartyCategory || de.Type == domain.ErrCodeInvalidLegalForm || de.Type == domain.ErrCodeInvalidPostalAddress ||
		de.Type == customizations.ErrCodeInvalidTaxNumber) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
		return true
	}
	return false
}
