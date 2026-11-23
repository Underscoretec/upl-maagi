package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"


	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── helpers ──────────────────────────────────────────────────────────────────

func newDisbursementFixture(t *testing.T) *domain.Disbursement {
	t.Helper()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	payeeID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 50000, Currency: "XOF"}

	d, err := domain.NewDisbursement(
		tenantID, createdBy,
		domain.PayeeTypeOwner, payeeID,
		sharedDomain.JSONRaw(`{"name":"Amadou Diallo"}`),
		amount,
		domain.DisbursementMethodBankTransfer,
		nil, nil,
	)
	require.NoError(t, err)
	return d
}

func someID() sharedDomain.ID { return sharedDomain.NewID() }

// ─── Constructor validation ────────────────────────────────────────────────────

func TestNewDisbursement_Valid(t *testing.T) {
	d := newDisbursementFixture(t)
	assert.Equal(t, domain.DisbursementStatusDraft, d.Status)
	assert.Equal(t, domain.PayeeTypeOwner, d.PayeeType)
	assert.Equal(t, domain.DisbursementMethodBankTransfer, d.Method)
	assert.True(t, d.CanEditFields())
}

func TestNewDisbursement_InvalidPayeeType(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		"unknown_payee", sharedDomain.NewID(),
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: 100, Currency: "XOF"},
		domain.DisbursementMethodCash,
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_payee_type")
}

func TestNewDisbursement_InvalidMethod(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		domain.PayeeTypeOwner, sharedDomain.NewID(),
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: 100, Currency: "XOF"},
		"carrier_pigeon",
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_disbursement_method")
}

func TestNewDisbursement_ZeroAmount(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		domain.PayeeTypeOwner, sharedDomain.NewID(),
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: 0, Currency: "XOF"},
		domain.DisbursementMethodCash,
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_amount")
}

func TestNewDisbursement_NegativeAmount(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		domain.PayeeTypeOwner, sharedDomain.NewID(),
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: -1, Currency: "XOF"},
		domain.DisbursementMethodCash,
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_amount")
}

func TestNewDisbursement_EmptyCurrency(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		domain.PayeeTypeOwner, sharedDomain.NewID(),
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: 100, Currency: ""},
		domain.DisbursementMethodCash,
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_currency")
}

func TestNewDisbursement_EmptyPayeeID(t *testing.T) {
	_, err := domain.NewDisbursement(
		sharedDomain.NewID(), sharedDomain.NewID(),
		domain.PayeeTypeOwner, sharedDomain.ID{}, // empty
		sharedDomain.JSONRaw("{}"),
		sharedDomain.Money{Amount: 100, Currency: "XOF"},
		domain.DisbursementMethodCash,
		nil, nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_payee_id")
}

// ─── CanEditFields ────────────────────────────────────────────────────────────

func TestCanEditFields(t *testing.T) {
	tests := []struct {
		status domain.DisbursementStatus
		want   bool
	}{
		{domain.DisbursementStatusDraft, true},
		{domain.DisbursementStatusPendingSignature, false},
		{domain.DisbursementStatusDeposited, false},
		{domain.DisbursementStatusConfirmed, false},
		{domain.DisbursementStatusValidated, false},
		{domain.DisbursementStatusCancelled, false},
		{domain.DisbursementStatusFailed, false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			d := newDisbursementFixture(t)
			d.Status = tc.status
			assert.Equal(t, tc.want, d.CanEditFields())
		})
	}
}

// ─── State-machine table-driven test ─────────────────────────────────────────

// disbursementTransitionTest defines one entry in the state-machine table test.
type disbursementTransitionTest struct {
	name        string
	fromStatus  domain.DisbursementStatus
	// setupFn advances the disbursement to fromStatus using valid transitions
	setupFn     func(d *domain.Disbursement) error
	// triggerFn applies the transition under test
	triggerFn   func(d *domain.Disbursement) error
	wantStatus  domain.DisbursementStatus
	wantErrCode string // non-empty means an error is expected
}

var (
	someDocID = sharedDomain.NewID
	someTime  = func() time.Time { return time.Now().UTC() }
)

// someDocIDPtr produces a pointer to a fresh ID for the transition call
// sites that now accept *sharedDomain.ID instead of a bare ID.
func someDocIDPtr() *sharedDomain.ID {
	id := sharedDomain.NewID()
	return &id
}

