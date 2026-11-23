package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
	"maagi/internal/shared/infrastructure/encryption"
)

// ConsolidatedTaxRepository provides sqlc/pgx data access for the consolidated tax system
// (tax_accounts + property_assessments), with tenant separation enforced by RLS. Both tables
// are FORCE ROW LEVEL SECURITY, so every method runs through database.InTenantTx. Money is
// stored as split *_amount/*_currency columns; numeric columns (tax_rate, land/building area,
// owner_share, compliance_score) round-trip via pgconv; exemptions/adjustments/metadata are
// jsonb maps; document-url lists are text[]. Reads filter deleted_at IS NULL (soft delete).
// PropertyTaxAccount access is delegated to the dedicated sqlc repo (it owns that table's
// encryption + mapping).
type ConsolidatedTaxRepository struct {
	pool      *pgxpool.Pool
	encryptor *encryption.FieldEncryptor
	propRepo  *SqlcPropertyTaxAccountRepository
}

// NewConsolidatedTaxRepository creates a new sqlc/pgx consolidated tax repository.
func NewConsolidatedTaxRepository(pool *pgxpool.Pool, encryptor *encryption.FieldEncryptor) *ConsolidatedTaxRepository {
	return &ConsolidatedTaxRepository{
		pool:      pool,
		encryptor: encryptor,
		propRepo:  NewSqlcPropertyTaxAccountRepository(pool, encryptor),
	}
}

// DecryptAccountNumber decrypts a property tax account's account number (delegated).
func (r *ConsolidatedTaxRepository) DecryptAccountNumber(account *domain.PropertyTaxAccount) error {
	return r.propRepo.DecryptAccountNumber(account)
}

// GetPropertyTaxAccountByID loads a PropertyTaxAccount by ID (delegated to the dedicated repo).
func (r *ConsolidatedTaxRepository) GetPropertyTaxAccountByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PropertyTaxAccount, error) {
	return r.propRepo.GetByID(ctx, tenantID, id)
}

// --- Tax accounts ----------------------------------------------------------------

// CreateTaxAccount inserts a new tax account.
func (r *ConsolidatedTaxRepository) CreateTaxAccount(ctx context.Context, account *domain.TaxAccount) error {
	if account.TenantID.IsEmpty() {
		return errors.New("tenant ID is required for multi-tenant operation")
	}
	return database.InTenantTx(ctx, r.pool, account.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return taxsqlc.NewQuerier(tx).CreateTaxAccount(ctx, createTaxAccountParams(account))
		})
}

// UpdateTaxAccount updates a tax account with optimistic locking (version check).
func (r *ConsolidatedTaxRepository) UpdateTaxAccount(ctx context.Context, account *domain.TaxAccount) error {
	if account.TenantID.IsEmpty() {
		return errors.New("tenant ID is required for multi-tenant operation")
	}
	return database.InTenantTx(ctx, r.pool, account.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).UpdateTaxAccount(ctx, taxdb.UpdateTaxAccountParams{
				ID:                        idToPgUUID(account.ID),
				TenantID:                  idToPgUUID(account.TenantID),
				Version:                   pgInt4(account.Version),
				PropertyID:                idToPgUUID(account.PropertyID),
				OwnerID:                   idToPgUUID(account.OwnerID),
				TaxIdentifier:             account.TaxIdentifier,
				Status:                    pgText(string(account.Status)),
				Country:                   account.Country,
				TaxJurisdiction:           pgText(account.TaxJurisdiction),
				LocalTaxCode:              pgText(account.LocalTaxCode),
				PaymentSchedule:           pgText(string(account.PaymentSchedule)),
				Currency:                  pgText(account.Currency),
				Language:                  pgText(account.Language),
				LegalSystem:               pgText(string(account.LegalSystem)),
				CurrentAssessmentAmount:   account.CurrentAssessment.Amount,
				CurrentAssessmentCurrency: pgCurrency(account.CurrentAssessment.Currency),
				YearlyTaxAmountAmount:     account.YearlyTaxAmount.Amount,
				YearlyTaxAmountCurrency:   pgCurrency(account.YearlyTaxAmount.Currency),
				CurrentTaxYear:            int32(account.CurrentTaxYear),
				TaxPeriodStart:            pgTimestamptz(account.TaxPeriodStart),
				TaxPeriodEnd:              pgTimestamptz(account.TaxPeriodEnd),
				LastAssessmentDate:        pgTimestamptzFromPtr(account.LastAssessmentDate),
				NextPaymentDue:            pgTimestamptzFromPtr(account.NextPaymentDue),
				IsCompliant:               pgBool(account.IsCompliant),
				ComplianceScore:           pgconv.PgNumeric(account.ComplianceScore),
				LastAuditDate:             pgTimestamptzFromPtr(account.LastAuditDate),
				PropertyManagerID:         idPtrToPgUUID(account.PropertyManagerID),
				UpdatedBy:                 idToPgUUID(account.UpdatedBy),
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return errors.New("update failed: record not found, version mismatch, or tenant access denied")
			}
			account.Version++
			return nil
		})
}

