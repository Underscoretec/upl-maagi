package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// dossier_repository.go — fiscal years, yearly tax files, DGI notices and instalments (property tax P0.2)
// over the RLS-fenced pgx pool. Every call runs in a tenant transaction.

// SqlcDossierRepository implements interfaces.DossierRepository.
type SqlcDossierRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcDossierRepository creates the repository.
func NewSqlcDossierRepository(pool *pgxpool.Pool) *SqlcDossierRepository {
	return &SqlcDossierRepository{pool: pool}
}

var _ interfaces.DossierRepository = (*SqlcDossierRepository)(nil)

func (r *SqlcDossierRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func optPgUUID(id *sharedDomain.ID) pgtype.UUID {
	if id == nil || id.IsZero() {
		return pgtype.UUID{}
	}
	return idToPgUUID(*id)
}

// utcPtr returns the time in UTC: due and issue dates are calendar dates stored at midnight UTC, so they
// must not be shifted into the server's zone on the way out.
func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func fiscalYearFrom(id, tenant pgtype.UUID, country string, year int32, ruleSet, status string, openedBy pgtype.UUID,
	openedAt pgtype.Timestamptz, closedBy pgtype.UUID, closedAt pgtype.Timestamptz) domain.FiscalYear {
	return domain.FiscalYear{
		ID: pgUUIDToID(id), TenantID: pgUUIDToID(tenant), CountryCode: country, Year: int(year), RuleSetID: ruleSet,
		Status: domain.FiscalYearStatus(status), OpenedBy: pgUUIDToID(openedBy), OpenedAt: openedAt.Time,
		ClosedBy: pgUUIDToIDPtr(closedBy), ClosedAt: tstzToTimePtr(closedAt),
	}
}

// GetFiscalYear returns the fiscal year, or nil when it is not open.
func (r *SqlcDossierRepository) GetFiscalYear(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int) (*domain.FiscalYear, error) {
	var out *domain.FiscalYear
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetFiscalYear(ctx, taxdb.GetFiscalYearParams{TenantID: idToPgUUID(tenantID), CountryCode: countryCode, FiscalYear: int32(year)})
		if err != nil {
			return err
		}
		fy := fiscalYearFrom(row.ID, row.TenantID, row.CountryCode, row.FiscalYear, row.RuleSetID, row.Status, row.OpenedBy, row.OpenedAt, row.ClosedBy, row.ClosedAt)
		out = &fy
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// GetFiscalYearByID returns the fiscal year, or nil when not found.
func (r *SqlcDossierRepository) GetFiscalYearByID(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.FiscalYear, error) {
	var out *domain.FiscalYear
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetFiscalYearByID(ctx, taxdb.GetFiscalYearByIDParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		fy := fiscalYearFrom(row.ID, row.TenantID, row.CountryCode, row.FiscalYear, row.RuleSetID, row.Status, row.OpenedBy, row.OpenedAt, row.ClosedBy, row.ClosedAt)
		out = &fy
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// ListFiscalYears returns the country's fiscal years, newest first.
func (r *SqlcDossierRepository) ListFiscalYears(ctx context.Context, tenantID sharedDomain.ID, countryCode string) ([]interfaces.FiscalYearSummary, error) {
	out := []interfaces.FiscalYearSummary{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListFiscalYears(ctx, taxdb.ListFiscalYearsParams{TenantID: idToPgUUID(tenantID), CountryCode: countryCode})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.FiscalYearSummary{
				FiscalYear:   fiscalYearFrom(row.ID, row.TenantID, row.CountryCode, row.FiscalYear, row.RuleSetID, row.Status, row.OpenedBy, row.OpenedAt, row.ClosedBy, row.ClosedAt),
				DossierCount: row.DossierCount,
			})
		}
		return nil
	})
	return out, err
}

// ListTaxMandates returns the active tax engagements of the year.
func (r *SqlcDossierRepository) ListTaxMandates(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int) ([]interfaces.TaxMandate, error) {
	out := []interfaces.TaxMandate{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxMandatesForYear(ctx, taxdb.ListTaxMandatesForYearParams{TenantID: idToPgUUID(tenantID), CountryCode: countryCode, FiscalYear: int32(year)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxMandate{
				EngagementID: pgUUIDToID(row.EngagementID), PropertyID: pgUUIDToID(row.PropertyID), OwnerID: pgUUIDToID(row.OwnerID),
				PropertyLabel: row.PropertyLabel, TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				TaxableAssetID: pgUUIDToIDPtr(row.TaxableAssetID),
			})
		}
		return nil
	})
	return out, err
}

