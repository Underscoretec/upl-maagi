package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// WithholdingProofHandler serves renter withholding proof requests (property tax redesign §6.2 part 5).
type WithholdingProofHandler struct {
	service *services.WithholdingProofService
}

// NewWithholdingProofHandler creates the handler.
func NewWithholdingProofHandler(s *services.WithholdingProofService) *WithholdingProofHandler {
	return &WithholdingProofHandler{service: s}
}

func (h *WithholdingProofHandler) ids(c *gin.Context) (userID, tenantID sharedDomain.ID, ok bool) {
	user, _ := c.Get("user_id")
	tenant, _ := c.Get("tenant_id")
	toString := func(v interface{}) string {
		switch x := v.(type) {
		case string:
			return x
		case sharedDomain.ID:
			return x.String()
		}
		return ""
	}
	u, uerr := sharedDomain.ParseID(toString(user))
	t, terr := sharedDomain.ParseID(toString(tenant))
	if uerr != nil || terr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "auth.unauthorized", "auth.unauthorized", errors.New("user or tenant missing"))
		return u, t, false
	}
	return u, t, true
}

func (h *WithholdingProofHandler) fail(c *gin.Context, err error) {
	var fe *domain.FiscalError
	if errors.As(err, &fe) {
		status := http.StatusBadRequest
		switch fe.Code {
		case domain.ErrCodeWithholdingProofNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeWithholdingProofLocked, domain.ErrCodeWithholdingProofNothingToRequest:
			status = http.StatusConflict
		case domain.ErrCodeWithholdingProofIncomplete, domain.ErrCodeWithholdingProofRequestNotSent:
			status = http.StatusUnprocessableEntity
		}
		presentation.SendErrorResponseWithCode(c, status, fe.Code, fe.Code, err)
		return
	}
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "tax.internal_error", "tax.internal_error", err)
}

func (h *WithholdingProofHandler) idParam(c *gin.Context, name string) (sharedDomain.ID, bool) {
	id, err := sharedDomain.ParseID(c.Param(name))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_id", "tax.invalid_id", err)
		return id, false
	}
	return id, true
}

// List returns the proof requests, refreshed from the rent invoices
// @Summary List renter withholding proof requests
// @Description One proof request per lease, owner and owner instalment date, from the rent invoices with a renter withholding line. Each lists the amount withheld, the documents given and those required, and whether it is overdue.
// @Tags Tax Withholding
// @Param status query string false "expected, partial, received, verified, requested or credited"
// @Param lease_id query string false "Lease"
// @Param owner_id query string false "Owner"
// @Param due_before query string false "Due on or before (YYYY-MM-DD)"
// @Param page query int false "Page (1-based)"
// @Param page_size query int false "Page size (max 500)"
// @Security BearerAuth
// @Router /api/v1/tax/withholding-proofs [get]
func (h *WithholdingProofHandler) List(c *gin.Context) {
	_, tenantID, ok := h.ids(c)
	if !ok {
		return
	}
	f := interfaces.WithholdingProofFilter{Status: strings.TrimSpace(c.Query("status"))}
	for key, dst := range map[string]**sharedDomain.ID{"lease_id": &f.LeaseID, "owner_id": &f.OwnerID} {
		if v := strings.TrimSpace(c.Query(key)); v != "" {
			id, err := sharedDomain.ParseID(v)
			if err != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_id", "tax.invalid_id", err)
				return
			}
			*dst = &id
		}
	}
	if v := strings.TrimSpace(c.Query("due_before")); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_date", "tax.invalid_date", err)
			return
		}
		f.DueBefore = &d
	}
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "100"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	f.Limit, f.Offset = size, (page-1)*size
	res, err := h.service.List(c.Request.Context(), tenantID, f)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// Get returns one proof request with its invoices and documents
// @Summary Get a renter withholding proof request
// @Tags Tax Withholding
// @Param id path string true "Proof request"
// @Security BearerAuth
// @Router /api/v1/tax/withholding-proofs/{id} [get]
func (h *WithholdingProofHandler) Get(c *gin.Context) {
	_, tenantID, ok := h.ids(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.service.Get(c.Request.Context(), tenantID, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// AddDocument attaches a document the renter gave
// @Summary Attach a document to a renter withholding proof request
// @Description The file is uploaded first (POST /files, entity_type tax_withholding_proof); proof_code is one of the country's required proofs (payment_receipt, withholding_certificate).
// @Tags Tax Withholding
// @Param id path string true "Proof request"
// @Param body body services.AddWithholdingProofDocumentInput true "Document"
// @Security BearerAuth
// @Router /api/v1/tax/withholding-proofs/{id}/documents [post]
func (h *WithholdingProofHandler) AddDocument(c *gin.Context) {
	userID, tenantID, ok := h.ids(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var in services.AddWithholdingProofDocumentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_request", "tax.invalid_request", err)
		return
	}
	res, err := h.service.AddDocument(c.Request.Context(), tenantID, id, userID, in)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

// RemoveDocument detaches a document from a proof request not verified yet
// @Summary Remove a document from a renter withholding proof request
// @Tags Tax Withholding
// @Param id path string true "Proof request"
// @Param document_id path string true "Document"
// @Security BearerAuth
// @Router /api/v1/tax/withholding-proofs/{id}/documents/{document_id} [delete]
func (h *WithholdingProofHandler) RemoveDocument(c *gin.Context) {
	_, tenantID, ok := h.ids(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	docID, ok := h.idParam(c, "document_id")
	if !ok {
		return
	}
	res, err := h.service.RemoveDocument(c.Request.Context(), tenantID, id, docID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// UpdateWithholdingProofRequest is the PATCH body: action verify or request.
type UpdateWithholdingProofRequest struct {
	Action string `json:"action"`
}

// Update performs an action on a proof request (verify, request)
// @Summary Verify a renter withholding proof request, or send the renter the official request
// @Description {"action": "verify"} records that the agency checked every required document (422 tax.withholding_proof.incomplete otherwise) and turns the withholding into credits on the owner's tax. {"action": "request"} sends the renter the official request for the missing documents now (email, then WhatsApp or SMS); 409 tax.withholding_proof.nothing_to_request when every document is in, 422 tax.withholding_proof.request_not_sent when no channel delivered it.
// @Tags Tax Withholding
// @Param id path string true "Proof request"
// @Param body body UpdateWithholdingProofRequest true "Action"
// @Security BearerAuth
// @Router /api/v1/tax/withholding-proofs/{id} [patch]
func (h *WithholdingProofHandler) Update(c *gin.Context) {
	userID, tenantID, ok := h.ids(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req UpdateWithholdingProofRequest
	if err := c.ShouldBindJSON(&req); err != nil || (req.Action != "verify" && req.Action != "request") {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "tax.invalid_request", "tax.invalid_request", err)
		return
	}
	var res *services.WithholdingProofResponse
	var err error
	if req.Action == "request" {
		res, err = h.service.SendRequest(c.Request.Context(), tenantID, id, &userID)
	} else {
		res, err = h.service.Verify(c.Request.Context(), tenantID, id, userID)
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