// GetTaxAccountByID loads a tax account by ID (tenant-scoped, non-deleted).
func (r *ConsolidatedTaxRepository) GetTaxAccountByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.TaxAccount, error) {
	return r.oneAccount(ctx, tenantID, func(q *taxdb.Queries) (taxdb.TaxTaxAccount, error) {
		return q.GetTaxAccountByID(ctx, taxdb.GetTaxAccountByIDParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	}, id.String())
}

// GetTaxAccountByIDCrossTenant loads a tax account by ID WITHOUT tenant scoping, for the
// background installment-due sweeper (no tenant in scope). The read goes through the
// tax.get_tax_account_by_id SECURITY DEFINER function under RunInSystemTx so the FORCE-RLS table is
// readable under the NOBYPASSRLS runtime role — NOT a Bypass-RLS superuser pool.
func (r *ConsolidatedTaxRepository) GetTaxAccountByIDCrossTenant(ctx context.Context, id sharedDomain.ID) (*domain.TaxAccount, error) {
	var out *domain.TaxAccount
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetTaxAccountByIDCrossTenant(ctx, idToPgUUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return sharedDomain.NewNotFoundError("TaxAccount", id.String())
			}
			return err
		}
		out = taxAccountToDomain(row)
		return nil
	})
	return out, err
}

// GetTaxAccountByProperty loads a tax account by property ID (tenant-scoped, non-deleted).
func (r *ConsolidatedTaxRepository) GetTaxAccountByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) (*domain.TaxAccount, error) {
	return r.oneAccount(ctx, tenantID, func(q *taxdb.Queries) (taxdb.TaxTaxAccount, error) {
		return q.GetTaxAccountByProperty(ctx, taxdb.GetTaxAccountByPropertyParams{PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID)})
	}, propertyID.String())
}

// FindByTaxIdentifier finds a tax account by its tax identifier (NCC), RLS-scoped to ctx tenant.
func (r *ConsolidatedTaxRepository) FindByTaxIdentifier(ctx context.Context, taxIdentifier string) (*domain.TaxAccount, error) {
	return r.oneAccount(ctx, sharedDomain.ID{}, func(q *taxdb.Queries) (taxdb.TaxTaxAccount, error) {
		return q.FindTaxAccountByTaxIdentifier(ctx, taxIdentifier)
	}, taxIdentifier)
}