// SaveYearDossiers stores the fiscal year when new and every missing tax file in one transaction.
func (r *SqlcDossierRepository) SaveYearDossiers(ctx context.Context, fy *domain.FiscalYear, isNew bool, dossiers []*domain.AnnualDossier) (int, error) {
	created := 0
	err := r.inTx(ctx, fy.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if isNew {
			if err := q.InsertFiscalYear(ctx, taxdb.InsertFiscalYearParams{
				ID: idToPgUUID(fy.ID), TenantID: idToPgUUID(fy.TenantID), CountryCode: fy.CountryCode, FiscalYear: int32(fy.Year),
				RuleSetID: fy.RuleSetID, Status: string(fy.Status), OpenedBy: idToPgUUID(fy.OpenedBy), OpenedAt: pgTimestamptz(fy.OpenedAt),
			}); err != nil {
				return fmt.Errorf("insert fiscal year: %w", err)
			}
		}
		for _, d := range dossiers {
			n, err := q.InsertDossierIfMissing(ctx, taxdb.InsertDossierIfMissingParams{
				ID: idToPgUUID(d.ID), TenantID: idToPgUUID(d.TenantID), FiscalYearID: idToPgUUID(fy.ID),
				TaxableAssetID: idToPgUUID(d.TaxableAssetID), TaxpayerProfileID: optPgUUID(d.TaxpayerProfileID),
				TaxpayerOwnerID: idToPgUUID(d.TaxpayerOwnerID), EngagementID: optPgUUID(d.EngagementID),
				Currency: d.Currency, Origin: string(d.Origin), CreatedBy: optPgUUID(&d.CreatedBy),
			})
			if err != nil {
				return fmt.Errorf("insert tax file: %w", err)
			}
			created += int(n)
		}
		return nil
	})
	return created, err
}

func dossierPageArgs(offset, limit int) (int32, int32) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return int32(offset), int32(limit)
}

// ListDossiers returns one page of tax files and the total.
func (r *SqlcDossierRepository) ListDossiers(ctx context.Context, tenantID sharedDomain.ID, f interfaces.DossierFilter) ([]interfaces.DossierSummary, int64, error) {
	out := []interfaces.DossierSummary{}
	var total int64
	offset, limit := dossierPageArgs(f.Offset, f.Limit)
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossiers(ctx, taxdb.ListDossiersParams{
			TenantID: idToPgUUID(tenantID), FiscalYearID: idToPgUUID(f.FiscalYearID), Status: optText(f.Status),
			OwnerID: optPgUUID(f.OwnerID), NoticeState: optText(f.NoticeState), Search: optText(f.Search),
			PageOffset: offset, PageLimit: limit,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			total = row.TotalCount
			out = append(out, interfaces.DossierSummary{
				ID: pgUUIDToID(row.ID), FiscalYearID: pgUUIDToID(row.FiscalYearID), TaxableAssetID: pgUUIDToID(row.TaxableAssetID),
				AssetLabel: row.AssetLabel, AssetAuthorityReference: row.AssetAuthorityReference, PropertyTitle: row.PropertyTitle,
				PropertyCode: row.PropertyCode,
				Taxpayer:     interfaces.DossierParty{OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Name: row.OwnerName, Salutation: row.OwnerSalutation, Code: row.OwnerCode},
				TaxpayerType: row.TaxpayerType, EngagementID: pgUUIDToIDPtr(row.EngagementID), Status: row.Status,
				MutationStatus: row.MutationStatus, Origin: row.Origin, Currency: row.Currency,
				Totals: interfaces.DossierTotals{
					Assessed: row.Assessed, Obligations: row.ObligationsTotal, Paid: row.PaidTotal,
					CarriedForward: row.CarriedForwardArrears, Credits: row.CreditsTotal, NoticeCount: row.NoticeCount, OverdueCount: row.OverdueCount,
					NextDueDate: utcPtr(tstzToTimePtr(row.NextDueDate)),
				},
				CreatedAt: row.CreatedAt.Time,
			})
		}
		return nil
	})
	return out, total, err
}

