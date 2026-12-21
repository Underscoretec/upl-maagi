package repositories

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// agreement_repository.go — pgx implementation of the management-agreement
// repository (owner GORM-exit Phase 1). management_agreements and
// agreement_templates have RLS forced, so every query runs inside
// database.RunInTenantTx with the correct tenant; the amendment/notification/
// metrics sub-tables have no RLS and are scoped via their agreement join
// (matching the previous GORM behaviour). Sub-entity methods live in
// agreement_subentities_pgx.go.
type agreementRepository struct {
	pilotPool *pgxpool.Pool
}

// NewAgreementRepository creates a new agreement repository.
func NewAgreementRepository(pilotPool *pgxpool.Pool) domain.AgreementRepository {
	return &agreementRepository{pilotPool: pilotPool}
}

// tx runs fn in a tenant-scoped tx (RLS GUCs applied), reusing the ctx's tx if present.
func (r *agreementRepository) tx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), fn)
}

// ctxTx runs fn in a tx scoped to the ctx tenant (for sub-tables that lack an
// explicit tenantID parameter).
func (r *agreementRepository) ctxTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), fn)
}

// ---- shared column helpers ------------------------------------------------

const agreementColumns = `
	id, tenant_id, owner_id, agency_id, agreement_number, agreement_type,
	COALESCE(property_ids,'{}'), property_scope, start_date, end_date,
	duration_months, COALESCE(auto_renewal,false), COALESCE(renewal_notice_days,0),
	management_fee_type, management_fee_percentage, management_fee_fixed_amount,
	COALESCE(management_fee_currency,'XOF'), letting_commission_percentage,
	renewal_commission_percentage, sale_commission_percentage,
	services_included, service_exclusions, COALESCE(payment_frequency,'monthly'),
	COALESCE(payment_due_days,0), late_payment_fee, COALESCE(termination_notice_days,0),
	early_termination_fee, COALESCE(termination_conditions,''), COALESCE(governing_law,''),
	COALESCE(dispute_resolution,''), regulatory_compliance, COALESCE(status,'draft'),
	signed_by_owner_at, signed_by_agency_at, effective_date, template_id,
	COALESCE(document_url,''), COALESCE(owner_signature_url,''), COALESCE(agency_signature_url,''),
	witness_signatures, COALESCE(version,0), parent_agreement_id, supersedes_agreement_id,
	COALESCE(notes,''), COALESCE(special_terms,''), metadata,
	COALESCE(created_at, now()), COALESCE(updated_at, now()), created_by, updated_by, deleted_at`

func scanAgreement(row pgx.Row) (*domain.ManagementAgreement, error) {
	var (
		a             domain.ManagementAgreement
		agreementType string
		propScope     string
		propertyIDs   []string
		feeType       string
		payFreq       string
		status        string
		templateID    *string
		parentID      *string
		supersedesID  *string
		updatedBy     *string
	)
	if err := row.Scan(
		&a.ID, &a.TenantID, &a.OwnerID, &a.AgencyID, &a.AgreementNumber, &agreementType,
		&propertyIDs, &propScope, &a.StartDate, &a.EndDate,
		&a.DurationMonths, &a.AutoRenewal, &a.RenewalNoticeDays,
		&feeType, &a.ManagementFeePercentage, &a.ManagementFeeFixedAmount,
		&a.ManagementFeeCurrency, &a.LettingCommissionPercentage,
		&a.RenewalCommissionPercentage, &a.SaleCommissionPercentage,
		&a.ServicesIncluded, &a.ServiceExclusions, &payFreq,
		&a.PaymentDueDays, &a.LatePaymentFee, &a.TerminationNoticeDays,
		&a.EarlyTerminationFee, &a.TerminationConditions, &a.GoverningLaw,
		&a.DisputeResolution, &a.RegulatoryCompliance, &status,
		&a.SignedByOwnerAt, &a.SignedByAgencyAt, &a.EffectiveDate, &templateID,
		&a.DocumentURL, &a.OwnerSignatureURL, &a.AgencySignatureURL,
		&a.WitnessSignatures, &a.Version, &parentID, &supersedesID,
		&a.Notes, &a.SpecialTerms, &a.Metadata,
		&a.CreatedAt, &a.UpdatedAt, &a.CreatedBy, &updatedBy, &a.DeletedAt,
	); err != nil {
		return nil, err
	}
	a.AgreementType = domain.AgreementType(agreementType)
	a.PropertyScope = domain.PropertyScope(propScope)
	a.PropertyIDs = agreementStringsToIDs(propertyIDs)
	a.ManagementFeeType = domain.ManagementFeeType(feeType)
	a.PaymentFrequency = domain.PaymentFrequency(payFreq)
	a.Status = domain.AgreementStatus(status)
	a.TemplateID = agreementNullIDPtr(templateID)
	a.ParentAgreementID = agreementNullIDPtr(parentID)
	a.SupersedesAgreementID = agreementNullIDPtr(supersedesID)
	a.UpdatedBy = agreementNullID(updatedBy)
	return &a, nil
}