// ListTaxAccountsByOwner lists an owner's tax accounts (with eager-loaded assessments).
func (r *ConsolidatedTaxRepository) ListTaxAccountsByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.TaxAccount, int64, error) {
	return r.listAccounts(ctx, tenantID,
		func(q *taxdb.Queries) ([]taxdb.TaxTaxAccount, error) {
			return q.ListTaxAccountsByOwner(ctx, taxdb.ListTaxAccountsByOwnerParams{
				OwnerID: idToPgUUID(ownerID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
			})
		},
		func(q *taxdb.Queries) (int64, error) {
			return q.CountTaxAccountsByOwner(ctx, taxdb.CountTaxAccountsByOwnerParams{OwnerID: idToPgUUID(ownerID), TenantID: idToPgUUID(tenantID)})
		})
}

// ListTaxAccountsByPropertyManager lists a property manager's tax accounts (with assessments).
func (r *ConsolidatedTaxRepository) ListTaxAccountsByPropertyManager(ctx context.Context, propertyManagerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.TaxAccount, int64, error) {
	return r.listAccounts(ctx, tenantID,
		func(q *taxdb.Queries) ([]taxdb.TaxTaxAccount, error) {
			return q.ListTaxAccountsByPropertyManager(ctx, taxdb.ListTaxAccountsByPropertyManagerParams{
				PropertyManagerID: idToPgUUID(propertyManagerID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
			})
		},
		func(q *taxdb.Queries) (int64, error) {
			return q.CountTaxAccountsByPropertyManager(ctx, taxdb.CountTaxAccountsByPropertyManagerParams{PropertyManagerID: idToPgUUID(propertyManagerID), TenantID: idToPgUUID(tenantID)})
		})
}

// --- Property assessments --------------------------------------------------------

// CreatePropertyTaxAssessment inserts a new property tax assessment.
func (r *ConsolidatedTaxRepository) CreatePropertyTaxAssessment(ctx context.Context, assessment *domain.PropertyTaxAssessment) error {
	if assessment.TenantID.IsEmpty() {
		return errors.New("tenant ID is required for multi-tenant operation")
	}
	params, err := createAssessmentParams(assessment)
	if err != nil {
		return err
	}
	return database.InTenantTx(ctx, r.pool, assessment.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return taxsqlc.NewQuerier(tx).CreatePropertyTaxAssessment(ctx, params)
		})
}

// GetPropertyTaxAssessmentByID loads an assessment by ID (tenant-scoped, non-deleted).
func (r *ConsolidatedTaxRepository) GetPropertyTaxAssessmentByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PropertyTaxAssessment, error) {
	var out *domain.PropertyTaxAssessment
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetPropertyTaxAssessmentByID(ctx, taxdb.GetPropertyTaxAssessmentByIDParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("PropertyTaxAssessment", id.String())
				}
				return err
			}
			a, err := assessmentToDomain(row)
			if err != nil {
				return err
			}
			out = a
			return nil
		})
	return out, err
}

// ListPropertyTaxAssessmentsByOwner lists an owner's assessments.
func (r *ConsolidatedTaxRepository) ListPropertyTaxAssessmentsByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.PropertyTaxAssessment, int64, error) {
	return r.listAssessments(ctx, tenantID,
		func(q *taxdb.Queries) ([]taxdb.TaxPropertyAssessment, error) {
			return q.ListPropertyTaxAssessmentsByOwner(ctx, taxdb.ListPropertyTaxAssessmentsByOwnerParams{
				OwnerID: idPtrToPgUUID(&ownerID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
			})
		},
		func(q *taxdb.Queries) (int64, error) {
			return q.CountPropertyTaxAssessmentsByOwner(ctx, taxdb.CountPropertyTaxAssessmentsByOwnerParams{OwnerID: idPtrToPgUUID(&ownerID), TenantID: idToPgUUID(tenantID)})
		})
}

// ListPropertyTaxAssessmentsByPropertyManager lists assessments for a property manager's accounts.
func (r *ConsolidatedTaxRepository) ListPropertyTaxAssessmentsByPropertyManager(ctx context.Context, propertyManagerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.PropertyTaxAssessment, int64, error) {
	return r.listAssessments(ctx, tenantID,
		func(q *taxdb.Queries) ([]taxdb.TaxPropertyAssessment, error) {
			return q.ListPropertyTaxAssessmentsByPropertyManager(ctx, taxdb.ListPropertyTaxAssessmentsByPropertyManagerParams{
				PropertyManagerID: idToPgUUID(propertyManagerID), TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
			})
		},
		func(q *taxdb.Queries) (int64, error) {
			return q.CountPropertyTaxAssessmentsByPropertyManager(ctx, taxdb.CountPropertyTaxAssessmentsByPropertyManagerParams{PropertyManagerID: idToPgUUID(propertyManagerID), TenantID: idToPgUUID(tenantID)})
		})
}

// --- Dashboards ------------------------------------------------------------------

// GetOwnerTaxSummary returns an owner's tax summary for a year (optionally PM-scoped).
func (r *ConsolidatedTaxRepository) GetOwnerTaxSummary(ctx context.Context, ownerID, tenantID sharedDomain.ID, propertyManagerID *sharedDomain.ID, year int) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetOwnerTaxSummary(ctx, taxdb.GetOwnerTaxSummaryParams{
				OwnerID:           idToPgUUID(ownerID),
				TenantID:          idToPgUUID(tenantID),
				TaxYear:           int32(year),
				PropertyManagerID: idPtrToPgUUID(propertyManagerID),
			})
			if err != nil {
				return err
			}
			out = map[string]interface{}{
				"total_assessed":   row.TotalAssessed,
				"total_paid":       row.TotalPaid,
				"total_exemptions": row.TotalExemptions,
				"total_owed":       row.TotalOwed,
				"assessment_count": row.AssessmentCount,
				"property_count":   row.PropertyCount,
				"overdue_count":    row.OverdueCount,
				"compliance_score": row.ComplianceScore,
			}
			return nil
		})
	return out, err
}

