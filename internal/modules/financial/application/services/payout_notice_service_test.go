package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type noticeContacts struct{ c PayoutNoticeContact }

func (n noticeContacts) OwnerContact(context.Context, sharedDomain.ID, sharedDomain.ID, string) (PayoutNoticeContact, error) {
	return n.c, nil
}

type noticeAgency struct{}

func (noticeAgency) AgencyNameAndLanguage(context.Context, sharedDomain.ID) (string, string, error) {
	return "Agire Group", "fr", nil
}

// noticeRenderer stands in for the agency's template: it echoes what the template would print.
type noticeRenderer struct{ data map[string]interface{} }

func (r *noticeRenderer) RenderPayoutNotice(_ context.Context, _ sharedDomain.ID, variant, _ string, data map[string]interface{}) (string, error) {
	r.data = data
	p := data["payout"].(map[string]interface{})
	o := data["owner"].(map[string]interface{})
	if variant == "email" {
		return "<html><head><title>Versement de " + p["amount"].(string) + " effectué</title></head><body>Bonjour " + o["addressedAs"].(string) + "</body></html>", nil
	}
	return "Bonjour " + o["addressedAs"].(string) + ", réf. " + p["reference"].(string), nil
}

type noticeChannel struct {
	name    string
	fail    bool
	subject string
	body    string
	sent    int
}

func (c *noticeChannel) Channel() string { return c.name }
func (c *noticeChannel) SendPayoutNotice(_ context.Context, _ sharedDomain.ID, _ PayoutNoticeContact, subject, body string) error {
	c.sent++
	c.subject, c.body = subject, body
	if c.fail {
		return errors.New("provider down")
	}
	return nil
}

type noticeLog struct{ records []PayoutNoticeRecord }

func (l *noticeLog) RecordPayoutNotice(_ context.Context, r PayoutNoticeRecord) error {
	l.records = append(l.records, r)
	return nil
}

type noticeFunding struct{ advance int64 }

func (f noticeFunding) ForDisbursements(_ context.Context, _ sharedDomain.ID, ids []sharedDomain.ID) (map[string]DisbursementFunding, error) {
	return map[string]DisbursementFunding{ids[0].String(): {Advance: f.advance}}, nil
}

func paidDisbursement() PaidDisbursement {
	return PaidDisbursement{
		TenantID: sharedDomain.NewID(), DisbursementID: sharedDomain.NewID(), ActorID: sharedDomain.NewID(),
		PayeeType: "owner", PayeeID: sharedDomain.NewID(), Amount: 2200000, Currency: "XOF",
		Method: "mobile_money", Reference: "OM-77812 & co", PaidAt: time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC),
	}
}

func TestPayoutNotice_SendsEveryChannelTheOwnerCanBeReachedOn(t *testing.T) {
	email, sms, wa := &noticeChannel{name: "email"}, &noticeChannel{name: "sms", fail: true}, &noticeChannel{name: "whatsapp"}
	renderer, log := &noticeRenderer{}, &noticeLog{}
	contact := PayoutNoticeContact{AddressedAs: "Mme Christelle Flora Adjo", Email: "adjo@example.com", Phone: "+2250700000000"}
	svc := NewPayoutNoticeService(noticeContacts{contact}, noticeAgency{}, renderer, log, nil, email, sms, wa).
		WithFundingReader(noticeFunding{advance: 80000})

	require.NoError(t, svc.Notify(context.Background(), paidDisbursement()), "a failed channel does not fail the notice")

	assert.Equal(t, "Versement de 2 200 000 F CFA effectué", email.subject, "the email's subject is its <title>")
	assert.Contains(t, email.body, "Bonjour Mme Christelle Flora Adjo")
	assert.Equal(t, "Bonjour Mme Christelle Flora Adjo, réf. OM-77812 & co", wa.body, "text messages are plain text")
	assert.Equal(t, 1, sms.sent)

	payout := renderer.data["payout"].(map[string]interface{})
	assert.Equal(t, "80 000 F CFA", payout["advance"])
	assert.Equal(t, "mobile money", payout["method"])
	assert.Equal(t, "12 décembre 2026", payout["paidOn"])
	assert.Equal(t, "Agire Group", renderer.data["agency"].(map[string]interface{})["name"])

	require.Len(t, log.records, 3, "each channel is recorded in the owner's messages")
	failed := map[string]bool{}
	for _, r := range log.records {
		failed[r.Channel] = r.Failed
	}
	assert.Equal(t, map[string]bool{"email": false, "sms": true, "whatsapp": false}, failed)
}

func TestPayoutNotice_SkipsChannelsWithoutAddressAndNonOwners(t *testing.T) {
	email, sms := &noticeChannel{name: "email"}, &noticeChannel{name: "sms"}
	log := &noticeLog{}
	svc := NewPayoutNoticeService(noticeContacts{PayoutNoticeContact{AddressedAs: "M. Kouame", Phone: "+2250700000001"}},
		noticeAgency{}, &noticeRenderer{}, log, nil, email, sms)

	require.NoError(t, svc.Notify(context.Background(), paidDisbursement()))
	assert.Zero(t, email.sent, "no email address")
	assert.Equal(t, 1, sms.sent)

	vendor := paidDisbursement()
	vendor.PayeeType = "vendor"
	require.NoError(t, svc.Notify(context.Background(), vendor))
	assert.Equal(t, 1, sms.sent, "vendors are not told")
}

func TestFormatNoticeMoney(t *testing.T) {
	assert.Equal(t, "500 F CFA", formatNoticeMoney(500, "XOF"))
	assert.Equal(t, "1 234,50 EUR", formatNoticeMoney(123450, "EUR"))
}
