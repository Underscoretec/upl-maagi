package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

var (
	// ErrStatementNotReadyToSend: only a finalized statement goes out (or a sent one, again).
	ErrStatementNotReadyToSend = domain.NewDomainError("STATEMENT_NOT_FINALIZED",
		"only a finalized statement can be sent; review and approve it first")
	// ErrOwnerEmailMissing: the owner has no email address to send to.
	ErrOwnerEmailMissing = domain.NewDomainError("OWNER_EMAIL_MISSING", "the owner has no email address")
	// ErrStatementDeliveryUnavailable: no mailer is wired.
	ErrStatementDeliveryUnavailable = domain.NewDomainError("STATEMENT_DELIVERY_UNAVAILABLE", "statement email is not configured")
)

// StatementEmail is one statement (or preview) PDF emailed to an owner. The
// mailer adds the agency's name and picks the language.
type StatementEmail struct {
	TenantID  domain.ID
	To        string
	OwnerName string
	// Owner, when known, is greeted with their title ("Mme Néné Balde", a
	// company's manager), in the language the mailer picks.
	Owner           *ownerDomain.Owner
	PeriodLabel     string
	StatementNumber string // empty for a preview
	NetDue          domain.Money
	Preview         bool
	PDF             []byte
	Filename        string
}

// StatementMailer emails a statement PDF to an owner (consumer-owned port; the
// bootstrap adapter uses the notifications email service).
type StatementMailer interface {
	SendStatementEmail(ctx context.Context, msg StatementEmail) error
}

// SetStatementMailer wires statement email delivery.
func (s *OwnerStatementService) SetStatementMailer(m StatementMailer) {
	s.mailer = m
}

// DeliverStatement emails the statement PDF to the owner, then marks a
// finalized statement sent. A statement already sent can be sent again (it
// stays sent; the count of notifications grows). Drafts and statements under
// review are refused: approve them first.
func (s *OwnerStatementService) DeliverStatement(ctx context.Context, request StatementDeliveryRequest) (*DeliveryStatus, error) {
	statement, err := s.financialRepo.GetStatementByID(ctx, request.TenantID, request.StatementID)
	if err != nil {
		return nil, fmt.Errorf("failed to get statement: %w", err)
	}
	resend := statement.Status == ownerDomain.OwnerStatementStatusSent || statement.Status == ownerDomain.StatementStatusSent
	if statement.Status != ownerDomain.OwnerStatementStatusFinalized && !resend {
		return nil, ErrStatementNotReadyToSend
	}
	if s.mailer == nil {
		return nil, ErrStatementDeliveryUnavailable
	}
	to := strings.TrimSpace(request.RecipientEmail)
	if to == "" {
		to = s.ownerEmail(ctx, statement.TenantID, statement.OwnerID, statement.OwnerEmail)
	}
	if to == "" {
		return nil, ErrOwnerEmailMissing
	}

	loadPDF := s.statementPDF
	if s.statementPDFLoader != nil {
		loadPDF = s.statementPDFLoader
	}
	pdf, err := loadPDF(ctx, statement)
	if err != nil {
		return nil, err
	}
	if err := s.mailer.SendStatementEmail(ctx, StatementEmail{
		TenantID:        statement.TenantID,
		To:              to,
		OwnerName:       statement.OwnerName,
		Owner:           s.statementOwner(ctx, statement.TenantID, statement.OwnerID),
		PeriodLabel:     statementPeriodLabel(statement.Period.StartDate, statement.Period.EndDate),
		StatementNumber: statement.StatementNumber,
		NetDue:          statement.NetAmount,
		PDF:             pdf,
		Filename:        statement.StatementNumber + ".pdf",
	}); err != nil {
		return nil, fmt.Errorf("failed to email the statement: %w", err)
	}

	now := time.Now().UTC()
	if resend {
		statement.NotificationsSent++
		statement.LastNotificationAt = &now
		if err := s.financialRepo.UpdateStatement(ctx, statement); err != nil {
			s.logger.Warn("Statement resent but its notification count was not saved",
				domain.Field{Key: "statement_id", Value: statement.ID},
				domain.Field{Key: "error", Value: err.Error()})
		}
	} else if _, err := s.MarkStatementSent(ctx, statement.ID, statement.TenantID, request.DeliveredBy); err != nil {
		return nil, fmt.Errorf("statement emailed but not marked sent: %w", err)
	}

	s.logger.Info("Statement emailed to owner",
		domain.Field{Key: "statement_id", Value: statement.ID},
		domain.Field{Key: "resend", Value: resend})
	return &DeliveryStatus{Delivered: true, DeliveryMethod: "email", DeliveredAt: now, Recipient: to}, nil
}

