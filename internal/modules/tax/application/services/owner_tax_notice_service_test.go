package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --- fakes ------------------------------------------------------------------------------------------------------

type noticeRepoFake struct {
	mu          sync.Mutex
	claims      map[string]bool
	finished    []interfaces.OwnerTaxNoticeRecord
	allocations map[sharedDomain.ID][]interfaces.OwnerTaxNoticeAllocation // by owner
	lines       map[sharedDomain.ID][]interfaces.OwnerTaxNoticeReceiptLine
	asked       int
}

func newNoticeRepoFake() *noticeRepoFake {
	return &noticeRepoFake{claims: map[string]bool{},
		allocations: map[sharedDomain.ID][]interfaces.OwnerTaxNoticeAllocation{}, lines: map[sharedDomain.ID][]interfaces.OwnerTaxNoticeReceiptLine{}}
}

func (r *noticeRepoFake) Claim(_ context.Context, rec interfaces.OwnerTaxNoticeRecord) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := strings.Join([]string{rec.Kind, rec.OwnerID.String(), rec.SubjectID.String(), rec.Channel}, "|")
	if r.claims[key] {
		return false, nil
	}
	r.claims[key] = true
	return true, nil
}

func (r *noticeRepoFake) Finish(_ context.Context, rec interfaces.OwnerTaxNoticeRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.finished = append(r.finished, rec)
	return nil
}

func (r *noticeRepoFake) DisbursementAllocations(_ context.Context, _, _, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxNoticeAllocation, error) {
	r.asked++
	return r.allocations[ownerID], nil
}

func (r *noticeRepoFake) ReceiptLines(_ context.Context, _, _, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxNoticeReceiptLine, error) {
	return r.lines[ownerID], nil
}

type noticeContactsFake struct {
	contacts map[sharedDomain.ID]OwnerTaxNoticeContact
}

func (c noticeContactsFake) OwnerContact(_ context.Context, _, ownerID sharedDomain.ID, _ string) (OwnerTaxNoticeContact, error) {
	return c.contacts[ownerID], nil
}

type noticeAgencyFake struct{}

func (noticeAgencyFake) AgencyNameAndLanguage(context.Context, sharedDomain.ID) (string, string, error) {
	return "Agence Plateau", "fr", nil
}

// noticeRendererFake renders a title for the email and a short text for the others, and keeps the data it got.
type noticeRendererFake struct {
	mu   sync.Mutex
	data []map[string]interface{}
}

func (r *noticeRendererFake) RenderOwnerTaxNotice(_ context.Context, _ sharedDomain.ID, docType, variant, _ string, data map[string]interface{}) (string, error) {
	r.mu.Lock()
	r.data = append(r.data, data)
	r.mu.Unlock()
	if variant == "email" {
		return "<html><head><title>" + docType + " email</title></head><body>hello</body></html>", nil
	}
	return docType + " " + variant + " &amp; link", nil
}

type sentMessage struct {
	channel string
	to      OwnerTaxNoticeContact
	msg     OwnerTaxNoticeMessage
}

type noticeChannelFake struct {
	name string
	log  *[]sentMessage
	mu   *sync.Mutex
	fail error
}

func (c noticeChannelFake) Channel() string { return c.name }
func (c noticeChannelFake) SendOwnerTaxNotice(_ context.Context, _ sharedDomain.ID, to OwnerTaxNoticeContact, msg OwnerTaxNoticeMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	*c.log = append(*c.log, sentMessage{channel: c.name, to: to, msg: msg})
	return c.fail
}

type noticeDossiersFake struct{ outstanding map[sharedDomain.ID]int64 }

func (d noticeDossiersFake) GetDossier(_ context.Context, _, id sharedDomain.ID) (*DossierDetailResponse, error) {
	out := &DossierDetailResponse{}
	out.Totals.Outstanding = sharedDomain.Money{Amount: d.outstanding[id], Currency: "XOF"}
	return out, nil
}

type noticeReceiptsFake struct{ receipt *domain.Receipt }

func (r noticeReceiptsFake) Get(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.Receipt, error) {
	return r.receipt, nil
}

type noticeFilesFake struct {
	att OwnerTaxAttachment
	err error
}

