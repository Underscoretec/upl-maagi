package handlers

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	fileServices "maagi/internal/modules/files/application/services"
	"maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type MaintenanceRequestHandler struct {
	maintenanceRequestService *services.MaintenanceRequestService
	fileService               *fileServices.FileService
}

func NewMaintenanceRequestHandler(
	maintenanceRequestService *services.MaintenanceRequestService,
	fileService *fileServices.FileService,
) *MaintenanceRequestHandler {
	return &MaintenanceRequestHandler{
		maintenanceRequestService: maintenanceRequestService,
		fileService:               fileService,
	}
}

// listWithFilters handles filtered list requests, building search criteria directly from query params.
func (h *MaintenanceRequestHandler) listWithFilters(c *gin.Context, tenantID domain.ID, page, limit, offset int) {
	// Build search criteria
	criteria := maintenanceDomain.MaintenanceRequestSearchCriteria{
		TenantID: tenantID,
		Offset:   offset,
		Limit:    limit,
	}

	// Parse status filter (can be comma-separated)
	statusFilter := c.Query("status")
	if statusFilter != "" {
		statuses := strings.Split(statusFilter, ",")
		if len(statuses) == 1 {
			// Single status - use pointer field
			status := maintenanceDomain.MaintenanceRequestStatus(strings.TrimSpace(statuses[0]))
			criteria.Status = &status
		} else if len(statuses) > 1 {
			// Multiple statuses - use slice field with IN clause
			statusSlice := make([]maintenanceDomain.MaintenanceRequestStatus, 0, len(statuses))
			for _, s := range statuses {
				statusSlice = append(statusSlice, maintenanceDomain.MaintenanceRequestStatus(strings.TrimSpace(s)))
			}
			criteria.Statuses = statusSlice
		}
	}

	// Parse urgency/priority filter.
	// `priority` param takes precedence; `urgency` is the legacy alias.
	// urgency=emergency maps to EmergencyOnly rather than a priority level.
	urgencyFilter := c.Query("urgency")
	priorityFilter := c.Query("priority")
	isEmergency := c.Query("isEmergency")

	// Support isEmergency=true as alternative to urgency=emergency
	if isEmergency == "true" && urgencyFilter == "" {
		urgencyFilter = "emergency"
	}

	if priorityFilter != "" {
		priority := maintenanceDomain.MaintenancePriority(priorityFilter)
		criteria.Priority = &priority
	} else if urgencyFilter != "" {
		if urgencyFilter == "emergency" {
			criteria.EmergencyOnly = true
		} else {
			priority := maintenanceDomain.MaintenancePriority(urgencyFilter)
			criteria.Priority = &priority
		}
	}

	// Parse isOverdue filter
	if c.Query("isOverdue") == "true" {
		criteria.OverdueOnly = true
	}

	// Parse propertyId filter
	if propertyIDStr := c.Query("propertyId"); propertyIDStr != "" {
		propertyID, err := domain.ParseID(propertyIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid propertyId format", err)
			return
		}
		criteria.PropertyID = &propertyID
	}

	// Parse unitId filter
	if unitIDStr := c.Query("unitId"); unitIDStr != "" {
		unitID, err := domain.ParseID(unitIDStr)
		if err == nil {
			criteria.UnitID = &unitID
		}
	}

	// Parse category filter
	if categoryStr := c.Query("category"); categoryStr != "" {
		category := maintenanceDomain.MaintenanceCategory(categoryStr)
		criteria.Category = &category
	}

	// Parse search text
	if searchText := c.Query("search"); searchText != "" {
		criteria.SearchText = &searchText
	}

	// Parse sort parameters; frontend sends "reportedDate" which maps to "requested_at"
	if sortBy := c.Query("sortBy"); sortBy != "" {
		switch sortBy {
		case "reportedDate":
			criteria.SortBy = "requested_at"
		case "requested_at", "priority", "status", "completion_date":
			criteria.SortBy = sortBy
		default:
			criteria.SortBy = "requested_at"
		}
	}

	if sortOrder := c.Query("sortOrder"); sortOrder == "asc" || sortOrder == "desc" {
		criteria.SortOrder = sortOrder
	}

	responses, err := h.maintenanceRequestService.SearchMaintenanceRequests(c.Request.Context(), criteria)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	// Get the actual total count for filtered results (ignoring pagination)
	totalCount, err := h.maintenanceRequestService.SearchCountMaintenanceRequests(c.Request.Context(), criteria)
	if err != nil {
		// If count fails, fall back to response length
		totalCount = int64(len(responses))
	}
	totalInt := int(totalCount)
	totalPages := (totalInt + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}

	// Return properly structured paginated response per API guidelines
	presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance requests retrieved successfully", gin.H{
		"requests":     responses,
		"total":        totalInt,
		"page":         page,
		"limit":        limit,
		"total_pages":  totalPages,
		"has_next":     page < totalPages,
		"has_previous": page > 1,
	})
}