func buildTransitionTests() []disbursementTransitionTest {
	return []disbursementTransitionTest{
		// ── Legal transitions ────────────────────────────────────────────

		{
			name:       "draft → pending_signature",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			wantStatus: domain.DisbursementStatusPendingSignature,
		},
		{
			name:       "pending_signature → deposited",
			fromStatus: domain.DisbursementStatusPendingSignature,
			setupFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.MarkDeposited(someTime(), someDocIDPtr(), "", someID())
			},
			wantStatus: domain.DisbursementStatusDeposited,
		},
		{
			name:       "deposited → confirmed",
			fromStatus: domain.DisbursementStatusDeposited,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				return d.MarkDeposited(someTime(), someDocIDPtr(), "", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Confirm(someTime(), someDocIDPtr(), "", someID())
			},
			wantStatus: domain.DisbursementStatusConfirmed,
		},
		{
			name:       "confirmed → validated",
			fromStatus: domain.DisbursementStatusConfirmed,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				if err := d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				return d.Confirm(someTime(), someDocIDPtr(), "", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Validate(someID())
			},
			wantStatus: domain.DisbursementStatusValidated,
		},
		{
			name:       "draft → cancelled",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("operator cancelled", someID())
			},
			wantStatus: domain.DisbursementStatusCancelled,
		},
		{
			name:       "pending_signature → cancelled",
			fromStatus: domain.DisbursementStatusPendingSignature,
			setupFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("revoked", someID())
			},
			wantStatus: domain.DisbursementStatusCancelled,
		},
		{
			name:       "deposited → cancelled",
			fromStatus: domain.DisbursementStatusDeposited,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				return d.MarkDeposited(someTime(), someDocIDPtr(), "", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("deposit rejected", someID())
			},
			wantStatus: domain.DisbursementStatusCancelled,
		},
		{
			name:       "confirmed → cancelled",
			fromStatus: domain.DisbursementStatusConfirmed,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				if err := d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				return d.Confirm(someTime(), someDocIDPtr(), "", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("confirmation failed", someID())
			},
			wantStatus: domain.DisbursementStatusCancelled,
		},
		{
			name:       "draft → failed",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.Fail("provider error", someID())
			},
			wantStatus: domain.DisbursementStatusFailed,
		},
		{
			name:       "pending_signature → failed",
			fromStatus: domain.DisbursementStatusPendingSignature,
			setupFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Fail("bank rejected", someID())
			},
			wantStatus: domain.DisbursementStatusFailed,
		},

		// ── Illegal transitions (must return typed error) ─────────────────

		{
			name:       "pending_signature → RequestSignature (already pending)",
			fromStatus: domain.DisbursementStatusPendingSignature,
			setupFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			wantStatus:  domain.DisbursementStatusPendingSignature,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "draft → MarkDeposited (skips pending_signature)",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.MarkDeposited(someTime(), someDocIDPtr(), "", someID())
			},
			wantStatus:  domain.DisbursementStatusDraft,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "draft → Confirm (skips intermediate steps)",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.Confirm(someTime(), someDocIDPtr(), "", someID())
			},
			wantStatus:  domain.DisbursementStatusDraft,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "draft → Validate (skips all steps)",
			fromStatus: domain.DisbursementStatusDraft,
			setupFn:    func(d *domain.Disbursement) error { return nil },
			triggerFn: func(d *domain.Disbursement) error {
				return d.Validate(someID())
			},
			wantStatus:  domain.DisbursementStatusDraft,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "validated → Cancel (terminal — cannot cancel)",
			fromStatus: domain.DisbursementStatusValidated,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				if err := d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				if err := d.Confirm(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				return d.Validate(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("too late", someID())
			},
			wantStatus:  domain.DisbursementStatusValidated,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "validated → Fail (terminal — cannot fail)",
			fromStatus: domain.DisbursementStatusValidated,
			setupFn: func(d *domain.Disbursement) error {
				if err := d.RequestSignature(someID()); err != nil {
					return err
				}
				if err := d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				if err := d.Confirm(someTime(), someDocIDPtr(), "", someID()); err != nil {
					return err
				}
				return d.Validate(someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Fail("too late", someID())
			},
			wantStatus:  domain.DisbursementStatusValidated,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "cancelled → Cancel (already terminal)",
			fromStatus: domain.DisbursementStatusCancelled,
			setupFn: func(d *domain.Disbursement) error {
				return d.Cancel("first cancel", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Cancel("second cancel", someID())
			},
			wantStatus:  domain.DisbursementStatusCancelled,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "failed → Fail (already terminal)",
			fromStatus: domain.DisbursementStatusFailed,
			setupFn: func(d *domain.Disbursement) error {
				return d.Fail("first fail", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.Fail("second fail", someID())
			},
			wantStatus:  domain.DisbursementStatusFailed,
			wantErrCode: "invalid_disbursement_transition",
		},
		{
			name:       "cancelled → RequestSignature (terminal cannot go forward)",
			fromStatus: domain.DisbursementStatusCancelled,
			setupFn: func(d *domain.Disbursement) error {
				return d.Cancel("revoked", someID())
			},
			triggerFn: func(d *domain.Disbursement) error {
				return d.RequestSignature(someID())
			},
			wantStatus:  domain.DisbursementStatusCancelled,
			wantErrCode: "invalid_disbursement_transition",
		},
	}
}

func TestDisbursementStateMachine(t *testing.T) {
	for _, tc := range buildTransitionTests() {
		t.Run(tc.name, func(t *testing.T) {
			d := newDisbursementFixture(t)

			// Apply setup transitions
			err := tc.setupFn(d)
			require.NoError(t, err, "setup should not fail")

			// Apply transition under test
			err = tc.triggerFn(d)

			if tc.wantErrCode != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErrCode)
				// Status must not have changed
				assert.Equal(t, tc.wantStatus, d.Status)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.wantStatus, d.Status)
			}
		})
	}
}

