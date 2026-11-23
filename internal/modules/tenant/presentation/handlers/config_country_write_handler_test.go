package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// config_country_write_handler_test.go — CFG.6-country. Covers the pure-HTTP branches of the L1 country
// write handlers (section validation, nil-writer 501, error→status mapping) that the store integration test
// doesn't exercise. The store itself is integration-tested in sharedcfg/country_config_write_test.go.

type fakeCountryWriter struct {
	updateFn   func(code, section string, value json.RawMessage) (int, error)
	listFn     func(code string) ([]customizations.CountryConfigVersion, error)
	rollbackFn func(code string, toVersion int) (int, error)
	rawFn      func(code string) (customizations.RawCountryProfile, error)
	updates    int
	rollbacks  int
}

func (f *fakeCountryWriter) GetCountryProfileRaw(_ context.Context, code string) (customizations.RawCountryProfile, error) {
	if f.rawFn != nil {
		return f.rawFn(code)
	}
	return customizations.RawCountryProfile{CountryCode: code}, nil
}

func (f *fakeCountryWriter) UpdateCountrySection(_ context.Context, code, section string, value json.RawMessage, _ *domain.ID, _ string) (int, error) {
	f.updates++
	if f.updateFn != nil {
		return f.updateFn(code, section, value)
	}
	return 2, nil
}
func (f *fakeCountryWriter) ListCountryConfigVersions(_ context.Context, code string) ([]customizations.CountryConfigVersion, error) {
	if f.listFn != nil {
		return f.listFn(code)
	}
	return nil, nil
}
func (f *fakeCountryWriter) RollbackCountryConfig(_ context.Context, code string, toVersion int, _ *domain.ID, _ string) (int, error) {
	f.rollbacks++
	if f.rollbackFn != nil {
		return f.rollbackFn(code, toVersion)
	}
	return 4, nil
}

func countryWriteContext(method, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, "/api/v1/admin/config/countries/ZZ", bytes.NewReader([]byte(body)))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "code", Value: "ZZ"}}
	return c, w
}

func TestPatchConfigCountry_NilWriter501(t *testing.T) {
	h := &CustomizationsHandler{}
	c, w := countryWriteContext(http.MethodPatch, `{"section":"tax","value":{"vat":1}}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("status=%d, want 501; body=%s", w.Code, w.Body.String())
	}
}

func TestPatchConfigCountry_RejectsNonEditableSection(t *testing.T) {
	fake := &fakeCountryWriter{}
	h := &CustomizationsHandler{countryWriter: fake}
	c, w := countryWriteContext(http.MethodPatch, `{"section":"bogus","value":{"x":1}}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	if fake.updates != 0 {
		t.Fatalf("writer must not be called for a bad section (updates=%d)", fake.updates)
	}
}

func TestPatchConfigCountry_RejectsNonObjectValue(t *testing.T) {
	fake := &fakeCountryWriter{}
	h := &CustomizationsHandler{countryWriter: fake}
	c, w := countryWriteContext(http.MethodPatch, `{"section":"tax","value":5}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	if fake.updates != 0 {
		t.Fatalf("writer must not be called for a non-object value (updates=%d)", fake.updates)
	}
}

func TestPatchConfigCountry_NotFound404(t *testing.T) {
	fake := &fakeCountryWriter{updateFn: func(string, string, json.RawMessage) (int, error) {
		return 0, domain.ErrNotFound
	}}
	h := &CustomizationsHandler{countryWriter: fake}
	c, w := countryWriteContext(http.MethodPatch, `{"section":"tax","value":{"vat":1}}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404; body=%s", w.Code, w.Body.String())
	}
}

func TestPatchConfigCountry_SuccessAndClear(t *testing.T) {
	fake := &fakeCountryWriter{}
	h := &CustomizationsHandler{countryWriter: fake}

	// set
	c, w := countryWriteContext(http.MethodPatch, `{"section":"tax","value":{"vat":20}}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusOK {
		t.Fatalf("set status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	data := env["data"].(map[string]any)
	if data["cleared"].(bool) {
		t.Fatalf("set must report cleared=false")
	}

	// clear (value omitted)
	c, w = countryWriteContext(http.MethodPatch, `{"section":"tax"}`)
	h.PatchConfigCountry(c)
	if w.Code != http.StatusOK {
		t.Fatalf("clear status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	data = env["data"].(map[string]any)
	if !data["cleared"].(bool) {
		t.Fatalf("clear must report cleared=true")
	}
}

func TestPostConfigCountryRollback_BadVersionAndNotFound(t *testing.T) {
	// to_version < 1 → 400, rollback not attempted.
	fake := &fakeCountryWriter{}
	h := &CustomizationsHandler{countryWriter: fake}
	c, w := countryWriteContext(http.MethodPost, `{"to_version":0}`)
	h.PostConfigCountryRollback(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	if fake.rollbacks != 0 {
		t.Fatalf("rollback must not be attempted for to_version<1")
	}

	// unknown target version → 404 CONFIG_VERSION_NOT_FOUND.
	fake = &fakeCountryWriter{rollbackFn: func(string, int) (int, error) {
		return 0, customizations.ErrConfigVersionNotFound
	}}
	h = &CustomizationsHandler{countryWriter: fake}
	c, w = countryWriteContext(http.MethodPost, `{"to_version":99}`)
	h.PostConfigCountryRollback(c)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404; body=%s", w.Code, w.Body.String())
	}
}
