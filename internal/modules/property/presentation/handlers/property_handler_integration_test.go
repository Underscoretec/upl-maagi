//go:build integration

// Property handler HTTP integration tests, rebuilt on the pgx harness
// (http_integration_test_setup_test.go) after the property module's GORM→pgx
// migration. Covers the owner-independent property lifecycle end-to-end over
// HTTP → service → pgx repository → migrated Postgres.

package handlers

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

type PropertyHandlerIntegrationTestSuite struct {
	suite.Suite
	HTTPIntegrationTestSuite
}

func (suite *PropertyHandlerIntegrationTestSuite) SetupSuite() {
	suite.SetupHTTPSuite(suite.T())
}

func (suite *PropertyHandlerIntegrationTestSuite) TearDownSuite() {
	suite.TearDownHTTPSuite(suite.T())
}

func TestPropertyHandlerIntegration(t *testing.T) {
	suite.Run(t, new(PropertyHandlerIntegrationTestSuite))
}

// --- CreateProperty ---

func (suite *PropertyHandlerIntegrationTestSuite) TestCreateProperty_Success() {
	t := suite.T()

	req := suite.newCreateRequest("Beautiful Family Home")
	w := suite.doAuthenticated("POST", "/api/v1/properties", req)

	property := suite.decodeProperty(t, w, http.StatusCreated)
	assert.Equal(t, req.Title, property.Title)
	assert.Equal(t, req.Description, property.Description)
	assert.Equal(t, req.PropertyType, property.PropertyType)
	assert.NotEmpty(t, property.ID)
	assert.Equal(t, propertyDomain.PropertyStatusAvailable, property.PropertyStatus)
	assert.NotZero(t, property.CreatedAt)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestCreateProperty_InvalidRequest() {
	t := suite.T()

	// Missing required fields (title/property_type/address/city/country).
	req := services.CreatePropertyRequest{OwnerID: suite.OwnerID}
	w := suite.doAuthenticated("POST", "/api/v1/properties", req)

	suite.assertErrorStatus(t, w, http.StatusBadRequest)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestCreateProperty_Unauthenticated() {
	t := suite.T()

	req := suite.newCreateRequest("Unauthorized Property")
	w := suite.doUnauthenticated("POST", "/api/v1/properties", req)

	suite.assertErrorStatus(t, w, http.StatusUnauthorized)
}

// --- GetProperty ---

func (suite *PropertyHandlerIntegrationTestSuite) TestGetProperty_Success() {
	t := suite.T()

	created := suite.createPropertyViaService(t, "Gettable Property")
	w := suite.doAuthenticated("GET", "/api/v1/properties/"+created.ID.String(), nil)

	property := suite.decodeProperty(t, w, http.StatusOK)
	assert.Equal(t, created.ID, property.ID)
	assert.Equal(t, created.Title, property.Title)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestGetProperty_NotFound() {
	t := suite.T()

	w := suite.doAuthenticated("GET", "/api/v1/properties/"+domain.NewID().String(), nil)
	suite.assertErrorStatus(t, w, http.StatusNotFound)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestGetProperty_InvalidID() {
	t := suite.T()

	w := suite.doAuthenticated("GET", "/api/v1/properties/invalid-id", nil)
	suite.assertErrorStatus(t, w, http.StatusBadRequest)
}

// --- UpdateProperty ---

func (suite *PropertyHandlerIntegrationTestSuite) TestUpdateProperty_Success() {
	t := suite.T()

	created := suite.createPropertyViaService(t, "Updatable Property")

	title := "Updated Property Title"
	description := "Updated description"
	updateReq := services.UpdatePropertyRequest{Title: &title, Description: &description}

	w := suite.doAuthenticated("PUT", "/api/v1/properties/"+created.ID.String(), updateReq)

	property := suite.decodeProperty(t, w, http.StatusOK)
	assert.Equal(t, title, property.Title)
	assert.Equal(t, description, property.Description)
	assert.Equal(t, created.ID, property.ID)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestUpdateProperty_NotFound() {
	t := suite.T()

	title := "Updated Title"
	updateReq := services.UpdatePropertyRequest{Title: &title}

	w := suite.doAuthenticated("PUT", "/api/v1/properties/"+domain.NewID().String(), updateReq)
	suite.assertErrorStatus(t, w, http.StatusNotFound)
}

// --- ListProperties ---

func (suite *PropertyHandlerIntegrationTestSuite) TestListProperties_Success() {
	t := suite.T()

	p1 := suite.createPropertyViaService(t, "Listed Property One")
	p2 := suite.createPropertyViaService(t, "Listed Property Two")

	w := suite.doAuthenticated("GET", "/api/v1/properties", nil)

	properties := suite.decodeProperties(t, w, http.StatusOK)
	ids := propertyIDStrings(properties)
	assert.Contains(t, ids, p1.ID.String())
	assert.Contains(t, ids, p2.ID.String())
}

// --- ChangePropertyStatus ---

func (suite *PropertyHandlerIntegrationTestSuite) TestChangePropertyStatus_Success() {
	t := suite.T()

	created := suite.createPropertyViaService(t, "Status-change Property")

	statusReq := map[string]interface{}{
		"status": string(propertyDomain.PropertyStatusInactive),
		"reason": "Property maintenance required",
	}
	w := suite.doAuthenticated("PATCH", "/api/v1/properties/"+created.ID.String()+"/status", statusReq)

	property := suite.decodeProperty(t, w, http.StatusOK)
	assert.Equal(t, propertyDomain.PropertyStatusInactive, property.PropertyStatus)
}

func (suite *PropertyHandlerIntegrationTestSuite) TestChangePropertyStatus_MissingStatus() {
	t := suite.T()

	created := suite.createPropertyViaService(t, "Status-missing Property")

	statusReq := map[string]interface{}{"reason": "no status provided"}
	w := suite.doAuthenticated("PATCH", "/api/v1/properties/"+created.ID.String()+"/status", statusReq)

	suite.assertErrorStatus(t, w, http.StatusBadRequest)
}

// --- DeleteProperty ---

func (suite *PropertyHandlerIntegrationTestSuite) TestDeleteProperty_Success() {
	t := suite.T()

	created := suite.createPropertyViaService(t, "Deletable Property")

	deleteReq := map[string]interface{}{"reason": "Property sold"}
	w := suite.doAuthenticated("DELETE", "/api/v1/properties/"+created.ID.String(), deleteReq)

	require.Equal(t, http.StatusNoContent, w.Code, "body: %s", w.Body.String())
}

// --- helpers ---

func propertyIDStrings(properties []*propertyDomain.Property) []string {
	ids := make([]string, len(properties))
	for i, p := range properties {
		ids[i] = p.ID.String()
	}
	return ids
}