// GetPropertyManagerTaxDashboard returns a property manager's tax dashboard rollup.
func (r *ConsolidatedTaxRepository) GetPropertyManagerTaxDashboard(ctx context.Context, propertyManagerID, tenantID sharedDomain.ID) (map[string]interface{}, error) {
	now := time.Now().UTC()
	var out map[string]interface{}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetPropertyManagerTaxDashboard(ctx, taxdb.GetPropertyManagerTaxDashboardParams{
				PropertyManagerID: idToPgUUID(propertyManagerID),
				TenantID:          idToPgUUID(tenantID),
				DueDate:           pgTimestamptz(now),
				DueDate_2:         pgTimestamptz(now.AddDate(0, 0, 30)),
				TaxYear:           int32(now.Year()),
			})
			if err != nil {
				return err
			}
			out = map[string]interface{}{
				"total_owners":        row.TotalOwners,
				"total_properties":    row.TotalProperties,
				"total_assessments":   row.TotalAssessments,
				"total_outstanding":   row.TotalOutstanding,
				"total_overdue":       row.TotalOverdue,
				"overdue_assessments": row.OverdueAssessments,
				"average_compliance":  row.AverageCompliance,
				"upcoming_payments":   row.UpcomingPayments,
			}
			return nil
		})
	return out, err
}

// --- shared helpers --------------------------------------------------------------

func (r *ConsolidatedTaxRepository) oneAccount(ctx context.Context, tenantID sharedDomain.ID, get func(*taxdb.Queries) (taxdb.TaxTaxAccount, error), notFoundKey string) (*domain.TaxAccount, error) {
	tenant := tenantID.String()
	if tenantID.IsEmpty() {
		tenant = database.TenantFromContext(ctx)
	}
	var out *domain.TaxAccount
	err := database.InTenantTx(ctx, r.pool, tenant, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxAccount", notFoundKey)
				}
				return err
			}
			out = taxAccountToDomain(row)
			return nil
		})
	return out, err
}

