package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ReviewServiceInterface is the subset of ReviewService the handler uses.
type ReviewServiceInterface interface {
	Hold(ctx context.Context, in services.HoldInput, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error)
	List(ctx context.Context, tenantID sharedDomain.ID, f domain.ReviewItemFilter) ([]*domain.ReviewItem, int64, error)
	Get(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.ReviewItem, error)
	Summary(ctx context.Context, tenantID sharedDomain.ID, currency string) ([]domain.ReviewItemSummary, error)
	Move(ctx context.Context, id, ownerID sharedDomain.ID, note string, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error)
	Ask(ctx context.Context, id sharedDomain.ID, question string, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error)
	Decide(ctx context.Context, id sharedDomain.ID, in services.DecideInput, tenantID, actorID sharedDomain.ID) (*domain.ReviewItem, error)
}

// ReviewHandler serves the review bucket: paid lines that can't be placed yet.
type ReviewHandler struct {
	service    ReviewServiceInterface
	ownerNames OwnerNameLookup
}

// WithOwnerNames wires the lookup that puts owners' names on the review list.
func (h *ReviewHandler) WithOwnerNames(lookup OwnerNameLookup) *ReviewHandler {
	h.ownerNames = lookup
	return h
}

// NewReviewHandler constructs the handler.
func NewReviewHandler(s ReviewServiceInterface) *ReviewHandler { return &ReviewHandler{service: s} }