func assessmentFrom(tenantID sharedDomain.ID, id, dossierID, profileID pgtype.UUID, number, status string, issue, due pgtype.Timestamptz,
	doc, notes pgtype.Text, currency, source, verification string, createdBy pgtype.UUID, createdAt pgtype.Timestamptz) *domain.Assessment {
	return &domain.Assessment{
		ID: pgUUIDToID(id), TenantID: tenantID, DossierID: pgUUIDToID(dossierID), TaxpayerProfileID: pgUUIDToID(profileID),
		NoticeNumber: number, IssueDate: issue.Time.UTC(), DueDate: utcPtr(tstzToTimePtr(due)), Lines: []domain.AssessmentLine{},
		Currency: currency, DocumentURL: textVal(doc), Notes: textVal(notes),
		Source: domain.AssessmentSource(source), Verification: domain.AssessmentVerification(verification), Status: status,
		CreatedBy: pgUUIDToID(createdBy), CreatedAt: createdAt.Time,
	}
}

// loadNoticeLines fills the lines of the given notices in one query.
func loadNoticeLines(ctx context.Context, q *taxdb.Queries, tenantID sharedDomain.ID, notices []*domain.Assessment) error {
	if len(notices) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, len(notices))
	byID := make(map[sharedDomain.ID]*domain.Assessment, len(notices))
	for i, n := range notices {
		ids[i] = idToPgUUID(n.ID)
		byID[n.ID] = n
	}
	rows, err := q.ListNoticeLines(ctx, taxdb.ListNoticeLinesParams{TenantID: idToPgUUID(tenantID), NoticeIds: ids})
	if err != nil {
		return fmt.Errorf("list notice lines: %w", err)
	}
	for _, row := range rows {
		if n := byID[pgUUIDToID(row.NoticeID)]; n != nil {
			n.Lines = append(n.Lines, domain.AssessmentLine{Component: row.ComponentCode, Amount: row.Amount})
		}
	}
	return nil
}

func obligationFrom(row taxdb.ListObligationsRow) interfaces.ObligationView {
	return interfaces.ObligationView{
		ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), AssessmentID: pgUUIDToIDPtr(row.AssessmentID),
		Number: int(row.InstallmentNumber), Quarter: int(row.Quarter.Int32), DueDate: row.DueDate.Time.UTC(),
		Status: row.PaymentStatus, Amount: row.Amount, Paid: row.Paid, Currency: row.Currency,
		PaymentDate: utcPtr(tstzToTimePtr(row.PaymentDate)), Source: row.Source, TaxableAssetID: pgUUIDToID(row.TaxableAssetID),
		AssetLabel: row.AssetLabel,
		Taxpayer:   interfaces.DossierParty{OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Name: row.OwnerName, Salutation: row.OwnerSalutation},
	}
}