func (f noticeFilesFake) ReadFile(context.Context, sharedDomain.ID) (OwnerTaxAttachment, error) {
	return f.att, f.err
}

type noticeHarness struct {
	svc      *OwnerTaxNoticeService
	repo     *noticeRepoFake
	renderer *noticeRendererFake
	sent     *[]sentMessage
	tenant   sharedDomain.ID
	owner    sharedDomain.ID
}

func newNoticeHarness(t *testing.T, fail map[string]error) *noticeHarness {
	t.Helper()
	h := &noticeHarness{repo: newNoticeRepoFake(), renderer: &noticeRendererFake{}, sent: &[]sentMessage{}, tenant: sharedDomain.NewID(), owner: sharedDomain.NewID()}
	var mu sync.Mutex
	channels := []OwnerTaxNoticeChannel{}
	for _, name := range []string{"email", "sms", "whatsapp"} {
		channels = append(channels, noticeChannelFake{name: name, log: h.sent, mu: &mu, fail: fail[name]})
	}
	contacts := noticeContactsFake{contacts: map[sharedDomain.ID]OwnerTaxNoticeContact{
		h.owner: {OwnerID: h.owner, AddressedAs: "Mme Adjo", Email: "adjo@example.test", Phone: "+2250700000000"},
	}}
	h.svc = NewOwnerTaxNoticeService(h.repo, contacts, noticeAgencyFake{}, h.renderer, noticeReceiptsFake{}, "https://app.example.test/owner/tax-center", nil, channels...)
	return h
}

func (h *noticeHarness) channelsSent() []string {
	var out []string
	for _, m := range *h.sent {
		out = append(out, m.channel)
	}
	return out
}

// --- payment notice ---------------------------------------------------------------------------------------------

func paymentAllocations(dossiers ...sharedDomain.ID) []interfaces.OwnerTaxNoticeAllocation {
	var out []interfaces.OwnerTaxNoticeAllocation
	for i, d := range dossiers {
		out = append(out, interfaces.OwnerTaxNoticeAllocation{
			ID: sharedDomain.NewID(), DossierID: d, Amount: 150_000, FromReserve: 150_000, Currency: "XOF",
			PaidAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), InstalmentNumber: i + 1, InstalmentCount: 4, FiscalYear: 2026,
			PropertyLabel: "Villa " + string(rune('A'+i)),
		})
	}
	return out
}

// One message per owner and disbursement on each channel, even though a payment of two tax files raises two events.
func TestNotifyPayment_OneMessagePerOwnerPerDisbursement(t *testing.T) {
	h := newNoticeHarness(t, nil)
	d1, d2 := sharedDomain.NewID(), sharedDomain.NewID()
	h.repo.allocations[h.owner] = paymentAllocations(d1, d2)
	disbursement := sharedDomain.NewID()
	ev := TaxPaymentSent{TenantID: h.tenant, DisbursementID: disbursement, OwnerID: h.owner, Source: "payment_center"}

	require.NoError(t, h.svc.NotifyPayment(context.Background(), ev)) // the event of the first tax file
	require.NoError(t, h.svc.NotifyPayment(context.Background(), ev)) // the event of the second tax file
	require.NoError(t, h.svc.NotifyPayment(context.Background(), ev)) // a redelivery

	assert.ElementsMatch(t, []string{"email", "sms", "whatsapp"}, h.channelsSent(), "each channel once")
	require.Len(t, h.repo.finished, 3)
	for _, rec := range h.repo.finished {
		assert.False(t, rec.Failed)
		assert.Equal(t, interfaces.OwnerTaxNoticePayment, rec.Kind)
		assert.Equal(t, disbursement, rec.SubjectID)
	}
}

