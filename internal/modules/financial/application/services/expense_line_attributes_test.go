package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func expenseErrCode(err error) string {
	var de *sharedDomain.DomainError
	if errors.As(err, &de) {
		return string(de.Type)
	}
	return ""
}

func allowChannels(codes ...string) ExpenseChannelValidator {
	return func(_ context.Context, _ sharedDomain.ID, code string) bool {
		for _, c := range codes {
			if c == code {
				return true
			}
		}
		return false
	}
}

func TestExpenseService_Create_LineDefaults(t *testing.T) {
	svc, _, _ := setupExpenseService()
	tenantID := sharedDomain.NewID()

	e, err := svc.Create(context.Background(), validCreateRequest(tenantID), tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.Purpose != domain.PurposeOwnerCost || e.FundedBy != domain.FundedByOwnerFunds {
		t.Errorf("got %q/%q", e.Purpose, e.FundedBy)
	}
}

func TestExpenseService_Create_ChannelChecked(t *testing.T) {
	svc, _, _ := setupExpenseService()
	svc.SetChannelValidator(allowChannels("bank_transfer", "mobile_money"))
	tenantID := sharedDomain.NewID()

	req := validCreateRequest(tenantID)
	req.Line = domain.LineAttributes{
		FundedBy: domain.FundedByAgencyAdvance, Channel: "mobile_money", ChannelDetail: "Wave",
		RecipientType: domain.RecipientVendor, RecipientName: "Jardinier",
	}
	e, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.FundedBy != domain.FundedByAgencyAdvance || e.Channel != "mobile_money" || e.RecipientName != "Jardinier" {
		t.Errorf("attributes not applied: %+v", e.LineAttributes())
	}

	req.Line.Channel = "carrier_pigeon"
	if _, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID()); expenseErrCode(err) != "invalid_channel" {
		t.Errorf("expected invalid_channel, got %v", err)
	}
}

func TestExpenseService_Create_ChannelRefusedWithoutValidator(t *testing.T) {
	svc, _, _ := setupExpenseService()
	tenantID := sharedDomain.NewID()
	req := validCreateRequest(tenantID)
	req.Line = domain.LineAttributes{Channel: "cash"}

	if _, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID()); expenseErrCode(err) != "channel_validation_unavailable" {
		t.Errorf("expected channel_validation_unavailable, got %v", err)
	}
}

func TestExpenseService_Create_PurposeMustMatchBearer(t *testing.T) {
	svc, _, _ := setupExpenseService()
	tenantID := sharedDomain.NewID()
	req := validCreateRequest(tenantID)
	req.BearerType = domain.ExpenseBearerAgency
	req.Line = domain.LineAttributes{Purpose: domain.PurposeRenterRefund}

	if _, err := svc.Create(context.Background(), req, tenantID, sharedDomain.NewID()); expenseErrCode(err) != "purpose_bearer_mismatch" {
		t.Errorf("expected purpose_bearer_mismatch, got %v", err)
	}
}

func TestExpenseService_MarkPaid_RecordsChannel(t *testing.T) {
	svc, repo, _ := setupExpenseService()
	svc.SetChannelValidator(allowChannels("cash"))
	tenantID, actor := sharedDomain.NewID(), sharedDomain.NewID()

	e, err := svc.Create(context.Background(), validCreateRequest(tenantID), tenantID, actor)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	e.Status = domain.ExpenseStatusApproved
	repo.expenses[e.ID] = e

	paid, err := svc.MarkPaid(context.Background(), e.ID, MarkExpensePaidRequest{
		PaidAt: time.Now().UTC(), Channel: "cash", PaymentReference: "REC-12",
	}, tenantID, actor)
	if err != nil {
		t.Fatalf("mark paid: %v", err)
	}
	if paid.Channel != "cash" || paid.PaymentReference != "REC-12" || paid.Status != domain.ExpenseStatusPaid {
		t.Errorf("got channel %q ref %q status %q", paid.Channel, paid.PaymentReference, paid.Status)
	}
}
