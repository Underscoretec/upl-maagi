package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeDocumentRepo struct {
	facts    *interfaces.TaxpayerDocumentFacts
	requests []interfaces.DocumentRequest
	certs    map[sharedDomain.ID]*domain.TaxCertificate
	missing  []interfaces.TaxpayerWithoutAccountNumber
	reminded map[sharedDomain.ID]bool
	files    map[string]sharedDomain.ID
}

func (f *fakeDocumentRepo) TaxpayerDocumentFacts(_ context.Context, _, id sharedDomain.ID) (*interfaces.TaxpayerDocumentFacts, error) {
	if f.facts == nil || f.facts.ProfileID != id {
		return nil, nil
	}
	cp := *f.facts
	return &cp, nil
}
func (f *fakeDocumentRepo) UpsertItems(_ context.Context, items []domain.DocumentItem) error {
	for _, it := range items {
		replaced := false
		for i, ex := range f.facts.Items {
			if ex.Key == it.Key {
				f.facts.Items[i], replaced = it, true
			}
		}
		if !replaced {
			f.facts.Items = append(f.facts.Items, it)
		}
	}
	return nil
}
func (f *fakeDocumentRepo) DeleteItem(_ context.Context, _, _ sharedDomain.ID, key string) error {
	out := f.facts.Items[:0]
	for _, it := range f.facts.Items {
		if it.Key != key {
			out = append(out, it)
		}
	}
	f.facts.Items = out
	return nil
}
func (f *fakeDocumentRepo) InsertRequest(_ context.Context, r interfaces.DocumentRequest) error {
	f.requests = append(f.requests, r)
	return nil
}
func (f *fakeDocumentRepo) OfficeItems(context.Context, sharedDomain.ID) ([]interfaces.OfficeDocumentItem, error) {
	var out []interfaces.OfficeDocumentItem
	for _, it := range f.facts.Items {
		if it.Status == domain.DocumentRequested && it.RequestedFrom == domain.RequestedFromTaxOffice {
			out = append(out, interfaces.OfficeDocumentItem{DocumentItem: it, OwnerName: f.facts.OwnerName, CreatedAt: it.At})
		}
	}
	return out, nil
}
func (f *fakeDocumentRepo) TaxpayersMissingYearStatement(context.Context, sharedDomain.ID, int) ([]interfaces.TaxpayerWithoutAccountNumber, error) {
	return f.missing, nil
}
func (f *fakeDocumentRepo) GetCertificate(_ context.Context, _, id sharedDomain.ID) (*domain.TaxCertificate, error) {
	return f.certs[id], nil
}
func (f *fakeDocumentRepo) InsertCertificate(_ context.Context, c *domain.TaxCertificate) error {
	if f.certs == nil {
		f.certs = map[sharedDomain.ID]*domain.TaxCertificate{}
	}
	f.certs[c.ID] = c
	f.facts.Certificates = append(f.facts.Certificates, *c)
	return nil
}
func (f *fakeDocumentRepo) UpdateCertificate(_ context.Context, c *domain.TaxCertificate) error {
	f.certs[c.ID] = c
	return nil
}
func (f *fakeDocumentRepo) DeleteCertificate(_ context.Context, _, id sharedDomain.ID) error {
	delete(f.certs, id)
	return nil
}