// The message lists every instalment the payment sent for the owner, and what remains for each tax file.
func TestNotifyPayment_ListsInstalmentsAndWhatRemains(t *testing.T) {
	h := newNoticeHarness(t, nil)
	d1, d2 := sharedDomain.NewID(), sharedDomain.NewID()
	h.repo.allocations[h.owner] = paymentAllocations(d1, d2)
	h.svc.WithDossiers(noticeDossiersFake{outstanding: map[sharedDomain.ID]int64{d1: 450_000, d2: 0}})

	require.NoError(t, h.svc.NotifyPayment(context.Background(), TaxPaymentSent{TenantID: h.tenant, DisbursementID: sharedDomain.NewID(), OwnerID: h.owner, Source: "payment_center"}))

	require.NotEmpty(t, h.renderer.data)
	data := h.renderer.data[0]
	assert.Equal(t, "Mme Adjo", data["owner"].(map[string]interface{})["addressedAs"])
	assert.Equal(t, "Agence Plateau", data["agency"].(map[string]interface{})["name"])
	payment := data["payment"].(map[string]interface{})
	assert.Equal(t, "300 000 F CFA", payment["total"])
	assert.Equal(t, "22 décembre 2026", payment["paidOn"])
	lines := payment["lines"].([]map[string]interface{})
	require.Len(t, lines, 2)
	assert.Equal(t, "1/4", lines[0]["instalment"])
	assert.Equal(t, "Villa A", lines[0]["property"])
	assert.Equal(t, "150 000 F CFA", lines[0]["amount"])
	assert.Equal(t, true, payment["hasRemaining"])
	assert.Equal(t, "450 000 F CFA", payment["remaining"])
	files := payment["files"].([]map[string]interface{})
	require.Len(t, files, 2)
	assert.Equal(t, true, files[0]["hasRemaining"])
	assert.Equal(t, false, files[1]["hasRemaining"])
	assert.Equal(t, "https://app.example.test/owner/tax-center", data["links"].(map[string]interface{})["taxCenter"])
}

// A payment by the owner sends nothing, and reads nothing.
func TestNotifyPayment_OwnerDirectSendsNothing(t *testing.T) {
	h := newNoticeHarness(t, nil)
	h.repo.allocations[h.owner] = paymentAllocations(sharedDomain.NewID())

	require.NoError(t, h.svc.NotifyPayment(context.Background(), TaxPaymentSent{TenantID: h.tenant, OwnerID: h.owner, Source: "owner_direct"}))

	assert.Empty(t, *h.sent)
	assert.Zero(t, h.repo.asked)
	assert.Empty(t, h.repo.finished)
}

// Two owners paid in one disbursement each get their own message.
func TestNotifyPayment_EachOwnerIsToldOnce(t *testing.T) {
	h := newNoticeHarness(t, nil)
	other := sharedDomain.NewID()
	h.svc.contacts = noticeContactsFake{contacts: map[sharedDomain.ID]OwnerTaxNoticeContact{
		h.owner: {OwnerID: h.owner, AddressedAs: "Mme Adjo", Email: "adjo@example.test"},
		other:   {OwnerID: other, AddressedAs: "M. Kouame", Email: "kouame@example.test"},
	}}
	h.repo.allocations[h.owner] = paymentAllocations(sharedDomain.NewID())
	h.repo.allocations[other] = paymentAllocations(sharedDomain.NewID())
	disbursement := sharedDomain.NewID()

	for _, o := range []sharedDomain.ID{h.owner, other, h.owner, other} {
		require.NoError(t, h.svc.NotifyPayment(context.Background(), TaxPaymentSent{TenantID: h.tenant, DisbursementID: disbursement, OwnerID: o, Source: "payment_center"}))
	}

	require.Len(t, *h.sent, 2, "email only: neither owner has a phone")
	assert.Equal(t, "adjo@example.test", (*h.sent)[0].to.Email)
	assert.Equal(t, "kouame@example.test", (*h.sent)[1].to.Email)
}