// ─── Audit-field population ───────────────────────────────────────────────────

func TestRequestSignature_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	by := someID()
	before := time.Now().UTC()
	err := d.RequestSignature(by)
	require.NoError(t, err)
	require.NotNil(t, d.SignatureRequestedAt)
	require.NotNil(t, d.SignatureRequestedBy)
	assert.Equal(t, by, *d.SignatureRequestedBy)
	assert.False(t, d.SignatureRequestedAt.Before(before))
}

func TestMarkDeposited_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	require.NoError(t, d.RequestSignature(someID()))

	by := someID()
	docID := someDocID()
	at := time.Now().UTC().Add(-1 * time.Hour)

	err := d.MarkDeposited(at, &docID, "", by)
	require.NoError(t, err)
	require.NotNil(t, d.DepositedAt)
	require.NotNil(t, d.DepositedBy)
	require.NotNil(t, d.DepositDocumentID)
	assert.Equal(t, at.UTC(), d.DepositedAt.UTC())
	assert.Equal(t, by, *d.DepositedBy)
	assert.Equal(t, docID, *d.DepositDocumentID)
}

func TestConfirm_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	require.NoError(t, d.RequestSignature(someID()))
	require.NoError(t, d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()))

	by := someID()
	docID := someDocID()
	at := time.Now().UTC().Add(-30 * time.Minute)

	err := d.Confirm(at, &docID, "", by)
	require.NoError(t, err)
	require.NotNil(t, d.ConfirmedAt)
	assert.Equal(t, at.UTC(), d.ConfirmedAt.UTC())
	assert.Equal(t, by, *d.ConfirmedBy)
	assert.Equal(t, docID, *d.ConfirmationDocumentID)
}

func TestValidate_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	require.NoError(t, d.RequestSignature(someID()))
	require.NoError(t, d.MarkDeposited(someTime(), someDocIDPtr(), "", someID()))
	require.NoError(t, d.Confirm(someTime(), someDocIDPtr(), "", someID()))

	by := someID()
	before := time.Now().UTC()
	err := d.Validate(by)
	require.NoError(t, err)
	require.NotNil(t, d.ValidatedAt)
	assert.Equal(t, by, *d.ValidatedBy)
	assert.False(t, d.ValidatedAt.Before(before))
}

func TestCancel_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	by := someID()
	before := time.Now().UTC()
	err := d.Cancel("wrong payee", by)
	require.NoError(t, err)
	require.NotNil(t, d.CancelledAt)
	assert.Equal(t, by, *d.CancelledBy)
	assert.Equal(t, "wrong payee", d.CancellationReason)
	assert.False(t, d.CancelledAt.Before(before))
}

func TestFail_SetsAuditFields(t *testing.T) {
	d := newDisbursementFixture(t)
	by := someID()
	before := time.Now().UTC()
	err := d.Fail("bank error", by)
	require.NoError(t, err)
	require.NotNil(t, d.FailedAt)
	assert.Equal(t, by, *d.FailedBy)
	assert.Equal(t, "bank error", d.FailureReason)
	assert.False(t, d.FailedAt.Before(before))
}

// ─── LedgerCategoryForPayee ───────────────────────────────────────────────────

func TestLedgerCategoryForPayee(t *testing.T) {
	tests := []struct {
		payeeType    domain.PayeeType
		wantCategory domain.FinancialMovementCategory
	}{
		{domain.PayeeTypeOwner, domain.CategoryOwnerPeriodPayout},
		{domain.PayeeTypeVendor, domain.CategoryVendorPayment},
		{domain.PayeeTypeRenter, domain.CategoryRenterRefund},
		{domain.PayeeTypeTaxAuthority, domain.CategoryTaxPayment},
		{domain.PayeeTypeOther, domain.CategoryManualAdjustment},
	}

	for _, tc := range tests {
		t.Run(string(tc.payeeType), func(t *testing.T) {
			tenantID := sharedDomain.NewID()
			createdBy := sharedDomain.NewID()
			d, err := domain.NewDisbursement(
				tenantID, createdBy,
				tc.payeeType, sharedDomain.NewID(),
				sharedDomain.JSONRaw(`{}`),
				sharedDomain.Money{Amount: 1000, Currency: "XOF"},
				domain.DisbursementMethodCash,
				nil, nil,
			)
			require.NoError(t, err)
			assert.Equal(t, tc.wantCategory, d.LedgerCategoryForPayee())
		})
	}
}
