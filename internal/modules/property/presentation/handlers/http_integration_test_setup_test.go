//go:build integration

// Property HTTP integration harness, rebuilt on pgx after the property module's
// GORM→pgx migration. The former GORM TestDBContainer helpers
// (propertyRepositories.SetupTestDatabase / .DB) no longer exist; this wires the
// real pgx PropertyRepository over a fresh, fully-migrated Postgres clone from the
// shared testbed (CloneMigrated → NewPilotPgxPool) and drives the handlers through
// a minimal Gin router.
//
// It is a _test.go file (test-only infra), so it is excluded from the GORM
// ratchet and is not compiled into packages that import the handlers for routing.
//
// Scope note: the suite exercises the owner-independent property lifecycle
// (create/get/list/update/change-status/delete) end-to-end over HTTP + service +
// pgx repo. Owner-scoped and media endpoints, which need seeded owner/FK rows and
// were drifted against long-removed request/response shapes, are intentionally not
// reconstructed here.

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	propertyRepositories "maagi/internal/modules/property/infrastructure/repositories"
	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// stubCurrencyResolver returns a fixed currency without touching config packs
// (NewPropertyService requires a non-nil resolver).
type stubCurrencyResolver struct{ currency string }

func (s stubCurrencyResolver) Resolve(context.Context, domain.ID) (string, error) {
	return s.currency, nil
}

// HTTPIntegrationTestSuite wires the property HTTP handlers over the real pgx
// PropertyRepository against a fresh, migrated Postgres clone.
type HTTPIntegrationTestSuite struct {
	testbed         *sit.Testbed
	pool            *pgxpool.Pool
	Router          *gin.Engine
	PropertyService *propertyServices.PropertyService
	TenantID        domain.ID
	UserID          domain.ID
	OwnerID         domain.ID
	JWTSecret       string
	Ctx             context.Context
}

// SetupHTTPSuite provisions the testbed, a migrated clone, a pgx pool and the
// property service + router.
func (suite *HTTPIntegrationTestSuite) SetupHTTPSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	suite.Ctx = context.Background()

	tb, err := sit.NewTestbed(suite.Ctx)
	require.NoError(t, err, "start testbed")
	suite.testbed = tb

	clone := tb.CloneMigrated(t)
	pool, err := sharedb.NewPilotPgxPool(suite.Ctx, clone.DSN)
	require.NoError(t, err, "open pgx pool over clone")
	suite.pool = pool

	suite.TenantID = domain.NewID()
	suite.UserID = domain.NewID()
	suite.OwnerID = domain.NewID()
	suite.JWTSecret = "test-jwt-secret-key-for-integration-tests-only"

	// Wire the service the way the production module does
	// (cmd/api/bootstrap/modules/property.go): a full service with the property
	// code service + unit repo, so create/update populate property_code_version
	// and status exactly as in production.
	propertyRepo := propertyRepositories.NewPropertyRepository(pool)
	unitRepo := propertyRepositories.NewUnitRepository(pool)
	codeService := propertyServices.NewPropertyCodeService(propertyRepo, &mockLogger{})
	suite.PropertyService = propertyServices.NewPropertyServiceFull(
		propertyRepo,
		unitRepo,
		codeService,
		nil, // kpiTracker not needed for these tests
		stubCurrencyResolver{currency: "XOF"},
	)

	suite.setupRouter()
}

// TearDownHTTPSuite closes the pool and tears down the testbed container.
func (suite *HTTPIntegrationTestSuite) TearDownHTTPSuite(_ *testing.T) {
	if suite.pool != nil {
		suite.pool.Close()
	}
	if suite.testbed != nil {
		suite.testbed.Close()
	}
}

// setupRouter builds a Gin router with a JWT auth middleware and the property
// CRUD routes exercised by the suite.
func (suite *HTTPIntegrationTestSuite) setupRouter() {
	gin.SetMode(gin.TestMode)
	suite.Router = gin.New()
	suite.Router.Use(suite.authMiddleware())

	h := NewPropertyHandler(suite.PropertyService)

	properties := suite.Router.Group("/api/v1/properties")
	{
		properties.POST("", h.CreateProperty)
		properties.GET("", h.ListProperties)
		properties.GET("/:id", h.GetProperty)
		properties.PUT("/:id", h.UpdateProperty)
		properties.DELETE("/:id", h.DeleteProperty)
		properties.PATCH("/:id/status", h.ChangePropertyStatus)
	}
}

