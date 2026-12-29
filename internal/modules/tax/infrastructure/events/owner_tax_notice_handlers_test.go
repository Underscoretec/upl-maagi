package events

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// memoryInbox is the inbox's idempotency: a (message, handler) pair runs once.
type memoryInbox struct {
	inbox.Store
	done map[string]bool
}

func (m *memoryInbox) ProcessIdempotent(ctx context.Context, _, messageID, handlerName, _ string, _ json.RawMessage, handler func(ctx context.Context) error) error {
	key := messageID + "|" + handlerName
	if m.done[key] {
		return nil
	}
	if err := handler(ctx); err != nil {
		return err
	}
	m.done[key] = true
	return nil
}

type paymentNotifierFake struct{ calls []taxServices.TaxPaymentSent }

func (f *paymentNotifierFake) NotifyPayment(_ context.Context, p taxServices.TaxPaymentSent) error {
	f.calls = append(f.calls, p)
	return nil
}

type receiptNotifierFake struct {
	calls []taxServices.TaxReceiptVerified
}

func (f *receiptNotifierFake) NotifyReceipt(_ context.Context, v taxServices.TaxReceiptVerified) error {
	f.calls = append(f.calls, v)
	return nil
}

func TestOwnerTaxPaymentNoticeHandler_PaymentCenterPaymentNotifiesTheOwner(t *testing.T) {
	tenant, owner, disbursement := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	alloc := &taxDomain.TaxPaymentAllocation{ID: sharedDomain.NewID(), InstallmentID: sharedDomain.NewID(), OwnerID: owner, Amount: 150_000, FromReserve: 150_000, Currency: "XOF"}
	event := taxDomain.NewTaxPaymentRecordedEvent(tenant, sharedDomain.NewID(), disbursement, []*taxDomain.TaxPaymentAllocation{alloc}, sharedDomain.NewID(), time.Now())

	notifier := &paymentNotifierFake{}
	h := NewOwnerTaxPaymentNoticeHandler(notifier, nil, &memoryInbox{done: map[string]bool{}})
	require.NoError(t, h.Handle(context.Background(), event))

	require.Len(t, notifier.calls, 1)
	assert.Equal(t, tenant, notifier.calls[0].TenantID)
	assert.Equal(t, owner, notifier.calls[0].OwnerID)
	assert.Equal(t, disbursement, notifier.calls[0].DisbursementID)
	assert.Equal(t, "payment_center", notifier.calls[0].Source)
	assert.Equal(t, "tax.payment.recorded", h.GetEventType())
}

// A redelivered event is processed once.
func TestOwnerTaxPaymentNoticeHandler_RedeliveryIsIdempotent(t *testing.T) {
	owner := sharedDomain.NewID()
	alloc := &taxDomain.TaxPaymentAllocation{ID: sharedDomain.NewID(), OwnerID: owner, Amount: 1, Currency: "XOF"}
	event := taxDomain.NewTaxPaymentRecordedEvent(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), []*taxDomain.TaxPaymentAllocation{alloc}, sharedDomain.NewID(), time.Now())

	notifier := &paymentNotifierFake{}
	h := NewOwnerTaxPaymentNoticeHandler(notifier, nil, &memoryInbox{done: map[string]bool{}})
	require.NoError(t, h.Handle(context.Background(), event))
	require.NoError(t, h.Handle(context.Background(), event))

	assert.Len(t, notifier.calls, 1)
}

// A payment by the owner raises the same event with source owner_direct: nothing is sent.
func TestOwnerTaxPaymentNoticeHandler_OwnerDirectPaymentSendsNothing(t *testing.T) {
	event := taxDomain.NewTaxPaymentRecordedEventFor(taxDomain.PaymentSourceOwnerDirect, sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		sharedDomain.NewID(), []sharedDomain.ID{sharedDomain.NewID()}, 75_000, "XOF", sharedDomain.NewID(), time.Now())

	notifier := &paymentNotifierFake{}
	h := NewOwnerTaxPaymentNoticeHandler(notifier, nil, &memoryInbox{done: map[string]bool{}})
	require.NoError(t, h.Handle(context.Background(), event))

	assert.Empty(t, notifier.calls)
}

func TestOwnerTaxReceiptNoticeHandler_NotifiesEveryOwnerTheReceiptCovers(t *testing.T) {
	tenant, first, second := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	receipt := &taxDomain.Receipt{ID: sharedDomain.NewID(), TenantID: tenant, Number: "Q-778", Currency: "XOF", Status: taxDomain.ReceiptStatusVerified}
	event := taxDomain.NewReceiptVerifiedEvent(receipt, []taxDomain.ReceiptLineScope{
		{DossierID: sharedDomain.NewID(), OwnerID: first, Amount: 100_000},
		{DossierID: sharedDomain.NewID(), OwnerID: second, Amount: 50_000},
		{DossierID: sharedDomain.NewID(), OwnerID: first, Amount: 20_000},
	}, sharedDomain.NewID())

	notifier := &receiptNotifierFake{}
	h := NewOwnerTaxReceiptNoticeHandler(notifier, nil, &memoryInbox{done: map[string]bool{}})
	require.NoError(t, h.Handle(context.Background(), event))
	require.NoError(t, h.Handle(context.Background(), event))

	require.Len(t, notifier.calls, 1, "idempotent on redelivery")
	assert.Equal(t, tenant, notifier.calls[0].TenantID)
	assert.Equal(t, receipt.ID, notifier.calls[0].ReceiptID)
	assert.Equal(t, []sharedDomain.ID{first, second}, notifier.calls[0].OwnerIDs)
	assert.Equal(t, "tax.receipt.verified", h.GetEventType())
}