// GetDossier returns the tax file with its properties, notices and instalments, or nil when not found.
func (r *SqlcDossierRepository) GetDossier(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.DossierDetail, error) {
	var out *interfaces.DossierDetail
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetDossier(ctx, taxdb.GetDossierParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		d := &interfaces.DossierDetail{
			Dossier: domain.AnnualDossier{
				ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), FiscalYearID: pgUUIDToID(row.FiscalYearID),
				TaxableAssetID: pgUUIDToID(row.TaxableAssetID), TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				TaxpayerOwnerID: pgUUIDToID(row.TaxpayerOwnerID), CurrentOwnerID: pgUUIDToID(row.CurrentOwnerID),
				RegisteredTaxpayerOwnerID: pgUUIDToID(row.RegisteredTaxpayerOwnerID), FundingPartyOwnerID: pgUUIDToID(row.FundingPartyOwnerID),
				MutationStatus: domain.MutationStatus(row.MutationStatus), EngagementID: pgUUIDToIDPtr(row.EngagementID),
				Status: domain.DossierStatus(row.Status), Currency: row.Currency, CarriedForwardArrears: row.CarriedForwardArrears,
				Origin: domain.DossierOrigin(row.Origin), CreatedBy: pgUUIDToID(row.CreatedBy), CreatedAt: row.CreatedAt.Time,
				UpdatedAt: row.UpdatedAt.Time,
			},
			FiscalYear: int(row.FiscalYear), CountryCode: row.CountryCode, RuleSetID: row.RuleSetID, FiscalYearStatus: row.FiscalYearStatus,
			AssetLabel: row.AssetLabel, AssetKind: row.AssetKind, AssetAuthorityRef: row.AssetAuthorityReference,
			Taxpayer:     interfaces.DossierParty{OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Name: row.OwnerName, Salutation: row.OwnerSalutation, Code: row.OwnerCode},
			TaxpayerType: row.TaxpayerType,
			Properties:   []interfaces.DossierProperty{}, Assessments: []*domain.Assessment{}, Obligations: []interfaces.ObligationView{},
		}
		props, err := q.ListDossierProperties(ctx, taxdb.ListDossierPropertiesParams{TenantID: idToPgUUID(tenantID), AssetID: row.TaxableAssetID})
		if err != nil {
			return err
		}
		for _, p := range props {
			d.Properties = append(d.Properties, interfaces.DossierProperty{ID: pgUUIDToID(p.ID), Title: p.Title, Code: p.PropertyCode})
		}
		notices, err := q.ListAssessmentsByDossier(ctx, taxdb.ListAssessmentsByDossierParams{TenantID: idToPgUUID(tenantID), DossierID: row.ID})
		if err != nil {
			return err
		}
		for _, n := range notices {
			d.Assessments = append(d.Assessments, assessmentFrom(tenantID, n.ID, n.DossierID, row.TaxpayerProfileID, n.NoticeNumber, n.Status,
				n.IssueDate, n.DueDate, n.DocumentUrl, n.Notes, n.Currency, n.Source, n.Verification, n.CreatedBy, n.CreatedAt))
		}
		if err := loadNoticeLines(ctx, q, tenantID, d.Assessments); err != nil {
			return err
		}
		obligations, err := q.ListObligations(ctx, taxdb.ListObligationsParams{TenantID: idToPgUUID(tenantID), DossierID: row.ID, PageLimit: 1000})
		if err != nil {
			return err
		}
		for _, o := range obligations {
			d.Obligations = append(d.Obligations, obligationFrom(o))
		}
		credits, err := q.ListTaxCreditsForDossier(ctx, taxdb.ListTaxCreditsForDossierParams{DossierID: row.ID, TenantID: idToPgUUID(tenantID)})
		if err != nil {
			return err
		}
		d.Credits = make([]domain.TaxCredit, 0, len(credits))
		for _, c := range credits {
			d.Credits = append(d.Credits, rowToTaxCredit(c))
		}
		out = d
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// CountActiveAssessments counts the notices of a tax file that are not cancelled.
func (r *SqlcDossierRepository) CountActiveAssessments(ctx context.Context, tenantID, dossierID sharedDomain.ID) (int64, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.CountActiveAssessments(ctx, taxdb.CountActiveAssessmentsParams{TenantID: idToPgUUID(tenantID), DossierID: idToPgUUID(dossierID)})
		return err
	})
	return n, err
}

