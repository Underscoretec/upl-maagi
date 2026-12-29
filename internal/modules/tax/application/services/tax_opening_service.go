package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_opening_service.go — property tax redesign P0.4e: the opening position import, which replaces the old
// tax_records import (that wrote the old model, outside the tax files). One row is one taxable asset of an owner in
// one fiscal year; it creates what is missing (taxpayer profile, taxable asset, tax file) and records what it
// carries: the notice by its total (with its instalments), the estimate communicated to the owner, last year's tax,
// the arrears carried in, the year's penalties, what was paid to date (the arrears first, then the instalments by
// due date) and the agency's internal note. Applying the same row again changes nothing. It is the fallback for
// agencies migrating from sheets; the preferred route is reading the notices themselves (P1.0).

// Error codes of the opening position import.
const (
	ErrCodeOpeningYearNotOpen     = "tax.opening.year_not_open"
	ErrCodeOpeningPropertyNeeded  = "tax.opening.property_required"
	ErrCodeOpeningAssetAmbiguous  = "tax.opening.asset_ambiguous"
	ErrCodeOpeningOtherTaxpayer   = "tax.opening.other_taxpayer"
	ErrCodeOpeningNoticeDiffers   = "tax.opening.notice_differs"
	ErrCodeOpeningBalanceMismatch = "tax.opening.balance_mismatch"
	ErrCodeOpeningPaidTooMuch     = "tax.opening.paid_more_than_owed"
	ErrCodeOpeningInvalidAmount   = "tax.opening.invalid_amount"
	// Warning: the taxpayer profile already holds another account number; it is kept.
	WarnOpeningAccountDiffers = "tax.opening.account_differs"
)

// OpeningRow is one row of the opening position, its owner and property already resolved. Amounts are in minor
// units; a nil amount is not given.
type OpeningRow struct {
	OwnerID            sharedDomain.ID
	PropertyID         *sharedDomain.ID
	Country            string
	FiscalYear         int
	TaxpayerAccount    string
	TaxpayerType       string
	AccountingPost     string
	CadastralReference string
	ArticleNumber      string
	NoticeNumber       string
	NoticeDate         *time.Time
	NoticeTotal        *int64
	InstalmentTerms    string
	EstimatedTotal     *int64
	PreviousYearTotal  *int64
	Arrears            *int64
	Penalties          *int64
	PaidToDate         *int64
	PaidToDateOn       *time.Time
	Balance            *int64
	InternalNotes      string
}

// OpeningResult is what a row did.
type OpeningResult struct {
	DossierID sharedDomain.ID
	// Created lists what the row created: taxpayer_profile, taxable_asset, tax_file, notice, penalty, paid_to_date.
	Created  []string
	Warnings []string
}

// openingProfiles is what the import needs of the taxpayer profiles (*PropertyTaxAccountService).
type openingProfiles interface {
	EnsureTaxpayerProfile(ctx context.Context, tenantID, ownerID sharedDomain.ID, countryCode string, userID sharedDomain.ID) (sharedDomain.ID, error)
	GetAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) (*PropertyTaxAccountResponse, error)
	SetAccountNumber(ctx context.Context, accountID, tenantID, userID sharedDomain.ID, req SetAccountNumberRequest) (*PropertyTaxAccountResponse, error)
	UpdateAccount(ctx context.Context, accountID, tenantID, userID sharedDomain.ID, req UpdatePropertyTaxAccountRequest) (*PropertyTaxAccountResponse, error)
}

// openingDossiers is what the import needs of the tax files (interfaces.DossierRepository).
type openingDossiers interface {
	GetFiscalYear(ctx context.Context, tenantID sharedDomain.ID, countryCode string, year int) (*domain.FiscalYear, error)
	SaveYearDossiers(ctx context.Context, fy *domain.FiscalYear, isNew bool, dossiers []*domain.AnnualDossier) (int, error)
	GetDossier(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.DossierDetail, error)
	AddObligation(ctx context.Context, o interfaces.NewObligation) error
}

// openingAssets creates taxable assets and their property links (interfaces.TaxableAssetRepository).
type openingAssets interface {
	Create(ctx context.Context, asset *domain.TaxableAsset) error
	AddProperty(ctx context.Context, l *domain.TaxableAssetProperty) error
}

// openingNotices records a notice (*DossierService); openingPayments records a paid to date (*TaxPaymentRecordService).
type openingNotices interface {
	RecordNotice(ctx context.Context, tenantID sharedDomain.ID, req RecordNoticeRequest, userID sharedDomain.ID) (*RecordNoticeResponse, error)
}
type openingPayments interface {
	RecordPaidToDate(ctx context.Context, tenantID, dossierID sharedDomain.ID, req RecordPaidToDateRequest, userID sharedDomain.ID) (*RecordedPaymentResponse, error)
}

