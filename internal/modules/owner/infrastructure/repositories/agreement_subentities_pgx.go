package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// agreement_subentities_pgx.go — pgx implementations for the agreement
// sub-entities: amendments, templates, notifications, metrics. Templates carry
// RLS (tenant tx); amendments/notifications/metrics have no tenant_id and are
// scoped via their management_agreements join, matching the prior GORM code.

// ---- Amendments -----------------------------------------------------------

func (r *agreementRepository) CreateAmendment(ctx context.Context, amendment *domain.AgreementAmendment) error {
	now := time.Now().UTC()
	if amendment.CreatedAt.IsZero() {
		amendment.CreatedAt = now
	}
	amendment.UpdatedAt = now
	changes := []byte(amendment.ChangesJSON)
	if len(changes) == 0 {
		changes = []byte("{}")
	}
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO owner.agreement_amendments
				(id, agreement_id, amendment_number, amendment_type, title, description,
				 changes_json, effective_date, notice_given_date, status, approved_by_owner,
				 approved_by_agency, owner_signature_url, agency_signature_url, document_url,
				 created_at, updated_at, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
			amendment.ID.String(), amendment.AgreementID.String(), amendment.AmendmentNumber,
			amendment.AmendmentType, amendment.Title, amendment.Description, changes,
			amendment.EffectiveDate, amendment.NoticeGivenDate, amendment.Status,
			amendment.ApprovedByOwner, amendment.ApprovedByAgency,
			agreementStrOrNull(amendment.OwnerSignatureURL), agreementStrOrNull(amendment.AgencySignatureURL),
			agreementStrOrNull(amendment.DocumentURL), amendment.CreatedAt, amendment.UpdatedAt,
			amendment.CreatedBy.String())
		if err != nil {
			return fmt.Errorf("create amendment (pgx): %w", err)
		}
		return nil
	})
}

func (r *agreementRepository) GetAmendments(ctx context.Context, tenantID, agreementID sharedDomain.ID) ([]domain.AgreementAmendment, error) {
	var out []domain.AgreementAmendment
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, agreement_id, amendment_number, amendment_type, title, description,
			       changes_json, effective_date, notice_given_date, COALESCE(status,'draft'),
			       COALESCE(approved_by_owner,false), COALESCE(approved_by_agency,false),
			       COALESCE(owner_signature_url,''), COALESCE(agency_signature_url,''),
			       COALESCE(document_url,''), COALESCE(created_at,now()), COALESCE(updated_at,now()), created_by
			FROM owner.agreement_amendments
			WHERE agreement_id=$1
			ORDER BY amendment_number ASC`, agreementID.String())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m domain.AgreementAmendment
			if err := rows.Scan(
				&m.ID, &m.AgreementID, &m.AmendmentNumber, &m.AmendmentType, &m.Title, &m.Description,
				&m.ChangesJSON, &m.EffectiveDate, &m.NoticeGivenDate, &m.Status,
				&m.ApprovedByOwner, &m.ApprovedByAgency, &m.OwnerSignatureURL, &m.AgencySignatureURL,
				&m.DocumentURL, &m.CreatedAt, &m.UpdatedAt, &m.CreatedBy,
			); err != nil {
				return err
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

func (r *agreementRepository) UpdateAmendment(ctx context.Context, amendment *domain.AgreementAmendment) error {
	amendment.UpdatedAt = time.Now().UTC()
	changes := []byte(amendment.ChangesJSON)
	if len(changes) == 0 {
		changes = []byte("{}")
	}
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE owner.agreement_amendments SET
				amendment_number=$2, amendment_type=$3, title=$4, description=$5, changes_json=$6,
				effective_date=$7, notice_given_date=$8, status=$9, approved_by_owner=$10,
				approved_by_agency=$11, owner_signature_url=$12, agency_signature_url=$13,
				document_url=$14, updated_at=$15
			WHERE id=$1`,
			amendment.ID.String(), amendment.AmendmentNumber, amendment.AmendmentType, amendment.Title,
			amendment.Description, changes, amendment.EffectiveDate, amendment.NoticeGivenDate,
			amendment.Status, amendment.ApprovedByOwner, amendment.ApprovedByAgency,
			agreementStrOrNull(amendment.OwnerSignatureURL), agreementStrOrNull(amendment.AgencySignatureURL),
			agreementStrOrNull(amendment.DocumentURL), amendment.UpdatedAt)
		if err != nil {
			return fmt.Errorf("update amendment (pgx): %w", err)
		}
		return nil
	})
}

// ---- Templates ------------------------------------------------------------

