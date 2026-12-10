package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// rent_notice_number.go — the number a rent notice PDF carries. A rent notice
// is numbered from the agency's scheme only: its renter statement's number for
// a lease's period, otherwise (a client-only invoice, an opening balance, a
// tenant without statements) its invoice's number. Never a documents-module
// number.

// RentNoticeNumberer returns the official number of an invoice's rent notice,
// issuing its renter statement first when it has none yet; "" when the invoice
// gets no statement.
type RentNoticeNumberer interface {
	RentNoticeNumber(ctx context.Context, invoice *domain.Invoice) (string, error)
}

// SetRentNoticeNumberer wires the rent notice numbering. Without it, notices
// carry their invoice's number.
func (s *InvoiceService) SetRentNoticeNumberer(n RentNoticeNumberer) {
	s.rentNoticeNumbers = n
}

// rentNoticeNumber is the number the invoice's rent notice carries.
func (s *InvoiceService) rentNoticeNumber(ctx context.Context, invoice *domain.Invoice) (string, error) {
	if s.rentNoticeNumbers != nil {
		number, err := s.rentNoticeNumbers.RentNoticeNumber(ctx, invoice)
		if err != nil {
			return "", fmt.Errorf("rent notice number: %w", err)
		}
		if number != "" {
			return number, nil
		}
		if s.logger != nil {
			s.logger.Info("Rent notice numbered with its invoice number: no renter statement for its lease and period",
				sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
				sharedDomain.Field{Key: "has_lease", Value: (invoice.LeaseID != nil && !invoice.LeaseID.IsEmpty()) || (invoice.ContractID != nil && !invoice.ContractID.IsEmpty())},
				sharedDomain.Field{Key: "has_period", Value: invoice.PeriodStart != nil})
		}
	}
	return invoice.InvoiceNumber, nil
}

// StatementRentNoticeNumberer numbers rent notices from renter statements:
// it issues the statement of the invoice's lease and period (idempotent) and
// returns its number. Issuing it here, just before the PDF renders, means the
// render never runs ahead of the statement (it used to race the
// statement-issuing event handler and fall back to another number).
type StatementRentNoticeNumberer struct {
	issuer     *RenterStatementIssuer
	statements domain.RenterStatementRepository
}

// NewStatementRentNoticeNumberer creates the numberer.
func NewStatementRentNoticeNumberer(issuer *RenterStatementIssuer, statements domain.RenterStatementRepository) *StatementRentNoticeNumberer {
	return &StatementRentNoticeNumberer{issuer: issuer, statements: statements}
}

// RentNoticeNumber implements RentNoticeNumberer.
func (n *StatementRentNoticeNumberer) RentNoticeNumber(ctx context.Context, invoice *domain.Invoice) (string, error) {
	leaseID := invoice.LeaseID
	if leaseID == nil || leaseID.IsEmpty() {
		leaseID = invoice.ContractID
	}
	if leaseID == nil || leaseID.IsEmpty() || invoice.PeriodStart == nil {
		return "", nil
	}
	if err := n.issuer.IssueForInvoice(ctx, invoice.ID, invoice.TenantID, invoice.CreatedBy); err != nil {
		return "", err
	}
	statement, err := n.statements.FindByLeasePeriod(ctx, *leaseID, invoice.TenantID, *invoice.PeriodStart)
	if err != nil {
		return "", err
	}
	if statement == nil {
		return "", nil
	}
	return statement.StatementNumber, nil
}
