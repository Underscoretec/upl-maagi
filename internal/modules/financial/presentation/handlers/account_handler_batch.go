package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PostBatchRenterLedgerEntries posts multiple ledger entries to renter accounts.
//
// DEPRECATED (Phase 2b): Batch direct ledger writes bypass the LedgerAdjustment approval pipeline.
// Use POST /api/v1/ledger-adjustments for each correction instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
// @Summary Batch post renter ledger entries
// @Description Post multiple charge or payment entries to renter accounts in a single batch
// @Tags Accounts
// @Accept json
// @Produce json
// @Param batch body BatchLedgerRequestDTO true "Batch request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/renters/ledger/batch [post]
func (h *AccountHandler) PostBatchRenterLedgerEntries(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var dto BatchLedgerRequestDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&dto); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	serviceReq, err := h.convertBatchDTO(dto)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid batch request", err)
		return
	}

	resp, err := h.ledgerService.PostBatchRenterEntries(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process batch", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Batch renter entries processed", resp)
}

// PostBatchOwnerLedgerEntries posts multiple ledger entries to owner accounts.
//
// DEPRECATED (Phase 2b): Batch direct ledger writes bypass the LedgerAdjustment approval pipeline.
// Use POST /api/v1/ledger-adjustments for each correction instead.
// This endpoint is retained for backward compatibility; it will be removed in a future release.
//
// @Summary Batch post owner ledger entries
// @Description Post multiple credit, debit, or payout entries to owner accounts in a single batch
// @Tags Accounts
// @Accept json
// @Produce json
// @Param batch body BatchLedgerRequestDTO true "Batch request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /accounts/owners/ledger/batch [post]
func (h *AccountHandler) PostBatchOwnerLedgerEntries(c *gin.Context) {
	userID, tenantID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var dto BatchLedgerRequestDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&dto); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	serviceReq, err := h.convertBatchDTO(dto)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid batch request", err)
		return
	}

	resp, err := h.ledgerService.PostBatchOwnerEntries(c.Request.Context(), serviceReq, tenantID, userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process batch", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Batch owner entries processed", resp)
}

// GetTransactionLegs returns all ledger entries belonging to the given
// transaction_id, ordered by leg_index ASC. The response groups them under a
// canonical envelope for the "View transaction" modal.
//
// @Summary      Get transaction legs
// @Description  Returns all ledger entries that share the given transaction_id (2 or 4 legs), ordered by leg_index ASC. Tenant-scoped.
// @Tags         Transactions
// @Produce      json
// @Param        id path string true "Transaction UUID"
// @Success      200 {object} presentation.SuccessResponse{data=TransactionLegsResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      404 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /transactions/{id}/legs [get]
func (h *AccountHandler) GetTransactionLegs(c *gin.Context) {
	// 1. Extract tenant context.
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDVal.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "internal_error", "Invalid tenant ID type", nil)
		return
	}

	// 2. Parse and validate path param.
	txIDStr := c.Param("id")
	txID, err := sharedDomain.ParseID(txIDStr)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_transaction_id", "Transaction ID must be a valid UUID", nil)
		return
	}

	// 3. Fetch via service (delegates to ledgerRepo.GetEntriesByTransactionID).
	entries, err := h.ledgerService.GetTransactionEntries(c.Request.Context(), txID, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "query_failed", "Failed to retrieve transaction legs", err)
		return
	}

	// 4. 404 when zero entries returned (unknown ID or wrong tenant).
	if len(entries) == 0 {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "transaction_not_found", "No ledger entries found for this transaction ID", nil)
		return
	}

	// 5. Build response.
	legs := make([]TransactionLegResponse, 0, len(entries))
	for _, e := range entries {
		leg := TransactionLegResponse{
			ID:          e.ID.String(),
			LegIndex:    e.LegIndex,
			AccountType: string(e.AccountType),
			EntryType:   string(e.EntryType),
			Amount:      e.Amount,
			Description: e.Description,
			OccurredAt:  e.OccurredAt.UTC().Format("2006-01-02T15:04:05Z"),
			Metadata:    e.Metadata,
		}
		legs = append(legs, leg)
	}

	data := TransactionLegsResponse{
		TransactionID: txID.String(),
		Legs:          legs,
		TotalCount:    len(legs),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transaction legs retrieved", data)
}