func (f *fakeDocumentRepo) OwnerItems(context.Context, sharedDomain.ID) ([]interfaces.OfficeDocumentItem, error) {
	var out []interfaces.OfficeDocumentItem
	for _, it := range f.facts.Items {
		if it.RequestedFrom == domain.RequestedFromOwner && it.Status != domain.DocumentNotAvailable {
			out = append(out, interfaces.OfficeDocumentItem{DocumentItem: it, OwnerName: f.facts.OwnerName, CreatedAt: it.At})
		}
	}
	return out, nil
}
func (f *fakeDocumentRepo) SetOwnerAnswer(_ context.Context, _, profileID, ownerID sharedDomain.ID, key, status string, fileID *sharedDomain.ID, note string, at time.Time) (bool, error) {
	if f.facts.ProfileID != profileID || f.facts.OwnerID != ownerID {
		return false, nil
	}
	for i, it := range f.facts.Items {
		if it.Key == key && it.RequestedFrom == domain.RequestedFromOwner {
			f.facts.Items[i].Status, f.facts.Items[i].FileID, f.facts.Items[i].OwnerNote, f.facts.Items[i].ReceivedAt = status, fileID, note, &at
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeDocumentRepo) OwnerRequestsToRemind(_ context.Context, _ sharedDomain.ID, cutoff time.Time) ([]interfaces.DocumentRequest, error) {
	var out []interfaces.DocumentRequest
	for _, r := range f.requests {
		if r.RequestedFrom != domain.RequestedFromOwner || f.reminded[r.ID] || r.SentAt == nil || !r.SentAt.Before(cutoff) {
			continue
		}
		for _, it := range f.facts.Items {
			if it.RequestID != nil && *it.RequestID == r.ID && it.Status == domain.DocumentRequested {
				out = append(out, r)
				break
			}
		}
	}
	return out, nil
}
func (f *fakeDocumentRepo) RequestItems(_ context.Context, _, requestID sharedDomain.ID) ([]domain.DocumentItem, error) {
	var out []domain.DocumentItem
	for _, it := range f.facts.Items {
		if it.RequestID != nil && *it.RequestID == requestID {
			out = append(out, it)
		}
	}
	return out, nil
}
func (f *fakeDocumentRepo) GetRequest(_ context.Context, _, requestID sharedDomain.ID) (*interfaces.DocumentRequest, error) {
	for _, r := range f.requests {
		if r.ID == requestID {
			cp := r
			return &cp, nil
		}
	}
	return nil, nil
}
func (f *fakeDocumentRepo) SetRequestReminded(_ context.Context, _, requestID sharedDomain.ID, _ time.Time) error {
	if f.reminded == nil {
		f.reminded = map[sharedDomain.ID]bool{}
	}
	f.reminded[requestID] = true
	return nil
}
func (f *fakeDocumentRepo) HeldFile(_ context.Context, _, _ sharedDomain.ID, kind string, recordID sharedDomain.ID) (*sharedDomain.ID, error) {
	if id, ok := f.files[kind+":"+recordID.String()]; ok {
		return &id, nil
	}
	return nil, nil
}
func (f *fakeDocumentRepo) OwnerProfiles(_ context.Context, _, ownerID sharedDomain.ID) ([]sharedDomain.ID, error) {
	if f.facts != nil && f.facts.OwnerID == ownerID {
		return []sharedDomain.ID{f.facts.ProfileID}, nil
	}
	return nil, nil
}

func ciKinds(string) []domain.CertificateKind {
	return []domain.CertificateKind{{Code: "tax_compliance", AttestsPreviousYear: true, ValidToEndOfIssueYear: true, BlockedByUnpaidTax: true}}
}

func documentFacts() *interfaces.TaxpayerDocumentFacts {
	notice := sharedDomain.NewID()
	receipt := sharedDomain.NewID()
	paid := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	return &interfaces.TaxpayerDocumentFacts{
		ProfileID: sharedDomain.NewID(), OwnerID: sharedDomain.NewID(), CountryCode: "CI", AccountingPost: "908", OwnerName: "Owner A",
		FirstYear: 2025, UnpaidDue: 100_000,
		Dossiers: []interfaces.DossierDocumentFact{
			{DossierID: sharedDomain.NewID(), FiscalYear: 2026, AssetLabel: "Villa", NoticeID: &notice, NoticeFile: false, AccountingPost: "908"},
			{DossierID: sharedDomain.NewID(), FiscalYear: 2025, AssetLabel: "Villa", AccountingPost: "912"},
		},
		Receipts: []interfaces.ReceiptDocumentFact{
			{PaymentKind: "payment_center", PaymentKey: sharedDomain.NewID(), PaidOn: &paid, Amount: 100_000, FiscalYear: 2026, Held: true, ReceiptID: &receipt},
			{PaymentKind: "owner", PaymentKey: sharedDomain.NewID(), PaidOn: &paid, Amount: 50_000, FiscalYear: 2026},
		},
		Statements: []interfaces.StatementDocumentFact{{ID: sharedDomain.NewID(), StatementAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), HasFile: true}},
	}
}

func TestBuildTaxpayerDocuments_EveryExpectedDocumentWithItsState(t *testing.T) {
	f := documentFacts()
	res := BuildTaxpayerDocuments(f, ciKinds("CI"), 0, time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 2025, res.FromYear, "from the first tax file's year")
	byKey := map[string]TaxDocumentResponse{}
	for _, d := range res.Documents {
		byKey[d.Key] = d
	}
	n2026 := byKey[domain.NoticeDocumentKey(f.Dossiers[0].DossierID)]
	assert.Equal(t, domain.DocumentHeld, n2026.Status)
	assert.True(t, n2026.FileMissing, "recorded without its scan")
	assert.Equal(t, domain.DocumentMissing, byKey[domain.NoticeDocumentKey(f.Dossiers[1].DossierID)].Status)
	assert.Equal(t, domain.DocumentHeld, byKey[domain.StatementDocumentKey(2026)].Status)
	assert.Equal(t, domain.DocumentMissing, byKey[domain.StatementDocumentKey(2025)].Status, "no statement dated in 2025")
	assert.Equal(t, domain.DocumentHeld, byKey[domain.ReceiptDocumentKey("payment_center", f.Receipts[0].PaymentKey)].Status)
	assert.Equal(t, domain.DocumentMissing, byKey[domain.ReceiptDocumentKey("owner", f.Receipts[1].PaymentKey)].Status)
	assert.Equal(t, map[string]int{domain.DocumentHeld: 3, domain.DocumentMissing: 3}, res.Counts)
	require.Len(t, res.CertificateKinds, 1)
	assert.Equal(t, 2025, res.CertificateKinds[0].DefaultYear, "attests the year before")
	assert.True(t, res.CertificateKinds[0].Blocked, "unpaid tax blocks it")
	assert.Equal(t, 2026, res.Documents[0].FiscalYear, "newest year first")
}

func TestTaxDocumentService_RequestMarkResetAndCertificates(t *testing.T) {
	ctx := context.Background()
	repo := &fakeDocumentRepo{facts: documentFacts()}
	svc := NewTaxDocumentService(repo, ciKinds, passTx{})
	svc.now = func() time.Time { return time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC) }
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	pid := repo.facts.ProfileID
	notice2025 := domain.NoticeDocumentKey(repo.facts.Dossiers[1].DossierID)

	res, err := svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "request_at_office",
		Keys: []string{notice2025, domain.StatementDocumentKey(2025), "certificate:tax_compliance:2025"}, Note: "visit on Monday"}, user)
	require.NoError(t, err)
	require.Len(t, repo.requests, 1)
	assert.Equal(t, domain.RequestedFromTaxOffice, repo.requests[0].RequestedFrom)
	byKey := map[string]TaxDocumentResponse{}
	for _, d := range res.Documents {
		byKey[d.Key] = d
	}
	assert.Equal(t, domain.DocumentRequested, byKey[notice2025].Status)
	assert.Equal(t, "912", byKey[notice2025].AccountingPost, "the post of the notice's tax file")
	assert.Equal(t, domain.DocumentRequested, byKey["certificate:tax_compliance:2025"].Status, "a certificate asked for is listed")

	var fe *domain.FiscalError
	_, err = svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "mark_not_available", Keys: []string{domain.StatementDocumentKey(2026)}, Reason: "x"}, user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeDocumentHeld, fe.Code)
	_, err = svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "mark_not_available", Keys: []string{domain.StatementDocumentKey(2025)}}, user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeDocumentReasonRequired, fe.Code)
	_, err = svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{"certificate:unknown:2025"}}, user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeDocumentUnknown, fe.Code)

	res, err = svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "mark_not_available", Keys: []string{domain.StatementDocumentKey(2025)},
		Reason: "The tax office no longer issues statements dated 2025"}, user)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Counts[domain.DocumentNotAvailable])

	res, err = svc.UpdateDocuments(ctx, tenant, pid, UpdateDocumentsRequest{Action: "reset", Keys: []string{domain.StatementDocumentKey(2025)}}, user)
	require.NoError(t, err)
	assert.Zero(t, res.Counts[domain.DocumentNotAvailable])

	// The certificate arrives: recorded with its file, it is held and valid to the end of its issue year.
	file := sharedDomain.NewID()
	issued := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	cert, err := svc.CreateCertificate(ctx, tenant, CertificateRequest{TaxpayerProfileID: pid, Kind: "tax_compliance", FiscalYear: 2025, IssuedOn: &issued, FileID: &file}, user)
	require.NoError(t, err)
	require.NotNil(t, cert.ValidUntil)
	assert.Equal(t, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), *cert.ValidUntil)
	assert.True(t, cert.Valid)
	docs, err := svc.Documents(ctx, tenant, pid, 0)
	require.NoError(t, err)
	for _, d := range docs.Documents {
		if d.Key == "certificate:tax_compliance:2025" {
			assert.Equal(t, domain.DocumentHeld, d.Status)
		}
	}
	_, err = svc.CreateCertificate(ctx, tenant, CertificateRequest{TaxpayerProfileID: pid, Kind: "other", FiscalYear: 2025}, user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodeCertificateUnknownKind, fe.Code)
}