// A channel that fails is recorded and not retried; the other channels still go out; a channel with no address is skipped.
func TestNotifyPayment_FailedChannelIsRecordedNotRetried(t *testing.T) {
	h := newNoticeHarness(t, map[string]error{"sms": errors.New("gateway down")})
	h.repo.allocations[h.owner] = paymentAllocations(sharedDomain.NewID())
	ev := TaxPaymentSent{TenantID: h.tenant, DisbursementID: sharedDomain.NewID(), OwnerID: h.owner, Source: "payment_center"}

	require.NoError(t, h.svc.NotifyPayment(context.Background(), ev))
	require.NoError(t, h.svc.NotifyPayment(context.Background(), ev))

	assert.ElementsMatch(t, []string{"email", "sms", "whatsapp"}, h.channelsSent(), "the failed channel is not tried again")
	failed := 0
	for _, rec := range h.repo.finished {
		if rec.Failed {
			failed++
			assert.Equal(t, "sms", rec.Channel)
			assert.Equal(t, "gateway down", rec.Error)
		}
	}
	assert.Equal(t, 1, failed)

	noPhone := newNoticeHarness(t, nil)
	noPhone.svc.contacts = noticeContactsFake{contacts: map[sharedDomain.ID]OwnerTaxNoticeContact{noPhone.owner: {Email: "adjo@example.test"}}}
	noPhone.repo.allocations[noPhone.owner] = paymentAllocations(sharedDomain.NewID())
	require.NoError(t, noPhone.svc.NotifyPayment(context.Background(), TaxPaymentSent{TenantID: noPhone.tenant, DisbursementID: sharedDomain.NewID(), OwnerID: noPhone.owner, Source: "payment_center"}))
	assert.Equal(t, []string{"email"}, noPhone.channelsSent())
}

// The email subject is the template's title; texts are plain (the renderer's HTML escaping is undone).
func TestNotifyPayment_EmailSubjectAndPlainText(t *testing.T) {
	h := newNoticeHarness(t, nil)
	h.repo.allocations[h.owner] = paymentAllocations(sharedDomain.NewID())
	require.NoError(t, h.svc.NotifyPayment(context.Background(), TaxPaymentSent{TenantID: h.tenant, DisbursementID: sharedDomain.NewID(), OwnerID: h.owner, Source: "payment_center"}))

	for _, m := range *h.sent {
		switch m.channel {
		case "email":
			assert.Equal(t, "tax_payment_notice email", m.msg.Subject)
			assert.Empty(t, m.msg.Attachments)
		default:
			assert.Equal(t, "tax_payment_notice "+m.channel+" & link", m.msg.Body)
		}
		assert.Equal(t, interfaces.OwnerTaxNoticePayment, m.msg.Kind)
	}
}

// --- receipt notice ---------------------------------------------------------------------------------------------

func verifiedReceipt(fileID *sharedDomain.ID) *domain.Receipt {
	date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	return &domain.Receipt{ID: sharedDomain.NewID(), Number: "Q-778", Date: &date, Currency: "XOF", Status: domain.ReceiptStatusVerified, FileID: fileID}
}

func receiptLines() []interfaces.OwnerTaxNoticeReceiptLine {
	return []interfaces.OwnerTaxNoticeReceiptLine{{DossierID: sharedDomain.NewID(), Amount: 150_000, ArticleNumber: "A-1", InstalmentNumber: 2, InstalmentCount: 4, FiscalYear: 2026, PropertyLabel: "Villa Cocody"}}
}

// The email carries the receipt's PDF; SMS and WhatsApp carry no file, only the link in their text.
func TestNotifyReceipt_EmailAttachesThePDFAndTextsCarryTheLink(t *testing.T) {
	h := newNoticeHarness(t, nil)
	file := sharedDomain.NewID()
	receipt := verifiedReceipt(&file)
	h.svc.receipts = noticeReceiptsFake{receipt: receipt}
	h.svc.WithReceiptFiles(noticeFilesFake{att: OwnerTaxAttachment{Filename: "quittance.pdf", ContentType: "application/pdf", Content: []byte("%PDF-1.7")}})
	h.repo.lines[h.owner] = receiptLines()

	require.NoError(t, h.svc.NotifyReceipt(context.Background(), TaxReceiptVerified{TenantID: h.tenant, ReceiptID: receipt.ID, OwnerIDs: []sharedDomain.ID{h.owner}}))

	require.Len(t, *h.sent, 3)
	for _, m := range *h.sent {
		if m.channel == "email" {
			require.Len(t, m.msg.Attachments, 1)
			assert.Equal(t, "quittance.pdf", m.msg.Attachments[0].Filename)
			assert.Equal(t, "application/pdf", m.msg.Attachments[0].ContentType)
			assert.Equal(t, []byte("%PDF-1.7"), m.msg.Attachments[0].Content)
			continue
		}
		assert.Empty(t, m.msg.Attachments, m.channel+" carries no file")
	}
	data := h.renderer.data[0]
	receiptData := data["receipt"].(map[string]interface{})
	assert.Equal(t, "Q-778", receiptData["number"])
	assert.Equal(t, "20 décembre 2026", receiptData["date"])
	assert.Equal(t, "150 000 F CFA", receiptData["amount"])
	assert.Equal(t, true, receiptData["attached"])
	assert.Equal(t, "https://app.example.test/owner/tax-center", data["links"].(map[string]interface{})["taxCenter"], "the link a text message holds")
}