// insertAgreement / updateAgreement share the 51-column argument list.
func (r *agreementRepository) writeArgs(a *domain.ManagementAgreement) []interface{} {
	return []interface{}{
		a.ID.String(), a.TenantID.String(), a.OwnerID.String(), a.AgencyID.String(),
		a.AgreementNumber, string(a.AgreementType), agreementIDsToStrings(a.PropertyIDs),
		string(a.PropertyScope), a.StartDate, a.EndDate, a.DurationMonths,
		a.AutoRenewal, a.RenewalNoticeDays, string(a.ManagementFeeType),
		a.ManagementFeePercentage, a.ManagementFeeFixedAmount, a.ManagementFeeCurrency,
		a.LettingCommissionPercentage, a.RenewalCommissionPercentage, a.SaleCommissionPercentage,
		a.ServicesIncluded, a.ServiceExclusions, string(a.PaymentFrequency),
		a.PaymentDueDays, a.LatePaymentFee, a.TerminationNoticeDays, a.EarlyTerminationFee,
		agreementStrOrNull(a.TerminationConditions), a.GoverningLaw, a.DisputeResolution,
		a.RegulatoryCompliance, string(a.Status), a.SignedByOwnerAt, a.SignedByAgencyAt,
		a.EffectiveDate, agreementPtrIDOrNull(a.TemplateID), agreementStrOrNull(a.DocumentURL),
		agreementStrOrNull(a.OwnerSignatureURL), agreementStrOrNull(a.AgencySignatureURL),
		a.WitnessSignatures, a.Version, agreementPtrIDOrNull(a.ParentAgreementID),
		agreementPtrIDOrNull(a.SupersedesAgreementID), agreementStrOrNull(a.Notes),
		agreementStrOrNull(a.SpecialTerms), a.Metadata, a.CreatedAt, a.UpdatedAt,
		a.CreatedBy.String(), agreementIDOrNull(a.UpdatedBy), a.DeletedAt,
	}
}

// ---- ManagementAgreement CRUD ---------------------------------------------

