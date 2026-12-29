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

// ListYearFileCoverage returns the eligible properties of the year with whether each has its tax file.
func (r *SqlcDossierRepository) ListYearFileCoverage(ctx context.Context, tenantID, fiscalYearID sharedDomain.ID, year int) ([]interfaces.YearFileCoverage, error) {
	out := []interfaces.YearFileCoverage{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListYearFileCoverage(ctx, taxdb.ListYearFileCoverageParams{TenantID: idToPgUUID(tenantID), FiscalYearID: idToPgUUID(fiscalYearID), FiscalYear: int32(year)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.YearFileCoverage{
				EngagementID: pgUUIDToID(row.EngagementID), PropertyID: pgUUIDToID(row.PropertyID), OwnerID: pgUUIDToID(row.OwnerID),
				PropertyLabel: row.PropertyLabel, PropertyCode: row.PropertyCode, OwnerName: row.OwnerName,
				OwnerSalutation: row.OwnerSalutation, HasFile: row.HasFile,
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
					CarriedForward: row.CarriedForwardArrears, Credits: row.CreditsTotal, CreditsHeld: row.CreditsHeld,
					NoticeCount: row.NoticeCount, LinesToComplete: row.LinesToCompleteCount, OverdueCount: row.OverdueCount,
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
	doc, notes pgtype.Text, currency, source, verification string, createdBy pgtype.UUID, createdAt pgtype.Timestamptz,
	article pgtype.Text, accountingPost string, linesStatus string, total int64) *domain.Assessment {
	return &domain.Assessment{
		ID: pgUUIDToID(id), TenantID: tenantID, DossierID: pgUUIDToID(dossierID), TaxpayerProfileID: pgUUIDToID(profileID),
		NoticeNumber: number, ArticleNumber: textVal(article), AccountingPost: accountingPost, IssueDate: issue.Time.UTC(), DueDate: utcPtr(tstzToTimePtr(due)),
		Lines: []domain.AssessmentLine{}, Amount: total, LinesStatus: linesStatus,
		Currency: currency, DocumentURL: textVal(doc), Notes: textVal(notes),
		Source: domain.AssessmentSource(source), Verification: domain.AssessmentVerification(verification), Status: status,
		CreatedBy: pgUUIDToID(createdBy), CreatedAt: createdAt.Time,
	}
}

// assessmentFromWithTerms sets the instalment terms printed on a notice (P0.2e).
func assessmentFromWithTerms(terms string, a *domain.Assessment) *domain.Assessment {
	a.InstalmentTerms = terms
	return a
}

func int64PtrFromPg(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func intPtrFromPg(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	x := int(v.Int32)
	return &x
}

// insertNoticeLines stores a notice's lines in their order.
func insertNoticeLines(ctx context.Context, q *taxdb.Queries, a *domain.Assessment) error {
	for i, l := range a.Lines {
		if err := q.InsertNoticeLine(ctx, taxdb.InsertNoticeLineParams{
			TenantID: idToPgUUID(a.TenantID), NoticeID: idToPgUUID(a.ID), Position: int32(i + 1),
			ComponentCode: optText(l.Component), NatureCode: optText(l.NatureCode), NatureLabel: optText(l.NatureLabel),
			BaseAmount: pgInt8FromPtr(l.Base), RateBps: pgInt4FromIntPtr(l.RateBps), Amount: l.Amount,
		}); err != nil {
			return fmt.Errorf("insert notice line: %w", err)
		}
	}
	return nil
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
			n.Lines = append(n.Lines, domain.AssessmentLine{
				Component: textVal(row.ComponentCode), NatureCode: textVal(row.NatureCode), NatureLabel: textVal(row.NatureLabel),
				Base: int64PtrFromPg(row.BaseAmount), RateBps: intPtrFromPg(row.RateBps), Amount: row.Amount,
			})
		}
	}
	return nil
}

func obligationFrom(row taxdb.ListObligationsRow) interfaces.ObligationView {
	return interfaces.ObligationView{
		ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), AssessmentID: pgUUIDToIDPtr(row.AssessmentID),
		Number: int(row.InstallmentNumber), Quarter: int(row.Quarter.Int32), DueDate: row.DueDate.Time.UTC(),
		Status: row.PaymentStatus, Amount: row.Amount, Paid: row.Paid, Currency: row.Currency, Kind: row.Kind,
		PaymentDate: utcPtr(tstzToTimePtr(row.PaymentDate)), Source: row.Source, TaxableAssetID: pgUUIDToID(row.TaxableAssetID),
		AssetLabel: row.AssetLabel, FiscalYear: int(row.FiscalYear), AccountingPost: row.AccountingPost, Allocated: row.Allocated,
		Taxpayer: interfaces.DossierParty{OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Name: row.OwnerName, Salutation: row.OwnerSalutation},
	}
}

// SetOwnerNote stores the note for the owner on a tax file (tax.dossier.not_found when there is none).
func (r *SqlcDossierRepository) SetOwnerNote(ctx context.Context, tenantID, id sharedDomain.ID, note string, by sharedDomain.ID, at time.Time) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.SetDossierOwnerNote(ctx, taxdb.SetDossierOwnerNoteParams{
			OwnerNote: note, UpdatedBy: idToPgUUID(by), UpdatedAt: pgTimestamptz(at), TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		})
		if err != nil {
			return fmt.Errorf("set owner note: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
		}
		return nil
	})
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
			TaxpayerType: row.TaxpayerType, ProfileAccountingPost: row.ProfileAccountingPost,
			OwnerNote: row.OwnerNote, OwnerNoteUpdatedAt: tstzToTimePtr(row.OwnerNoteUpdatedAt),
			EstimatedTotal: int64PtrFromPg(row.EstimatedTotal), PreviousYearTotal: int64PtrFromPg(row.PreviousYearTotal), InternalNote: row.InternalNote,
			Properties: []interfaces.DossierProperty{}, Assessments: []*domain.Assessment{}, Obligations: []interfaces.ObligationView{},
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
			d.Assessments = append(d.Assessments, assessmentFromWithTerms(n.InstalmentTerms, assessmentFrom(tenantID, n.ID, n.DossierID, row.TaxpayerProfileID, n.NoticeNumber, n.Status,
				n.IssueDate, n.DueDate, n.DocumentUrl, n.Notes, n.Currency, n.Source, n.Verification, n.CreatedBy, n.CreatedAt,
				n.ArticleNumber, n.AccountingPost, n.LinesStatus, n.Total)))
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
			ArticleNumber: optText(a.ArticleNumber), AccountingPost: a.AccountingPost, LinesStatus: linesStatusOf(a),
			InstalmentTerms: a.InstalmentTerms, CreatedBy: idToPgUUID(a.CreatedBy), CreatedAt: pgTimestamptz(a.CreatedAt),
		}); err != nil {
			if database.IsUniqueViolation(err, "idx_tax_notices_notice_number") {
				return domain.NewFiscalError(domain.ErrCodeNoticeNumberTaken, "the agency already has a notice with this number")
			}
			return fmt.Errorf("insert notice: %w", err)
		}
		if err := insertNoticeLines(ctx, q, a); err != nil {
			return err
		}
		return insertObligations(ctx, q, a, taxYear, lines)
	})
}

