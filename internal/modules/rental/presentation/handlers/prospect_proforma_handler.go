package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// proformaErrorStatus maps proforma / draft-lease domain error codes to HTTP statuses.
var proformaErrorStatus = map[string]int{
	rentalDomain.ErrCodeProformaInvalidTransition: http.StatusConflict,
	rentalDomain.ErrCodeProformaTermsLocked:       http.StatusConflict,
	rentalDomain.ErrCodeProformaNotAgreed:         http.StatusConflict,
	rentalServices.ErrCodeProspectNotApproved:     http.StatusConflict,
	rentalServices.ErrCodeDraftLeaseLocked:        http.StatusConflict,
	rentalDomain.ErrCodeProformaJustification:     http.StatusBadRequest,
	rentalDomain.ErrCodeProformaExtendDate:        http.StatusBadRequest,
	"APPROVAL_NOTE_REQUIRED":                      http.StatusBadRequest,
	"INVALID_FIRST_PAYMENT_INPUTS":                http.StatusBadRequest,
}

// sendProformaDomainError answers a coded proforma / draft-lease domain error (the frontend localizes
// the code). Reports whether it responded.
func sendProformaDomainError(c *gin.Context, err error) bool {
	var de *domain.DomainError
	if !errors.As(err, &de) {
		return false
	}
	status, ok := proformaErrorStatus[de.Type]
	if !ok {
		return false
	}
	presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
	return true
}

func proformaContext(c *gin.Context) (prospectID, tenantID, userID domain.ID, ok bool) {
	pid, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}
	t, tOK := c.Get("tenant_id")
	u, uOK := c.Get("user_id")
	if !tOK || !uOK {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}
	return pid, t.(domain.ID), u.(domain.ID), true
}

func (h *ProspectHandler) sendProformaResult(c *gin.Context, view *rentalServices.ProformaView, err error, okMsg string) {
	if err != nil {
		if sendProformaDomainError(c, err) {
			return
		}
		switch {
		case errors.Is(err, rentalServices.ErrNoRentalEngagement), errors.Is(err, rentalServices.ErrNoActiveRentalEngagement):
			// Same code the create_lease transition uses: the property has no rental engagement.
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, "PROPERTY_NO_RENTAL_ENGAGEMENT",
				"Selected property has no active rental engagement; a lease cannot be prepared", nil)
			return
		case errors.Is(err, rentalServices.ErrPropertyAlreadyLeased):
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, "UNIT_ALREADY_LEASED", err.Error(), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Proforma operation failed", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, okMsg, view)
}

// GetProforma returns the prospect's proforma: the current version and every version.
// @Summary Get a prospect's proforma
// @Tags Prospects
// @Produce json
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=services.ProformaView}
// @Router /prospects/{id}/proforma [get]
func (h *ProspectHandler) GetProforma(c *gin.Context) {
	pid, tid, _, ok := proformaContext(c)
	if !ok {
		return
	}
	view, err := h.prospectService.GetProforma(c.Request.Context(), tid, pid)
	h.sendProformaResult(c, view, err, "Proforma")
}

// PutLeaseTerms saves the negotiated terms on the prospect's draft lease (created on the first save)
// and keeps a draft proforma version. Body: the create-lease payload.
// @Summary Save a prospect's proforma terms
// @Tags Prospects
// @Accept json
// @Produce json
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=services.ProformaView}
// @Failure 409 {object} presentation.APIErrorResponse "PROFORMA_TERMS_LOCKED | PROFORMA_PROSPECT_NOT_APPROVED"
// @Router /prospects/{id}/lease-terms [put]
func (h *ProspectHandler) PutLeaseTerms(c *gin.Context) {
	pid, tid, uid, ok := proformaContext(c)
	if !ok {
		return
	}
	var terms rentalServices.CreateLeaseRequest
	if err := c.ShouldBindJSON(&terms); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	view, err := h.prospectService.SaveProformaTerms(ctx, tid, pid, uid, terms)
	h.sendProformaResult(c, view, err, "Proforma terms saved")
}

// PatchProforma applies a lifecycle action to the current proforma version:
// {"action":"issue"|"accept"|"revise"|"extend"|"withdraw", "valid_until", "reason", "justification"}.
// @Summary Act on a prospect's proforma
// @Tags Prospects
// @Accept json
// @Produce json
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=services.ProformaView}
// @Failure 400 {object} presentation.APIErrorResponse "APPROVAL_JUSTIFICATION_REQUIRED | PROFORMA_EXTEND_DATE_INVALID"
// @Failure 409 {object} presentation.APIErrorResponse "PROFORMA_INVALID_TRANSITION"
// @Router /prospects/{id}/proforma [patch]
func (h *ProspectHandler) PatchProforma(c *gin.Context) {
	pid, tid, uid, ok := proformaContext(c)
	if !ok {
		return
	}
	var req rentalServices.ProformaActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	view, err := h.prospectService.ActOnProforma(ctx, tid, pid, uid, req)
	h.sendProformaResult(c, view, err, "Proforma updated")
}

// DecideProformaApproval records the agency owner's decision on a version waiting for approval:
// {"approval": {"decision": "approved"|"rejected", "note": "..."}} (a note is required to reject).
// Gated on leases:approve_terms.
// @Summary Approve or reject a proforma version
// @Tags Prospects
// @Accept json
// @Produce json
// @Param id path string true "Prospect ID"
// @Param version path int true "Proforma version"
// @Success 200 {object} presentation.SuccessResponse{data=services.ProformaView}
// @Failure 400 {object} presentation.APIErrorResponse "APPROVAL_NOTE_REQUIRED"
// @Failure 409 {object} presentation.APIErrorResponse "PROFORMA_INVALID_TRANSITION"
// @Router /prospects/{id}/proforma/versions/{version} [patch]
func (h *ProspectHandler) DecideProformaApproval(c *gin.Context) {
	pid, tid, uid, ok := proformaContext(c)
	if !ok {
		return
	}
	version, err := strconv.Atoi(c.Param("version"))
	if err != nil || version < 1 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid proforma version", err)
		return
	}
	var body struct {
		Approval *rentalServices.ProformaDecisionRequest `json:"approval"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Approval == nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload: approval is required", err)
		return
	}
	view, dErr := h.prospectService.DecideProformaApproval(c.Request.Context(), tid, pid, version, uid, *body.Approval)
	h.sendProformaResult(c, view, dErr, "Proforma decision recorded")
}