func (r *agreementRepository) Create(ctx context.Context, agreement *domain.ManagementAgreement) error {
	now := time.Now().UTC()
	if agreement.CreatedAt.IsZero() {
		agreement.CreatedAt = now
	}
	agreement.UpdatedAt = now
	return r.tx(ctx, agreement.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO owner.management_agreements
				(id, tenant_id, owner_id, agency_id, agreement_number, agreement_type,
				 property_ids, property_scope, start_date, end_date, duration_months,
				 auto_renewal, renewal_notice_days, management_fee_type, management_fee_percentage,
				 management_fee_fixed_amount, management_fee_currency, letting_commission_percentage,
				 renewal_commission_percentage, sale_commission_percentage, services_included,
				 service_exclusions, payment_frequency, payment_due_days, late_payment_fee,
				 termination_notice_days, early_termination_fee, termination_conditions, governing_law,
				 dispute_resolution, regulatory_compliance, status, signed_by_owner_at, signed_by_agency_at,
				 effective_date, template_id, document_url, owner_signature_url, agency_signature_url,
				 witness_signatures, version, parent_agreement_id, supersedes_agreement_id, notes,
				 special_terms, metadata, created_at, updated_at, created_by, updated_by, deleted_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7::uuid[],$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
				$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,
				$41,$42,$43,$44,$45,$46,$47,$48,$49,$50,$51)`,
			r.writeArgs(agreement)...)
		if err != nil {
			return fmt.Errorf("create agreement (pgx): %w", err)
		}
		return nil
	})
}

func (r *agreementRepository) GetByID(ctx context.Context, tenantID, agreementID sharedDomain.ID) (*domain.ManagementAgreement, error) {
	var result *domain.ManagementAgreement
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		a, err := scanAgreement(tx.QueryRow(ctx,
			`SELECT `+agreementColumns+` FROM owner.management_agreements
			 WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL`,
			agreementID.String(), tenantID.String()))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		result = a
		return err
	})
	return result, err
}

func (r *agreementRepository) GetByNumber(ctx context.Context, tenantID sharedDomain.ID, agreementNumber string) (*domain.ManagementAgreement, error) {
	var result *domain.ManagementAgreement
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		a, err := scanAgreement(tx.QueryRow(ctx,
			`SELECT `+agreementColumns+` FROM owner.management_agreements
			 WHERE agreement_number=$1 AND tenant_id=$2 AND deleted_at IS NULL`,
			agreementNumber, tenantID.String()))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		result = a
		return err
	})
	return result, err
}

func (r *agreementRepository) Update(ctx context.Context, agreement *domain.ManagementAgreement) error {
	agreement.UpdatedAt = time.Now().UTC()
	// Dedicated sequential arg list — created_at/created_by are intentionally not
	// updated, so a separate list (vs writeArgs) avoids unused-parameter errors.
	a := agreement
	args := []interface{}{
		a.OwnerID.String(), a.AgencyID.String(), a.AgreementNumber, string(a.AgreementType),
		agreementIDsToStrings(a.PropertyIDs), string(a.PropertyScope), a.StartDate, a.EndDate,
		a.DurationMonths, a.AutoRenewal, a.RenewalNoticeDays, string(a.ManagementFeeType),
		a.ManagementFeePercentage, a.ManagementFeeFixedAmount, a.ManagementFeeCurrency,
		a.LettingCommissionPercentage, a.RenewalCommissionPercentage, a.SaleCommissionPercentage,
		a.ServicesIncluded, a.ServiceExclusions, string(a.PaymentFrequency), a.PaymentDueDays,
		a.LatePaymentFee, a.TerminationNoticeDays, a.EarlyTerminationFee,
		agreementStrOrNull(a.TerminationConditions), a.GoverningLaw, a.DisputeResolution,
		a.RegulatoryCompliance, string(a.Status), a.SignedByOwnerAt, a.SignedByAgencyAt,
		a.EffectiveDate, agreementPtrIDOrNull(a.TemplateID), agreementStrOrNull(a.DocumentURL),
		agreementStrOrNull(a.OwnerSignatureURL), agreementStrOrNull(a.AgencySignatureURL),
		a.WitnessSignatures, a.Version, agreementPtrIDOrNull(a.ParentAgreementID),
		agreementPtrIDOrNull(a.SupersedesAgreementID), agreementStrOrNull(a.Notes),
		agreementStrOrNull(a.SpecialTerms), a.Metadata, a.UpdatedAt, agreementIDOrNull(a.UpdatedBy),
		a.DeletedAt, a.ID.String(), a.TenantID.String(),
	}
	return r.tx(ctx, agreement.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `
			UPDATE owner.management_agreements SET
				owner_id=$1, agency_id=$2, agreement_number=$3, agreement_type=$4,
				property_ids=$5::uuid[], property_scope=$6, start_date=$7, end_date=$8,
				duration_months=$9, auto_renewal=$10, renewal_notice_days=$11, management_fee_type=$12,
				management_fee_percentage=$13, management_fee_fixed_amount=$14, management_fee_currency=$15,
				letting_commission_percentage=$16, renewal_commission_percentage=$17,
				sale_commission_percentage=$18, services_included=$19, service_exclusions=$20,
				payment_frequency=$21, payment_due_days=$22, late_payment_fee=$23,
				termination_notice_days=$24, early_termination_fee=$25, termination_conditions=$26,
				governing_law=$27, dispute_resolution=$28, regulatory_compliance=$29, status=$30,
				signed_by_owner_at=$31, signed_by_agency_at=$32, effective_date=$33, template_id=$34,
				document_url=$35, owner_signature_url=$36, agency_signature_url=$37, witness_signatures=$38,
				version=$39, parent_agreement_id=$40, supersedes_agreement_id=$41, notes=$42,
				special_terms=$43, metadata=$44, updated_at=$45, updated_by=$46, deleted_at=$47
			WHERE id=$48 AND tenant_id=$49`,
			args...)
		if err != nil {
			return fmt.Errorf("update agreement (pgx): %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("agreement %s not found for update", agreement.ID)
		}
		return nil
	})
}

func (r *agreementRepository) Delete(ctx context.Context, tenantID, agreementID sharedDomain.ID) error {
	return r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE owner.management_agreements SET deleted_at=now(), updated_at=now()
			 WHERE id=$1 AND tenant_id=$2`, agreementID.String(), tenantID.String())
		return err
	})
}

