package interfaces

import (
	"context"
	sharedDomain "maagi/internal/shared/domain"
)

// DocumentPaymentIntegrator defines document-to-payment integration points.
// Implementations should create a payment linked to a document (invoice/lease)
// and return either a provider redirect URL (for hosted flows) or an external
// payment reference for server-side flows.
// PaymentIntegrationResult contains the key values returned after initiating
// a payment for a document. Implementations should create a payment linked
// to a document (invoice/lease) and return either a provider redirect URL
// (for hosted flows), an external payment reference for server-side flows
// and the internal payment id.
type PaymentIntegrationResult struct {
	RedirectURL       string                 `json:"redirect_url"`
	ExternalReference string                 `json:"external_reference"`
	PaymentID         string                 `json:"payment_id"`
	PaymentData       map[string]interface{} `json:"payment_data,omitempty"`
}

type DocumentPaymentIntegrator interface {
	// payerEmail and payerPhone are passed through to the Financial InitiatePaymentRequest.Payer
	InitiatePaymentForDocument(ctx context.Context, tenantID sharedDomain.ID, userID sharedDomain.ID, documentID sharedDomain.ID, amount int64, currency string, provider string, paymentMethod string, returnURL string, payerEmail string, payerPhone string) (PaymentIntegrationResult, error)
}
