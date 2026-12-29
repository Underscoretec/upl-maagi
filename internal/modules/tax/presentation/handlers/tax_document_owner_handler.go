package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// tax_document_owner_handler.go — collecting documents on the owner's behalf (property tax redesign P0.5b2): the
// owners' tax authorizations, the visit sheet of an accounting post, and the owner portal's tax documents.

// WithOwnerResolver adds the lookup from the portal user to the owner (the owner portal endpoints).
func (h *TaxDocumentHandler) WithOwnerResolver(r OwnerResolver) *TaxDocumentHandler {
	h.owner = r
	return h
}

// ListAuthorizations godoc
// @Summary The owners' tax authorizations
// @Description The authorizations owners gave the agency to obtain tax documents from the tax authority on their behalf, newest first, optionally of one taxpayer (taxpayer_profile_id). Requires tax:view.
// @Tags Tax Files
// @Param taxpayer_profile_id query string false "Taxpayer profile ID"
// @Success 200 {array} services.TaxAuthorizationResponse
// @Security BearerAuth
// @Router /api/v1/tax/authorizations [get]
func (h *TaxDocumentHandler) ListAuthorizations(c *gin.Context) {
	_, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var profile *sharedDomain.ID
	if raw := strings.TrimSpace(c.Query("taxpayer_profile_id")); raw != "" {
		id, err := sharedDomain.ParseID(raw)
		if err != nil {
			h.badRequest(c, "tax.invalid_request", err)
			return
		}
		profile = &id
	}
	res, err := h.docs.ListAuthorizations(c.Request.Context(), tenantID, profile)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// CreateAuthorization godoc
// @Summary Record an owner's tax authorization
// @Description source contract: the owner's signed engagement contract grants it (contract_signed_on required; approved at once). source owner_portal: proposed, the owner approves it in the owner portal. kinds are the documents covered (notice, statement, receipt, certificate). One live authorization per taxpayer (tax.authorization.exists). Requires tax:manage.
// @Tags Tax Files
// @Param body body services.AuthorizationRequest true "Authorization"
// @Success 201 {object} services.TaxAuthorizationResponse
// @Security BearerAuth
// @Router /api/v1/tax/authorizations [post]
func (h *TaxDocumentHandler) CreateAuthorization(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	var req services.AuthorizationRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.CreateAuthorization(c.Request.Context(), tenantID, req, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "ok", res)
}

type authorizationAction struct {
	Action string `json:"action" validate:"required,oneof=revoke"`
}

// UpdateAuthorization godoc
// @Summary Revoke an owner's tax authorization
// @Description action revoke. Error codes tax.authorization.not_found, tax.authorization.revoked. Requires tax:manage.
// @Tags Tax Files
// @Param id path string true "Authorization ID"
// @Success 200 {object} services.TaxAuthorizationResponse
// @Security BearerAuth
// @Router /api/v1/tax/authorizations/{id} [patch]
func (h *TaxDocumentHandler) UpdateAuthorization(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req authorizationAction
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.RevokeAuthorization(c.Request.Context(), tenantID, id, userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// GetOfficeVisit godoc
// @Summary The visit sheet of an accounting post
// @Description Per taxpayer, the documents asked for at the tax office of accounting_post (none: without a post) and not held yet, with the owner, the taxpayer account number (reading it is audited), the taxable assets with their references, and the authorization the agency acts under. Requires tax:view.
// @Tags Tax Files
// @Param accounting_post query string false "Accounting post (none: without a post)"
// @Success 200 {object} services.OfficeVisitResponse
// @Security BearerAuth
// @Router /api/v1/tax/office-visits [get]
func (h *TaxDocumentHandler) GetOfficeVisit(c *gin.Context) {
	userID, tenantID, ok := h.userAndTenant(c)
	if !ok {
		return
	}
	res, err := h.docs.OfficeVisit(c.Request.Context(), tenantID, c.Query("accounting_post"), userID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

func (h *TaxDocumentHandler) resolveOwner(c *gin.Context) (userID, tenantID, ownerID sharedDomain.ID, ok bool) {
	userID, tenantID, ok = h.userAndTenant(c)
	if !ok {
		return
	}
	if h.owner == nil {
		h.fail(c, domain.NewFiscalError(domain.ErrCodePlanOwnerNotResolved, "owner portal unavailable"))
		return userID, tenantID, ownerID, false
	}
	owner, err := h.owner(c.Request.Context(), tenantID, userID)
	if err != nil || owner.IsEmpty() {
		h.fail(c, domain.NewFiscalError(domain.ErrCodePlanOwnerNotResolved, "no owner profile for this user"))
		return userID, tenantID, ownerID, false
	}
	return userID, tenantID, owner, true
}

// GetMyDocuments godoc
// @Summary My tax documents (owner portal)
// @Description Per taxpayer profile of the authenticated owner: the documents the agency asked them for (requested, received, not_held, with the agency's reason when one was sent back) and those it holds; and the owner's tax authorizations.
// @Tags Owner Portal
// @Success 200 {object} services.OwnerTaxDocumentsResponse
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/documents [get]
func (h *TaxDocumentHandler) GetMyDocuments(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	res, err := h.docs.MyDocuments(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// AnswerMyDocument godoc
// @Summary Send a document the agency asked for, or say I do not have it (owner portal)
// @Description action upload with file_id (uploaded with POST /files), or not_held with note. Only a document the agency asked the owner for can be answered (tax.document.unknown otherwise). Returns the owner's documents.
// @Tags Owner Portal
// @Param body body services.OwnerAnswerRequest true "Answer"
// @Success 200 {object} services.OwnerTaxDocumentsResponse
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/documents [patch]
func (h *TaxDocumentHandler) AnswerMyDocument(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	var req services.OwnerAnswerRequest
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.AnswerMyDocument(c.Request.Context(), tenantID, ownerID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

type ownerAuthorizationAction struct {
	Action string `json:"action" validate:"required,oneof=approve revoke"`
}

// DecideMyAuthorization godoc
// @Summary Approve or revoke my tax authorization (owner portal)
// @Description action approve (a proposed authorization; the date, the user and the client address are kept) or revoke. Error codes tax.authorization.not_found, tax.authorization.not_proposed, tax.authorization.revoked.
// @Tags Owner Portal
// @Param id path string true "Authorization ID"
// @Success 200 {object} services.TaxAuthorizationResponse
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/authorizations/{id} [patch]
func (h *TaxDocumentHandler) DecideMyAuthorization(c *gin.Context) {
	userID, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "id")
	if !ok {
		return
	}
	var req ownerAuthorizationAction
	if !h.bind(c, &req) {
		return
	}
	res, err := h.docs.DecideMyAuthorization(c.Request.Context(), tenantID, ownerID, id, req.Action, userID, c.ClientIP())
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}

// GetMyDocumentFile godoc
// @Summary Open a document the agency holds (owner portal)
// @Description A short-lived link (url, expires_at) to the file of a document listed as held for the authenticated owner: taxpayer_profile_id (one of the owner's) and key. A receipt opens once verified. tax.document.file_not_found when the document is not held for the owner or has no file.
// @Tags Owner Portal
// @Param taxpayer_profile_id query string true "Taxpayer profile ID"
// @Param key query string true "Document key"
// @Success 200 {object} services.OwnerDocumentFileResponse
// @Security BearerAuth
// @Router /api/v1/owners/me/tax/documents/file [get]
func (h *TaxDocumentHandler) GetMyDocumentFile(c *gin.Context) {
	_, tenantID, ownerID, ok := h.resolveOwner(c)
	if !ok {
		return
	}
	profileID, err := sharedDomain.ParseID(strings.TrimSpace(c.Query("taxpayer_profile_id")))
	key := strings.TrimSpace(c.Query("key"))
	if err != nil || key == "" || len(key) > 200 {
		h.badRequest(c, "tax.invalid_request", err)
		return
	}
	res, err := h.docs.MyDocumentFile(c.Request.Context(), tenantID, ownerID, profileID, key)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", res)
}
