package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

type fakeLegalSchemas struct{ schema customizations.UISchema }

func (f fakeLegalSchemas) Resolve(context.Context, domain.ID, string) (customizations.UISchema, error) {
	return f.schema, nil
}

type fakeLegalStore struct{ saved map[string]any }

func (f *fakeLegalStore) SetLegalDetails(_ context.Context, _ domain.ID, legal map[string]any) (*TenantDTO, error) {
	f.saved = legal
	return &TenantDTO{}, nil
}

var legalTestSchema = customizations.UISchema{Fields: []customizations.UISchemaField{
	{Key: "identification", Input: "select", Required: true, Options: []customizations.UISchemaFieldOption{{Value: "idu"}, {Value: "separate"}}},
	{Key: "idu", Input: "text", Required: true, AppliesWhen: json.RawMessage(`{"identification":"idu"}`)},
	{Key: "rccm", Input: "text", Required: true, AppliesWhen: json.RawMessage(`{"identification":"separate"}`)},
}}

func TestLegalDetailsService_StoresOnlyValidatedValues(t *testing.T) {
	store := &fakeLegalStore{}
	svc := NewLegalDetailsService(fakeLegalSchemas{legalTestSchema}, store)

	_, err := svc.Save(context.Background(), domain.NewID(), map[string]any{
		"identification": "idu", "idu": "CI-ABJ-2005-B-3439", "rccm": "hidden", "extra": "x",
	})

	require.NoError(t, err)
	assert.Equal(t, map[string]any{"identification": "idu", "idu": "CI-ABJ-2005-B-3439"}, store.saved)
}

func TestLegalDetailsService_RejectsAndStoresNothing(t *testing.T) {
	store := &fakeLegalStore{}
	svc := NewLegalDetailsService(fakeLegalSchemas{legalTestSchema}, store)

	_, err := svc.Save(context.Background(), domain.NewID(), map[string]any{"identification": "separate"})

	var invalid *LegalDetailsInvalidError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []customizations.FieldError{{Field: "rccm", Code: customizations.FieldErrRequired}}, invalid.Fields)
	assert.Nil(t, store.saved)
}

func TestLegalDetailsService_CountryWithoutForm(t *testing.T) {
	svc := NewLegalDetailsService(fakeLegalSchemas{}, &fakeLegalStore{})

	_, err := svc.Save(context.Background(), domain.NewID(), map[string]any{"x": "y"})

	assert.True(t, errors.Is(err, ErrLegalDetailsUnavailable))
}
