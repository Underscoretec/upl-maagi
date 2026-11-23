package domain

import (
	"encoding/json"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestDocument creates a minimal Document for testing purposes.
// It uses NewDocument with test IDs and sets GeneratedAt to a fixed date so
// year-sensitive assertions remain stable.
func createTestDocument(t *testing.T, docType DocumentType) *Document {
	t.Helper()

	tenantID := sharedDomain.NewID()
	templateID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	doc, err := NewDocument(
		tenantID,
		docType,
		templateID,
		1,
		"Test Document",
		"en",
		"",
		userID,
	)
	require.NoError(t, err)

	// Fix GeneratedAt to 2026 so year assertions are predictable.
	doc.GeneratedAt = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	return doc
}

// --- formatNumber tests ---

func TestFormatNumber_YearIs4Digits(t *testing.T) {
	result := formatNumber("INV", 2026, 3)
	assert.Equal(t, "INV-003-2026", result)
	assert.NotContains(t, result, "02026")
}

func TestFormatNumber_SequenceZeroPadded3Digits(t *testing.T) {
	result := formatNumber("REC", 2026, 1)
	assert.Equal(t, "REC-001-2026", result)
}

// --- GenerateDocumentNumberWithContext tests ---

func TestGenerateDocumentNumberWithContext_MonthlyInvoice(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.GenerateDocumentNumberWithContext("INV", "R-JJ99Z", "04-2026", 1)
	assert.Equal(t, "INV-R-JJ99Z-04-2026-001", doc.DocumentNumber)
}

func TestGenerateDocumentNumberWithContext_Receipt(t *testing.T) {
	doc := createTestDocument(t, TypeReceipt)
	doc.GenerateDocumentNumberWithContext("REC", "R-GARXA", "04-2026", 3)
	assert.Equal(t, "REC-R-GARXA-04-2026-003", doc.DocumentNumber)
}

func TestGenerateDocumentNumberWithContext_WorkOrder(t *testing.T) {
	doc := createTestDocument(t, TypeWorkOrder)
	doc.GenerateDocumentNumberWithContext("WO", "S3KS6-APT2B", "", 1)
	assert.Equal(t, "WO-S3KS6-APT2B-001", doc.DocumentNumber)
}

func TestGenerateDocumentNumberWithContext_LeaseContract(t *testing.T) {
	doc := createTestDocument(t, TypeLease)
	doc.GenerateDocumentNumberWithContext("LEASE", "R-JJ99Z", "", 1)
	assert.Equal(t, "LEASE-R-JJ99Z-001", doc.DocumentNumber)
}

func TestGenerateDocumentNumberWithContext_NoEntityCode_FallsBack(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.GenerateDocumentNumberWithContext("INV", "", "", 5)
	assert.Equal(t, "INV-005-2026", doc.DocumentNumber)
}

// --- DocumentEntityContext tests ---

func TestDocumentEntityContext_SerializesCorrectly(t *testing.T) {
	ctx := &DocumentEntityContext{
		EntityType:   "lease",
		EntityID:     "some-uuid",
		EntityCode:   "R-JJ99Z",
		PropertyName: "Appartement 4 pièces",
		PersonName:   "Ndzie Claudia Maria",
		PersonType:   "renter",
		LeaseNumber:  "LSE-20260404-d83468dc",
		BillingMonth: "04-2026",
	}

	b, err := json.Marshal(ctx)
	assert.NoError(t, err)

	var parsed DocumentEntityContext
	err = json.Unmarshal(b, &parsed)
	assert.NoError(t, err)
	assert.Equal(t, "R-JJ99Z", parsed.EntityCode)
	assert.Equal(t, "04-2026", parsed.BillingMonth)
}

func TestDocument_EntityContext_NullWhenNotSet(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	assert.Nil(t, doc.EntityContext)

	b, err := json.Marshal(doc)
	assert.NoError(t, err)
	assert.NotContains(t, string(b), "entity_context")
}

func TestDocument_EntityContext_SetAndRetrieve(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.EntityContext = &DocumentEntityContext{
		EntityType: "lease",
		EntityCode: "R-JJ99Z",
		PersonName: "Test Renter",
	}
	assert.NotNil(t, doc.EntityContext)
	assert.Equal(t, "R-JJ99Z", doc.EntityContext.EntityCode)
}

// --- Void tests ---

func TestDocument_Void_SetsStatus(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.Status = StatusGenerated
	err := doc.Void("Replaced by newer version")
	assert.NoError(t, err)
	assert.Equal(t, StatusVoided, doc.Status)
}

func TestDocument_Void_StoresReasonInDescription(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.Status = StatusGenerated
	reason := "Replaced by INV-R-JJ99Z-04-2026-002"
	err := doc.Void(reason)
	assert.NoError(t, err)
	assert.Equal(t, reason, doc.Description)
}

func TestDocument_Void_AlreadyVoided_ReturnsError(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.Status = StatusVoided
	err := doc.Void("reason")
	assert.Error(t, err)
}

func TestDocument_Void_DraftStatus_ReturnsError(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.Status = StatusDraft
	err := doc.Void("reason")
	assert.Error(t, err)
}

func TestDocument_Void_SentStatus_Succeeds(t *testing.T) {
	doc := createTestDocument(t, TypeInvoice)
	doc.Status = StatusSent
	err := doc.Void("Corrected amount")
	assert.NoError(t, err)
	assert.Equal(t, StatusVoided, doc.Status)
}