// insertObligations stores a notice's instalments.
func insertObligations(ctx context.Context, q *taxdb.Queries, a *domain.Assessment, taxYear int, lines []domain.ObligationLine) error {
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
}

func linesStatusOf(a *domain.Assessment) string {
	if a.LinesStatus == "" {
		return domain.NoticeLinesComplete
	}
	return a.LinesStatus
}

// CompleteAssessmentLines stores the lines of a notice recorded by its total and marks it complete, in one
// transaction. A notice cancelled or completed meanwhile is refused (tax.assessment.lines_already_complete).
func (r *SqlcDossierRepository) CompleteAssessmentLines(ctx context.Context, a *domain.Assessment, by sharedDomain.ID) error {
	return r.inTx(ctx, a.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.CompleteAssessmentLines(ctx, taxdb.CompleteAssessmentLinesParams{
			ArticleNumber: optText(a.ArticleNumber), UpdatedBy: idToPgUUID(by), TenantID: idToPgUUID(a.TenantID), ID: idToPgUUID(a.ID),
		})
		if err != nil {
			return fmt.Errorf("complete notice: %w", err)
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeNoticeLinesComplete, "the notice is cancelled or its lines are already entered")
		}
		return insertNoticeLines(ctx, q, a)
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
			n.DocumentUrl, n.Notes, n.Currency, n.Source, n.Verification, n.CreatedBy, n.CreatedAt, n.ArticleNumber, n.AccountingPost, n.LinesStatus, n.Total)
		out.InstalmentTerms = n.InstalmentTerms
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
			Status: optText(f.Status), DueBefore: dueBefore, OwnerID: optPgUUID(f.OwnerID), AccountingPost: optText(f.AccountingPost),
			Payable: f.Payable, PageOffset: offset, PageLimit: limit,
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

