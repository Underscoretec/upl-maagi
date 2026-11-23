package documentgen

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// proformaMockProspectRepo implements rentalDomain.ProspectRepository for proforma tests.
// Only the methods actually called by ProformaAssembler have real implementations;
// all others panic to catch accidental usage.
type proformaMockProspectRepo struct {
	prospects map[string]*rentalDomain.Prospect
}

func (m *proformaMockProspectRepo) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Prospect, error) {
	p, ok := m.prospects[id.String()]
	if !ok {
		return nil, fmt.Errorf("prospect not found: %s", id)
	}
	return p, nil
}

func (m *proformaMockProspectRepo) Create(ctx context.Context, prospect *rentalDomain.Prospect) error {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) Update(ctx context.Context, prospect *rentalDomain.Prospect) error {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) Save(ctx context.Context, prospect *rentalDomain.Prospect) error {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) GetByEmail(ctx context.Context, email string, tenantID sharedDomain.ID) (*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) GetByPhone(ctx context.Context, phone string, tenantID sharedDomain.ID) (*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) FindByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) CountByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) FindByInterestedProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) FindByApplicationDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) FindProspectsNeedingFollowUp(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) Search(ctx context.Context, criteria rentalDomain.ProspectSearchCriteria) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Prospect, error) {
	panic("not implemented")
}
func (m *proformaMockProspectRepo) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}

// proformaMockPropertyRepo implements propertyDomain.PropertyRepository for proforma tests.
type proformaMockPropertyRepo struct {
	properties map[string]*propertyDomain.Property
}

func (m *proformaMockPropertyRepo) FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	property, ok := m.properties[id.String()]
	if !ok {
		return nil, fmt.Errorf("property not found: %s", id)
	}
	return property, nil
}

func (m *proformaMockPropertyRepo) Save(ctx context.Context, property *propertyDomain.Property) error {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByIDWithDetails(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByIDWithImages(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByIDWithDocuments(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID sharedDomain.ID) (string, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID sharedDomain.ID) error {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) CountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID) (int64, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) GetPropertyValueStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyValueStats, error) {
	panic("not implemented")
}
func (m *proformaMockPropertyRepo) GetPropertyCodeStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyCodeStats, error) {
	panic("not implemented")
}

// --- Test helpers ---

func createTestProspect(tenantID sharedDomain.ID) *rentalDomain.Prospect {
	createdBy := sharedDomain.NewID()
	prospectID := sharedDomain.NewID()
	maxAmount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}
	moveDate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	return &rentalDomain.Prospect{
		AggregateRoot:        sharedDomain.NewAggregateRoot(prospectID, tenantID, createdBy),
		Email:                "amara.diallo@example.com",
		FirstName:            "Amara",
		LastName:             "Diallo",
		PhoneNumber:          "+221771234567",
		Status:               rentalDomain.ProspectStatusApplicant,
		InterestedProperties: rentalDomain.PropertyIDList{},
		BudgetRange: rentalDomain.MoneyRange{
			Max:      &maxAmount,
			Currency: "XOF",
		},
		DesiredMoveDate: &moveDate,
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
	}
}

func createTestProspectWithProperty(tenantID, propertyID sharedDomain.ID) *rentalDomain.Prospect {
	prospect := createTestProspect(tenantID)
	prospect.InterestedProperties = rentalDomain.PropertyIDList{propertyID}
	return prospect
}

// --- Tests ---

func TestProformaAssembler_SupportedEntityType(t *testing.T) {
	assembler := NewProformaAssembler(nil, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})
	assert.Equal(t, "prospect", assembler.SupportedEntityType())
}

func TestProformaAssembler_SupportedDocumentTypes(t *testing.T) {
	assembler := NewProformaAssembler(nil, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})
	types := assembler.SupportedDocumentTypes()
	// Only the proforma: the first invoice is a lease document issued by the financial module, so the
	// prospect-scoped "invoice" output is retired (create-lease UX consolidation, increment 3).
	assert.Equal(t, []domain.DocumentType{domain.TypeProposalInvoice}, types)
}