// TaxOpeningService applies opening position rows.
type TaxOpeningService struct {
	repo       interfaces.TaxOpeningRepository
	dossiers   openingDossiers
	assets     openingAssets
	profiles   openingProfiles
	notices    openingNotices
	payments   openingPayments
	// currency is the agency's configured currency (Settings → Localization).
	currency func(ctx context.Context, tenantID sharedDomain.ID) string
	tx       persistence.TxManager
	now        func() time.Time
}

// NewTaxOpeningService builds the service.
func NewTaxOpeningService(repo interfaces.TaxOpeningRepository, dossiers openingDossiers, assets openingAssets, profiles openingProfiles,
	notices openingNotices, payments openingPayments, currency func(ctx context.Context, tenantID sharedDomain.ID) string, tx persistence.TxManager) *TaxOpeningService {
	return &TaxOpeningService{repo: repo, dossiers: dossiers, assets: assets, profiles: profiles, notices: notices, payments: payments,
		currency: currency, tx: tx, now: time.Now}
}

func openingError(code, msg string) error { return domain.NewFiscalError(code, msg) }

// Currency is the agency's configured currency, in which the import reads its amounts and creates tax files.
func (s *TaxOpeningService) Currency(ctx context.Context, tenantID sharedDomain.ID) string {
	if s.currency == nil {
		return ""
	}
	return s.currency(ctx, tenantID)
}

// OpeningErrorDetails returns the code, message and data of a row's refusal, ok false for any other error.
func OpeningErrorDetails(err error) (code, message string, data map[string]any, ok bool) {
	var fe *domain.FiscalError
	if !errors.As(err, &fe) {
		return "", "", nil, false
	}
	data = map[string]any{}
	for k, v := range fe.Data {
		data[k] = v
	}
	return fe.Code, fe.Message, data, true
}

