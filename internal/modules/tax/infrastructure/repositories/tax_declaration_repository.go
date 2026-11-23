package repositories

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxDeclarationRepository is the sqlc/pgx implementation of
// interfaces.TaxDeclarationRepository. tax.tax_declarations is FORCE ROW LEVEL SECURITY, so
// every method runs through database.InTenantTx (ambient tenant tx if present, else a fresh
// tenant-scoped tx). The money columns (declared/assessed/previous_arrears/penalties) and
// validation_errors are jsonb; this repo (un)marshals them to domain.Money / domain.JSONMap
// inline, matching the GORM Value()/Scan() semantics. The domain owns a subset of the wide
// table's columns — the rest keep their DB defaults, exactly as the GORM model did. The
// id/number/reference reads carry no tenant filter: RLS scopes them, matching the GORM path.
type SqlcTaxDeclarationRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxDeclarationRepository creates a new sqlc/pgx tax declaration repository.
func NewSqlcTaxDeclarationRepository(pool *pgxpool.Pool) *SqlcTaxDeclarationRepository {
	return &SqlcTaxDeclarationRepository{pool: pool}
}

var _ interfaces.TaxDeclarationRepository = (*SqlcTaxDeclarationRepository)(nil)

// Save inserts a new tax declaration.
func (r *SqlcTaxDeclarationRepository) Save(ctx context.Context, d *domain.TaxDeclaration) error {
	return database.InTenantTx(ctx, r.pool, d.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			declared, assessed, arrears, penalties, validationErrors, err := declarationJSON(d)
			if err != nil {
				return err
			}
			return taxsqlc.NewQuerier(tx).CreateTaxDeclaration(ctx, taxdb.CreateTaxDeclarationParams{
				ID:                idToPgUUID(d.ID),
				TenantID:          idToPgUUID(d.TenantID),
				TaxAccountID:      idToPgUUID(d.TaxAccountID),
				PropertyID:        idPtrToPgUUID(d.PropertyID),
				PropertyCode:      pgText(d.PropertyCode),
				TaxCenter:         pgText(d.TaxCenter),
				AccountingPost:    pgText(d.AccountingPost),
				DeclarationNumber: d.DeclarationNumber,
				FilingReference:   pgText(d.FilingReference),
				TaxYear:           int32(d.TaxYear),
				PeriodStart:       pgTimestamptz(d.PeriodStart),
				PeriodEnd:         pgTimestamptz(d.PeriodEnd),
				DeclarationType:   string(d.DeclarationType),
				FilingDate:        pgTimestamptz(d.FilingDate),
				FilingDeadline:    pgTimestamptz(d.FilingDeadline),
				SubmissionDate:    pgTimestamptzFromPtr(d.SubmittedDate),
				Status:            pgText(string(d.Status)),
				DeclaredAmount:    declared,
				AssessedAmount:    assessed,
				PreviousArrears:   arrears,
				Penalties:         penalties,
				AmendmentOf:       idPtrToPgUUID(d.AmendmentOf),
				DocumentUrl:       pgText(d.DocumentURL),
				ValidationErrors:  validationErrors,
				SubmittedBy:       idPtrToPgUUID(d.SubmittedBy),
				ReviewedBy:        idPtrToPgUUID(d.ReviewedBy),
				ReviewedAt:        pgTimestamptzFromPtr(d.ReviewedAt),
				Notes:             pgText(d.Notes),
				CreatedAt:         pgTimestamptz(d.CreatedAt),
				UpdatedAt:         pgTimestamptz(d.UpdatedAt),
				CreatedBy:         idToPgUUID(d.CreatedBy),
				UpdatedBy:         idToPgUUID(d.UpdatedBy),
			})
		})
}

