package repositories

import (
	"context"
	"encoding/json"
	"errors"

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

// property_declaration_repository.go — the property declarations on the tax files and what their forms print
// (property tax redesign P1.3), under the agency's row-level security.

// SqlcPropertyDeclarationRepository implements interfaces.PropertyDeclarationRepository.
type SqlcPropertyDeclarationRepository struct{ pool *pgxpool.Pool }

// NewSqlcPropertyDeclarationRepository builds the repository.
func NewSqlcPropertyDeclarationRepository(pool *pgxpool.Pool) *SqlcPropertyDeclarationRepository {
	return &SqlcPropertyDeclarationRepository{pool: pool}
}

var _ interfaces.PropertyDeclarationRepository = (*SqlcPropertyDeclarationRepository)(nil)

func (r *SqlcPropertyDeclarationRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func pgTextOrNull(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// Create inserts a new declaration; a second annual or initial declaration on a tax file is refused.
func (r *SqlcPropertyDeclarationRepository) Create(ctx context.Context, d *domain.PropertyDeclaration) error {
	targets, err := json.Marshal(d.Targets)
	if err != nil {
		return err
	}
	err = r.inTx(ctx, d.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.InsertPropertyDeclaration(ctx, taxdb.InsertPropertyDeclarationParams{
			ID: idToPgUUID(d.ID), TenantID: idToPgUUID(d.TenantID), DossierID: idToPgUUID(d.DossierID),
			TaxableAssetID: idToPgUUID(d.TaxableAssetID), TaxpayerProfileID: idPtrToPgUUID(d.TaxpayerProfileID),
			OwnerID: idToPgUUID(d.OwnerID), FiscalYear: int32(d.FiscalYear), Kind: d.Kind, Status: d.Status,
			DeclarationCategory: d.DeclarationCategory, Trigger: d.Trigger, TriggerNote: d.TriggerNote,
			EffectiveDate: pgDateFromPtr(d.EffectiveDate), DiscoveryDate: pgDateFromPtr(d.DiscoveryDate),
			StatutoryDueDate: pgDateFromPtr(d.StatutoryDueDate), InternalTargets: targets,
			RequiresOwnerApproval: d.RequiresApproval, Currency: d.Currency, AmendmentOf: idPtrToPgUUID(d.AmendmentOf),
			Notes: d.Notes, CreatedBy: idPtrToPgUUID(d.CreatedBy),
		})
	})
	if database.IsUniqueViolation(err, "property_declarations_one_per_file") {
		return domain.NewFiscalError(domain.ErrCodeDeclarationExists, "the tax file already has this declaration")
	}
	return err
}

// Save writes a declaration's workflow fields.
func (r *SqlcPropertyDeclarationRepository) Save(ctx context.Context, d *domain.PropertyDeclaration) error {
	form, err := json.Marshal(d.Form)
	if err != nil {
		return err
	}
	return r.inTx(ctx, d.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		n, err := q.UpdatePropertyDeclaration(ctx, taxdb.UpdatePropertyDeclarationParams{
			ID: idToPgUUID(d.ID), TenantID: idToPgUUID(d.TenantID), Status: d.Status,
			ReviewOutcome: d.ReviewOutcome, ReviewNote: d.ReviewNote, ReviewedAt: pgTimestamptzFromPtr(d.ReviewedAt),
			StatutoryDueDate: pgDateFromPtr(d.StatutoryDueDate), RequiresOwnerApproval: d.RequiresApproval,
			ApprovalRequestedAt: pgTimestamptzFromPtr(d.ApprovalRequestedAt), ApprovedOn: pgDateFromPtr(d.ApprovedOn),
			ApprovalNote: d.ApprovalNote, ApprovalFileID: idPtrToPgUUID(d.ApprovalFileID),
			Form: form, FormPreparedAt: pgTimestamptzFromPtr(d.FormPreparedAt), AnnualRentalValue: d.AnnualRentalValue,
			Currency: d.Currency, FeeScale: d.Fee.Scale, FeeExclVat: d.Fee.ExclVAT, FeeVat: d.Fee.VAT,
			FeeTotal: d.Fee.Total, FeePolicy: d.Fee.Policy, FeeChargedAt: pgTimestamptzFromPtr(d.FeeChargedAt),
			SubmittedOn: pgDateFromPtr(d.SubmittedOn), SubmissionMethod: d.SubmissionMethod,
			SubmissionReference: d.SubmissionReference, SubmittedBy: idPtrToPgUUID(d.SubmittedBy),
			AcknowledgedOn: pgDateFromPtr(d.AcknowledgedOn), AcknowledgementReference: d.AckReference,
			AcknowledgementFileID: idPtrToPgUUID(d.AckFileID), Notes: d.Notes, CancelledReason: d.CancelledReason,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.NewFiscalError(domain.ErrCodeDeclarationNotFound, "declaration not found")
		}
		return nil
	})
}

func declarationFromRow(row taxdb.TaxPropertyDeclaration) (*domain.PropertyDeclaration, error) {
	d := &domain.PropertyDeclaration{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), DossierID: pgUUIDToID(row.DossierID),
		TaxableAssetID: pgUUIDToID(row.TaxableAssetID), TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
		OwnerID: pgUUIDToID(row.OwnerID), FiscalYear: int(row.FiscalYear), Kind: row.Kind, Status: row.Status,
		DeclarationCategory: row.DeclarationCategory, ReviewOutcome: row.ReviewOutcome, ReviewNote: row.ReviewNote,
		ReviewedAt: tstzToTimePtr(row.ReviewedAt), Trigger: row.Trigger, TriggerNote: row.TriggerNote,
		EffectiveDate: dateToTimePtr(row.EffectiveDate), DiscoveryDate: dateToTimePtr(row.DiscoveryDate),
		StatutoryDueDate: dateToTimePtr(row.StatutoryDueDate), RequiresApproval: row.RequiresOwnerApproval,
		ApprovalRequestedAt: tstzToTimePtr(row.ApprovalRequestedAt), ApprovedOn: dateToTimePtr(row.ApprovedOn),
		ApprovalNote: row.ApprovalNote, ApprovalFileID: pgUUIDToIDPtr(row.ApprovalFileID),
		FormPreparedAt: tstzToTimePtr(row.FormPreparedAt), AnnualRentalValue: row.AnnualRentalValue, Currency: row.Currency,
		Fee:          domain.DeclarationFeeCharge{Scale: row.FeeScale, ExclVAT: row.FeeExclVat, VAT: row.FeeVat, Total: row.FeeTotal, Policy: row.FeePolicy},
		FeeChargedAt: tstzToTimePtr(row.FeeChargedAt), SubmittedOn: dateToTimePtr(row.SubmittedOn),
		SubmissionMethod: row.SubmissionMethod, SubmissionReference: row.SubmissionReference,
		SubmittedBy: pgUUIDToIDPtr(row.SubmittedBy), AcknowledgedOn: dateToTimePtr(row.AcknowledgedOn),
		AckReference: row.AcknowledgementReference, AckFileID: pgUUIDToIDPtr(row.AcknowledgementFileID),
		AmendmentOf: pgUUIDToIDPtr(row.AmendmentOf), Notes: row.Notes, CancelledReason: row.CancelledReason,
		CreatedBy: pgUUIDToIDPtr(row.CreatedBy), CreatedAt: tstzToTime(row.CreatedAt), UpdatedAt: tstzToTime(row.UpdatedAt),
	}
	if len(row.InternalTargets) > 0 {
		if err := json.Unmarshal(row.InternalTargets, &d.Targets); err != nil {
			return nil, err
		}
	}
	if len(row.Form) > 0 {
		if err := json.Unmarshal(row.Form, &d.Form); err != nil {
			return nil, err
		}
	}
	if d.Form.Properties == nil {
		d.Form.Properties = []domain.DeclarationFormProperty{}
	}
	if d.Form.Leases == nil {
		d.Form.Leases = []domain.DeclarationFormLease{}
	}
	return d, nil
}

// Get returns a declaration, nil when not found.
func (r *SqlcPropertyDeclarationRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyDeclaration, error) {
	var out *domain.PropertyDeclaration
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetPropertyDeclaration(ctx, taxdb.GetPropertyDeclarationParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out, err = declarationFromRow(row)
		return err
	})
	return out, err
}