// parseFormDataRequest parses multipart form data into CreateMaintenanceRequestRequest
func (h *MaintenanceRequestHandler) parseFormDataRequest(c *gin.Context) (services.CreateMaintenanceRequestRequest, error) {
	return parseMaintenanceForm(c, true)
}

// parseMaintenanceForm is the shared multipart parser. requireRequestorType is
// false for the renter portal, where requestor_id/requestor_type are forced
// server-side from the auth context and any client value is ignored.
func parseMaintenanceForm(c *gin.Context, requireRequestorType bool) (services.CreateMaintenanceRequestRequest, error) {
	var req services.CreateMaintenanceRequestRequest

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil { // 32MB max memory
		return req, fmt.Errorf("failed to parse multipart form: %w", err)
	}

	form := c.Request.MultipartForm
	if form == nil {
		return req, fmt.Errorf("no form data found")
	}

	// Helper function to get form value
	getFormValue := func(key string) string {
		if values := form.Value[key]; len(values) > 0 {
			return values[0]
		}
		return ""
	}

	// Parse required fields
	propertyIDStr := getFormValue("property_id")
	if propertyIDStr == "" {
		return req, fmt.Errorf("property_id is required")
	}
	propertyID, err := domain.ParseID(propertyIDStr)
	if err != nil {
		return req, fmt.Errorf("invalid property_id: %w", err)
	}
	req.PropertyID = propertyID

	// requestor_id is optional in multipart — the handler sets it from the
	// authenticated user context if not provided (line 76-83 of CreateMaintenanceRequest)
	requestorIDStr := getFormValue("requestor_id")
	if requestorIDStr != "" {
		requestorID, err := domain.ParseID(requestorIDStr)
		if err != nil {
			return req, fmt.Errorf("invalid requestor_id: %w", err)
		}
		req.RequestorID = requestorID
	}

	// Parse requestor type
	requestorTypeStr := getFormValue("requestor_type")
	if requestorTypeStr == "" && requireRequestorType {
		return req, fmt.Errorf("requestor_type is required")
	}
	req.RequestorType = maintenanceDomain.RequestorType(requestorTypeStr)

	// Parse basic string fields
	req.Title = getFormValue("title")
	if req.Title == "" {
		return req, fmt.Errorf("title is required")
	}

	req.Description = getFormValue("description")
	if req.Description == "" {
		return req, fmt.Errorf("description is required")
	}

	// Parse category
	categoryStr := getFormValue("category")
	if categoryStr == "" {
		return req, fmt.Errorf("category is required")
	}
	req.Category = maintenanceDomain.MaintenanceCategory(categoryStr)

	// Parse priority
	priorityStr := getFormValue("priority")
	if priorityStr == "" {
		return req, fmt.Errorf("priority is required")
	}
	req.Priority = maintenanceDomain.MaintenancePriority(priorityStr)

	// Parse optional fields
	req.Location = getFormValue("location")
	req.AccessInstructions = getFormValue("access_instructions")

	// Parse unit ID for multi-unit properties
	unitIDStr := getFormValue("unit_id")
	if unitIDStr != "" {
		unitID, err := domain.ParseID(unitIDStr)
		if err != nil {
			return req, fmt.Errorf("invalid unit_id: %w", err)
		}
		req.UnitID = &unitID
	}

	// Parse location type (unit, common_area, exterior, building_system)
	locationTypeStr := getFormValue("location_type")
	if locationTypeStr != "" {
		req.LocationType = maintenanceDomain.LocationType(locationTypeStr)
	}

	// Parse cost allocation (owner, tenant, shared, hoa)
	costAllocationStr := getFormValue("cost_allocation")
	if costAllocationStr != "" {
		req.CostAllocation = maintenanceDomain.CostAllocation(costAllocationStr)
	}

	// Parse contact info (JSON string)
	contactInfoStr := getFormValue("contact_info")
	if contactInfoStr != "" {
		var contactInfo maintenanceDomain.RequestorContactInfo
		if err := json.Unmarshal([]byte(contactInfoStr), &contactInfo); err != nil {
			return req, fmt.Errorf("invalid contact_info JSON: %w", err)
		}
		req.ContactInfo = contactInfo
	}

	// Parse preferred date
	preferredDateStr := getFormValue("preferred_date")
	if preferredDateStr != "" {
		preferredDate, err := time.Parse(time.RFC3339, preferredDateStr)
		if err != nil {
			return req, fmt.Errorf("invalid preferred_date format: %w", err)
		}
		req.PreferredDate = &preferredDate
	}

	// Parse urgent by date
	urgentByStr := getFormValue("urgent_by")
	if urgentByStr != "" {
		urgentBy, err := time.Parse(time.RFC3339, urgentByStr)
		if err != nil {
			return req, fmt.Errorf("invalid urgent_by format: %w", err)
		}
		req.UrgentBy = &urgentBy
	}

	// Parse preferred time slot (JSON string)
	preferredTimeSlotStr := getFormValue("preferred_time_slot")
	if preferredTimeSlotStr != "" {
		var timeSlot maintenanceDomain.TimeSlot
		if err := json.Unmarshal([]byte(preferredTimeSlotStr), &timeSlot); err != nil {
			return req, fmt.Errorf("invalid preferred_time_slot JSON: %w", err)
		}
		req.PreferredTimeSlot = &timeSlot
	}

	// Parse boolean fields
	if isRecurringStr := getFormValue("is_recurring"); isRecurringStr != "" {
		req.IsRecurring = isRecurringStr == "true"
	}

	if isWarrantyClaimStr := getFormValue("is_warranty_claim"); isWarrantyClaimStr != "" {
		req.IsWarrantyClaim = isWarrantyClaimStr == "true"
	}

	// Parse recurrence pattern (JSON string)
	recurrencePatternStr := getFormValue("recurrence_pattern")
	if recurrencePatternStr != "" {
		var recurrencePattern maintenanceDomain.RecurrencePattern
		if err := json.Unmarshal([]byte(recurrencePatternStr), &recurrencePattern); err != nil {
			return req, fmt.Errorf("invalid recurrence_pattern JSON: %w", err)
		}
		req.RecurrencePattern = &recurrencePattern
	}

	// Parse original work order ID
	originalWorkOrderIDStr := getFormValue("original_work_order_id")
	if originalWorkOrderIDStr != "" {
		originalWorkOrderID, err := domain.ParseID(originalWorkOrderIDStr)
		if err != nil {
			return req, fmt.Errorf("invalid original_work_order_id: %w", err)
		}
		req.OriginalWorkOrderID = &originalWorkOrderID
	}

	// Parse before images array (JSON string)
	beforeImagesStr := getFormValue("before_images")
	if beforeImagesStr != "" {
		var beforeImages []string
		if err := json.Unmarshal([]byte(beforeImagesStr), &beforeImages); err != nil {
			return req, fmt.Errorf("invalid before_images JSON: %w", err)
		}
		req.BeforeImages = beforeImages
	}

	// File uploads in multipart requests are handled after request creation
	// via processUploadedFiles, which runs post-CreateMaintenanceRequest to associate
	// files with the newly-created request ID.

	return req, nil
}

