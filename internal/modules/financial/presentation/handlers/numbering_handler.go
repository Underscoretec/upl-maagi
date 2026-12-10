package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/presentation/dto"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
	"maagi/internal/shared/presentation"
)

// NumberingHandler exposes the generic, document-type-keyed numbering settings
// surface (invoice today; extensible to receipt/disbursement/… and eventually
// lease), backed by the shared numbering.Service. The document type is a path
// parameter, validated against the set actually wired to creation.
type NumberingHandler struct {
	svc *numbering.Service
}

// NewNumberingHandler builds the handler.
func NewNumberingHandler(svc *numbering.Service) *NumberingHandler {
	return &NumberingHandler{svc: svc}
}

// docType reads and validates the :documentType path param.
func (h *NumberingHandler) docType(c *gin.Context) (numbering.DocumentType, bool) {
	dt := numbering.DocumentType(c.Param("documentType"))
	if !numbering.IsManagedDocumentType(dt) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("Unsupported numbering document type %q", dt), nil)
		return "", false
	}
	return dt, true
}

func (h *NumberingHandler) tenantID(c *gin.Context) (domain.ID, bool) {
	return extractCtxID(c, "tenant_id")
}
func (h *NumberingHandler) userID(c *gin.Context) (domain.ID, bool) {
	return extractCtxID(c, "user_id")
}

// extractCtxID reads an ID (domain.ID or string) from the gin context.
func extractCtxID(c *gin.Context, key string) (domain.ID, bool) {
	val, exists := c.Get(key)
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, key+" not found in context", nil)
		return domain.ID{}, false
	}
	switch v := val.(type) {
	case domain.ID:
		return v, true
	case string:
		id, err := domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid "+key+" format", err)
			return domain.ID{}, false
		}
		return id, true
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid "+key+" type", nil)
		return domain.ID{}, false
	}
}

// parseOptionalCtxID reads an optional ID from a query param. Absent/empty → (zero ID, true). A present
// but malformed value → it writes a 400 and returns (zero, false).
func parseOptionalCtxID(c *gin.Context, queryKey string) (domain.ID, bool) {
	raw := c.Query(queryKey)
	if raw == "" {
		return domain.ID{}, true
	}
	id, err := domain.ParseID(raw)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, queryKey+" is not a valid id", err)
		return domain.ID{}, false
	}
	return id, true
}

func schemeToResponse(s *numbering.NumberingScheme, samples []string) dto.NumberingSchemeResponse {
	resp := dto.NumberingSchemeResponse{
		ID:            s.ID.String(),
		DocumentType:  string(s.DocumentType),
		Template:      s.Template,
		Prefix:        s.Prefix,
		SeqResetMode:  string(s.SeqResetMode),
		SeqPadding:    s.SeqPadding,
		EffectiveFrom: s.EffectiveFrom.Format("2006-01-02T15:04:05Z07:00"),
		Confirmed:     s.Confirmed,
		Samples:       samples,
	}
	for _, t := range numbering.AvailableTokens(s.DocumentType) {
		resp.AvailableTokens = append(resp.AvailableTokens, dto.NumberingTokenResponse{Token: t.Token, Context: t.Context, AppliesTo: t.AppliesTo})
	}
	if s.ReplacedAt != nil {
		r := s.ReplacedAt.Format("2006-01-02T15:04:05Z07:00")
		resp.ReplacedAt = &r
	}
	return resp
}

// GetActiveScheme returns the active scheme for the document type + sample numbers.
// @Router /numbering/{documentType} [get]
func (h *NumberingHandler) GetActiveScheme(c *gin.Context) {
	dt, ok := h.docType(c)
	if !ok {
		return
	}
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	scheme, err := h.svc.GetActiveScheme(ctx, tenantID, dt)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load active numbering scheme", err)
		return
	}
	samples, _ := h.svc.PreviewScheme(ctx, tenantID, dt, numbering.UpdateSchemeInput{
		Template: scheme.Template, Prefix: scheme.Prefix, SeqResetMode: scheme.SeqResetMode, SeqPadding: scheme.SeqPadding,
	}, 3)
	resp := schemeToResponse(scheme, samples)
	resp.AgencyCode = h.svc.AgencyCode(ctx, tenantID)
	presentation.SendSuccessResponse(c, http.StatusOK, "Active numbering scheme retrieved", resp)
}

// UpdateScheme archives the active scheme and saves a new one.
// @Router /numbering/{documentType} [put]
func (h *NumberingHandler) UpdateScheme(c *gin.Context) {
	dt, ok := h.docType(c)
	if !ok {
		return
	}
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	userID, ok := h.userID(c)
	if !ok {
		return
	}
	var req dto.UpdateNumberingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	ns, err := h.svc.UpdateScheme(c.Request.Context(), tenantID, userID, dt, numbering.UpdateSchemeInput{
		Template: req.Template, Prefix: req.Prefix, SeqResetMode: numbering.ResetMode(req.SeqResetMode),
		SeqPadding: req.SeqPadding, StartingNumber: req.StartingNumber,
	})
	if err != nil {
		if presentation.SendNumberingTokenError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Failed to update numbering scheme: %s", err.Error()), err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Numbering scheme updated", schemeToResponse(ns, nil))
}

// PreviewScheme renders sample numbers for a candidate scheme (no persistence).
// @Router /numbering/{documentType}/preview [post]
func (h *NumberingHandler) PreviewScheme(c *gin.Context) {
	dt, ok := h.docType(c)
	if !ok {
		return
	}
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req dto.PreviewNumberingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	samples, err := h.svc.PreviewScheme(c.Request.Context(), tenantID, dt, numbering.UpdateSchemeInput{
		Template: req.Template, Prefix: req.Prefix, SeqResetMode: numbering.ResetMode(req.SeqResetMode), SeqPadding: req.SeqPadding,
	}, 3)
	if err != nil {
		if presentation.SendNumberingTokenError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Failed to preview numbering scheme: %s", err.Error()), err)
		return
	}
	if samples == nil {
		samples = []string{}
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Numbering preview generated", dto.PreviewNumberingResponse{Samples: samples})
}

// GetSchemeHistory returns all scheme versions, newest first.
// @Router /numbering/{documentType}/history [get]
func (h *NumberingHandler) GetSchemeHistory(c *gin.Context) {
	dt, ok := h.docType(c)
	if !ok {
		return
	}
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	schemes, err := h.svc.GetSchemeHistory(c.Request.Context(), tenantID, dt)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve numbering scheme history", err)
		return
	}
	out := make([]dto.NumberingSchemeResponse, 0, len(schemes))
	for _, s := range schemes {
		out = append(out, schemeToResponse(s, nil))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Numbering scheme history retrieved", out)
}

// ConfirmScheme marks the active scheme confirmed.
// @Router /numbering/{documentType}/confirm [post]
func (h *NumberingHandler) ConfirmScheme(c *gin.Context) {
	dt, ok := h.docType(c)
	if !ok {
		return
	}
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	if err := h.svc.ConfirmScheme(c.Request.Context(), tenantID, dt); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to confirm numbering scheme", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Numbering scheme confirmed", nil)
}
