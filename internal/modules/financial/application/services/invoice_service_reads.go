package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// GetInvoice retrieves an invoice by ID with tenant validation
func (s *InvoiceService) GetInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	invoice, err := s.invoiceRepo.GetByID(ctx, invoiceID)
	if err != nil {
		return nil, err
	}

	// Validate tenant ownership
	if invoice.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("invoice_not_found", "Invoice not found or access denied")
	}

	return invoice, nil
}

// GetInvoiceByDocumentID retrieves an invoice by document ID (stored in invoice metadata when related_entity is lease:id)
func (s *InvoiceService) GetInvoiceByDocumentID(ctx context.Context, documentID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return s.invoiceRepo.GetByDocumentID(ctx, documentID, tenantID)
}

// invoiceFilterLister is the optional combined-filter reader of an invoice
// repository (see repositories.InvoiceRepository.ListByFilter).
type invoiceFilterLister interface {
	ListByFilter(ctx context.Context, tenantID sharedDomain.ID, f domain.InvoiceListFilter, limit, offset int) ([]*domain.Invoice, int64, error)
}

// ListInvoices retrieves invoices for a tenant with filtering and pagination
func (s *InvoiceService) ListInvoices(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter InvoiceFilter,
	limit, offset int,
) ([]*domain.Invoice, int64, error) {
	// Every filter that is set applies together.
	if lister, ok := s.invoiceRepo.(invoiceFilterLister); ok {
		f := domain.InvoiceListFilter{
			ClientID: filter.ClientID,
			Type:     filter.Type,
			Search:   strings.TrimSpace(filter.Search),
			From:     filter.FromDate,
			To:       filter.ToDate,
		}
		if filter.Status != "" {
			if status, err := domain.ParseInvoiceStatus(filter.Status); err == nil {
				f.Status = status
			}
		}
		if !f.IsEmpty() {
			return lister.ListByFilter(ctx, tenantID, f, limit, offset)
		}
		return s.invoiceRepo.GetByTenant(ctx, tenantID, limit, offset)
	}

	// Repositories without the combined reader keep the one-filter behaviour.
	if filter.Status != "" {
		if status, err := domain.ParseInvoiceStatus(filter.Status); err == nil {
			return s.invoiceRepo.GetByStatus(ctx, status, tenantID, limit, offset)
		}
	}

	if filter.ClientID != nil {
		return s.invoiceRepo.GetByClient(ctx, *filter.ClientID, tenantID, limit, offset)
	}

	if strings.TrimSpace(filter.Search) != "" {
		return s.invoiceRepo.GetBySearch(ctx, tenantID, strings.TrimSpace(filter.Search), limit, offset)
	}

	if filter.FromDate != nil && filter.ToDate != nil {
		return s.invoiceRepo.GetByDateRange(ctx, tenantID, *filter.FromDate, *filter.ToDate, limit, offset)
	}

	// Default: get all invoices for tenant
	return s.invoiceRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// GetInvoicesByClient retrieves invoices for a specific client
func (s *InvoiceService) GetInvoicesByClient(
	ctx context.Context,
	clientID, tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Invoice, int64, error) {
	return s.invoiceRepo.GetByClient(ctx, clientID, tenantID, limit, offset)
}

// GetInvoicesByStatus retrieves invoices by status
func (s *InvoiceService) GetInvoicesByStatus(
	ctx context.Context,
	status domain.InvoiceStatus,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Invoice, int64, error) {
	return s.invoiceRepo.GetByStatus(ctx, status, tenantID, limit, offset)
}

// GetOverdueInvoices retrieves all overdue invoices
func (s *InvoiceService) GetOverdueInvoices(
	ctx context.Context,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Invoice, int64, error) {
	return s.invoiceRepo.GetOverdueInvoices(ctx, tenantID, limit, offset)
}

// GetInvoicesByRenter retrieves invoices for a specific renter (client) with optional filters
func (s *InvoiceService) GetInvoicesByRenter(
	ctx context.Context,
	renterID sharedDomain.ID,
	filter InvoiceFilter,
	tenantID sharedDomain.ID,
	limit, offset int,
) ([]*domain.Invoice, int64, error) {
	// If a status filter is provided, fetch by status then filter by renter
	if filter.Status != "" {
		if status, err := domain.ParseInvoiceStatus(filter.Status); err == nil {
			invoices, _, err := s.invoiceRepo.GetByStatus(ctx, status, tenantID, limit, offset)
			if err != nil {
				return nil, 0, err
			}

			// Filter results by renter/client ID and type if provided
			var filtered []*domain.Invoice
			for _, inv := range invoices {
				if inv.ClientID == renterID {
					if filter.Type != "" {
						if string(inv.Type) == filter.Type {
							filtered = append(filtered, inv)
						}
					} else {
						filtered = append(filtered, inv)
					}
				}
			}

			return filtered, int64(len(filtered)), nil
		}
	}

	// Otherwise get by client and optionally apply type/date filters
	invoices, total, err := s.invoiceRepo.GetByClient(ctx, renterID, tenantID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	// Apply in-memory filters for type and date range
	var filtered []*domain.Invoice
	for _, inv := range invoices {
		// Type filter
		if filter.Type != "" && string(inv.Type) != filter.Type {
			continue
		}

		// Date range filter (created_at)
		if filter.FromDate != nil && filter.ToDate != nil {
			if inv.CreatedAt.Before(*filter.FromDate) || inv.CreatedAt.After(*filter.ToDate) {
				continue
			}
		}

		filtered = append(filtered, inv)
	}

	return filtered, total, nil
}

// GetInvoiceStats retrieves invoice statistics
func (s *InvoiceService) GetInvoiceStats(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.InvoiceStats, error) {
	return s.invoiceRepo.GetInvoiceStats(ctx, tenantID, from, to)
}
