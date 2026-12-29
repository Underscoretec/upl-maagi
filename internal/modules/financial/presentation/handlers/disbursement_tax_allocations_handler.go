package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// disbursement_tax_allocations_handler.go — property tax redesign P0.4b: the instalments a payment to the tax
// authority pays (tax_allocations on POST /disbursements, and on the list and the detail).

// bindTaxAllocations parses tax_allocations into the service request; false when it already answered 400.
func (h *DisbursementHandler) bindTaxAllocations(c *gin.Context, in []dto.TaxAllocationDTO, req *services.CreateDisbursementRequest) bool {
	for _, a := range in {
		id, err := sharedDomain.ParseID(a.ObligationID)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OBLIGATION_ID", "tax_allocations[].obligation_id must be a valid UUID", nil)
			return false
		}
		req.TaxAllocations = append(req.TaxAllocations, services.TaxAllocationLine{ObligationID: id, FromReserve: a.FromReserve, Advance: a.Advance})
	}
	return true
}

// disbursementTaxAllocationsReader returns the instalments each tax authority payment pays. Implemented by
// *services.DisbursementService (asserted, so the handler's service interface and its mocks do not grow).
type disbursementTaxAllocationsReader interface {
	TaxAllocationsFor(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]services.TaxAllocationView, error)
}

// addTaxAllocations fills the instalments each tax authority payment pays. A failed lookup leaves them out.
func (h *DisbursementHandler) addTaxAllocations(c *gin.Context, tenantID sharedDomain.ID, items []*domain.Disbursement, responses []dto.DisbursementResponse) {
	reader, ok := h.service.(disbursementTaxAllocationsReader)
	if !ok {
		return
	}
	ids := make([]sharedDomain.ID, 0, len(items))
	for _, d := range items {
		if d.PayeeType == domain.PayeeTypeTaxAuthority {
			ids = append(ids, d.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	byID, err := reader.TaxAllocationsFor(c.Request.Context(), tenantID, ids)
	if err != nil {
		return
	}
	for i, d := range items {
		if list, ok := byID[d.ID.String()]; ok {
			responses[i].TaxAllocations = list
		}
	}
}
