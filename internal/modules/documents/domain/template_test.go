package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	docDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/shared/domain"
)

// helpers for building a minimal valid Template without going through the database.
func newTestTemplate(t *testing.T) *docDomain.Template {
	t.Helper()
	tenantID, err := domain.ParseID(domain.SystemTenantID)
	require.NoError(t, err)
	userID := domain.NewID()

	tmpl, err := docDomain.NewTemplate(
		tenantID,
		docDomain.TypeInvoice,
		"Test Template",
		"A test template",
		false,
		userID,
	)
	require.NoError(t, err)
	return tmpl
}

// --- SetActiveVersion tests ---

func TestSetActiveVersion_SetsCurrentVersionID(t *testing.T) {
	tmpl := newTestTemplate(t)
	versionID := domain.NewID()
	userID := domain.NewID()

	err := tmpl.SetActiveVersion(versionID, 3, userID)

	require.NoError(t, err)
	require.NotNil(t, tmpl.CurrentVersionID)
	assert.Equal(t, versionID.String(), tmpl.CurrentVersionID.String())
}

func TestSetActiveVersion_SetsVersionNumberToProvidedValue(t *testing.T) {
	tmpl := newTestTemplate(t)
	versionID := domain.NewID()
	userID := domain.NewID()

	err := tmpl.SetActiveVersion(versionID, 7, userID)

	require.NoError(t, err)
	// Must be the exact value passed in, NOT an auto-increment.
	assert.Equal(t, 7, tmpl.VersionNumber)
}

func TestSetActiveVersion_ReturnsErrorForEmptyVersionID(t *testing.T) {
	tmpl := newTestTemplate(t)
	var emptyID domain.ID
	userID := domain.NewID()

	err := tmpl.SetActiveVersion(emptyID, 1, userID)

	require.Error(t, err)
	var valErr *domain.ValidationError
	require.ErrorAs(t, err, &valErr)
	assert.Equal(t, "version_id", valErr.Field)
}

func TestSetActiveVersion_ReturnsErrorForVersionNumberLessThanOne(t *testing.T) {
	tmpl := newTestTemplate(t)
	versionID := domain.NewID()
	userID := domain.NewID()

	for _, bad := range []int{0, -1, -100} {
		err := tmpl.SetActiveVersion(versionID, bad, userID)
		require.Errorf(t, err, "expected error for version_number=%d", bad)
		var valErr *domain.ValidationError
		require.ErrorAs(t, err, &valErr)
		assert.Equal(t, "version_number", valErr.Field)
	}
}

func TestSetActiveVersion_AddsDomainEvent(t *testing.T) {
	tmpl := newTestTemplate(t)
	tmpl.ClearEvents() // discard the creation event

	versionID := domain.NewID()
	userID := domain.NewID()

	err := tmpl.SetActiveVersion(versionID, 2, userID)

	require.NoError(t, err)
	events := tmpl.Events()
	require.Len(t, events, 1)
	assert.Equal(t, docDomain.EventTypeTemplatePublished, events[0].GetEventType())
}

// --- NewTemplate tenant validation tests ---

func TestNewTemplate_ReturnsErrorWhenTenantIDIsEmpty(t *testing.T) {
	var emptyTenantID domain.ID
	userID := domain.NewID()

	// For a non-system template
	_, err := docDomain.NewTemplate(
		emptyTenantID,
		docDomain.TypeInvoice,
		"Template",
		"",
		false,
		userID,
	)
	require.Error(t, err)
	var valErr *domain.ValidationError
	require.ErrorAs(t, err, &valErr)
	assert.Equal(t, "tenant_id", valErr.Field)
}

func TestNewTemplate_ReturnsErrorWhenTenantIDIsEmptyForSystemTemplate(t *testing.T) {
	var emptyTenantID domain.ID
	userID := domain.NewID()

	// System templates also require a tenant ID now (they use SystemTenantID).
	_, err := docDomain.NewTemplate(
		emptyTenantID,
		docDomain.TypeInvoice,
		"System Template",
		"",
		true,
		userID,
	)
	require.Error(t, err)
	var valErr *domain.ValidationError
	require.ErrorAs(t, err, &valErr)
	assert.Equal(t, "tenant_id", valErr.Field)
}

func TestNewTemplate_SucceedsWithNonEmptyTenantIDForSystemTemplate(t *testing.T) {
	systemTenantID, err := domain.ParseID(domain.SystemTenantID)
	require.NoError(t, err)
	userID := domain.NewID()

	tmpl, err := docDomain.NewTemplate(
		systemTenantID,
		docDomain.TypeInvoice,
		"System Template",
		"A system-level template",
		true,
		userID,
	)

	require.NoError(t, err)
	require.NotNil(t, tmpl)
	assert.True(t, tmpl.IsSystemTemplate)
	assert.Equal(t, systemTenantID.String(), tmpl.TenantID.String())
}

func TestNewTemplate_SucceedsWithNonEmptyTenantIDForNonSystemTemplate(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	tmpl, err := docDomain.NewTemplate(
		tenantID,
		docDomain.TypeLease,
		"Tenant Template",
		"A regular tenant template",
		false,
		userID,
	)

	require.NoError(t, err)
	require.NotNil(t, tmpl)
	assert.False(t, tmpl.IsSystemTemplate)
	assert.Equal(t, tenantID.String(), tmpl.TenantID.String())
}
