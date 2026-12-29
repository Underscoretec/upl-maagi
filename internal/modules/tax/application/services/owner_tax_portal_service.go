package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_portal_service.go — the owner portal's tax files (property tax redesign P0.4d, R6). For each of the
// owner's tax files (one per property and year) the owner sees what the DGI assessed, what is paid and by whom, what
// remains and when the next instalment is due, and the payments with their receipt status. A verified receipt can be
// opened. The owner is resolved by the caller from the portal user; nothing here takes an owner id from a request,
// and a tax file or receipt of another owner is simply not there.

// Where a payment came from, as the owner portal tells it.
const (
	// OwnerTaxSourceAgency is a payment the agency made for the owner from the tax reserve (Payment Center).
	OwnerTaxSourceAgency = "agency"
	// OwnerTaxSourceOwner is a payment the owner made directly.
	OwnerTaxSourceOwner = "owner"
	// OwnerTaxSourceRenterWithholding is tax a renter withheld on the rent and paid for the owner (a credit).
	OwnerTaxSourceRenterWithholding = "renter_withholding"
	// OwnerTaxSourceStatement is what a DGI account statement (or the paid to date of the migration) shows paid.
	OwnerTaxSourceStatement = "statement"
)

// OwnerTaxPaidResponse is what is paid on a tax file, by source. Total is their sum.
type OwnerTaxPaidResponse struct {
	// FromReserve is paid by the agency from the owner's tax reserve (Payment Center payments sent).
	FromReserve int64 `json:"from_reserve"`
	// ByOwner is paid by the owner directly.
	ByOwner int64 `json:"by_owner"`
	// RenterWithholding is tax the renters withheld and paid for the owner (verified proofs, applied).
	RenterWithholding int64 `json:"renter_withholding"`
	// Statement is what the DGI account statement or the opening position shows paid.
	Statement int64 `json:"statement"`
	Total     int64 `json:"total"`
}

// OwnerTaxNextDueResponse is the next instalment to pay.
type OwnerTaxNextDueResponse struct {
	DueDate time.Time `json:"due_date"`
	Amount  int64     `json:"amount"`
}

// OwnerTaxPaymentResponse is one payment on a tax file as the owner sees it.
type OwnerTaxPaymentResponse struct {
	ID               sharedDomain.ID `json:"id"`
	Date             time.Time       `json:"date"`
	Amount           int64           `json:"amount"`
	Source           string          `json:"source"`
	InstalmentNumber int             `json:"instalment_number,omitempty"`
	// ReceiptStatus is missing, received, verified, or statement for an opening payment the statement backs.
	ReceiptStatus string `json:"receipt_status"`
	// ReceiptID is set only when the receipt is verified: it is what the owner opens with
	// GET /owners/me/tax/receipts/{id}/file.
	ReceiptID *sharedDomain.ID `json:"receipt_id,omitempty"`
}

// OwnerTaxFileResponse is one of the owner's tax files: a property (or taxable asset) and a fiscal year.
type OwnerTaxFileResponse struct {
	ID            sharedDomain.ID `json:"id"`
	FiscalYear    int             `json:"fiscal_year"`
	AssetLabel    string          `json:"asset_label"`
	PropertyLabel string          `json:"property_label"`
	Currency      string          `json:"currency"`
	// Assessed is what the DGI assessed (its notices, not cancelled).
	Assessed int64                `json:"assessed"`
	Paid     OwnerTaxPaidResponse `json:"paid"`
	// Remaining is what is still owed.
	Remaining int64 `json:"remaining"`
	// NextDue is the next instalment to pay; absent when nothing is left to pay.
	NextDue  *OwnerTaxNextDueResponse  `json:"next_due,omitempty"`
	Payments []OwnerTaxPaymentResponse `json:"payments"`
}

// OwnerReceiptFileResponse is where the owner opens a verified receipt.
type OwnerReceiptFileResponse struct {
	URL       string `json:"url"`
	ExpiresIn int    `json:"expires_in"`
	Number    string `json:"number"`
}

// OwnerTaxFileLinks gives a file a link to open it (the files module's presigned URL).
type OwnerTaxFileLinks interface {
	FileURL(ctx context.Context, fileID sharedDomain.ID, expiry time.Duration) (string, error)
}

// ownerTaxDossiers reads a tax file with its payments, credits and instalments (DossierService).
type ownerTaxDossiers interface {
	GetDossier(ctx context.Context, tenantID, id sharedDomain.ID) (*DossierDetailResponse, error)
}

// OwnerTaxPortalService serves the owner portal's tax files and receipt files.
type OwnerTaxPortalService struct {
	repo     interfaces.OwnerTaxPortalRepository
	dossiers ownerTaxDossiers
	files    OwnerTaxFileLinks
	expiry   time.Duration
}

// NewOwnerTaxPortalService builds the service. files may be nil: receipt files are then unavailable.
func NewOwnerTaxPortalService(repo interfaces.OwnerTaxPortalRepository, dossiers ownerTaxDossiers, files OwnerTaxFileLinks) *OwnerTaxPortalService {
	return &OwnerTaxPortalService{repo: repo, dossiers: dossiers, files: files, expiry: time.Hour}
}

