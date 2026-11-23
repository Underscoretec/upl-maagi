package resolvers

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakePackUISchemaReader struct {
	schemas customizations.UISchemaSet
	err     error
}

func (f fakePackUISchemaReader) GetUISchemasForTenant(_ context.Context, _ sharedDomain.ID) (customizations.UISchemaSet, error) {
	return f.schemas, f.err
}

// ─── Fixtures ────────────────────────────────────────────────────────────────

func ciAddressSchema() customizations.UISchema {
	return customizations.UISchema{
		Fields: []customizations.UISchemaField{
			{Key: "street", Input: "text", Required: false, LabelKey: "address.street"},
			{Key: "commune", Input: "text", Required: true, LabelKey: "address.commune_ci"},
			{Key: "city", Input: "text", Required: true, LabelKey: "address.city"},
		},
	}
}

// ─── Constructor ─────────────────────────────────────────────────────────────

func TestNewUISchemaResolver_NilReader_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil reader")
		}
	}()
	_ = NewUISchemaResolver(nil)
}

// ─── Resolve ─────────────────────────────────────────────────────────────────

func TestResolve_SchemaPresent_ReturnsSchema(t *testing.T) {
	set := customizations.UISchemaSet{"property_address": ciAddressSchema()}
	r := NewUISchemaResolver(fakePackUISchemaReader{schemas: set})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{}, "property_address")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got.Fields) != 3 || got.Fields[1].Key != "commune" {
		t.Errorf("got %+v, want CI address schema", got)
	}
}

func TestResolve_SchemaMissing_ReturnsEmptyNoError(t *testing.T) {
	// The pack declares SOME schemas but not the requested one — that's a
	// "fall back to consumer defaults" signal, not an error.
	set := customizations.UISchemaSet{"phone": {Fields: []customizations.UISchemaField{}}}
	r := NewUISchemaResolver(fakePackUISchemaReader{schemas: set})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{}, "property_address")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got.Fields) != 0 {
		t.Errorf("got %+v, want empty UISchema", got)
	}
}

func TestResolve_PackContributesNothing_ReturnsEmptyNoError(t *testing.T) {
	// Pack reader returned nil (no L1 contribution at all). Not an error.
	r := NewUISchemaResolver(fakePackUISchemaReader{schemas: nil})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{}, "property_address")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got.Fields) != 0 {
		t.Errorf("got %+v, want empty UISchema", got)
	}
}

func TestResolve_PackReaderError_Propagates(t *testing.T) {
	sentinel := errors.New("pack-store-down")
	r := NewUISchemaResolver(fakePackUISchemaReader{err: sentinel})

	_, err := r.Resolve(context.Background(), sharedDomain.ID{}, "property_address")
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel, got %v", err)
	}
}

// ─── ResolveAll ──────────────────────────────────────────────────────────────

func TestResolveAll_ReturnsPackContent(t *testing.T) {
	set := customizations.UISchemaSet{
		"property_address": ciAddressSchema(),
		"phone":            {Fields: []customizations.UISchemaField{}},
	}
	r := NewUISchemaResolver(fakePackUISchemaReader{schemas: set})

	got, err := r.ResolveAll(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("ResolveAll: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got len=%d, want 2", len(got))
	}
	if _, ok := got["property_address"]; !ok {
		t.Errorf("expected property_address in %+v", got)
	}
}

func TestResolveAll_PackEmpty_ReturnsNilNoError(t *testing.T) {
	r := NewUISchemaResolver(fakePackUISchemaReader{schemas: nil})
	got, err := r.ResolveAll(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("ResolveAll: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}