func TestTaxTaskService_DocumentTasks(t *testing.T) {
	repo := &fakeDocumentRepo{facts: documentFacts()}
	notice2025 := domain.NoticeDocumentKey(repo.facts.Dossiers[1].DossierID)
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	repo.facts.Items = []domain.DocumentItem{
		{Key: notice2025, Kind: domain.DocumentNotice, FiscalYear: 2025, TaxpayerProfileID: repo.facts.ProfileID, AccountingPost: "912",
			Status: domain.DocumentRequested, RequestedFrom: domain.RequestedFromTaxOffice, At: at},
		// Asked for at the office but held since: no longer on the task.
		{Key: domain.StatementDocumentKey(2026), Kind: domain.DocumentStatement, FiscalYear: 2026, TaxpayerProfileID: repo.facts.ProfileID,
			AccountingPost: "912", Status: domain.DocumentRequested, RequestedFrom: domain.RequestedFromTaxOffice, At: at},
	}
	missing := sharedDomain.NewID()
	repo.missing = []interfaces.TaxpayerWithoutAccountNumber{{TaxpayerProfileID: missing, OwnerName: "Owner B"}}
	svc := NewTaxTaskService(&fakeTaxTaskRecords{}, &recordingSink{}).WithDocuments(repo)

	svc.now = func() time.Time { return time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC) }
	wanted, err := svc.Wanted(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	require.Len(t, wanted, 1, "before 1 February, no statement task")
	office := wanted[0]
	assert.Equal(t, "documents_at_office:912", office.Key)
	assert.Equal(t, 1, office.Params["document_count"])

	svc.now = func() time.Time { return time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC) }
	wanted, err = svc.Wanted(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	require.Len(t, wanted, 2)
	assert.Equal(t, "statement_to_request:"+missing.String()+":2027", wanted[1].Key)
	assert.Equal(t, "tax_taxpayer", wanted[1].RelatedEntityType)
}
