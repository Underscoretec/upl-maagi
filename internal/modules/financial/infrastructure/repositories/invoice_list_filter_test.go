package repositories

import (
	"strings"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestInvoiceListWhere_AppliesEveryFilterTogether(t *testing.T) {
	tenant, client := sharedDomain.NewID(), sharedDomain.NewID()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	where, args := invoiceListWhere(tenant, domain.InvoiceListFilter{
		Status: domain.InvoiceStatusPaid, ClientID: &client, Type: "rental", Search: "bamba", From: &from, To: &to,
	})
	for _, want := range []string{"tenant_id = $1", "status = $2", "client_id = $3::uuid", "invoice_type = $4", "$5", "issue_date >= $6::date", "issue_date <= $7::date"} {
		if !strings.Contains(where, want) {
			t.Errorf("where %q lacks %q", where, want)
		}
	}
	if len(args) != 7 || args[5] != "2026-12-01" || args[6] != "2026-12-31" {
		t.Errorf("args = %v", args)
	}
}

func TestInvoiceListWhere_OneEndedDateRangeAndNoFilters(t *testing.T) {
	tenant := sharedDomain.NewID()
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	where, args := invoiceListWhere(tenant, domain.InvoiceListFilter{To: &to})
	if !strings.Contains(where, "issue_date <= $2::date") || strings.Contains(where, ">=") || len(args) != 2 {
		t.Errorf("to-only: where=%q args=%v", where, args)
	}
	if where, args = invoiceListWhere(tenant, domain.InvoiceListFilter{}); where != "tenant_id = $1::uuid" || len(args) != 1 {
		t.Errorf("empty: where=%q args=%v", where, args)
	}
}