// Update updates an existing tax declaration (updated_at bumped to NOW()).
func (r *SqlcTaxDeclarationRepository) Update(ctx context.Context, d *domain.TaxDeclaration) error {
	return database.InTenantTx(ctx, r.pool, d.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			declared, assessed, arrears, penalties, validationErrors, err := declarationJSON(d)
			if err != nil {
				return err
			}
			rows, err := taxsqlc.NewQuerier(tx).UpdateTaxDeclaration(ctx, taxdb.UpdateTaxDeclarationParams{
				ID:                idToPgUUID(d.ID),
				TaxAccountID:      idToPgUUID(d.TaxAccountID),
				PropertyID:        idPtrToPgUUID(d.PropertyID),
				PropertyCode:      pgText(d.PropertyCode),
				TaxCenter:         pgText(d.TaxCenter),
				AccountingPost:    pgText(d.AccountingPost),
				DeclarationNumber: d.DeclarationNumber,
				FilingReference:   pgText(d.FilingReference),
				TaxYear:           int32(d.TaxYear),
				PeriodStart:       pgTimestamptz(d.PeriodStart),
				PeriodEnd:         pgTimestamptz(d.PeriodEnd),
				DeclarationType:   string(d.DeclarationType),
				FilingDate:        pgTimestamptz(d.FilingDate),
				FilingDeadline:    pgTimestamptz(d.FilingDeadline),
				SubmissionDate:    pgTimestamptzFromPtr(d.SubmittedDate),
				Status:            pgText(string(d.Status)),
				DeclaredAmount:    declared,
				AssessedAmount:    assessed,
				PreviousArrears:   arrears,
				Penalties:         penalties,
				AmendmentOf:       idPtrToPgUUID(d.AmendmentOf),
				DocumentUrl:       pgText(d.DocumentURL),
				ValidationErrors:  validationErrors,
				SubmittedBy:       idPtrToPgUUID(d.SubmittedBy),
				ReviewedBy:        idPtrToPgUUID(d.ReviewedBy),
				ReviewedAt:        pgTimestamptzFromPtr(d.ReviewedAt),
				Notes:             pgText(d.Notes),
				UpdatedBy:         idToPgUUID(d.UpdatedBy),
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxDeclaration", d.ID.String())
			}
			return nil
		})
}

// FindByID retrieves a tax declaration by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxDeclarationRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TaxDeclaration, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxDeclaration, error) {
		return q.GetTaxDeclarationByID(ctx, idToPgUUID(id))
	}, id.String())
}

// FindByDeclarationNumber finds a declaration by declaration number.
func (r *SqlcTaxDeclarationRepository) FindByDeclarationNumber(ctx context.Context, number string) (*domain.TaxDeclaration, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxDeclaration, error) {
		return q.GetTaxDeclarationByNumber(ctx, number)
	}, number)
}

// FindByFilingReference finds a declaration by filing reference.
func (r *SqlcTaxDeclarationRepository) FindByFilingReference(ctx context.Context, reference string) (*domain.TaxDeclaration, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxDeclaration, error) {
		return q.GetTaxDeclarationByFilingReference(ctx, pgText(reference))
	}, reference)
}

// Delete deletes a tax declaration by ID (RLS-scoped to the ctx tenant). The GORM model
// carries no soft-delete field, so this is a hard delete — matching the prior behaviour.
func (r *SqlcTaxDeclarationRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).DeleteTaxDeclaration(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxDeclaration", id.String())
			}
			return nil
		})
}

// FindByTaxAccountID finds declarations by tax account ID.
func (r *SqlcTaxDeclarationRepository) FindByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationsByTaxAccountID(ctx, idToPgUUID(taxAccountID))
	})
}

// FindByTaxYear finds declarations by tenant and tax year (ordered by filing date).
func (r *SqlcTaxDeclarationRepository) FindByTaxYear(ctx context.Context, tenantID sharedDomain.ID, taxYear int) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationsByTaxYear(ctx, taxdb.FindTaxDeclarationsByTaxYearParams{
			TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
		})
	})
}

// FindByTenantIDAndYear finds declarations by tenant and tax year (ordered by created_at).
func (r *SqlcTaxDeclarationRepository) FindByTenantIDAndYear(ctx context.Context, tenantID sharedDomain.ID, taxYear int) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationsByTenantAndYear(ctx, taxdb.FindTaxDeclarationsByTenantAndYearParams{
			TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
		})
	})
}