// AddObligation stores one instalment on a tax file outside a notice's schedule.
func (r *SqlcDossierRepository) AddObligation(ctx context.Context, o interfaces.NewObligation) error {
	return r.inTx(ctx, o.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.InsertObligation(ctx, taxdb.InsertObligationParams{
			ID: idToPgUUID(o.ID), TenantID: idToPgUUID(o.TenantID), TaxAccountID: idToPgUUID(o.ProfileID), DossierID: idToPgUUID(o.DossierID),
			Source: pgText(o.Source), Kind: pgText(o.Kind), InstallmentNumber: int32(o.Number), TaxYear: int32(o.TaxYear),
			Quarter: pgInt4((int(o.DueDate.Month())-1)/3 + 1), DueDate: pgTimestamptz(o.DueDate), Amount: o.Amount, Currency: o.Currency,
			CreatedAt: pgTimestamptz(o.CreatedAt), CreatedBy: idToPgUUID(o.CreatedBy),
		})
	})
}

// SetNoticeAccountingPost sets the accounting post of a notice that is not cancelled.
// RescheduleAssessment sets a notice's instalment terms and replaces its instalments (P0.2e). The notice is locked;
// instalments nothing refers to are deleted, the others (with released allocations only) cancelled.
func (r *SqlcDossierRepository) RescheduleAssessment(ctx context.Context, tenantID, id sharedDomain.ID, terms string, taxYear int, lines []domain.ObligationLine, by sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		if _, err := q.LockActiveAssessment(ctx, taxdb.LockActiveAssessmentParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found or cancelled")
			}
			return err
		}
		inUse, err := q.CountInstalmentsInUseOfAssessment(ctx, taxdb.CountInstalmentsInUseOfAssessmentParams{TenantID: idToPgUUID(tenantID), AssessmentID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		if inUse > 0 {
			return domain.NewFiscalError(domain.ErrCodeInstalmentsInUse, "an instalment of the notice is already paid or being paid")
		}
		if _, err := q.DeleteUnreferencedInstalmentsOfAssessment(ctx, taxdb.DeleteUnreferencedInstalmentsOfAssessmentParams{TenantID: idToPgUUID(tenantID), AssessmentID: idToPgUUID(id)}); err != nil {
			return err
		}
		if _, err := q.CancelUnpaidObligationsOfAssessment(ctx, taxdb.CancelUnpaidObligationsOfAssessmentParams{
			TenantID: idToPgUUID(tenantID), AssessmentID: idToPgUUID(id), UpdatedBy: idToPgUUID(by),
		}); err != nil {
			return err
		}
		if _, err := q.SetNoticeInstalmentTerms(ctx, taxdb.SetNoticeInstalmentTermsParams{
			InstalmentTerms: terms, UpdatedBy: idToPgUUID(by), TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		}); err != nil {
			return err
		}
		n, err := q.GetAssessment(ctx, taxdb.GetAssessmentParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err != nil {
			return err
		}
		a := &domain.Assessment{ID: id, TenantID: tenantID, DossierID: pgUUIDToID(n.DossierID), TaxpayerProfileID: pgUUIDToID(n.TaxAccountID),
			Currency: n.Currency, Source: domain.AssessmentSource(n.Source), CreatedBy: by, CreatedAt: time.Now().UTC()}
		return insertObligations(ctx, q, a, taxYear, lines)
	})
}

func (r *SqlcDossierRepository) SetNoticeAccountingPost(ctx context.Context, tenantID, id sharedDomain.ID, post string, by sharedDomain.ID) (bool, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.SetNoticeAccountingPost(ctx, taxdb.SetNoticeAccountingPostParams{
			AccountingPost: post, UpdatedBy: idToPgUUID(by), TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		return err
	})
	return n > 0, err
}