// authMiddleware parses the test JWT, sets the gin user/tenant keys the handlers
// read, and injects the DB execution role into the request context so the repo's
// InTenantTx establishes a valid tenant transaction.
func (suite *HTTPIntegrationTestSuite) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) <= 7 || authHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(authHeader[7:], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(suite.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		c.Set("user_id", claims["user_id"])
		c.Set("tenant_id", claims["tenant_id"])

		// The pgx repositories derive their tenant transaction from the DB
		// context (database.TenantFromContext) and the execution role from
		// database.UserRoleFromContext, so both must be injected here — gin's
		// c.Set keys alone are not visible to the repository layer.
		ctx := c.Request.Context()
		if tenantID, ok := claims["tenant_id"].(string); ok {
			ctx = sharedb.ContextWithTenant(ctx, tenantID)
		}
		ctx = sharedb.ContextWithUserRole(ctx, sharedb.RoleAppUser)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// generateJWTToken signs a test token for the given user/tenant.
func (suite *HTTPIntegrationTestSuite) generateJWTToken(userID, tenantID domain.ID) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   userID.String(),
		"tenant_id": tenantID.String(),
		"exp":       time.Now().Add(time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	})
	signed, _ := token.SignedString([]byte(suite.JWTSecret))
	return signed
}

// doAuthenticated issues an authenticated HTTP request against the suite router.
func (suite *HTTPIntegrationTestSuite) doAuthenticated(method, url string, body interface{}) *httptest.ResponseRecorder {
	return suite.do(method, url, body, suite.generateJWTToken(suite.UserID, suite.TenantID))
}

// doUnauthenticated issues an HTTP request with no Authorization header.
func (suite *HTTPIntegrationTestSuite) doUnauthenticated(method, url string, body interface{}) *httptest.ResponseRecorder {
	return suite.do(method, url, body, "")
}

func (suite *HTTPIntegrationTestSuite) do(method, url string, body interface{}, bearer string) *httptest.ResponseRecorder {
	var buf []byte
	if body != nil {
		buf, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, url, bytes.NewBuffer(buf))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)
	return w
}

// decodeProperty asserts the status and unwraps the standard success envelope
// ({success, message, data: {property}}) into the property.
func (suite *HTTPIntegrationTestSuite) decodeProperty(t *testing.T, w *httptest.ResponseRecorder, wantStatus int) *propertyDomain.Property {
	require.Equal(t, wantStatus, w.Code, "body: %s", w.Body.String())
	var env struct {
		Data propertyServices.PropertyResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env), "body: %s", w.Body.String())
	require.NotNil(t, env.Data.Property, "envelope data.property was nil; body: %s", w.Body.String())
	return env.Data.Property
}

// decodeProperties unwraps the paginated envelope ({data: {items: [...]}}, as
// produced by presentation.SendPaginatedResponse) into the property slice.
func (suite *HTTPIntegrationTestSuite) decodeProperties(t *testing.T, w *httptest.ResponseRecorder, wantStatus int) []*propertyDomain.Property {
	require.Equal(t, wantStatus, w.Code, "body: %s", w.Body.String())
	var env struct {
		Data struct {
			Items []*propertyDomain.Property `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env), "body: %s", w.Body.String())
	return env.Data.Items
}

// assertErrorStatus asserts an error response with the given status and the
// standard APIErrorResponse "error" field.
func (suite *HTTPIntegrationTestSuite) assertErrorStatus(t *testing.T, w *httptest.ResponseRecorder, wantStatus int) {
	require.Equal(t, wantStatus, w.Code, "body: %s", w.Body.String())
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), "body: %s", w.Body.String())
	require.Contains(t, body, "error", "error response must carry an 'error' field")
}

// newCreateRequest builds a valid CreatePropertyRequest for the suite's tenant/owner.
func (suite *HTTPIntegrationTestSuite) newCreateRequest(title string) propertyServices.CreatePropertyRequest {
	return propertyServices.CreatePropertyRequest{
		Title:        title,
		Description:  "A property created by the HTTP integration suite",
		PropertyType: propertyDomain.PropertyTypeHouse,
		Address: domain.Address{
			Street:     "123 Test Street",
			City:       "Test City",
			District:   "Test District",
			PostalCode: "12345",
			Country:    "USA",
		},
		City:    "Test City",
		Country: "USA",
		OwnerID: suite.OwnerID,
		Characteristics: propertyDomain.PropertyCharacteristics{
			TotalArea:     150.0,
			Bedrooms:      3,
			Bathrooms:     2,
			Floors:        2,
			ParkingSpaces: 2,
			Condition:     "good",
			Furnishing:    "unfurnished",
		},
	}
}

// createPropertyViaService creates a property through the full HTTP create path
// (used to set up fixtures for read/update/delete tests), so fixtures and
// assertions exercise identical tenant/role plumbing.
func (suite *HTTPIntegrationTestSuite) createPropertyViaService(t *testing.T, title string) *propertyDomain.Property {
	w := suite.doAuthenticated("POST", "/api/v1/properties", suite.newCreateRequest(title))
	return suite.decodeProperty(t, w, http.StatusCreated)
}