// processUploadedFiles processes file attachments from a multipart request and uploads
// them against the given maintenance request ID. Errors are logged but never returned —
// the maintenance request has already been created at this point so file failures must
// not fail the HTTP response.
func (h *MaintenanceRequestHandler) processUploadedFiles(
	c *gin.Context,
	requestID domain.ID,
	tenantID domain.ID,
	userID domain.ID,
) {
	form, err := c.MultipartForm()
	if err != nil || form == nil {
		return
	}

	// Collect files from all supported field names and indexed variants.
	var files []*multipart.FileHeader
	for _, fieldName := range []string{"before_images", "attachments", "files"} {
		if f, ok := form.File[fieldName]; ok {
			files = append(files, f...)
		}
		// Also accept indexed variants: before_images[0], before_images[1], etc.
		for i := 0; i < 10; i++ {
			key := fmt.Sprintf("%s[%d]", fieldName, i)
			if f, ok := form.File[key]; ok {
				files = append(files, f...)
			}
		}
	}

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			fmt.Printf("WARNING: Failed to open maintenance file %s: %v\n", fileHeader.Filename, err)
			continue
		}
		defer file.Close()

		_, uploadErr := h.fileService.UploadFile(c.Request.Context(), fileServices.UploadFileRequest{
			FileName:     fileHeader.Filename,
			Content:      file,
			ContentType:  fileHeader.Header.Get("Content-Type"),
			FileSize:     fileHeader.Size,
			Category:     fileServices.FileCategoryMaintenancePhoto,
			EntityType:   "maintenance_request",
			EntityID:     &requestID,
			UploadedBy:   userID,
			TenantID:     tenantID,
			ProcessImage: true,
		})
		if uploadErr != nil {
			fmt.Printf("WARNING: Failed to upload maintenance file %s: %v\n", fileHeader.Filename, uploadErr)
		}
	}
}