var agreementSortColumns = map[string]string{
	"created_at": "created_at", "updated_at": "updated_at", "start_date": "start_date",
	"end_date": "end_date", "agreement_number": "agreement_number", "status": "status",
}

func (r *agreementRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters domain.AgreementFilters) (*domain.PaginatedAgreements, error) {
	where := "tenant_id = $1 AND deleted_at IS NULL"
	args := []interface{}{tenantID.String()}
	where, args = applyAgreementFilters(where, args, filters)

	sortCol := "created_at"
	if c, ok := agreementSortColumns[filters.SortBy]; ok {
		sortCol = c
	}
	sortDir := "ASC"
	if filters.SortOrder == "desc" || filters.SortOrder == "DESC" {
		sortDir = "DESC"
	}
	if filters.SortBy == "" {
		sortCol, sortDir = "created_at", "DESC"
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	out := &domain.PaginatedAgreements{Page: page, Limit: limit}
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`SELECT COUNT(*) FROM owner.management_agreements WHERE `+where, args...).Scan(&out.Total); err != nil {
			return fmt.Errorf("failed to count agreements: %w", err)
		}
		q := fmt.Sprintf(`SELECT %s FROM owner.management_agreements WHERE %s ORDER BY %s %s LIMIT $%d OFFSET $%d`,
			agreementColumns, where, sortCol, sortDir, len(args)+1, len(args)+2)
		rows, err := tx.Query(ctx, q, append(args, limit, offset)...)
		if err != nil {
			return fmt.Errorf("failed to fetch agreements: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanAgreement(rows)
			if err != nil {
				return err
			}
			out.Agreements = append(out.Agreements, *a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	out.TotalPages = int(math.Ceil(float64(out.Total) / float64(limit)))
	out.HasNext = page < out.TotalPages
	out.HasPrevious = page > 1
	return out, nil
}

// applyAgreementFilters appends parameterized predicates mirroring the GORM path.
func applyAgreementFilters(where string, args []interface{}, filters domain.AgreementFilters) (string, []interface{}) {
	add := func(clauseFmt string, val interface{}) {
		args = append(args, val)
		where += fmt.Sprintf(" AND "+clauseFmt, len(args))
	}
	if filters.AgreementType != "" {
		add("agreement_type = $%d", string(filters.AgreementType))
	}
	if filters.Status != "" {
		add("status = $%d", string(filters.Status))
	}
	if filters.OwnerID != nil {
		add("owner_id = $%d", filters.OwnerID.String())
	}
	if filters.PropertyID != nil {
		add("$%d = ANY(property_ids)", filters.PropertyID.String())
	}
	if filters.StartDateFrom != nil {
		add("start_date >= $%d", *filters.StartDateFrom)
	}
	if filters.StartDateTo != nil {
		add("start_date <= $%d", *filters.StartDateTo)
	}
	if filters.EndDateFrom != nil {
		add("end_date >= $%d", *filters.EndDateFrom)
	}
	if filters.EndDateTo != nil {
		add("end_date <= $%d", *filters.EndDateTo)
	}
	if filters.SignedOnly != nil && *filters.SignedOnly {
		where += " AND signed_by_owner_at IS NOT NULL AND signed_by_agency_at IS NOT NULL"
	}
	if filters.ExpiringInDays != nil {
		args = append(args, time.Now().AddDate(0, 0, *filters.ExpiringInDays))
		where += fmt.Sprintf(" AND end_date IS NOT NULL AND end_date <= $%d", len(args))
	}
	if filters.Search != "" {
		args = append(args, filters.Search)
		where += " AND " + searchsql.AnyContains([]string{"agreement_number", "notes", "special_terms"}, fmt.Sprintf("$%d", len(args)))
	}
	return where, args
}

func (r *agreementRepository) GetByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.AgreementFilters) (*domain.PaginatedAgreements, error) {
	filters.OwnerID = &ownerID
	return r.List(ctx, tenantID, filters)
}

func (r *agreementRepository) GetActiveByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]domain.ManagementAgreement, error) {
	return r.queryAgreements(ctx, tenantID,
		`SELECT `+agreementColumns+` FROM owner.management_agreements
		 WHERE tenant_id=$1 AND owner_id=$2 AND status=$3 AND deleted_at IS NULL`,
		tenantID.String(), ownerID.String(), string(domain.AgreementStatusActive))
}

