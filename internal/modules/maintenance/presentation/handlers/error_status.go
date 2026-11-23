package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/presentation"
)

// error_status.go — maps maintenance service errors to the correct HTTP status.
// Domain/state-machine and validation errors become 4xx (proper rejection — an
// invalid transition must not read as a server fault); only genuinely
// unexpected errors stay 500. Replaces the previous blanket `500 "Service
// error"` in the action handlers, so e.g. approving a request that hasn't been
// reviewed, or suspending a blacklisted contractor, returns 409 rather than 500.

var maintenanceNotFoundErrors = []error{
	services.ErrMaintenanceRequestNotFound,
	services.ErrWorkOrderNotFound,
	services.ErrContractorNotFound,
	services.ErrUnitNotFound,
}

var maintenanceConflictErrors = []error{
	services.ErrMaintenanceRequestAlreadyExists,
	services.ErrMaintenanceRequestAlreadyCompleted,
	services.ErrMaintenanceRequestAlreadyAssigned,
	services.ErrMaintenanceRequestNotPending,
	services.ErrInvalidMaintenanceRequestTransition,
	services.ErrMaintenanceRequestRequiresApproval,
	services.ErrEngagementClosed,
	services.ErrWorkOrderAlreadyExists,
	services.ErrWorkOrderAlreadyCompleted,
	services.ErrWorkOrderAlreadyAssigned,
	services.ErrWorkOrderAlreadyStarted,
	services.ErrWorkOrderNotPending,
	services.ErrWorkOrderNotStarted,
	services.ErrInvalidWorkOrderTransition,
	services.ErrContractorAlreadyExists,
	services.ErrContractorAlreadyActive,
	services.ErrContractorNotActive,
	services.ErrContractorIsBlacklisted,
	services.ErrInvalidContractorTransition,
	services.ErrContractorCannotBeDeleted,
	services.ErrMaintenanceRequestCannotBeDeleted,
	services.ErrWorkOrderCannotBeDeleted,
	services.ErrDuplicateContractorEmail,
	services.ErrDuplicateContractorPhone,
	services.ErrDuplicateContractorLicense,
}

var maintenanceBadRequestErrors = []error{
	services.ErrInvalidMaintenanceRequestData,
	services.ErrInvalidApprovalData,
	services.ErrInvalidAssignmentData,
	services.ErrInvalidRequestCompletionData,
	services.ErrInvalidWorkOrderData,
	services.ErrInvalidContractorData,
	services.ErrInvalidAvailabilityData,
	services.ErrInvalidRatingData,
	services.ErrUnitNotBelongsToProperty,
}

var maintenanceForbiddenErrors = []error{
	services.ErrUnauthorizedMaintenanceRequestAccess,
	services.ErrUnauthorizedWorkOrderAccess,
	services.ErrUnauthorizedContractorAccess,
}

// maintenanceErrorStatus classifies a maintenance service error into an HTTP
// status code (defaults to 500 for unknown/unexpected errors).
func maintenanceErrorStatus(err error) int {
	switch {
	case matchesAny(err, maintenanceNotFoundErrors):
		return http.StatusNotFound
	case matchesAny(err, maintenanceForbiddenErrors):
		return http.StatusForbidden
	case matchesAny(err, maintenanceConflictErrors):
		return http.StatusConflict
	case matchesAny(err, maintenanceBadRequestErrors):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func matchesAny(err error, set []error) bool {
	for _, e := range set {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// sendMaintenanceServiceError sends the standard error response with the
// classified status. For 5xx it keeps a generic message; for 4xx it surfaces the
// (safe, sentinel-derived) error text so the client sees why it was rejected.
func sendMaintenanceServiceError(c *gin.Context, err error) {
	status := maintenanceErrorStatus(err)
	msg := "Service error"
	if status != http.StatusInternalServerError {
		msg = err.Error()
	}
	presentation.SendErrorResponse(c, status, msg, err)
}