const agreementTemplateColumns = `
	id, tenant_id, name, COALESCE(description,''), template_type, COALESCE(version,'1.0'),
	template_content, variables, default_terms, COALESCE(is_active,true), COALESCE(is_default,false),
	required_fields, last_legal_review, COALESCE(reviewed_by,''), COALESCE(compliance_notes,''),
	COALESCE(created_at,now()), COALESCE(updated_at,now()), created_by, deleted_at`

func scanAgreementTemplate(row pgx.Row) (*domain.AgreementTemplate, error) {
	var (
		t            domain.AgreementTemplate
		templateType string
	)
	if err := row.Scan(
		&t.ID, &t.TenantID, &t.Name, &t.Description, &templateType, &t.Version,
		&t.TemplateContent, &t.Variables, &t.DefaultTerms, &t.IsActive, &t.IsDefault,
		&t.RequiredFields, &t.LastLegalReview, &t.ReviewedBy, &t.ComplianceNotes,
		&t.CreatedAt, &t.UpdatedAt, &t.CreatedBy, &t.DeletedAt,
	); err != nil {
		return nil, err
	}
	t.TemplateType = domain.AgreementType(templateType)
	return &t, nil
}

func (r *agreementRepository) CreateTemplate(ctx context.Context, template *domain.AgreementTemplate) error {
	now := time.Now().UTC()
	if template.CreatedAt.IsZero() {
		template.CreatedAt = now
	}
	template.UpdatedAt = now
	return r.tx(ctx, template.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO owner.agreement_templates
				(id, tenant_id, name, description, template_type, version, template_content,
				 variables, default_terms, is_active, is_default, required_fields, last_legal_review,
				 reviewed_by, compliance_notes, created_at, updated_at, created_by, deleted_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
			template.ID.String(), template.TenantID.String(), template.Name,
			agreementStrOrNull(template.Description), string(template.TemplateType), template.Version,
			template.TemplateContent, template.Variables, template.DefaultTerms, template.IsActive,
			template.IsDefault, template.RequiredFields, template.LastLegalReview,
			agreementStrOrNull(template.ReviewedBy), agreementStrOrNull(template.ComplianceNotes),
			template.CreatedAt, template.UpdatedAt, template.CreatedBy.String(), template.DeletedAt)
		if err != nil {
			return fmt.Errorf("create template (pgx): %w", err)
		}
		return nil
	})
}

func (r *agreementRepository) GetTemplates(ctx context.Context, tenantID sharedDomain.ID, templateType domain.AgreementType) ([]domain.AgreementTemplate, error) {
	var out []domain.AgreementTemplate
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		q := `SELECT ` + agreementTemplateColumns + `
			 FROM owner.agreement_templates
			 WHERE tenant_id=$1 AND COALESCE(is_active,true)=true AND deleted_at IS NULL`
		args := []interface{}{tenantID.String()}
		if templateType != "" {
			args = append(args, string(templateType))
			q += fmt.Sprintf(" AND template_type=$%d", len(args))
		}
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			t, err := scanAgreementTemplate(rows)
			if err != nil {
				return err
			}
			out = append(out, *t)
		}
		return rows.Err()
	})
	return out, err
}

func (r *agreementRepository) GetDefaultTemplate(ctx context.Context, tenantID sharedDomain.ID, templateType domain.AgreementType) (*domain.AgreementTemplate, error) {
	var result *domain.AgreementTemplate
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		t, err := scanAgreementTemplate(tx.QueryRow(ctx,
			`SELECT `+agreementTemplateColumns+`
			 FROM owner.agreement_templates
			 WHERE tenant_id=$1 AND template_type=$2 AND is_default=true AND COALESCE(is_active,true)=true
			   AND deleted_at IS NULL`,
			tenantID.String(), string(templateType)))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		result = t
		return err
	})
	return result, err
}