func TestProformaAssembler_AssembleData_HappyPath(t *testing.T) {
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	prospect := createTestProspectWithProperty(tenantID, propertyID)

	property := &propertyDomain.Property{
		AggregateRoot: sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:         "Appartement Plateau",
		City:          "Dakar",
		Neighborhood:  "Plateau",
		Address: sharedDomain.Address{
			Street: "Avenue Pompidou",
		},
	}

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}
	propertyRepo := &proformaMockPropertyRepo{
		properties: map[string]*propertyDomain.Property{
			propertyID.String(): property,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, propertyRepo, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, map[string]interface{}{})

	require.NoError(t, err)
	require.NotNil(t, data)

	// Prospect fields
	assert.Equal(t, "Amara Diallo", data["prospectName"])
	assert.Equal(t, "amara.diallo@example.com", data["prospectEmail"])
	assert.Equal(t, "+221771234567", data["prospectPhone"])

	// Property fields
	assert.Equal(t, "Appartement Plateau", data["propertyName"])
	assert.Equal(t, "Dakar", data["propertyCity"])
	assert.NotEmpty(t, data["propertyAddress"])

	// Financial fields
	assert.Equal(t, int64(150000), data["proposedRent"])
	assert.Equal(t, "XOF", data["currency"])

	// Date fields
	assert.Equal(t, "01/06/2026", data["moveInDate"])
	assert.NotEmpty(t, data["proformaDate"])
	assert.NotEmpty(t, data["proformaNumber"])

	// Proforma number format: PROP-{shortID}-{MM}-{YYYY}, matching the "PROP" prefix
	// mandated for TypeProposalInvoice by domain.defaultPrefixForType (document.go)
	// and by the canonical naming convention in
	// docs/proposals/agency/portal/documents/document-naming-and-identification-proposal.md
	// (§3.2: "Proforma Invoice | PROP-{client}-{MM}-{YYYY}-{seq}"). The assembler was
	// switched from the original "PF-" placeholder to "PROP-" in commit c52d6b3e
	// ("fix: correct to get the proforma invoice properly generatedp"), explicitly to
	// follow that naming proposal — this test's "PF-" assertion was never updated.
	proformaNumber, ok := data["proformaNumber"].(string)
	require.True(t, ok)
	assert.True(t, strings.HasPrefix(proformaNumber, "PROP-"), "expected PROP- prefix, got %q", proformaNumber)
	assert.Contains(t, proformaNumber, fmt.Sprintf("-%02d-%d", time.Now().Month(), time.Now().Year()))

	// Entity context
	ctx_data, ok := data["__entity_context"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "prospect", ctx_data["entity_type"])
	assert.Equal(t, prospect.ID.String(), ctx_data["entity_id"])
	assert.Equal(t, "Amara Diallo", ctx_data["person_name"])
	assert.Equal(t, "prospect", ctx_data["person_type"])
	assert.Equal(t, "Appartement Plateau", ctx_data["property_name"])
}

func TestProformaAssembler_AssembleData_ProspectNotFound(t *testing.T) {
	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   sharedDomain.NewID(),
	}

	data, err := assembler.AssembleData(ctx, ref, sharedDomain.NewID(), map[string]interface{}{})

	assert.Error(t, err)
	assert.Nil(t, data)
	assert.Contains(t, err.Error(), "failed to fetch prospect")
}

func TestProformaAssembler_AssembleData_NoInterestedProperties(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID) // no interested properties

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, map[string]interface{}{})

	require.NoError(t, err)
	require.NotNil(t, data)

	// Property fields should be empty strings
	assert.Equal(t, "", data["propertyName"])
	assert.Equal(t, "", data["propertyAddress"])
	assert.Equal(t, "", data["propertyCity"])

	// Other fields should still be populated
	assert.Equal(t, "Amara Diallo", data["prospectName"])
	assert.Equal(t, int64(150000), data["proposedRent"])
}

func TestProformaAssembler_AssembleData_PropertyFetchError_ContinuesGracefully(t *testing.T) {
	tenantID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	prospect := createTestProspectWithProperty(tenantID, propertyID)

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}
	// Empty property repo — FindByID will return an error
	propertyRepo := &proformaMockPropertyRepo{
		properties: map[string]*propertyDomain.Property{},
	}

	assembler := NewProformaAssembler(prospectRepo, propertyRepo, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}

	// Should not return an error even though the property lookup fails
	data, err := assembler.AssembleData(ctx, ref, tenantID, map[string]interface{}{})

	require.NoError(t, err)
	require.NotNil(t, data)

	// Property fields should be empty but prospect fields must be present
	assert.Equal(t, "", data["propertyName"])
	assert.Equal(t, "Amara Diallo", data["prospectName"])
}

func TestProformaAssembler_AssembleData_CurrencyFromOptions(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}
	options := map[string]interface{}{
		"currency": "EUR",
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	require.NoError(t, err)
	assert.Equal(t, "EUR", data["currency"])
}

func TestProformaAssembler_AssembleData_ProposedRentFromOptions(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}
	options := map[string]interface{}{
		"proposedRent": int64(200000),
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, options)

	require.NoError(t, err)
	// options override should take precedence over budget range
	assert.Equal(t, int64(200000), data["proposedRent"])
}

func TestProformaAssembler_AssembleData_NoBudgetRange(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	// Clear budget information
	prospect.BudgetRange = rentalDomain.MoneyRange{}

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, map[string]interface{}{})

	require.NoError(t, err)
	// Should default to zero with the default currency
	assert.Equal(t, int64(0), data["proposedRent"])
	assert.Equal(t, "XOF", data["currency"])
}

func TestProformaAssembler_AssembleData_NoDesiredMoveDate(t *testing.T) {
	tenantID := sharedDomain.NewID()
	prospect := createTestProspect(tenantID)
	prospect.DesiredMoveDate = nil

	prospectRepo := &proformaMockProspectRepo{
		prospects: map[string]*rentalDomain.Prospect{
			prospect.ID.String(): prospect,
		},
	}

	assembler := NewProformaAssembler(prospectRepo, nil, &fakeProformaComposer{}, &leaseReceiptMockLogger{})

	ctx := context.Background()
	ref := services.EntityRef{
		EntityType: "prospect",
		EntityID:   prospect.ID,
	}

	data, err := assembler.AssembleData(ctx, ref, tenantID, map[string]interface{}{})

	require.NoError(t, err)
	assert.Equal(t, "", data["moveInDate"])
}
