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

// SqlcTaxLegalProceedingRepository is the sqlc/pgx implementation of
// interfaces.TaxLegalProceedingRepository. tax.tax_legal_proceedings is FORCE ROW LEVEL SECURITY,
// so every method runs through database.InTenantTx. Money is split columns (disputed/penalty/
// interest/settlement); payment_plan/metadata are jsonb maps and case_documents is a jsonb array —
// (un)marshalled inline. The domain was reshaped to this table's schema (the authoritative migrated
// one); hard delete (no soft-delete column). The id/case-number reads rely on RLS for isolation.
type SqlcTaxLegalProceedingRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxLegalProceedingRepository creates a new sqlc/pgx tax legal proceeding repository.
func NewSqlcTaxLegalProceedingRepository(pool *pgxpool.Pool) *SqlcTaxLegalProceedingRepository {
	return &SqlcTaxLegalProceedingRepository{pool: pool}
}

var _ interfaces.TaxLegalProceedingRepository = (*SqlcTaxLegalProceedingRepository)(nil)

// Save inserts a new legal proceeding.
func (r *SqlcTaxLegalProceedingRepository) Save(ctx context.Context, p *domain.TaxLegalProceeding) error {
	return database.InTenantTx(ctx, r.pool, p.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			params, err := createLegalProceedingParams(p)
			if err != nil {
				return err
			}
			return taxsqlc.NewQuerier(tx).CreateTaxLegalProceeding(ctx, params)
		})
}

// Update updates an existing legal proceeding (updated_at bumped to NOW()).
func (r *SqlcTaxLegalProceedingRepository) Update(ctx context.Context, p *domain.TaxLegalProceeding) error {
	return database.InTenantTx(ctx, r.pool, p.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			paymentPlan, err := jsonbFromMap(p.PaymentPlan)
			if err != nil {
				return err
			}
			caseDocuments, err := jsonArray(p.CaseDocuments)
			if err != nil {
				return err
			}
			metadata, err := jsonbFromMap(p.Metadata)
			if err != nil {
				return err
			}
			rows, err := taxsqlc.NewQuerier(tx).UpdateTaxLegalProceeding(ctx, taxdb.UpdateTaxLegalProceedingParams{
				ID:                       idToPgUUID(p.ID),
				TaxAccountID:             idToPgUUID(p.TaxAccountID),
				CaseType:                 p.CaseType,
				InitiatedBy:              p.InitiatedBy,
				TaxAuthority:             p.TaxAuthority,
				LegalRepresentative:      pgTextFromPtr(p.LegalRepresentative),
				DisputedAmountAmount:     pgInt8(p.DisputedAmount.Amount),
				DisputedAmountCurrency:   pgCurrency(p.DisputedAmount.Currency),
				PenaltyAmountAmount:      pgInt8(p.PenaltyAmount.Amount),
				PenaltyAmountCurrency:    pgCurrency(p.PenaltyAmount.Currency),
				InterestAmountAmount:     pgInt8(p.InterestAmount.Amount),
				InterestAmountCurrency:   pgCurrency(p.InterestAmount.Currency),
				Status:                   pgText(p.Status),
				FilingDate:               pgTimestamptz(p.FilingDate),
				HearingDate:              pgTimestamptzFromPtr(p.HearingDate),
				DecisionDate:             pgTimestamptzFromPtr(p.DecisionDate),
				AppealDeadline:           pgTimestamptzFromPtr(p.AppealDeadline),
				Outcome:                  pgTextFromPtr(p.Outcome),
				SettlementAmountAmount:   pgInt8(p.SettlementAmount.Amount),
				SettlementAmountCurrency: pgCurrency(p.SettlementAmount.Currency),
				PaymentPlan:              paymentPlan,
				CaseDocuments:            caseDocuments,
				Notes:                    pgTextFromPtr(p.Notes),
				Metadata:                 metadata,
				UpdatedBy:                idToPgUUID(p.UpdatedBy),
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxLegalProceeding", p.ID.String())
			}
			return nil
		})
}

// FindByID retrieves a legal proceeding by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxLegalProceedingRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TaxLegalProceeding, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxLegalProceeding, error) {
		return q.GetTaxLegalProceedingByID(ctx, idToPgUUID(id))
	}, id.String())
}

// FindByCaseNumber finds a legal proceeding by case number.
func (r *SqlcTaxLegalProceedingRepository) FindByCaseNumber(ctx context.Context, caseNumber string) (*domain.TaxLegalProceeding, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxLegalProceeding, error) {
		return q.GetTaxLegalProceedingByCaseNumber(ctx, caseNumber)
	}, caseNumber)
}

