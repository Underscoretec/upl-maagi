package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RenderFailureHandler serves the agency's documents that could not be
// rendered:
//
//	GET   /api/v1/documents/render_failures       list, most recent first
//	PATCH /api/v1/documents/render_failures/:id   {"action": "retry"}
type RenderFailureHandler struct {
	service *documentsServices.RenderFailureService
}

// NewRenderFailureHandler creates the handler.
func NewRenderFailureHandler(service *documentsServices.RenderFailureService) *RenderFailureHandler {
	return &RenderFailureHandler{service: service}
}

type renderFailureResponse struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	EntityID  string     `json:"entity_id"`
	Variant   string     `json:"variant,omitempty"`
	Label     string     `json:"label"`
	ErrorCode string     `json:"error_code"`
	Attempts  int        `json:"attempts"`
	FailedAt  time.Time  `json:"failed_at"`
	RetriedAt *time.Time `json:"retried_at,omitempty"`
}

func toRenderFailureResponse(f domain.RenderFailure) renderFailureResponse {
	return renderFailureResponse{
		ID: f.ID.String(), Kind: f.Kind, EntityID: f.EntityID.String(), Variant: f.Variant,
		Label: f.Label, ErrorCode: f.ErrorCode, Attempts: f.Attempts, FailedAt: f.FailedAt, RetriedAt: f.RetriedAt,
	}
}

// ListRenderFailures handles GET /api/v1/documents/render_failures.
func (h *RenderFailureHandler) ListRenderFailures(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Unauthorized", err)
		return
	}
	failures, err := h.service.List(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "render_failures_unavailable", "Could not load the documents that failed to render", err)
		return
	}
	out := make([]renderFailureResponse, 0, len(failures))
	for _, f := range failures {
		out = append(out, toRenderFailureResponse(f))
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Render failures retrieved", out)
}

type patchRenderFailureRequest struct {
	Action string `json:"action"`
}

// PatchRenderFailure handles PATCH /api/v1/documents/render_failures/:id with
// action "retry": the document's render is queued again.
func (h *RenderFailureHandler) PatchRenderFailure(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Unauthorized", err)
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid id", err)
		return
	}
	var req patchRenderFailureRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Action != "retry" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_action", "Unsupported action", err)
		return
	}
	f, err := h.service.Retry(c.Request.Context(), tenantID, id)
	if err != nil {
		var nf *sharedDomain.NotFoundError
		if errors.As(err, &nf) {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "render_failure_not_found", "Not found", err)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "render_retry_unavailable", "The document could not be queued again", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Render queued again", toRenderFailureResponse(*f))
}