func (r *agreementRepository) UpdateTemplate(ctx context.Context, template *domain.AgreementTemplate) error {
	template.UpdatedAt = time.Now().UTC()
	return r.tx(ctx, template.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE owner.agreement_templates SET
				name=$3, description=$4, template_type=$5, version=$6, template_content=$7,
				variables=$8, default_terms=$9, is_active=$10, is_default=$11, required_fields=$12,
				last_legal_review=$13, reviewed_by=$14, compliance_notes=$15, updated_at=$16, deleted_at=$17
			WHERE id=$1 AND tenant_id=$2`,
			template.ID.String(), template.TenantID.String(), template.Name,
			agreementStrOrNull(template.Description), string(template.TemplateType), template.Version,
			template.TemplateContent, template.Variables, template.DefaultTerms, template.IsActive,
			template.IsDefault, template.RequiredFields, template.LastLegalReview,
			agreementStrOrNull(template.ReviewedBy), agreementStrOrNull(template.ComplianceNotes),
			template.UpdatedAt, template.DeletedAt)
		if err != nil {
			return fmt.Errorf("update template (pgx): %w", err)
		}
		return nil
	})
}

// ---- Notifications --------------------------------------------------------

func (r *agreementRepository) CreateNotification(ctx context.Context, n *domain.AgreementNotification) error {
	now := time.Now().UTC()
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO owner.agreement_notifications
				(id, agreement_id, notification_type, title, message, recipient_type,
				 owner_notified, agency_notified, scheduled_for, sent_at, days_before_event,
				 status, delivery_attempts, related_date, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
			n.ID.String(), n.AgreementID.String(), n.NotificationType, n.Title, n.Message,
			n.RecipientType, n.OwnerNotified, n.AgencyNotified, n.ScheduledFor, n.SentAt,
			n.DaysBeforeEvent, n.Status, n.DeliveryAttempts, n.RelatedDate, n.CreatedAt, n.UpdatedAt)
		if err != nil {
			return fmt.Errorf("create notification (pgx): %w", err)
		}
		return nil
	})
}

func (r *agreementRepository) GetPendingNotifications(ctx context.Context, tenantID sharedDomain.ID) ([]domain.AgreementNotification, error) {
	var out []domain.AgreementNotification
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT n.id, n.agreement_id, n.notification_type, n.title, n.message, n.recipient_type,
			       COALESCE(n.owner_notified,false), COALESCE(n.agency_notified,false), n.scheduled_for,
			       n.sent_at, COALESCE(n.days_before_event,0), COALESCE(n.status,'scheduled'),
			       COALESCE(n.delivery_attempts,0), n.related_date, COALESCE(n.created_at,now()),
			       COALESCE(n.updated_at,now())
			FROM owner.agreement_notifications n
			JOIN owner.management_agreements a ON n.agreement_id = a.id
			WHERE a.tenant_id=$1 AND n.status='scheduled' AND n.scheduled_for <= $2`,
			tenantID.String(), time.Now().UTC())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n domain.AgreementNotification
			if err := rows.Scan(
				&n.ID, &n.AgreementID, &n.NotificationType, &n.Title, &n.Message, &n.RecipientType,
				&n.OwnerNotified, &n.AgencyNotified, &n.ScheduledFor, &n.SentAt, &n.DaysBeforeEvent,
				&n.Status, &n.DeliveryAttempts, &n.RelatedDate, &n.CreatedAt, &n.UpdatedAt,
			); err != nil {
				return err
			}
			out = append(out, n)
		}
		return rows.Err()
	})
	return out, err
}

