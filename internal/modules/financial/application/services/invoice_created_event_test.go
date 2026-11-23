package services

import (
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestBuildInvoiceCreatedEvent verifies that CreateInvoice's centralized
// invoice.created emission (Phase 3 / Option A) maps every field off the
// persisted invoice, defaults AutoGeneratePDF=true, carries AutoSend, and
// propagates property / contract / recurring-schedule references. This is the
// single emission point for ALL invoices (HTTP + recurring), replacing the
// recurring generator's separate emit and CreateInvoice's fire-and-forget
// render goroutine.
func TestBuildInvoiceCreatedEvent(t *testing.T) {
	s := &InvoiceService{}

	propID := sharedDomain.NewID()
	contractID := sharedDomain.NewID()
	schedID := sharedDomain.NewID()
	occ := 3
	due := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)

	inv := &domain.Invoice{
		InvoiceNumber:       "FACT-2026-001",
		Type:                domain.InvoiceTypeRental,
		Currency:            "XOF",
		ClientID:            sharedDomain.NewID(),
		ClientName:          "Client",
		ClientEmail:         "c@x.com",
		DueDate:             due,
		TotalAmount:         sharedDomain.Money{Amount: 250000, Currency: "XOF"},
		PropertyID:          &propID,
		ContractID:          &contractID,
		RecurringScheduleID: &schedID,
		ScheduleOccurrence:  &occ,
	}
	inv.ID = sharedDomain.NewID()
	inv.TenantID = sharedDomain.NewID()
	inv.CreatedBy = sharedDomain.NewID()

	evt := s.buildInvoiceCreatedEvent(inv, true)

	if evt.InvoiceID != inv.ID {
		t.Errorf("InvoiceID = %s, want %s", evt.InvoiceID, inv.ID)
	}
	if evt.TenantID != inv.TenantID {
		t.Errorf("TenantID = %s, want %s", evt.TenantID, inv.TenantID)
	}
	if evt.ClientID != inv.ClientID {
		t.Errorf("ClientID = %s, want %s", evt.ClientID, inv.ClientID)
	}
	if evt.CreatedBy != inv.CreatedBy {
		t.Errorf("CreatedBy = %s, want %s", evt.CreatedBy, inv.CreatedBy)
	}
	if !evt.AutoGeneratePDF {
		t.Error("AutoGeneratePDF should default to true")
	}
	if !evt.AutoSend {
		t.Error("AutoSend should reflect the argument (true)")
	}
	if evt.Amount != 250000 {
		t.Errorf("Amount = %d, want 250000", evt.Amount)
	}
	if evt.Currency != "XOF" {
		t.Errorf("Currency = %q, want XOF", evt.Currency)
	}
	if evt.InvoiceType != string(domain.InvoiceTypeRental) {
		t.Errorf("InvoiceType = %q, want %q", evt.InvoiceType, domain.InvoiceTypeRental)
	}
	if evt.InvoiceNumber != "FACT-2026-001" {
		t.Errorf("InvoiceNumber = %q, want FACT-2026-001", evt.InvoiceNumber)
	}
	if evt.PropertyID == nil || *evt.PropertyID != propID {
		t.Errorf("PropertyID = %v, want %s", evt.PropertyID, propID)
	}
	if evt.ContractID == nil || *evt.ContractID != contractID {
		t.Errorf("ContractID = %v, want %s", evt.ContractID, contractID)
	}
	if evt.RecurringScheduleID == nil || *evt.RecurringScheduleID != schedID {
		t.Errorf("RecurringScheduleID = %v, want %s", evt.RecurringScheduleID, schedID)
	}
}

// TestBuildInvoiceCreatedEvent_NoOptionalRefs ensures the builder is safe when
// property / contract / recurring-schedule are absent (a plain one-off invoice).
func TestBuildInvoiceCreatedEvent_NoOptionalRefs(t *testing.T) {
	s := &InvoiceService{}
	inv := &domain.Invoice{
		InvoiceNumber: "FACT-2026-002",
		Type:          domain.InvoiceTypeRental,
		Currency:      "XOF",
		TotalAmount:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		DueDate:       time.Now(),
	}
	inv.ID = sharedDomain.NewID()
	inv.TenantID = sharedDomain.NewID()

	evt := s.buildInvoiceCreatedEvent(inv, false)

	if evt.AutoSend {
		t.Error("AutoSend should be false")
	}
	if evt.PropertyID != nil || evt.ContractID != nil || evt.RecurringScheduleID != nil {
		t.Error("optional refs should stay nil when the invoice has none")
	}
}
