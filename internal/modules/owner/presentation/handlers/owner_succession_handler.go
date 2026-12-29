package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerSuccessionHandler serves an owner's succession case: GET/PUT/PATCH /owners/:id/succession.
type OwnerSuccessionHandler struct {
	service *services.OwnerSuccessionService
}

// NewOwnerSuccessionHandler constructs the handler.
func NewOwnerSuccessionHandler(service *services.OwnerSuccessionService) *OwnerSuccessionHandler {
	return &OwnerSuccessionHandler{service: service}
}

func (h *OwnerSuccessionHandler) ids(c *gin.Context) (tenantID, userID, ownerID domain.ID, ok bool) {
	var err error
	if tenantID, err = presentation.ParseIDFromContext(c.MustGet("tenant_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}
	if userID, err = presentation.ParseIDFromContext(c.MustGet("user_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}
	if ownerID, err = domain.ParseID(c.Param("id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}
	return tenantID, userID, ownerID, true
}

// fail answers a succession error: a coded 400 or 404, else 500.
func (h *OwnerSuccessionHandler) fail(c *gin.Context, err error) {
	var de *domain.DomainError
	if errors.As(err, &de) {
		status := http.StatusBadRequest
		if de.Type == ownerDomain.ErrCodeSuccessionNotFound {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to handle the succession", err)
}

// Get answers the owner's succession case (data.case null when none) and whether payouts are held.
func (h *OwnerSuccessionHandler) Get(c *gin.Context) {
	tenantID, _, ownerID, ok := h.ids(c)
	if !ok {
		return
	}
	view, err := h.service.Get(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Succession retrieved", view)
}

// Put reports the owner's death (opens the case) or changes its fields.
func (h *OwnerSuccessionHandler) Put(c *gin.Context) {
	tenantID, userID, ownerID, ok := h.ids(c)
	if !ok {
		return
	}
	var req services.SuccessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	view, err := h.service.Save(c.Request.Context(), tenantID, ownerID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Succession saved", view)
}

// Patch changes the case's fields, or its status with {"action": "verify" | "dispute" | "reopen"}.
func (h *OwnerSuccessionHandler) Patch(c *gin.Context) {
	tenantID, userID, ownerID, ok := h.ids(c)
	if !ok {
		return
	}
	var req services.SuccessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	var (
		view *services.SuccessionView
		err  error
	)
	if req.Action != "" {
		view, err = h.service.ChangeStatus(c.Request.Context(), tenantID, ownerID, userID, req.Action)
	} else {
		view, err = h.service.Save(c.Request.Context(), tenantID, ownerID, userID, req)
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Succession updated", view)
}