func (r *agreementRepository) GetExpiringAgreements(ctx context.Context, tenantID sharedDomain.ID, days int) ([]domain.ManagementAgreement, error) {
	return r.queryAgreements(ctx, tenantID,
		`SELECT `+agreementColumns+` FROM owner.management_agreements
		 WHERE tenant_id=$1 AND status=$2 AND end_date IS NOT NULL AND end_date <= $3 AND deleted_at IS NULL`,
		tenantID.String(), string(domain.AgreementStatusActive), time.Now().AddDate(0, 0, days))
}

func (r *agreementRepository) GetPendingSignature(ctx context.Context, tenantID sharedDomain.ID) ([]domain.ManagementAgreement, error) {
	return r.queryAgreements(ctx, tenantID,
		`SELECT `+agreementColumns+` FROM owner.management_agreements
		 WHERE tenant_id=$1 AND status=$2 AND deleted_at IS NULL`,
		tenantID.String(), string(domain.AgreementStatusPendingSignature))
}

func (r *agreementRepository) GetByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]domain.ManagementAgreement, error) {
	return r.queryAgreements(ctx, tenantID,
		`SELECT `+agreementColumns+` FROM owner.management_agreements
		 WHERE tenant_id=$1 AND $2 = ANY(property_ids) AND deleted_at IS NULL`,
		tenantID.String(), propertyID.String())
}

// queryAgreements runs a multi-row agreement SELECT inside the tenant tx.
func (r *agreementRepository) queryAgreements(ctx context.Context, tenantID sharedDomain.ID, sql string, args ...interface{}) ([]domain.ManagementAgreement, error) {
	var out []domain.ManagementAgreement
	err := r.tx(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanAgreement(rows)
			if err != nil {
				return err
			}
			out = append(out, *a)
		}
		return rows.Err()
	})
	return out, err
}

// ---- small encode/decode helpers (agreement-prefixed to avoid package collisions) ----

func agreementIDsToStrings(ids []sharedDomain.ID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func agreementStringsToIDs(ss []string) []sharedDomain.ID {
	if len(ss) == 0 {
		return nil
	}
	out := make([]sharedDomain.ID, 0, len(ss))
	for _, s := range ss {
		if id, err := sharedDomain.ParseID(s); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func agreementNullID(s *string) sharedDomain.ID {
	if s == nil || *s == "" {
		return sharedDomain.ID{}
	}
	if id, err := sharedDomain.ParseID(*s); err == nil {
		return id
	}
	return sharedDomain.ID{}
}

func agreementNullIDPtr(s *string) *sharedDomain.ID {
	if s == nil || *s == "" {
		return nil
	}
	if id, err := sharedDomain.ParseID(*s); err == nil {
		return &id
	}
	return nil
}

func agreementIDOrNull(id sharedDomain.ID) interface{} {
	if id.IsZero() {
		return nil
	}
	return id.String()
}

func agreementPtrIDOrNull(id *sharedDomain.ID) interface{} {
	if id == nil || id.IsZero() {
		return nil
	}
	return id.String()
}

func agreementStrOrNull(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
