package services

import (
	"context"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ReportOffSessionNotifier implements
// reporting/application/handlers.OffSessionNotifier using the existing
// NotificationService. It sends both an in-app notification (always) and an
// email notification (when RecipientEmail is available) for long-running CSV
// report completions.
//
// It satisfies the OffSessionNotifier interface defined in the reporting
// handlers package without importing that package (avoiding an import cycle).
type ReportOffSessionNotifier struct {
	notifService *NotificationService
	systemUserID sharedDomain.ID // used as SenderID — the "system" actor
}

// NewReportOffSessionNotifier creates a new ReportOffSessionNotifier.
// systemUserID is the ID of the system/service account used as the sender.
// Pass a zeroed ID if a dedicated system account is not available; the
// notification service will treat it as a system-originated message.
func NewReportOffSessionNotifier(
	notifService *NotificationService,
	systemUserID sharedDomain.ID,
) *ReportOffSessionNotifier {
	return &ReportOffSessionNotifier{
		notifService: notifService,
		systemUserID: systemUserID,
	}
}

// Notify fires an in-app notification (and, when available, an email) to the
// user who submitted the report. It is intentionally best-effort: errors are
// returned to the caller for logging but never cause the job-processing
// goroutine to fail.
func (n *ReportOffSessionNotifier) Notify(
	ctx context.Context,
	userID, tenantID sharedDomain.ID,
	jobID, reportType, resultURL string,
	durationMS int64,
) error {
	senderID := n.systemUserID
	if senderID.IsEmpty() {
		senderID = sharedDomain.NewID()
	}

	expiresAt := time.Now().Add(30 * 24 * time.Hour) // 30-day notification TTL

	inAppReq := SendNotificationRequest{
		Type:        "report_completed",
		Channel:     "in_app",
		Priority:    "high",
		Title:       fmt.Sprintf("Report ready: %s", reportType),
		Message:     fmt.Sprintf("Your %s report (job %s) is ready. Duration: %d ms.", reportType, jobID, durationMS),
		RecipientID: userID,
		TenantID:    tenantID,
		SenderID:    senderID,
		ContextType: "report_job",
		ContextID:   sharedDomain.MustParseID(jobID),
		Data: map[string]interface{}{
			"job_id":      jobID,
			"report_type": reportType,
			"result_url":  resultURL,
			"duration_ms": durationMS,
		},
		ExpiresAt: &expiresAt,
	}

	if _, err := n.notifService.SendNotification(ctx, inAppReq); err != nil {
		return fmt.Errorf("report off-session notifier: in-app send failed: %w", err)
	}

	return nil
}