// FindByStatus finds declarations by status.
func (r *SqlcTaxDeclarationRepository) FindByStatus(ctx context.Context, tenantID sharedDomain.ID, status domain.DeclarationStatus) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationsByStatus(ctx, taxdb.FindTaxDeclarationsByStatusParams{
			TenantID: idToPgUUID(tenantID), Status: pgText(string(status)),
		})
	})
}

// FindByType finds declarations by declaration type.
func (r *SqlcTaxDeclarationRepository) FindByType(ctx context.Context, tenantID sharedDomain.ID, declarationType domain.DeclarationType) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationsByType(ctx, taxdb.FindTaxDeclarationsByTypeParams{
			TenantID: idToPgUUID(tenantID), DeclarationType: string(declarationType),
		})
	})
}

// FindOverdueDeclarations finds overdue declarations (draft/pending past the deadline).
func (r *SqlcTaxDeclarationRepository) FindOverdueDeclarations(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindOverdueTaxDeclarations(ctx, idToPgUUID(tenantID))
	})
}

// FindAmendments finds amendment declarations for an original declaration. The link column
// is amendment_of (the GORM path queried a non-existent original_decl_id column).
func (r *SqlcTaxDeclarationRepository) FindAmendments(ctx context.Context, originalDeclarationID sharedDomain.ID) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindTaxDeclarationAmendments(ctx, idToPgUUID(originalDeclarationID))
	})
}

// FindPendingValidation finds submitted-but-unvalidated declarations.
func (r *SqlcTaxDeclarationRepository) FindPendingValidation(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxDeclaration, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error) {
		return q.FindPendingValidationTaxDeclarations(ctx, idToPgUUID(tenantID))
	})
}

// GetDeclarationStats retrieves declaration statistics for a tax year in a single query
// (the GORM path reused one *gorm.DB across sequential Count calls, leaking each WHERE into
// the next; the COUNT(*) FILTER form is the correct independent-tally equivalent).
func (r *SqlcTaxDeclarationRepository) GetDeclarationStats(ctx context.Context, tenantID sharedDomain.ID, taxYear int) (*domain.DeclarationStats, error) {
	var out *domain.DeclarationStats
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetTaxDeclarationStats(ctx, taxdb.GetTaxDeclarationStatsParams{
				TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
			})
			if err != nil {
				return err
			}
			completionRate := float64(0)
			onTimeRate := float64(0)
			if row.TotalDeclarations > 0 {
				completed := row.AcceptedDeclarations + row.RejectedDeclarations
				completionRate = float64(completed) / float64(row.TotalDeclarations) * 100
				onTimeRate = float64(row.OnTimeFilings) / float64(row.TotalDeclarations) * 100
			}
			out = &domain.DeclarationStats{
				TaxYear:              taxYear,
				TotalDeclarations:    row.TotalDeclarations,
				PendingDeclarations:  row.PendingDeclarations,
				AcceptedDeclarations: row.AcceptedDeclarations,
				RejectedDeclarations: row.RejectedDeclarations,
				OverdueDeclarations:  row.OverdueDeclarations,
				CompletionRate:       completionRate,
				OnTimeFilingRate:     onTimeRate,
			}
			return nil
		})
	return out, err
}

// --- shared read helpers ---------------------------------------------------------