func amountOf(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// ApplyRow applies one row in one transaction.
func (s *TaxOpeningService) ApplyRow(ctx context.Context, tenantID sharedDomain.ID, row OpeningRow, userID sharedDomain.ID) (*OpeningResult, error) {
	for _, p := range []*int64{row.NoticeTotal, row.EstimatedTotal, row.PreviousYearTotal, row.Arrears, row.Penalties, row.PaidToDate, row.Balance} {
		if p != nil && *p < 0 {
			return nil, openingError(ErrCodeOpeningInvalidAmount, "amounts cannot be negative")
		}
	}
	if row.Balance != nil {
		want := amountOf(row.Arrears) + amountOf(row.NoticeTotal) + amountOf(row.Penalties) - amountOf(row.PaidToDate)
		if want != *row.Balance {
			return nil, domain.NewFiscalError(ErrCodeOpeningBalanceMismatch,
				fmt.Sprintf("the balance (%d) is not arrears + notice + penalties - paid to date (%d)", *row.Balance, want)).
				WithData("expected", want).WithData("balance", *row.Balance)
		}
	}
	if amountOf(row.PaidToDate) > amountOf(row.Arrears)+amountOf(row.NoticeTotal)+amountOf(row.Penalties) {
		return nil, openingError(ErrCodeOpeningPaidTooMuch, "more was paid than is owed")
	}
	out := &OpeningResult{Created: []string{}, Warnings: []string{}}
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		return s.apply(ctx, tenantID, row, userID, out)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *TaxOpeningService) apply(ctx context.Context, tenantID sharedDomain.ID, row OpeningRow, userID sharedDomain.ID, out *OpeningResult) error {
	country := strings.ToUpper(strings.TrimSpace(row.Country))
	fy, err := s.dossiers.GetFiscalYear(ctx, tenantID, country, row.FiscalYear)
	if err != nil {
		return err
	}
	if fy == nil || fy.Status == domain.FiscalYearClosed {
		return openingError(ErrCodeOpeningYearNotOpen, "the fiscal year is not open: open it first")
	}
	profileID, err := s.profile(ctx, tenantID, row, country, userID, out)
	if err != nil {
		return err
	}
	dossierID, err := s.dossier(ctx, tenantID, row, fy, profileID, country, userID, out)
	if err != nil {
		return err
	}
	out.DossierID = dossierID
	d, err := s.dossiers.GetDossier(ctx, tenantID, dossierID)
	if err != nil {
		return err
	}
	if d == nil {
		return domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if err := s.notice(ctx, tenantID, row, d, userID, out); err != nil {
		return err
	}
	if amountOf(row.Penalties) > 0 {
		n, err := s.repo.ImportPenalties(ctx, tenantID, dossierID)
		if err != nil {
			return err
		}
		if n == 0 {
			maxNumber := 0
			for _, o := range d.Obligations {
				if o.Number > maxNumber {
					maxNumber = o.Number
				}
			}
			due := time.Date(row.FiscalYear, 1, 1, 0, 0, 0, 0, time.UTC)
			if row.PaidToDateOn != nil {
				due = row.PaidToDateOn.UTC()
			}
			if err := s.dossiers.AddObligation(ctx, interfaces.NewObligation{ID: sharedDomain.NewID(), TenantID: tenantID, ProfileID: profileID,
				DossierID: dossierID, Kind: domain.InstalmentKindPenalty, Source: "import", Number: maxNumber + 1, TaxYear: row.FiscalYear,
				DueDate: due, Amount: *row.Penalties, Currency: d.Dossier.Currency, CreatedBy: userID, CreatedAt: s.now().UTC()}); err != nil {
				return err
			}
			out.Created = append(out.Created, "penalty")
		}
	}
	// What was paid to date settles the arrears first, then the year's instalments by due date.
	paid, arrears := amountOf(row.PaidToDate), amountOf(row.Arrears)
	toArrears := minInt64(paid, arrears)
	figures := interfaces.OpeningFigures{Estimated: row.EstimatedTotal, PreviousYear: row.PreviousYearTotal}
	if row.Arrears != nil {
		carried := arrears - toArrears
		figures.CarriedForward = &carried
	}
	if note := strings.TrimSpace(row.InternalNotes); note != "" {
		figures.InternalNote = &note
	}
	if err := s.repo.SetOpening(ctx, tenantID, dossierID, figures, userID); err != nil {
		return err
	}
	if toYear := paid - toArrears; toYear > 0 {
		on := s.now().UTC()
		if row.PaidToDateOn != nil {
			on = row.PaidToDateOn.UTC()
		}
		res, err := s.payments.RecordPaidToDate(ctx, tenantID, dossierID, RecordPaidToDateRequest{Date: on, Amount: toYear}, userID)
		if err != nil {
			if code, ok := fiscalCodeOf(err); ok && code == domain.ErrCodePaymentOverallocated {
				return openingError(ErrCodeOpeningPaidTooMuch, "more was paid than the instalments owe")
			}
			return err
		}
		if res != nil && res.PaymentID != nil {
			out.Created = append(out.Created, "paid_to_date")
		}
	}
	return nil
}

// profile ensures the owner's taxpayer profile in the country and supplements its account number and type.
func (s *TaxOpeningService) profile(ctx context.Context, tenantID sharedDomain.ID, row OpeningRow, country string, userID sharedDomain.ID, out *OpeningResult) (sharedDomain.ID, error) {
	id, err := s.profiles.EnsureTaxpayerProfile(ctx, tenantID, row.OwnerID, country, userID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	acc, err := s.profiles.GetAccount(ctx, id, tenantID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if account := domain.NormalizeTaxpayerAccount(row.TaxpayerAccount); account != "" {
		switch {
		case !acc.HasAccountNumber:
			if _, err := s.profiles.SetAccountNumber(ctx, id, tenantID, userID, SetAccountNumberRequest{AccountNumber: account}); err != nil {
				return sharedDomain.ID{}, err
			}
		case len(account) < 4 || acc.AccountNumberLast4 != account[len(account)-4:]:
			out.Warnings = append(out.Warnings, WarnOpeningAccountDiffers)
		}
	}
	if t := strings.TrimSpace(row.TaxpayerType); t != "" && acc.TaxpayerType == nil {
		tt := domain.TaxpayerType(t)
		if _, err := s.profiles.UpdateAccount(ctx, id, tenantID, userID, UpdatePropertyTaxAccountRequest{TaxpayerType: &tt}); err != nil {
			return sharedDomain.ID{}, err
		}
	}
	return id, nil
}

// dossier finds the row's tax file (by article number, else by the property's taxable asset), creating the asset
// and the tax file when missing.
func (s *TaxOpeningService) dossier(ctx context.Context, tenantID sharedDomain.ID, row OpeningRow, fy *domain.FiscalYear, profileID sharedDomain.ID,
	country string, userID sharedDomain.ID, out *OpeningResult) (sharedDomain.ID, error) {
	if article := strings.TrimSpace(row.ArticleNumber); article != "" {
		if normalized, err := domain.NormalizeArticleNumber(article); err == nil && normalized != "" {
			hits, err := s.repo.DossiersByArticle(ctx, tenantID, normalized)
			if err != nil {
				return sharedDomain.ID{}, err
			}
			for _, h := range hits {
				if h.FiscalYearID != fy.ID {
					continue
				}
				if h.OwnerID != row.OwnerID {
					return sharedDomain.ID{}, openingError(ErrCodeOpeningOtherTaxpayer, "the article number is another taxpayer's")
				}
				return h.DossierID, nil
			}
		}
	}
	propertyID := row.PropertyID
	if propertyID == nil {
		props, err := s.repo.OwnerProperties(ctx, tenantID, row.OwnerID)
		if err != nil {
			return sharedDomain.ID{}, err
		}
		if len(props) != 1 {
			return sharedDomain.ID{}, openingError(ErrCodeOpeningPropertyNeeded, "the owner has several properties: name the property")
		}
		propertyID = &props[0]
	}
	assets, err := s.repo.AssetsForProperty(ctx, tenantID, *propertyID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	var assetID *sharedDomain.ID
	cadastral := domain.NormalizeCadastralReference(row.CadastralReference)
	switch {
	case cadastral != "":
		for _, a := range assets {
			if domain.NormalizeCadastralReference(a.AuthorityReference) == cadastral {
				id := a.ID
				assetID = &id
			}
		}
		if assetID == nil && len(assets) == 1 && strings.TrimSpace(assets[0].AuthorityReference) == "" {
			id := assets[0].ID
			assetID = &id
		}
	case len(assets) == 1:
		id := assets[0].ID
		assetID = &id
	case len(assets) > 1:
		return sharedDomain.ID{}, openingError(ErrCodeOpeningAssetAmbiguous, "the property has several taxable assets: give the article number or the cadastral reference")
	}
	if assetID == nil {
		label := strings.TrimSpace(row.CadastralReference)
		if label == "" {
			if label, err = s.repo.PropertyTitle(ctx, tenantID, *propertyID); err != nil {
				return sharedDomain.ID{}, err
			}
		}
		a, err := domain.NewTaxableAsset(tenantID, domain.TaxableAssetKindParcel, label, strings.TrimSpace(row.CadastralReference), userID)
		if err != nil {
			return sharedDomain.ID{}, err
		}
		if err := s.assets.Create(ctx, a); err != nil {
			return sharedDomain.ID{}, err
		}
		link, err := domain.NewTaxableAssetProperty(tenantID, a.ID, *propertyID, nil, userID)
		if err != nil {
			return sharedDomain.ID{}, err
		}
		if err := s.assets.AddProperty(ctx, link); err != nil {
			return sharedDomain.ID{}, err
		}
		assetID = &a.ID
		out.Created = append(out.Created, "taxable_asset")
	}
	existing, err := s.repo.DossierForAsset(ctx, tenantID, row.OwnerID, *assetID, fy.ID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if existing != nil {
		return *existing, nil
	}
	currency := s.Currency(ctx, tenantID)
	d, err := domain.NewAnnualDossier(tenantID, fy.ID, *assetID, row.OwnerID, &profileID, nil, currency, 0, domain.DossierOriginImport, userID)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if _, err := s.dossiers.SaveYearDossiers(ctx, fy, false, []*domain.AnnualDossier{d}); err != nil {
		return sharedDomain.ID{}, err
	}
	out.Created = append(out.Created, "tax_file")
	return d.ID, nil
}

// notice records the notice by its total when the file has none; a file whose notice has another total is refused
// (a correction is made on the tax file).
func (s *TaxOpeningService) notice(ctx context.Context, tenantID sharedDomain.ID, row OpeningRow, d *interfaces.DossierDetail, userID sharedDomain.ID, out *OpeningResult) error {
	if amountOf(row.NoticeTotal) <= 0 {
		return nil
	}
	if active := activeNotice(d); active != nil {
		if active.Total() != *row.NoticeTotal {
			return openingError(ErrCodeOpeningNoticeDiffers, "the tax file holds a notice with another total: correct it on the tax file")
		}
		return nil
	}
	// Without its printed number the notice gets one of its own: the article number, else one per tax file.
	number := strings.TrimSpace(row.NoticeNumber)
	if number == "" {
		number = strings.TrimSpace(row.ArticleNumber)
	}
	if number == "" {
		number = fmt.Sprintf("OPENING-%d-%s", row.FiscalYear, strings.ToUpper(d.Dossier.ID.String()[:8]))
	}
	issued := time.Date(row.FiscalYear, 1, 1, 0, 0, 0, 0, time.UTC)
	if row.NoticeDate != nil {
		issued = row.NoticeDate.UTC()
	}
	res, err := s.notices.RecordNotice(ctx, tenantID, RecordNoticeRequest{
		DossierID: d.Dossier.ID, NoticeNumber: number, ArticleNumber: row.ArticleNumber, IssueDate: issued,
		AccountingPost: row.AccountingPost, InstalmentTerms: row.InstalmentTerms, TotalOnly: true, Total: *row.NoticeTotal,
		Notes: "From the opening position import",
	}, userID)
	if err != nil {
		return err
	}
	out.Created = append(out.Created, "notice")
	out.Warnings = append(out.Warnings, res.Warnings...)
	return nil
}