// ListFiles returns the owner's tax files, newest fiscal year first, for one fiscal year when given. It never returns
// a tax file whose taxpayer is another owner.
func (s *OwnerTaxPortalService) ListFiles(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear *int) ([]OwnerTaxFileResponse, error) {
	ids, err := s.repo.ListOwnerDossierIDs(ctx, tenantID, ownerID, fiscalYear)
	if err != nil {
		return nil, err
	}
	out := make([]OwnerTaxFileResponse, 0, len(ids))
	for _, id := range ids {
		d, err := s.dossiers.GetDossier(ctx, tenantID, id)
		if err != nil {
			return nil, err
		}
		// Defence in depth: the list is already the owner's own.
		if d.Taxpayer.OwnerID != ownerID {
			continue
		}
		out = append(out, ownerTaxFile(d))
	}
	return out, nil
}

// ReceiptFile returns the link to the file of a VERIFIED receipt that covers one of the owner's payments. Any other
// receipt (not verified, no file, another owner's, unknown) is tax.receipt.not_found.
func (s *OwnerTaxPortalService) ReceiptFile(ctx context.Context, tenantID, ownerID, receiptID sharedDomain.ID) (*OwnerReceiptFileResponse, error) {
	notFound := domain.NewFiscalError(domain.ErrCodeReceiptNotFound, "receipt not found")
	f, err := s.repo.VerifiedReceiptFile(ctx, tenantID, ownerID, receiptID)
	if err != nil {
		return nil, err
	}
	if f == nil || s.files == nil {
		return nil, notFound
	}
	url, err := s.files.FileURL(ctx, f.FileID, s.expiry)
	if err != nil {
		if sharedDomain.IsNotFoundError(err) {
			return nil, notFound
		}
		return nil, err
	}
	return &OwnerReceiptFileResponse{URL: url, ExpiresIn: int(s.expiry.Seconds()), Number: f.Number}, nil
}

// ownerTaxFile projects a tax file for the owner. Payments of the agency count when sent; payments by the owner and
// from statements when they count as paid; credits of renter withholding when applied (not held).
func ownerTaxFile(d *DossierDetailResponse) OwnerTaxFileResponse {
	out := OwnerTaxFileResponse{
		ID: d.ID, FiscalYear: d.FiscalYear, AssetLabel: d.Asset.Label, PropertyLabel: d.Asset.Label, Currency: d.Currency,
		Assessed: d.Totals.Assessed.Amount, Remaining: d.Totals.Outstanding.Amount, Payments: []OwnerTaxPaymentResponse{},
	}
	if d.Property != nil && d.Property.Title != "" {
		out.PropertyLabel = d.Property.Title
	}

	verifiedOnly := func(status string, id *sharedDomain.ID) *sharedDomain.ID {
		if status == domain.ReceiptVerified {
			return id
		}
		return nil
	}
	for _, p := range d.Payments {
		if p.Status != string(domain.AllocationSent) {
			continue // planned or released: not paid
		}
		when := p.CreatedAt
		if p.SentAt != nil {
			when = *p.SentAt
		}
		out.Paid.FromReserve += p.Amount
		out.Payments = append(out.Payments, OwnerTaxPaymentResponse{
			ID: p.ID, Date: when, Amount: p.Amount, Source: OwnerTaxSourceAgency, InstalmentNumber: p.InstallmentNumber,
			ReceiptStatus: p.ReceiptStatus, ReceiptID: verifiedOnly(p.ReceiptStatus, p.ReceiptID),
		})
	}
	for _, p := range d.OutsidePayments {
		if !p.CountsAsPaid {
			continue
		}
		source := OwnerTaxSourceStatement
		if p.Source == domain.PaymentSourceOwnerDirect {
			source = OwnerTaxSourceOwner
			out.Paid.ByOwner += p.Amount
		} else {
			out.Paid.Statement += p.Amount
		}
		out.Payments = append(out.Payments, OwnerTaxPaymentResponse{
			ID: p.ID, Date: p.PaymentDate, Amount: p.Amount, Source: source, InstalmentNumber: p.InstallmentNumber,
			ReceiptStatus: p.ReceiptStatus, ReceiptID: verifiedOnly(p.ReceiptStatus, p.ReceiptID),
		})
	}
	for _, c := range d.Credits {
		if c.Held {
			continue // not applied to the file: it reduces nothing yet
		}
		source := OwnerTaxSourceStatement
		if c.Source == domain.TaxCreditSourceRenterWithholding {
			source = OwnerTaxSourceRenterWithholding
			out.Paid.RenterWithholding += c.Amount.Amount
		} else {
			out.Paid.Statement += c.Amount.Amount
		}
		out.Payments = append(out.Payments, OwnerTaxPaymentResponse{
			ID: c.ID, Date: c.CreatedAt, Amount: c.Amount.Amount, Source: source, ReceiptStatus: domain.ReceiptStatement,
		})
	}
	out.Paid.Total = out.Paid.FromReserve + out.Paid.ByOwner + out.Paid.RenterWithholding + out.Paid.Statement

	sort.SliceStable(out.Payments, func(i, j int) bool { return out.Payments[i].Date.After(out.Payments[j].Date) })

	for _, o := range d.Obligations {
		if o.Status == "paid" || o.Status == "cancelled" || o.Status == "waived" || o.Outstanding.Amount <= 0 {
			continue
		}
		if out.NextDue == nil || o.DueDate.Before(out.NextDue.DueDate) {
			out.NextDue = &OwnerTaxNextDueResponse{DueDate: o.DueDate, Amount: o.Outstanding.Amount}
		}
	}
	return out
}