func (r *SqlcTaxDeclarationRepository) one(ctx context.Context, get func(*taxdb.Queries) (taxdb.TaxTaxDeclaration, error), notFoundKey string) (*domain.TaxDeclaration, error) {
	var out *domain.TaxDeclaration
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxDeclaration", notFoundKey)
				}
				return err
			}
			d, err := taxDeclarationToDomain(row)
			if err != nil {
				return err
			}
			out = d
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SqlcTaxDeclarationRepository) many(ctx context.Context, tenantID string, list func(*taxdb.Queries) ([]taxdb.TaxTaxDeclaration, error)) ([]*domain.TaxDeclaration, error) {
	var out []*domain.TaxDeclaration
	err := database.InTenantTx(ctx, r.pool, tenantID, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(taxsqlc.NewQuerier(tx))
			if err != nil {
				return err
			}
			out = make([]*domain.TaxDeclaration, 0, len(rows))
			for _, row := range rows {
				d, err := taxDeclarationToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, d)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// declarationJSON marshals the four jsonb Money columns and validation_errors for a write.
func declarationJSON(d *domain.TaxDeclaration) (declared, assessed, arrears, penalties, validationErrors []byte, err error) {
	if declared, err = moneyJSON(d.DeclaredAmount); err != nil {
		return
	}
	if assessed, err = moneyJSON(d.AssessedAmount); err != nil {
		return
	}
	if arrears, err = moneyJSON(d.PreviousArrears); err != nil {
		return
	}
	if penalties, err = moneyJSON(d.Penalties); err != nil {
		return
	}
	validationErrors, err = json.Marshal(d.ValidationErrors)
	if err != nil {
		return
	}
	if string(validationErrors) == "null" {
		validationErrors = []byte("{}")
	}
	return
}

// taxDeclarationToDomain maps a row to the domain aggregate, reconstructing the Money value
// objects and JSONMap from jsonb (the inline equivalent of the GORM Scan hooks). The wide
// table's unmapped columns (assorted *_amount/*_currency scalars, validation/amendment
// bookkeeping) are not surfaced by the domain and are intentionally skipped.
func taxDeclarationToDomain(row taxdb.TaxTaxDeclaration) (*domain.TaxDeclaration, error) {
	declared, err := moneyFromJSON(row.DeclaredAmount)
	if err != nil {
		return nil, err
	}
	assessed, err := moneyFromJSON(row.AssessedAmount)
	if err != nil {
		return nil, err
	}
	arrears, err := moneyFromJSON(row.PreviousArrears)
	if err != nil {
		return nil, err
	}
	penalties, err := moneyFromJSON(row.Penalties)
	if err != nil {
		return nil, err
	}

	d := &domain.TaxDeclaration{
		TaxAccountID:      pgUUIDToID(row.TaxAccountID),
		PropertyCode:      textVal(row.PropertyCode),
		TaxCenter:         textVal(row.TaxCenter),
		AccountingPost:    textVal(row.AccountingPost),
		DeclarationNumber: row.DeclarationNumber,
		FilingReference:   textVal(row.FilingReference),
		TaxYear:           int(row.TaxYear),
		PeriodStart:       tstzToTime(row.PeriodStart),
		PeriodEnd:         tstzToTime(row.PeriodEnd),
		DeclarationType:   domain.DeclarationType(row.DeclarationType),
		FilingDate:        tstzToTime(row.FilingDate),
		FilingDeadline:    tstzToTime(row.FilingDeadline),
		SubmittedDate:     tstzToTimePtr(row.SubmissionDate),
		Status:            domain.DeclarationStatus(textVal(row.Status)),
		DeclaredAmount:    declared,
		AssessedAmount:    assessed,
		PreviousArrears:   arrears,
		Penalties:         penalties,
		DocumentURL:       textVal(row.DocumentUrl),
		ReviewedAt:        tstzToTimePtr(row.ReviewedAt),
		Notes:             textVal(row.Notes),
	}
	d.ID = pgUUIDToID(row.ID)
	d.TenantID = pgUUIDToID(row.TenantID)
	d.CreatedAt = tstzToTime(row.CreatedAt)
	d.UpdatedAt = tstzToTime(row.UpdatedAt)
	d.CreatedBy = pgUUIDToID(row.CreatedBy)
	d.UpdatedBy = pgUUIDToID(row.UpdatedBy)

	if row.PropertyID.Valid {
		pid := pgUUIDToID(row.PropertyID)
		d.PropertyID = &pid
	}
	if row.AmendmentOf.Valid {
		aid := pgUUIDToID(row.AmendmentOf)
		d.AmendmentOf = &aid
	}
	if row.SubmittedBy.Valid {
		sb := pgUUIDToID(row.SubmittedBy)
		d.SubmittedBy = &sb
	}
	if row.ReviewedBy.Valid {
		rb := pgUUIDToID(row.ReviewedBy)
		d.ReviewedBy = &rb
	}
	if len(row.ValidationErrors) > 0 && string(row.ValidationErrors) != "null" {
		if err := json.Unmarshal(row.ValidationErrors, &d.ValidationErrors); err != nil {
			return nil, err
		}
	}
	return d, nil
}