// List returns the declarations matching the filter.
func (r *SqlcPropertyDeclarationRepository) List(ctx context.Context, tenantID sharedDomain.ID, f interfaces.DeclarationListFilter) ([]interfaces.DeclarationListItem, error) {
	out := []interfaces.DeclarationListItem{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListPropertyDeclarations(ctx, taxdb.ListPropertyDeclarationsParams{
			TenantID: idToPgUUID(tenantID), FiscalYear: pgInt4FromIntPtr(f.FiscalYear), Status: pgTextOrNull(f.Status),
			Kind: pgTextOrNull(f.Kind), DeclarationCategory: pgTextOrNull(f.Category), OwnerID: idPtrToPgUUID(f.OwnerID),
			DossierID: idPtrToPgUUID(f.DossierID), IncludeCancelled: f.IncludeCancelled, Search: pgTextOrNull(f.Search),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			d, err := declarationFromRow(row.TaxPropertyDeclaration)
			if err != nil {
				return err
			}
			out = append(out, interfaces.DeclarationListItem{
				Declaration: d, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode,
				AssetLabel: row.AssetLabel, AssetAuthorityReference: row.AssetAuthorityReference,
			})
		}
		return nil
	})
	return out, err
}

// Dossier returns a tax file with what a declaration needs, nil when not found.
func (r *SqlcPropertyDeclarationRepository) Dossier(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.DeclarationDossier, error) {
	var out *interfaces.DeclarationDossier
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetDossierForDeclaration(ctx, taxdb.GetDossierForDeclarationParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = &interfaces.DeclarationDossier{
			ID: pgUUIDToID(row.ID), AssetID: pgUUIDToID(row.TaxableAssetID), AssetLabel: row.AssetLabel,
			AssetReference: row.AssetAuthorityReference, ProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
			OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Status: row.Status, Currency: row.Currency, FiscalYear: int(row.FiscalYear),
			CountryCode: row.CountryCode, RuleSetID: row.RuleSetID, TaxpayerType: row.TaxpayerType,
			TaxpayerSubcategory: row.TaxpayerSubcategory,
		}
		return nil
	})
	return out, err
}