// RecordAssessment stores a DGI notice and its instalments in one transaction.
func (r *SqlcDossierRepository) RecordAssessment(ctx context.Context, a *domain.Assessment, taxYear int, lines []domain.ObligationLine) error {
	return r.inTx(ctx, a.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if err := q.InsertAssessment(ctx, taxdb.InsertAssessmentParams{
			ID: idToPgUUID(a.ID), TenantID: idToPgUUID(a.TenantID), TaxAccountID: idToPgUUID(a.TaxpayerProfileID),
			DossierID: idToPgUUID(a.DossierID), NoticeNumber: a.NoticeNumber, Status: a.Status, IssueDate: pgTimestamptz(a.IssueDate),
			DueDate: pgTimestamptzFromPtr(a.DueDate), Title: a.NoticeNumber, Total: a.Total(), Currency: a.Currency,
			DocumentUrl: optText(a.DocumentURL), Notes: optText(a.Notes), Source: string(a.Source), Verification: string(a.Verification),
			CreatedBy: idToPgUUID(a.CreatedBy), CreatedAt: pgTimestamptz(a.CreatedAt),
		}); err != nil {
			return fmt.Errorf("insert notice: %w", err)
		}
		for _, l := range a.Lines {
			if err := q.InsertNoticeLine(ctx, taxdb.InsertNoticeLineParams{
				TenantID: idToPgUUID(a.TenantID), NoticeID: idToPgUUID(a.ID), ComponentCode: l.Component, Amount: l.Amount,
			}); err != nil {
				return fmt.Errorf("insert notice line: %w", err)
			}
		}
		source := "assessment"
		if a.Source == domain.AssessmentSourceImport {
			source = "import"
		}
		for _, l := range lines {
			if err := q.InsertObligation(ctx, taxdb.InsertObligationParams{
				ID: idToPgUUID(sharedDomain.NewID()), TenantID: idToPgUUID(a.TenantID), TaxAccountID: idToPgUUID(a.TaxpayerProfileID),
				DossierID: idToPgUUID(a.DossierID), AssessmentID: idToPgUUID(a.ID), Source: pgText(source),
				InstallmentNumber: int32(l.Number), TaxYear: int32(taxYear), Quarter: pgInt4(l.Quarter),
				DueDate: pgTimestamptz(l.DueDate), Amount: l.Amount, Currency: a.Currency,
				CreatedAt: pgTimestamptz(a.CreatedAt), CreatedBy: idToPgUUID(a.CreatedBy),
			}); err != nil {
				return fmt.Errorf("insert instalment: %w", err)
			}
		}
		return nil
	})
}

// GetAssessment returns a DGI notice recorded on a tax file, or nil when not found.
func (r *SqlcDossierRepository) GetAssessment(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.Assessment, error) {
	var out *domain.Assessment
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.GetAssessment(ctx, taxdb.GetAssessmentParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		out = assessmentFrom(tenantID, n.ID, n.DossierID, n.TaxAccountID, n.NoticeNumber, n.Status, n.IssueDate, n.DueDate,
			n.DocumentUrl, n.Notes, n.Currency, n.Source, n.Verification, n.CreatedBy, n.CreatedAt)
		return loadNoticeLines(ctx, q, tenantID, []*domain.Assessment{out})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// CancelAssessment cancels a notice and its unpaid instalments in one transaction.
func (r *SqlcDossierRepository) CancelAssessment(ctx context.Context, tenantID, id, by sharedDomain.ID) (int, error) {
	cancelled := 0
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.CancelAssessment(ctx, taxdb.CancelAssessmentParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id), UpdatedBy: idToPgUUID(by)})
		if err != nil {
			return err
		}
		if n == 0 {
			return pgx.ErrNoRows
		}
		m, err := q.CancelUnpaidObligationsOfAssessment(ctx, taxdb.CancelUnpaidObligationsOfAssessmentParams{
			TenantID: idToPgUUID(tenantID), AssessmentID: idToPgUUID(id), UpdatedBy: idToPgUUID(by),
		})
		cancelled = int(m)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found or already cancelled")
	}
	return cancelled, err
}

// ListObligations returns one page of instalments and the total.
func (r *SqlcDossierRepository) ListObligations(ctx context.Context, tenantID sharedDomain.ID, f interfaces.ObligationFilter) ([]interfaces.ObligationView, int64, error) {
	out := []interfaces.ObligationView{}
	var total int64
	offset, limit := dossierPageArgs(f.Offset, f.Limit)
	var dueBefore pgtype.Date
	if f.DueBefore != nil {
		dueBefore = pgDate(*f.DueBefore)
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListObligations(ctx, taxdb.ListObligationsParams{
			TenantID: idToPgUUID(tenantID), FiscalYearID: optPgUUID(f.FiscalYearID), DossierID: optPgUUID(f.DossierID),
			Status: optText(f.Status), DueBefore: dueBefore, PageOffset: offset, PageLimit: limit,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			total = row.TotalCount
			out = append(out, obligationFrom(row))
		}
		return nil
	})
	return out, total, err
}