func (r *ConsolidatedTaxRepository) listAccounts(ctx context.Context, tenantID sharedDomain.ID, list func(*taxdb.Queries) ([]taxdb.TaxTaxAccount, error), count func(*taxdb.Queries) (int64, error)) ([]*domain.TaxAccount, int64, error) {
	if tenantID.IsEmpty() {
		return nil, 0, errors.New("tenant ID is required for multi-tenant operation")
	}
	var out []*domain.TaxAccount
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := taxsqlc.NewQuerier(tx)
			n, err := count(q)
			if err != nil {
				return err
			}
			total = n
			rows, err := list(q)
			if err != nil {
				return err
			}
			out = make([]*domain.TaxAccount, 0, len(rows))
			ids := make([]pgtype.UUID, 0, len(rows))
			byID := make(map[string]*domain.TaxAccount, len(rows))
			for _, row := range rows {
				a := taxAccountToDomain(row)
				out = append(out, a)
				ids = append(ids, row.ID)
				byID[a.ID.String()] = a
			}
			if len(ids) == 0 {
				return nil
			}
			// Eager-load assessments (the GORM Preload equivalent).
			assessRows, err := q.FindPropertyAssessmentsByTaxAccountIDs(ctx, ids)
			if err != nil {
				return err
			}
			for _, ar := range assessRows {
				a, err := assessmentToDomain(ar)
				if err != nil {
					return err
				}
				if parent := byID[a.TaxAccountID.String()]; parent != nil {
					parent.PropertyAssessments = append(parent.PropertyAssessments, *a)
				}
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *ConsolidatedTaxRepository) listAssessments(ctx context.Context, tenantID sharedDomain.ID, list func(*taxdb.Queries) ([]taxdb.TaxPropertyAssessment, error), count func(*taxdb.Queries) (int64, error)) ([]*domain.PropertyTaxAssessment, int64, error) {
	if tenantID.IsEmpty() {
		return nil, 0, errors.New("tenant ID is required for multi-tenant operation")
	}
	var out []*domain.PropertyTaxAssessment
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := taxsqlc.NewQuerier(tx)
			n, err := count(q)
			if err != nil {
				return err
			}
			total = n
			rows, err := list(q)
			if err != nil {
				return err
			}
			out = make([]*domain.PropertyTaxAssessment, 0, len(rows))
			for _, row := range rows {
				a, err := assessmentToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, a)
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// --- params / mappers ------------------------------------------------------------

func createTaxAccountParams(a *domain.TaxAccount) taxdb.CreateTaxAccountParams {
	return taxdb.CreateTaxAccountParams{
		ID:                        idToPgUUID(a.ID),
		TenantID:                  idToPgUUID(a.TenantID),
		PropertyID:                idToPgUUID(a.PropertyID),
		OwnerID:                   idToPgUUID(a.OwnerID),
		TaxIdentifier:             a.TaxIdentifier,
		Status:                    pgText(string(a.Status)),
		Country:                   a.Country,
		TaxJurisdiction:           pgText(a.TaxJurisdiction),
		LocalTaxCode:              pgText(a.LocalTaxCode),
		PaymentSchedule:           pgText(string(a.PaymentSchedule)),
		Currency:                  pgText(a.Currency),
		Language:                  pgText(a.Language),
		LegalSystem:               pgText(string(a.LegalSystem)),
		CurrentAssessmentAmount:   a.CurrentAssessment.Amount,
		CurrentAssessmentCurrency: pgCurrency(a.CurrentAssessment.Currency),
		YearlyTaxAmountAmount:     a.YearlyTaxAmount.Amount,
		YearlyTaxAmountCurrency:   pgCurrency(a.YearlyTaxAmount.Currency),
		CurrentTaxYear:            int32(a.CurrentTaxYear),
		TaxPeriodStart:            pgTimestamptz(a.TaxPeriodStart),
		TaxPeriodEnd:              pgTimestamptz(a.TaxPeriodEnd),
		LastAssessmentDate:        pgTimestamptzFromPtr(a.LastAssessmentDate),
		NextPaymentDue:            pgTimestamptzFromPtr(a.NextPaymentDue),
		IsCompliant:               pgBool(a.IsCompliant),
		ComplianceScore:           pgconv.PgNumeric(a.ComplianceScore),
		LastAuditDate:             pgTimestamptzFromPtr(a.LastAuditDate),
		PropertyManagerID:         idPtrToPgUUID(a.PropertyManagerID),
		CreatedAt:                 pgTimestamptz(a.CreatedAt),
		UpdatedAt:                 pgTimestamptz(a.UpdatedAt),
		CreatedBy:                 idToPgUUID(a.CreatedBy),
		UpdatedBy:                 idToPgUUID(a.UpdatedBy),
		Version:                   pgInt4(a.Version),
	}
}

func taxAccountToDomain(row taxdb.TaxTaxAccount) *domain.TaxAccount {
	a := &domain.TaxAccount{
		PropertyID:                pgUUIDToID(row.PropertyID),
		OwnerID:                   pgUUIDToID(row.OwnerID),
		TaxIdentifier:             row.TaxIdentifier,
		Status:                    domain.TaxAccountStatus(textVal(row.Status)),
		Country:                   row.Country,
		TaxJurisdiction:           textVal(row.TaxJurisdiction),
		LocalTaxCode:              textVal(row.LocalTaxCode),
		PaymentSchedule:           domain.PaymentScheduleType(textVal(row.PaymentSchedule)),
		Currency:                  textVal(row.Currency),
		Language:                  textVal(row.Language),
		LegalSystem:               domain.LegalSystemType(textVal(row.LegalSystem)),
		CurrentAssessmentAmount:   row.CurrentAssessmentAmount,
		CurrentAssessmentCurrency: orXOF(textVal(row.CurrentAssessmentCurrency)),
		YearlyTaxAmountAmount:     row.YearlyTaxAmountAmount,
		YearlyTaxAmountCurrency:   orXOF(textVal(row.YearlyTaxAmountCurrency)),
		CurrentTaxYear:            int(row.CurrentTaxYear),
		TaxPeriodStart:            tstzToTime(row.TaxPeriodStart),
		TaxPeriodEnd:              tstzToTime(row.TaxPeriodEnd),
		LastAssessmentDate:        tstzToTimePtr(row.LastAssessmentDate),
		NextPaymentDue:            tstzToTimePtr(row.NextPaymentDue),
		IsCompliant:               pgBoolVal(row.IsCompliant),
		ComplianceScore:           pgconv.NumericToFloat(row.ComplianceScore),
		LastAuditDate:             tstzToTimePtr(row.LastAuditDate),
		PropertyManagerID:         pgUUIDToIDPtr(row.PropertyManagerID),
	}
	a.ID = pgUUIDToID(row.ID)
	a.TenantID = pgUUIDToID(row.TenantID)
	a.CreatedAt = tstzToTime(row.CreatedAt)
	a.UpdatedAt = tstzToTime(row.UpdatedAt)
	a.CreatedBy = pgUUIDToID(row.CreatedBy)
	a.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	a.Version = int(row.Version.Int32)
	a.LoadMoneyFields()
	return a
}

func createAssessmentParams(a *domain.PropertyTaxAssessment) (taxdb.CreatePropertyTaxAssessmentParams, error) {
	exemptions, err := jsonbFromMap(a.Exemptions)
	if err != nil {
		return taxdb.CreatePropertyTaxAssessmentParams{}, err
	}
	adjustments, err := jsonbFromMap(a.Adjustments)
	if err != nil {
		return taxdb.CreatePropertyTaxAssessmentParams{}, err
	}
	metadata, err := jsonbFromMap(a.Metadata)
	if err != nil {
		return taxdb.CreatePropertyTaxAssessmentParams{}, err
	}
	return taxdb.CreatePropertyTaxAssessmentParams{
		ID:                       idToPgUUID(a.ID),
		TenantID:                 idToPgUUID(a.TenantID),
		TaxAccountID:             idToPgUUID(a.TaxAccountID),
		PropertyID:               idToPgUUID(a.PropertyID),
		AssessmentNumber:         a.AssessmentNumber,
		TaxYear:                  int32(a.TaxYear),
		TaxPeriod:                string(a.TaxPeriod),
		AssessedValueAmount:      a.AssessedValue.Amount,
		AssessedValueCurrency:    orXOF(a.AssessedValue.Currency),
		TaxRate:                  pgconv.PgNumeric(a.TaxRate),
		TaxAmountAmount:          a.TaxAmount.Amount,
		TaxAmountCurrency:        orXOF(a.TaxAmount.Currency),
		TaxAuthority:             a.TaxAuthority,
		TaxAuthorityReference:    pgTextFromPtr(a.TaxAuthorityReference),
		TaxJurisdiction:          pgTextFromPtr(a.TaxJurisdiction),
		PropertyTaxID:            pgTextFromPtr(a.PropertyTaxID),
		AssessmentDate:           pgTimestamptz(a.AssessmentDate),
		IssuedDate:               pgTimestamptz(a.IssuedDate),
		DueDate:                  pgTimestamptz(a.DueDate),
		DelinquentDate:           pgTimestamptzFromPtr(a.DelinquentDate),
		Exemptions:               exemptions,
		ExemptionAmountAmount:    pgInt8(a.ExemptionAmount.Amount),
		ExemptionAmountCurrency:  pgCurrency(a.ExemptionAmount.Currency),
		Adjustments:              adjustments,
		AdjustmentAmountAmount:   pgInt8(a.AdjustmentAmount.Amount),
		AdjustmentAmountCurrency: pgCurrency(a.AdjustmentAmount.Currency),
		FinalTaxAmountAmount:     a.FinalTaxAmount.Amount,
		FinalTaxAmountCurrency:   orXOF(a.FinalTaxAmount.Currency),
		PropertyType:             pgTextFromPtr(a.PropertyType),
		PropertyUse:              pgTextFromPtr(a.PropertyUse),
		LandArea:                 pgNumericFromPtr(a.LandArea),
		BuildingArea:             pgNumericFromPtr(a.BuildingArea),
		PaymentStatus:            pgText(string(a.PaymentStatus)),
		TotalPaidAmount:          pgInt8(a.TotalPaid.Amount),
		TotalPaidCurrency:        pgCurrency(a.TotalPaid.Currency),
		BalanceDueAmount:         pgInt8(a.BalanceDue.Amount),
		BalanceDueCurrency:       pgCurrency(a.BalanceDue.Currency),
		OwnerID:                  idPtrToPgUUID(a.OwnerID),
		OwnerSharePercentage:     pgNumericFromPtr(a.OwnerSharePercentage),
		AppealStatus:             pgTextFromPtr(appealStatusPtr(a.AppealStatus)),
		AppealDate:               pgTimestamptzFromPtr(a.AppealDate),
		AppealReference:          pgTextFromPtr(a.AppealReference),
		AppealOutcome:            pgTextFromPtr(a.AppealOutcome),
		AssessmentDocumentUrl:    pgText(a.AssessmentDocumentURL),
		ReceiptDocumentUrls:      a.ReceiptDocumentURLs,
		AppealDocumentUrls:       a.AppealDocumentURLs,
		Notes:                    pgTextFromPtr(a.Notes),
		Metadata:                 metadata,
		CreatedAt:                pgTimestamptz(a.CreatedAt),
		UpdatedAt:                pgTimestamptz(a.UpdatedAt),
		CreatedBy:                idToPgUUID(a.CreatedBy),
		UpdatedBy:                idToPgUUID(a.UpdatedBy),
		Version:                  pgInt4(1), // PropertyTaxAssessment has no Version field; DB default
	}, nil
}

func assessmentToDomain(row taxdb.TaxPropertyAssessment) (*domain.PropertyTaxAssessment, error) {
	exemptions, err := mapFromJSONB(row.Exemptions)
	if err != nil {
		return nil, err
	}
	adjustments, err := mapFromJSONB(row.Adjustments)
	if err != nil {
		return nil, err
	}
	metadata, err := mapFromJSONB(row.Metadata)
	if err != nil {
		return nil, err
	}
	a := &domain.PropertyTaxAssessment{
		TaxAccountID:             pgUUIDToID(row.TaxAccountID),
		PropertyID:               pgUUIDToID(row.PropertyID),
		AssessmentNumber:         row.AssessmentNumber,
		TaxYear:                  int(row.TaxYear),
		TaxPeriod:                domain.TaxPeriod(row.TaxPeriod),
		TaxRate:                  pgconv.NumericToFloat(row.TaxRate),
		AssessedValueAmount:      row.AssessedValueAmount,
		AssessedValueCurrency:    orXOF(row.AssessedValueCurrency),
		TaxAmountAmount:          row.TaxAmountAmount,
		TaxAmountCurrency:        orXOF(row.TaxAmountCurrency),
		TaxAuthority:             row.TaxAuthority,
		TaxAuthorityReference:    textPtr(row.TaxAuthorityReference),
		TaxJurisdiction:          textPtr(row.TaxJurisdiction),
		PropertyTaxID:            textPtr(row.PropertyTaxID),
		AssessmentDate:           tstzToTime(row.AssessmentDate),
		IssuedDate:               tstzToTime(row.IssuedDate),
		DueDate:                  tstzToTime(row.DueDate),
		DelinquentDate:           tstzToTimePtr(row.DelinquentDate),
		Exemptions:               exemptions,
		ExemptionAmountAmount:    row.ExemptionAmountAmount.Int64,
		ExemptionAmountCurrency:  orXOF(textVal(row.ExemptionAmountCurrency)),
		Adjustments:              adjustments,
		AdjustmentAmountAmount:   row.AdjustmentAmountAmount.Int64,
		AdjustmentAmountCurrency: orXOF(textVal(row.AdjustmentAmountCurrency)),
		FinalTaxAmountAmount:     row.FinalTaxAmountAmount,
		FinalTaxAmountCurrency:   orXOF(row.FinalTaxAmountCurrency),
		PropertyType:             textPtr(row.PropertyType),
		PropertyUse:              textPtr(row.PropertyUse),
		LandArea:                 numericToFloatPtr(row.LandArea),
		BuildingArea:             numericToFloatPtr(row.BuildingArea),
		PaymentStatus:            domain.TaxPaymentStatus(textVal(row.PaymentStatus)),
		TotalPaidAmount:          row.TotalPaidAmount.Int64,
		TotalPaidCurrency:        orXOF(textVal(row.TotalPaidCurrency)),
		BalanceDueAmount:         row.BalanceDueAmount.Int64,
		BalanceDueCurrency:       orXOF(textVal(row.BalanceDueCurrency)),
		OwnerID:                  pgUUIDToIDPtr(row.OwnerID),
		OwnerSharePercentage:     numericToFloatPtr(row.OwnerSharePercentage),
		AppealStatus:             appealStatusFromPg(row.AppealStatus),
		AppealDate:               tstzToTimePtr(row.AppealDate),
		AppealReference:          textPtr(row.AppealReference),
		AppealOutcome:            textPtr(row.AppealOutcome),
		AssessmentDocumentURL:    textVal(row.AssessmentDocumentUrl),
		ReceiptDocumentURLs:      row.ReceiptDocumentUrls,
		AppealDocumentURLs:       row.AppealDocumentUrls,
		Notes:                    textPtr(row.Notes),
		Metadata:                 metadata,
	}
	a.ID = pgUUIDToID(row.ID)
	a.TenantID = pgUUIDToID(row.TenantID)
	a.CreatedAt = tstzToTime(row.CreatedAt)
	a.UpdatedAt = tstzToTime(row.UpdatedAt)
	a.CreatedBy = pgUUIDToID(row.CreatedBy)
	a.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	a.LoadMoneyFields()
	return a, nil
}

// --- small local helpers ---------------------------------------------------------

func orXOF(cur string) string {
	if cur == "" {
		return "XOF"
	}
	return cur
}

func pgNumericFromPtr(f *float64) pgtype.Numeric {
	if f == nil {
		return pgtype.Numeric{}
	}
	return pgconv.PgNumeric(*f)
}

func numericToFloatPtr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	v := pgconv.NumericToFloat(n)
	return &v
}

func jsonbFromMap(m map[string]interface{}) ([]byte, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if string(b) == "null" {
		return []byte("{}"), nil
	}
	return b, nil
}

func mapFromJSONB(b []byte) (map[string]interface{}, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func appealStatusPtr(s *domain.AppealStatus) *string {
	if s == nil {
		return nil
	}
	v := string(*s)
	return &v
}

func appealStatusFromPg(t pgtype.Text) *domain.AppealStatus {
	if !t.Valid {
		return nil
	}
	v := domain.AppealStatus(t.String)
	return &v
}
