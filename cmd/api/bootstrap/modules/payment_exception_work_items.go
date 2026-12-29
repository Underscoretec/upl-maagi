package modules

import (
	"context"
	"strings"

	financialServices "maagi/internal/modules/financial/application/services"
	reportingServices "maagi/internal/modules/reporting/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// paymentExceptionWorkItems implements reportingServices.WorkItemApprovalReader: the Payment
// Center's approvals and exceptions in My Work, in the assignee's list once someone is given one.
// The work type is "payment_<kind>" so the screen titles each item in the reader's language.
type paymentExceptionWorkItems struct {
	svc *financialServices.PaymentExceptionService
}

var _ reportingServices.WorkItemApprovalReader = paymentExceptionWorkItems{}

var paymentExceptionTitles = map[string]string{
	financialServices.PaymentExceptionAdvanceApproval:  "Approve an owner advance",
	financialServices.PaymentExceptionSignature:        "Sign a disbursement",
	financialServices.PaymentExceptionMissingBank:      "Add bank details for a disbursement",
	financialServices.PaymentExceptionFailedPayment:    "Handle a failed payment",
	financialServices.PaymentExceptionWaitingClearance: "Owner funds waiting to clear",
	financialServices.PaymentExceptionOwesAgency:       "Owner owes the agency",
	financialServices.PaymentExceptionPayoutHeld:       "Payouts held for a succession",
}

func (r paymentExceptionWorkItems) ListPendingApprovals(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]reportingServices.WorkApprovalItem, error) {
	out := []reportingServices.WorkApprovalItem{}
	if r.svc == nil {
		return out, nil
	}
	list, err := r.svc.List(ctx, tenantID, financialServices.PaymentExceptionFilter{})
	if err != nil {
		return out, err
	}
	for _, item := range list.Items {
		if len(out) >= limit {
			break
		}
		// Monitoring items (an owner owing the agency, money not cleared yet) only reach My Work when
		// someone was given one; otherwise they are not work.
		if item.Group == financialServices.PaymentExceptionGroupMonitoring && item.AssigneeID == nil {
			continue
		}
		subtitle := item.PayeeName
		if item.Reference != "" {
			subtitle = strings.TrimSpace(subtitle + " · " + item.Reference)
		}
		wi := reportingServices.WorkApprovalItem{
			ID: item.Key, Kind: "payment_" + item.Kind, Title: paymentExceptionTitles[item.Kind], Subtitle: subtitle,
			LinkEntity: "payment_exception", LinkID: item.Key,
		}
		if item.AssigneeID != nil {
			wi.AssigneeUserID = *item.AssigneeID
		}
		out = append(out, wi)
	}
	return out, nil
}