// CampaignDossiers returns the open tax files of a fiscal year with their taxpayer's category.
func (r *SqlcPropertyDeclarationRepository) CampaignDossiers(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) ([]interfaces.DeclarationDossier, error) {
	var out []interfaces.DeclarationDossier
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDossiersForDeclarationCampaign(ctx, taxdb.ListDossiersForDeclarationCampaignParams{TenantID: idToPgUUID(tenantID), FiscalYear: int32(fiscalYear)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.DeclarationDossier{
				ID: pgUUIDToID(row.ID), AssetID: pgUUIDToID(row.TaxableAssetID), ProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				OwnerID: pgUUIDToID(row.TaxpayerOwnerID), Currency: row.Currency, FiscalYear: fiscalYear,
				TaxpayerType: row.TaxpayerType, TaxpayerSubcategory: row.TaxpayerSubcategory, HasAnnual: row.HasAnnual,
			})
		}
		return nil
	})
	return out, err
}

// FiscalYearRuleSet returns the country and rule set of the agency's fiscal year; empty when the year is not open.
func (r *SqlcPropertyDeclarationRepository) FiscalYearRuleSet(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) (string, string, error) {
	var country, ruleSetID string
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetFiscalYearRuleSet(ctx, taxdb.GetFiscalYearRuleSetParams{TenantID: idToPgUUID(tenantID), FiscalYear: int32(fiscalYear)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		country, ruleSetID = row.CountryCode, row.RuleSetID
		return nil
	})
	return country, ruleSetID, err
}

// FormTaxpayer reads the taxpayer part of a form.
func (r *SqlcPropertyDeclarationRepository) FormTaxpayer(ctx context.Context, tenantID, ownerID sharedDomain.ID) (domain.DeclarationFormTaxpayer, error) {
	var out domain.DeclarationFormTaxpayer
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetDeclarationFormTaxpayer(ctx, taxdb.GetDeclarationFormTaxpayerParams{OwnerID: idToPgUUID(ownerID), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = domain.DeclarationFormTaxpayer{
			OwnerID: pgUUIDToID(row.ID).String(), Name: row.Name, Salutation: row.Salutation, OwnerCode: row.OwnerCode,
			TaxpayerType: row.OwnerType, LegalForm: row.LegalForm, Phone: row.Phone, Email: row.Email,
			Address: row.AddressStreet, City: row.AddressCity,
		}
		return nil
	})
	return out, err
}

// FormProperties reads the parcel's properties.
func (r *SqlcPropertyDeclarationRepository) FormProperties(ctx context.Context, tenantID, assetID sharedDomain.ID) ([]domain.DeclarationFormProperty, error) {
	out := []domain.DeclarationFormProperty{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDeclarationFormProperties(ctx, taxdb.ListDeclarationFormPropertiesParams{TenantID: idToPgUUID(tenantID), AssetID: idToPgUUID(assetID)})
		if err != nil {
			return err
		}
		for _, p := range rows {
			out = append(out, domain.DeclarationFormProperty{
				PropertyID: pgUUIDToID(p.ID).String(), Title: p.Title, Code: p.PropertyCode, PropertyType: p.PropertyType,
				Address: p.Address, City: p.City, Municipality: p.Municipality, District: p.District,
				Neighborhood: p.Neighborhood, Estate: p.Estate, LotNumber: p.LotNumber, Block: p.Block, Parcel: p.Parcel,
				Section: p.Section, TitleDeedNumber: p.TitleDeedNumber, LandRegistryRef: p.LandRegistryRef,
			})
		}
		return nil
	})
	return out, err
}

// FormLeases reads the lease rows of a parcel for a year: the monthly rent and the rent annualised.
func (r *SqlcPropertyDeclarationRepository) FormLeases(ctx context.Context, tenantID, assetID sharedDomain.ID, year int, currency string) ([]domain.DeclarationFormLease, error) {
	out := []domain.DeclarationFormLease{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListDeclarationFormLeases(ctx, taxdb.ListDeclarationFormLeasesParams{
			TenantID: idToPgUUID(tenantID), AssetID: idToPgUUID(assetID), Year: int32(year), Currency: currency,
		})
		if err != nil {
			return err
		}
		for _, l := range rows {
			out = append(out, domain.DeclarationFormLease{
				LeaseID: pgUUIDToID(l.ID).String(), LeaseNumber: l.LeaseNumber, PropertyID: pgUUIDToID(l.PropertyID).String(),
				Unit: l.Unit, LeaseType: l.LeaseType, RenterName: l.RenterName, StartDate: dateToTimePtr(l.StartDate),
				EndDate: dateToTimePtr(l.EndDate), MonthsInYear: int(l.MonthsInYear), MonthlyRent: l.MonthlyRent,
				AnnualRent: l.MonthlyRent * 12, Included: true,
			})
		}
		return nil
	})
	return out, err
}