// Delete hard-deletes a legal proceeding by ID.
func (r *SqlcTaxLegalProceedingRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).DeleteTaxLegalProceeding(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxLegalProceeding", id.String())
			}
			return nil
		})
}

// FindByTaxAccountID finds proceedings by tax account ID.
func (r *SqlcTaxLegalProceedingRepository) FindByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) ([]*domain.TaxLegalProceeding, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxLegalProceeding, error) {
		return q.FindTaxLegalProceedingsByTaxAccountID(ctx, idToPgUUID(taxAccountID))
	})
}

// FindByStatus finds proceedings by status.
func (r *SqlcTaxLegalProceedingRepository) FindByStatus(ctx context.Context, tenantID sharedDomain.ID, status string) ([]*domain.TaxLegalProceeding, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxLegalProceeding, error) {
		return q.FindTaxLegalProceedingsByStatus(ctx, taxdb.FindTaxLegalProceedingsByStatusParams{
			TenantID: idToPgUUID(tenantID), Status: pgText(status),
		})
	})
}

// FindByType finds proceedings by case type.
func (r *SqlcTaxLegalProceedingRepository) FindByType(ctx context.Context, tenantID sharedDomain.ID, caseType string) ([]*domain.TaxLegalProceeding, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxLegalProceeding, error) {
		return q.FindTaxLegalProceedingsByCaseType(ctx, taxdb.FindTaxLegalProceedingsByCaseTypeParams{
			TenantID: idToPgUUID(tenantID), CaseType: caseType,
		})
	})
}

// FindActive finds active (open/in_progress/appealed) proceedings.
func (r *SqlcTaxLegalProceedingRepository) FindActive(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxLegalProceeding, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxLegalProceeding, error) {
		return q.FindActiveTaxLegalProceedings(ctx, idToPgUUID(tenantID))
	})
}

// GetLegalProceedingStats computes proceeding statistics for a tenant in a single query.
func (r *SqlcTaxLegalProceedingRepository) GetLegalProceedingStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.LegalProceedingStats, error) {
	var out *domain.LegalProceedingStats
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetTaxLegalProceedingStats(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			rate := float64(0)
			if row.TotalProceedings > 0 {
				rate = float64(row.ResolvedProceedings) / float64(row.TotalProceedings) * 100
			}
			out = &domain.LegalProceedingStats{
				ActiveProceedings:   row.ActiveProceedings,
				ResolvedProceedings: row.ResolvedProceedings,
				TotalOutstanding:    sharedDomain.Money{Amount: row.TotalOutstanding, Currency: currencyOrDefault(row.Currency)},
				AverageDuration:     row.AvgDurationDays,
				ResolutionRate:      rate,
			}
			return nil
		})
	return out, err
}

// --- shared helpers --------------------------------------------------------------