func (r *agreementRepository) UpdateNotification(ctx context.Context, n *domain.AgreementNotification) error {
	n.UpdatedAt = time.Now().UTC()
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE owner.agreement_notifications SET
				notification_type=$2, title=$3, message=$4, recipient_type=$5, owner_notified=$6,
				agency_notified=$7, scheduled_for=$8, sent_at=$9, days_before_event=$10, status=$11,
				delivery_attempts=$12, related_date=$13, updated_at=$14
			WHERE id=$1`,
			n.ID.String(), n.NotificationType, n.Title, n.Message, n.RecipientType, n.OwnerNotified,
			n.AgencyNotified, n.ScheduledFor, n.SentAt, n.DaysBeforeEvent, n.Status,
			n.DeliveryAttempts, n.RelatedDate, n.UpdatedAt)
		if err != nil {
			return fmt.Errorf("update notification (pgx): %w", err)
		}
		return nil
	})
}

// ---- Metrics --------------------------------------------------------------

// Columns are mt-qualified because GetMetrics joins management_agreements (a);
// unqualified id/agreement_id would be ambiguous across the join.
const agreementMetricsColumns = `
	mt.id, mt.agreement_id, mt.period_start, mt.period_end, mt.metric_type,
	COALESCE(mt.total_revenue,0), COALESCE(mt.management_fees_earned,0), COALESCE(mt.commission_earned,0),
	COALESCE(mt.expenses_incurred,0), COALESCE(mt.net_income,0), COALESCE(mt.properties_managed,0),
	COALESCE(mt.tenants_managed,0), COALESCE(mt.maintenance_requests,0), COALESCE(mt.vacancy_days,0),
	COALESCE(mt.occupancy_rate,0), mt.owner_satisfaction_score, mt.response_time_hours,
	mt.issue_resolution_time_hours, mt.metrics_data, COALESCE(mt.calculated_at,now()), mt.calculated_by`

func scanAgreementMetrics(rows pgx.Rows) (*domain.AgreementMetrics, error) {
	var (
		m            domain.AgreementMetrics
		calculatedBy *string
	)
	if err := rows.Scan(
		&m.ID, &m.AgreementID, &m.PeriodStart, &m.PeriodEnd, &m.MetricType,
		&m.TotalRevenue, &m.ManagementFeesEarned, &m.CommissionEarned, &m.ExpensesIncurred,
		&m.NetIncome, &m.PropertiesManaged, &m.TenantsManaged, &m.MaintenanceRequests,
		&m.VacancyDays, &m.OccupancyRate, &m.OwnerSatisfactionScore, &m.ResponseTimeHours,
		&m.IssueResolutionTimeHours, &m.MetricsData, &m.CalculatedAt, &calculatedBy,
	); err != nil {
		return nil, err
	}
	m.CalculatedBy = agreementNullIDPtr(calculatedBy)
	return &m, nil
}

func (r *agreementRepository) CreateMetrics(ctx context.Context, m *domain.AgreementMetrics) error {
	if m.CalculatedAt.IsZero() {
		m.CalculatedAt = time.Now().UTC()
	}
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO owner.agreement_metrics
				(id, agreement_id, period_start, period_end, metric_type, total_revenue,
				 management_fees_earned, commission_earned, expenses_incurred, net_income,
				 properties_managed, tenants_managed, maintenance_requests, vacancy_days, occupancy_rate,
				 owner_satisfaction_score, response_time_hours, issue_resolution_time_hours, metrics_data,
				 calculated_at, calculated_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`,
			m.ID.String(), m.AgreementID.String(), m.PeriodStart, m.PeriodEnd, m.MetricType,
			m.TotalRevenue, m.ManagementFeesEarned, m.CommissionEarned, m.ExpensesIncurred, m.NetIncome,
			m.PropertiesManaged, m.TenantsManaged, m.MaintenanceRequests, m.VacancyDays, m.OccupancyRate,
			m.OwnerSatisfactionScore, m.ResponseTimeHours, m.IssueResolutionTimeHours, m.MetricsData,
			m.CalculatedAt, agreementPtrIDOrNull(m.CalculatedBy))
		if err != nil {
			return fmt.Errorf("create metrics (pgx): %w", err)
		}
		return nil
	})
}

func (r *agreementRepository) GetMetrics(ctx context.Context, tenantID, agreementID sharedDomain.ID, period string) ([]domain.AgreementMetrics, error) {
	var out []domain.AgreementMetrics
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		q := `SELECT ` + agreementMetricsColumns + `
			 FROM owner.agreement_metrics mt
			 JOIN owner.management_agreements a ON mt.agreement_id = a.id
			 WHERE a.tenant_id=$1 AND mt.agreement_id=$2`
		args := []interface{}{tenantID.String(), agreementID.String()}
		if period != "" {
			args = append(args, period)
			q += fmt.Sprintf(" AND mt.metric_type=$%d", len(args))
		}
		q += " ORDER BY mt.period_start DESC"
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			m, err := scanAgreementMetrics(rows)
			if err != nil {
				return err
			}
			out = append(out, *m)
		}
		return rows.Err()
	})
	return out, err
}

func (r *agreementRepository) UpdateMetrics(ctx context.Context, m *domain.AgreementMetrics) error {
	return r.ctxTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE owner.agreement_metrics SET
				period_start=$2, period_end=$3, metric_type=$4, total_revenue=$5,
				management_fees_earned=$6, commission_earned=$7, expenses_incurred=$8, net_income=$9,
				properties_managed=$10, tenants_managed=$11, maintenance_requests=$12, vacancy_days=$13,
				occupancy_rate=$14, owner_satisfaction_score=$15, response_time_hours=$16,
				issue_resolution_time_hours=$17, metrics_data=$18, calculated_at=$19, calculated_by=$20
			WHERE id=$1`,
			m.ID.String(), m.PeriodStart, m.PeriodEnd, m.MetricType, m.TotalRevenue,
			m.ManagementFeesEarned, m.CommissionEarned, m.ExpensesIncurred, m.NetIncome,
			m.PropertiesManaged, m.TenantsManaged, m.MaintenanceRequests, m.VacancyDays, m.OccupancyRate,
			m.OwnerSatisfactionScore, m.ResponseTimeHours, m.IssueResolutionTimeHours, m.MetricsData,
			m.CalculatedAt, agreementPtrIDOrNull(m.CalculatedBy))
		if err != nil {
			return fmt.Errorf("update metrics (pgx): %w", err)
		}
		return nil
	})
}
