package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// rentalPaymentReceiptRenderer implements rentalServices.PaymentReceiptRenderer
// over the financial module: it finds the payment's lease and renders the same
// documents-module receipt the financial receipt routes serve. The financial
// module's receipt generator is resolved when a receipt is asked for, since
// the rental module starts first.
type rentalPaymentReceiptRenderer struct {
	app      *bootstrap.Application
	payments financialDomain.PaymentRepository
}

func (r rentalPaymentReceiptRenderer) RenderPaymentReceipt(ctx context.Context, tenantID, paymentID sharedDomain.ID) (sharedDomain.ID, error) {
	fm, ok := r.app.ModuleRegistry.GetModule("Financial").(*FinancialModule)
	if !ok || fm == nil || fm.receiptPDFGenerator == nil {
		return sharedDomain.ID{}, fmt.Errorf("receipt rendering is not available")
	}
	renderer, ok := fm.receiptPDFGenerator.(financialServices.ReceiptDocumentRenderer)
	if !ok {
		return sharedDomain.ID{}, fmt.Errorf("receipt rendering is not available")
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	payment, err := r.payments.GetByID(ctx, paymentID)
	if err != nil || payment == nil {
		return sharedDomain.ID{}, fmt.Errorf("payment %s not found", paymentID)
	}
	if payment.TenantID != tenantID {
		return sharedDomain.ID{}, fmt.Errorf("payment %s not found", paymentID)
	}
	if payment.ContractID == nil || payment.ContractID.IsEmpty() {
		return sharedDomain.ID{}, fmt.Errorf("payment %s has no lease; no receipt can be rendered", paymentID)
	}
	source := payment.ID
	if payment.InvoiceID != nil && !payment.InvoiceID.IsEmpty() {
		source = *payment.InvoiceID
	}
	return renderer.GenerateReceiptDocument(ctx, tenantID, *payment.ContractID, source)
}
