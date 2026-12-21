package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
)

// PaymentReceiptResponse is the renter-portal receipt payload: proof that a
// payment settled, plus (when the underlying receipt has lease/invoice
// context) a time-limited download URL for the rendered PDF. See
// handlers.PaymentHandler.GetMyPaymentReceipt.
type PaymentReceiptResponse struct {
	ReceiptID     string    `json:"receipt_id"`
	ReceiptNumber string    `json:"receipt_number"`
	PaymentID     string    `json:"payment_id"`
	Amount        int64     `json:"amount"`
	Currency      string    `json:"currency"`
	PaymentMethod string    `json:"payment_method"`
	Provider      string    `json:"provider"`
	IssuedAt      time.Time `json:"issued_at"`
	// DownloadURL is a time-limited (1h) presigned URL for the PDF, populated
	// only when the document could be generated/resolved — empty for a "basic"
	// receipt with no lease/invoice context.
	DownloadURL string `json:"download_url,omitempty"`
	// PDFStatus is "rendering" while the receipt's PDF is being prepared
	// (download_url is then empty); empty otherwise.
	PDFStatus string `json:"pdf_status,omitempty"`
}

// ToPaymentReceiptResponse maps a domain.Receipt onto the renter-portal DTO.
func ToPaymentReceiptResponse(receipt *domain.Receipt) PaymentReceiptResponse {
	return PaymentReceiptResponse{
		ReceiptID:     receipt.ID.String(),
		ReceiptNumber: receipt.ReceiptNumber,
		PaymentID:     receipt.PaymentID.String(),
		Amount:        receipt.Amount.Amount,
		Currency:      receipt.Amount.Currency,
		PaymentMethod: receipt.PaymentMethod,
		Provider:      receipt.Provider,
		IssuedAt:      receipt.IssuedAt,
	}
}