// SendStatementPreview emails the preview PDF (marked PREVIEW, no number) for
// the period to the owner. Nothing is saved.
func (s *OwnerStatementService) SendStatementPreview(ctx context.Context, tenantID, ownerID domain.ID, period PreviewPeriod, language string) (*DeliveryStatus, error) {
	p, err := period.aggregatorPeriod()
	if err != nil {
		return nil, err
	}
	if s.mailer == nil {
		return nil, ErrStatementDeliveryUnavailable
	}
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil, domain.NewNotFoundError("owner", ownerID.String())
	}
	to := strings.TrimSpace(owner.Email)
	if to == "" {
		return nil, ErrOwnerEmailMissing
	}
	preview, err := s.PreviewStatement(ctx, tenantID, ownerID, period)
	if err != nil {
		return nil, err
	}
	pdf, err := s.PreviewStatementPDF(ctx, tenantID, ownerID, period, language)
	if err != nil {
		return nil, err
	}
	if err := s.mailer.SendStatementEmail(ctx, StatementEmail{
		TenantID:    tenantID,
		To:          to,
		OwnerName:   owner.GetFullName(),
		Owner:       owner,
		PeriodLabel: p.Label,
		NetDue:      domain.Money{Amount: preview.Totals.NetAmount.Amount, Currency: preview.Currency},
		Preview:     true,
		PDF:         pdf,
		Filename:    fmt.Sprintf("statement-preview-%s-%s.pdf", period.Start.Format("2006-01-02"), period.End.Format("2006-01-02")),
	}); err != nil {
		return nil, fmt.Errorf("failed to email the preview: %w", err)
	}
	return &DeliveryStatus{Delivered: true, DeliveryMethod: "email", DeliveredAt: time.Now().UTC(), Recipient: to}, nil
}

// statementPDF returns the statement's stored PDF, generating it first when it
// has none yet.
func (s *OwnerStatementService) statementPDF(ctx context.Context, statement *ownerDomain.OwnerStatement) ([]byte, error) {
	if s.documentService == nil {
		return nil, fmt.Errorf("statement PDF: document service not configured")
	}
	if _, err := s.GetStatementPDFURL(ctx, statement.ID, statement.TenantID); err != nil {
		return nil, fmt.Errorf("statement PDF: %w", err)
	}
	fresh, err := s.financialRepo.GetStatementByID(ctx, statement.TenantID, statement.ID)
	if err != nil {
		return nil, fmt.Errorf("statement PDF: %w", err)
	}
	docID, err := extractDocumentIDFromPath(fresh.DocumentPath)
	if err != nil {
		return nil, fmt.Errorf("statement PDF: no document recorded on the statement: %w", err)
	}
	return s.documentService.GetDocumentPDF(ctx, docID, statement.TenantID)
}

// ownerEmail prefers the owner's current address over the one copied onto the
// statement when it was generated.
func (s *OwnerStatementService) ownerEmail(ctx context.Context, tenantID, ownerID domain.ID, fallback string) string {
	if owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID); err == nil && strings.TrimSpace(owner.Email) != "" {
		return strings.TrimSpace(owner.Email)
	}
	return strings.TrimSpace(fallback)
}

// statementOwner is the statement's owner, nil when it cannot be read (the
// email then greets the name stored on the statement).
func (s *OwnerStatementService) statementOwner(ctx context.Context, tenantID, ownerID domain.ID) *ownerDomain.Owner {
	owner, err := s.ownerRepo.GetByID(ctx, tenantID, ownerID)
	if err != nil {
		return nil
	}
	return owner
}

// statementPeriodLabel names a statement's period: the month for a whole
// calendar month, else the date range.
func statementPeriodLabel(start, end time.Time) string {
	p, err := PreviewPeriod{Start: start, End: end}.aggregatorPeriod()
	if err != nil {
		return ""
	}
	return p.Label
}
