package events

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
)

// The notice reads disbursement.paid both as it is serialized on the bus (the whole
// event, amount as a Money object) and as its in-process payload map.
func TestPaidDisbursementFromEvent_BothShapes(t *testing.T) {
	d, err := financialDomain.NewImportedDisbursement(domain.NewID(), domain.NewID(), financialDomain.PayeeTypeOwner, domain.NewID(),
		[]byte(`{}`), domain.NewMoneyFromMinorUnits(517000, "XOF"), financialDomain.DisbursementMethodMobileMoney, time.Now())
	require.NoError(t, err)
	at := time.Date(2026, 12, 12, 9, 30, 0, 0, time.UTC)
	d.ConfirmedAt, d.ConfirmationReference = &at, "OM-1"
	ev := financialDomain.NewDisbursementPaidEvent(d, domain.NewID())

	wire, err := json.Marshal(ev)
	require.NoError(t, err)
	inProcess, err := json.Marshal(ev.GetPayload())
	require.NoError(t, err)

	for name, raw := range map[string][]byte{"wire": wire, "in-process": inProcess} {
		p, err := paidDisbursementFromEvent(ev, raw)
		require.NoError(t, err, name)
		assert.Equal(t, int64(517000), p.Amount, name)
		assert.Equal(t, "XOF", p.Currency, name)
		assert.Equal(t, "owner", p.PayeeType, name)
		assert.Equal(t, d.PayeeID, p.PayeeID, name)
		assert.Equal(t, "mobile_money", p.Method, name)
		assert.Equal(t, "OM-1", p.Reference, name)
		assert.True(t, at.Equal(p.PaidAt), name)
	}
}
