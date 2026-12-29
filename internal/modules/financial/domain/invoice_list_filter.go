package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceListFilter narrows an invoice list. Every field that is set applies at
// the same time. From and To are inclusive calendar days of the issue date.
type InvoiceListFilter struct {
	Status   InvoiceStatus
	ClientID *sharedDomain.ID
	Type     string
	Search   string
	From     *time.Time
	To       *time.Time
}

// IsEmpty reports whether no filter is set.
func (f InvoiceListFilter) IsEmpty() bool {
	return f.Status == "" && f.ClientID == nil && f.Type == "" && f.Search == "" && f.From == nil && f.To == nil
}