// Without the file (not readable) the email still goes, without an attachment and saying so.
func TestNotifyReceipt_UnreadableFileSendsEmailWithoutAttachment(t *testing.T) {
	h := newNoticeHarness(t, nil)
	file := sharedDomain.NewID()
	receipt := verifiedReceipt(&file)
	h.svc.receipts = noticeReceiptsFake{receipt: receipt}
	h.svc.WithReceiptFiles(noticeFilesFake{err: errors.New("storage down")})
	h.repo.lines[h.owner] = receiptLines()

	require.NoError(t, h.svc.NotifyReceipt(context.Background(), TaxReceiptVerified{TenantID: h.tenant, ReceiptID: receipt.ID, OwnerIDs: []sharedDomain.ID{h.owner}}))

	require.Len(t, *h.sent, 3)
	for _, m := range *h.sent {
		assert.Empty(t, m.msg.Attachments)
	}
	assert.Equal(t, false, h.renderer.data[0]["receipt"].(map[string]interface{})["attached"])
}

// An owner is told once per receipt; an owner the receipt has no line for, and a receipt no longer verified, send nothing.
func TestNotifyReceipt_OncePerReceiptAndOnlyOwnersItCovers(t *testing.T) {
	h := newNoticeHarness(t, nil)
	other := sharedDomain.NewID()
	receipt := verifiedReceipt(nil)
	h.svc.receipts = noticeReceiptsFake{receipt: receipt}
	h.repo.lines[h.owner] = receiptLines()
	ev := TaxReceiptVerified{TenantID: h.tenant, ReceiptID: receipt.ID, OwnerIDs: []sharedDomain.ID{h.owner, other}}

	require.NoError(t, h.svc.NotifyReceipt(context.Background(), ev))
	require.NoError(t, h.svc.NotifyReceipt(context.Background(), ev)) // verified again after a reopen, or redelivered

	assert.Len(t, *h.sent, 3, "the owner with a line, once on each channel; the other owner has none")

	h2 := newNoticeHarness(t, nil)
	reopened := verifiedReceipt(nil)
	reopened.Status = domain.ReceiptStatusReceived
	h2.svc.receipts = noticeReceiptsFake{receipt: reopened}
	h2.repo.lines[h2.owner] = receiptLines()
	require.NoError(t, h2.svc.NotifyReceipt(context.Background(), TaxReceiptVerified{TenantID: h2.tenant, ReceiptID: reopened.ID, OwnerIDs: []sharedDomain.ID{h2.owner}}))
	assert.Empty(t, *h2.sent, "a receipt no longer verified is not announced")
}

// --- formatting -------------------------------------------------------------------------------------------------

func TestNoticeMoneyAndDates(t *testing.T) {
	assert.Equal(t, "2 200 000 F CFA", noticeMoney(2_200_000, "XOF"))
	assert.Equal(t, "0 F CFA", noticeMoney(0, "XOF"))
	assert.Equal(t, "1 234,50 EUR", noticeMoney(123_450, "EUR"), "a currency with decimals keeps them (minor units, not whole)")
	assert.Equal(t, "5 janvier 2027", noticeDate(time.Date(2027, 1, 5, 23, 0, 0, 0, time.UTC), "fr"))
	assert.Equal(t, "5 January 2027", noticeDate(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), "en"))
	assert.Equal(t, "", instalmentLabel(0, 4))
	assert.Equal(t, "3/4", instalmentLabel(3, 4))
}
