package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

type portalHandlerRepo struct {
	receipt  *interfaces.OwnerReceiptFile
	gotOwner sharedDomain.ID
	gotYear  *int
}

func (r *portalHandlerRepo) ListOwnerDossierIDs(_ context.Context, _, ownerID sharedDomain.ID, year *int) ([]sharedDomain.ID, error) {
	r.gotOwner, r.gotYear = ownerID, year
	return nil, nil
}

func (r *portalHandlerRepo) VerifiedReceiptFile(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) (*interfaces.OwnerReceiptFile, error) {
	return r.receipt, nil
}

type portalHandlerDossiers struct{}

func (portalHandlerDossiers) GetDossier(context.Context, sharedDomain.ID, sharedDomain.ID) (*services.DossierDetailResponse, error) {
	return nil, errors.New("not used")
}

type portalHandlerLinks struct{}

func (portalHandlerLinks) FileURL(context.Context, sharedDomain.ID, time.Duration) (string, error) {
	return "https://files.example.test/signed", nil
}

func portalRouter(h *OwnerTaxPortalHandler, withUser bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if withUser {
			c.Set("user_id", sharedDomain.NewID().String())
			c.Set("tenant_id", sharedDomain.NewID().String())
		}
		c.Next()
	})
	r.GET("/owners/me/tax/files", h.ListMyFiles)
	r.GET("/owners/me/tax/receipts/:id/file", h.GetMyReceiptFile)
	return r
}

func get(r http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body.Code
}

// The owner is the portal user's own profile: with no profile there is no tax file and no receipt.
func TestOwnerTaxPortalHandler_NoOwnerProfileIs403(t *testing.T) {
	repo := &portalHandlerRepo{}
	svc := services.NewOwnerTaxPortalService(repo, portalHandlerDossiers{}, portalHandlerLinks{})
	for name, resolver := range map[string]OwnerResolver{
		"no resolver": nil,
		"no profile": func(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.ID, error) {
			return sharedDomain.ID{}, errors.New("none")
		},
	} {
		r := portalRouter(NewOwnerTaxPortalHandler(svc, resolver), true)
		for _, path := range []string{"/owners/me/tax/files", "/owners/me/tax/receipts/" + sharedDomain.NewID().String() + "/file"} {
			w := get(r, path)
			assert.Equal(t, http.StatusForbidden, w.Code, name+" "+path)
			assert.Equal(t, "tax.owner_portal.owner_not_resolved", errorCode(t, w))
		}
	}
	assert.True(t, repo.gotOwner.IsEmpty(), "nothing was read")
}

// The owner passed on is the resolved one (never one from the request); the fiscal year filter is checked.
func TestOwnerTaxPortalHandler_ListUsesTheResolvedOwnerAndChecksTheYear(t *testing.T) {
	owner := sharedDomain.NewID()
	repo := &portalHandlerRepo{}
	h := NewOwnerTaxPortalHandler(services.NewOwnerTaxPortalService(repo, portalHandlerDossiers{}, portalHandlerLinks{}),
		func(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.ID, error) { return owner, nil })
	r := portalRouter(h, true)

	w := get(r, "/owners/me/tax/files?fiscal_year=2026&owner_id="+sharedDomain.NewID().String())
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, owner, repo.gotOwner)
	require.NotNil(t, repo.gotYear)
	assert.Equal(t, 2026, *repo.gotYear)
	assert.Contains(t, w.Body.String(), `"data":[]`, "no tax file is an empty list")

	assert.Equal(t, http.StatusBadRequest, get(r, "/owners/me/tax/files?fiscal_year=abc").Code)
	assert.Equal(t, http.StatusUnauthorized, get(portalRouter(h, false), "/owners/me/tax/files").Code)
}

// A receipt that is not the owner's (or not verified) is a 404 with the receipt code; a verified one gives its link.
func TestOwnerTaxPortalHandler_ReceiptFile(t *testing.T) {
	owner, receipt := sharedDomain.NewID(), sharedDomain.NewID()
	repo := &portalHandlerRepo{}
	h := NewOwnerTaxPortalHandler(services.NewOwnerTaxPortalService(repo, portalHandlerDossiers{}, portalHandlerLinks{}),
		func(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.ID, error) { return owner, nil })
	r := portalRouter(h, true)
	path := "/owners/me/tax/receipts/" + receipt.String() + "/file"

	w := get(r, path)
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "tax.receipt.not_found", errorCode(t, w))

	repo.receipt = &interfaces.OwnerReceiptFile{ReceiptID: receipt, FileID: sharedDomain.NewID(), Number: "Q-778"}
	w = get(r, path)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "https://files.example.test/signed")

	assert.Equal(t, http.StatusBadRequest, get(r, "/owners/me/tax/receipts/not-an-id/file").Code)
}