type reviewItemResponse struct {
	ID           string                 `json:"id"`
	Reason       string                 `json:"reason"`
	ReasonDetail string                 `json:"reason_detail,omitempty"`
	Status       string                 `json:"status"`
	SourceType   string                 `json:"source_type"`
	SourceRef    string                 `json:"source_ref,omitempty"`
	OwnerID      *string                `json:"owner_id,omitempty"`
	OwnerName    string                 `json:"owner_name,omitempty"`
	PropertyID   *string                `json:"property_id,omitempty"`
	Amount       dto.MoneyResponseDTO   `json:"amount"`
	OccurredOn   string                 `json:"occurred_on"`
	Description  string                 `json:"description"`
	Proposed     map[string]interface{} `json:"proposed"`
	Decision     map[string]interface{} `json:"decision"`
	DecidedAt    *time.Time             `json:"decided_at,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

func reviewItemToResponse(it *domain.ReviewItem) reviewItemResponse {
	r := reviewItemResponse{
		ID: it.ID.String(), Reason: string(it.Reason), ReasonDetail: it.ReasonDetail,
		Status: string(it.Status), SourceType: it.SourceType, SourceRef: it.SourceRef,
		Amount: dto.MoneyToResponse(it.Amount), OccurredOn: it.OccurredOn.Format("2006-01-02"),
		Description: it.Description, Proposed: it.Proposed, Decision: it.Decision,
		DecidedAt: it.DecidedAt, CreatedAt: it.CreatedAt,
	}
	if r.Proposed == nil {
		r.Proposed = map[string]interface{}{}
	}
	if r.Decision == nil {
		r.Decision = map[string]interface{}{}
	}
	if it.OwnerID != nil {
		s := it.OwnerID.String()
		r.OwnerID = &s
	}
	if it.PropertyID != nil {
		s := it.PropertyID.String()
		r.PropertyID = &s
	}
	return r
}

func handleReviewError(c *gin.Context, err error) {
	if de, ok := err.(*sharedDomain.DomainError); ok {
		switch de.Type {
		case "review_item_not_found":
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(de.Type), de.Message, nil)
		case "review_item_decided", "review_item_exists":
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, string(de.Type), de.Message, nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(de.Type), de.Message, nil)
		}
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Review action failed", err)
}

// List lists review items with the open summary per reason.
// @Summary List lines under review
// @Tags Review
// @Produce json
// @Param status query string false "pending | asked | decided | open (pending and asked)"
// @Param reason query string false "Review reason"
// @Param owner_id query string false "Owner ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /api/v1/financial/review-items [get]
func (h *ReviewHandler) List(c *gin.Context) {
	tenantID, _, ok := contextIDs(c)
	if !ok {
		return
	}
	f := domain.ReviewItemFilter{}
	if v := c.Query("status"); v != "" {
		st := domain.ReviewStatus(v)
		f.Status = &st
	}
	if v := c.Query("reason"); v != "" {
		rs := domain.ReviewReason(v)
		f.Reason = &rs
	}
	if v := c.Query("owner_id"); v != "" {
		id, err := sharedDomain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_owner_id", "owner_id must be a valid UUID", nil)
			return
		}
		f.OwnerID = &id
	}
	f.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "50"))
	items, total, err := h.service.List(c.Request.Context(), tenantID, f)
	if err != nil {
		handleReviewError(c, err)
		return
	}
	summary, err := h.service.Summary(c.Request.Context(), tenantID, c.DefaultQuery("currency", "XOF"))
	if err != nil {
		handleReviewError(c, err)
		return
	}
	ownerIDs := make([]sharedDomain.ID, 0, len(items))
	for _, it := range items {
		if it.OwnerID != nil {
			ownerIDs = append(ownerIDs, *it.OwnerID)
		}
	}
	names := ownerNamesFor(c.Request.Context(), h.ownerNames, tenantID, ownerIDs)
	out := make([]reviewItemResponse, 0, len(items))
	for _, it := range items {
		r := reviewItemToResponse(it)
		if it.OwnerID != nil {
			r.OwnerName = names[*it.OwnerID]
		}
		out = append(out, r)
	}
	sum := make([]gin.H, 0, len(summary))
	for _, s := range summary {
		sum = append(sum, gin.H{"reason": s.Reason, "count": s.Count, "total": dto.MoneyToResponse(s.Total)})
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Review items retrieved", gin.H{
		"items": out, "total": total, "summary": sum,
	})
}

type holdReviewItemRequest struct {
	Reason       string                 `json:"reason"`
	ReasonDetail string                 `json:"reason_detail,omitempty"`
	OwnerID      *string                `json:"owner_id,omitempty"`
	PropertyID   *string                `json:"property_id,omitempty"`
	Amount       dto.MoneyDTO           `json:"amount" binding:"required"`
	OccurredOn   string                 `json:"occurred_on" binding:"required"`
	Description  string                 `json:"description" binding:"required"`
	Proposed     map[string]interface{} `json:"proposed,omitempty"`
}

// Create holds a paid line for review (staff, day to day).
// @Summary Put a paid line into review
// @Tags Review
// @Accept json
// @Produce json
// @Success 201 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /api/v1/financial/review-items [post]
func (h *ReviewHandler) Create(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	var req holdReviewItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	occurred, err := dto.ParseFlexibleDate(req.OccurredOn)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_occurred_on", "occurred_on must be YYYY-MM-DD", nil)
		return
	}
	in := services.HoldInput{
		Reason: domain.ReviewManual, ReasonDetail: req.ReasonDetail, SourceType: "manual",
		Amount: moneyDTOToMoney(req.Amount), OccurredOn: occurred, Description: req.Description, Proposed: req.Proposed,
	}
	if req.Reason != "" {
		in.Reason = domain.ReviewReason(req.Reason)
	}
	if in.OwnerID, err = optionalID(req.OwnerID); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_owner_id", "owner_id must be a valid UUID", nil)
		return
	}
	if in.PropertyID, err = optionalID(req.PropertyID); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_property_id", "property_id must be a valid UUID", nil)
		return
	}
	item, err := h.service.Hold(c.Request.Context(), in, tenantID, userID)
	if err != nil {
		handleReviewError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Line held for review", reviewItemToResponse(item))
}

type patchReviewItemRequest struct {
	Action   string  `json:"action" binding:"required"` // decide | move | ask
	Outcome  string  `json:"outcome,omitempty"`         // owner_cost | agency_cost | owner_advance
	OwnerID  *string `json:"owner_id,omitempty"`
	Category string  `json:"category,omitempty"` // expense category for cost outcomes
	Note     string  `json:"note,omitempty"`
	Question string  `json:"question,omitempty"`
}

// Patch decides, moves or queries a line under review.
// @Summary Decide, move or ask about a line under review
// @Tags Review
// @Accept json
// @Produce json
// @Param id path string true "Review item ID"
// @Success 200 {object} presentation.SuccessResponse
// @Security BearerAuth
// @Router /api/v1/financial/review-items/{id} [patch]
func (h *ReviewHandler) Patch(c *gin.Context) {
	tenantID, userID, ok := contextIDs(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ID", "id must be a valid UUID", nil)
		return
	}
	var req patchReviewItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	owner, err := optionalID(req.OwnerID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_owner_id", "owner_id must be a valid UUID", nil)
		return
	}
	ctx := c.Request.Context()
	var item *domain.ReviewItem
	switch req.Action {
	case "decide":
		item, err = h.service.Decide(ctx, id, services.DecideInput{
			Outcome: domain.ReviewOutcome(req.Outcome), OwnerID: owner,
			Category: domain.ExpenseCategory(req.Category), Note: req.Note,
		}, tenantID, userID)
	case "move":
		if owner == nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "review_owner_required", "owner_id is required to move a line", nil)
			return
		}
		item, err = h.service.Move(ctx, id, *owner, req.Note, tenantID, userID)
	case "ask":
		item, err = h.service.Ask(ctx, id, req.Question, tenantID, userID)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_action", "action must be decide, move or ask", nil)
		return
	}
	if err != nil {
		handleReviewError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Review item updated", reviewItemToResponse(item))
}

func optionalID(s *string) (*sharedDomain.ID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