func (r *SqlcTaxLegalProceedingRepository) one(ctx context.Context, get func(*taxdb.Queries) (taxdb.TaxTaxLegalProceeding, error), notFoundKey string) (*domain.TaxLegalProceeding, error) {
	var out *domain.TaxLegalProceeding
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxLegalProceeding", notFoundKey)
				}
				return err
			}
			p, err := legalProceedingToDomain(row)
			if err != nil {
				return err
			}
			out = p
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SqlcTaxLegalProceedingRepository) many(ctx context.Context, tenantID string, list func(*taxdb.Queries) ([]taxdb.TaxTaxLegalProceeding, error)) ([]*domain.TaxLegalProceeding, error) {
	var out []*domain.TaxLegalProceeding
	err := database.InTenantTx(ctx, r.pool, tenantID, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(taxsqlc.NewQuerier(tx))
			if err != nil {
				return err
			}
			out = make([]*domain.TaxLegalProceeding, 0, len(rows))
			for _, row := range rows {
				p, err := legalProceedingToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, p)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func createLegalProceedingParams(p *domain.TaxLegalProceeding) (taxdb.CreateTaxLegalProceedingParams, error) {
	paymentPlan, err := jsonbFromMap(p.PaymentPlan)
	if err != nil {
		return taxdb.CreateTaxLegalProceedingParams{}, err
	}
	caseDocuments, err := jsonArray(p.CaseDocuments)
	if err != nil {
		return taxdb.CreateTaxLegalProceedingParams{}, err
	}
	metadata, err := jsonbFromMap(p.Metadata)
	if err != nil {
		return taxdb.CreateTaxLegalProceedingParams{}, err
	}
	return taxdb.CreateTaxLegalProceedingParams{
		ID:                       idToPgUUID(p.ID),
		TenantID:                 idToPgUUID(p.TenantID),
		TaxAccountID:             idToPgUUID(p.TaxAccountID),
		CaseNumber:               p.CaseNumber,
		CaseType:                 p.CaseType,
		InitiatedBy:              p.InitiatedBy,
		TaxAuthority:             p.TaxAuthority,
		LegalRepresentative:      pgTextFromPtr(p.LegalRepresentative),
		DisputedAmountAmount:     pgInt8(p.DisputedAmount.Amount),
		DisputedAmountCurrency:   pgCurrency(p.DisputedAmount.Currency),
		PenaltyAmountAmount:      pgInt8(p.PenaltyAmount.Amount),
		PenaltyAmountCurrency:    pgCurrency(p.PenaltyAmount.Currency),
		InterestAmountAmount:     pgInt8(p.InterestAmount.Amount),
		InterestAmountCurrency:   pgCurrency(p.InterestAmount.Currency),
		Status:                   pgText(p.Status),
		FilingDate:               pgTimestamptz(p.FilingDate),
		HearingDate:              pgTimestamptzFromPtr(p.HearingDate),
		DecisionDate:             pgTimestamptzFromPtr(p.DecisionDate),
		AppealDeadline:           pgTimestamptzFromPtr(p.AppealDeadline),
		Outcome:                  pgTextFromPtr(p.Outcome),
		SettlementAmountAmount:   pgInt8(p.SettlementAmount.Amount),
		SettlementAmountCurrency: pgCurrency(p.SettlementAmount.Currency),
		PaymentPlan:              paymentPlan,
		CaseDocuments:            caseDocuments,
		Notes:                    pgTextFromPtr(p.Notes),
		Metadata:                 metadata,
		CreatedAt:                pgTimestamptz(p.CreatedAt),
		UpdatedAt:                pgTimestamptz(p.UpdatedAt),
		CreatedBy:                idToPgUUID(p.CreatedBy),
		UpdatedBy:                idToPgUUID(p.UpdatedBy),
	}, nil
}

func legalProceedingToDomain(row taxdb.TaxTaxLegalProceeding) (*domain.TaxLegalProceeding, error) {
	paymentPlan, err := mapFromJSONB(row.PaymentPlan)
	if err != nil {
		return nil, err
	}
	metadata, err := mapFromJSONB(row.Metadata)
	if err != nil {
		return nil, err
	}
	caseDocuments, err := stringsFromJSON(row.CaseDocuments)
	if err != nil {
		return nil, err
	}
	p := &domain.TaxLegalProceeding{
		TaxAccountID:        pgUUIDToID(row.TaxAccountID),
		CaseNumber:          row.CaseNumber,
		CaseType:            row.CaseType,
		InitiatedBy:         row.InitiatedBy,
		TaxAuthority:        row.TaxAuthority,
		LegalRepresentative: textPtr(row.LegalRepresentative),
		DisputedAmount:      money(row.DisputedAmountAmount.Int64, row.DisputedAmountCurrency),
		PenaltyAmount:       money(row.PenaltyAmountAmount.Int64, row.PenaltyAmountCurrency),
		InterestAmount:      money(row.InterestAmountAmount.Int64, row.InterestAmountCurrency),
		SettlementAmount:    money(row.SettlementAmountAmount.Int64, row.SettlementAmountCurrency),
		Status:              textVal(row.Status),
		FilingDate:          tstzToTime(row.FilingDate),
		HearingDate:         tstzToTimePtr(row.HearingDate),
		DecisionDate:        tstzToTimePtr(row.DecisionDate),
		AppealDeadline:      tstzToTimePtr(row.AppealDeadline),
		Outcome:             textPtr(row.Outcome),
		PaymentPlan:         paymentPlan,
		CaseDocuments:       caseDocuments,
		Notes:               textPtr(row.Notes),
		Metadata:            metadata,
	}
	p.ID = pgUUIDToID(row.ID)
	p.TenantID = pgUUIDToID(row.TenantID)
	p.CreatedAt = tstzToTime(row.CreatedAt)
	p.UpdatedAt = tstzToTime(row.UpdatedAt)
	p.CreatedBy = pgUUIDToID(row.CreatedBy)
	p.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	return p, nil
}

// jsonArray marshals a string slice to a jsonb array ([] for nil).
func jsonArray(ss []string) ([]byte, error) {
	if len(ss) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(ss)
}

// stringsFromJSON reconstructs a string slice from a jsonb array (nil for empty/NULL).
func stringsFromJSON(b []byte) ([]string, error) {
	if len(b) == 0 || string(b) == "null" || string(b) == "[]" {
		return nil, nil
	}
	var ss []string
	if err := json.Unmarshal(b, &ss); err != nil {
		return nil, err
	}
	return ss, nil
}
