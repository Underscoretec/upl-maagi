package services

import (
	"context"
	"errors"
	"fmt"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// LegalDetailsSchema is the country form that defines an agency's legal
// details (legal form, registration and tax numbers, representative).
const LegalDetailsSchema = "business_registration"

// ErrLegalDetailsUnavailable: the agency's country has no legal details form yet.
var ErrLegalDetailsUnavailable = errors.New("legal details are not defined for this country")

// LegalDetailsInvalidError lists the values the country form rejected.
type LegalDetailsInvalidError struct {
	Fields []customizations.FieldError
}

func (e *LegalDetailsInvalidError) Error() string {
	return fmt.Sprintf("legal details rejected: %d field(s)", len(e.Fields))
}

type legalDetailsSchemaResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID, schemaName string) (customizations.UISchema, error)
}

type legalDetailsStore interface {
	SetLegalDetails(ctx context.Context, id domain.ID, legal map[string]any) (*TenantDTO, error)
}

// LegalDetailsService saves an agency's legal details after checking them
// against its country's form, so documents can rely on what is stored.
type LegalDetailsService struct {
	schemas legalDetailsSchemaResolver
	tenants legalDetailsStore
}

func NewLegalDetailsService(schemas legalDetailsSchemaResolver, tenants legalDetailsStore) *LegalDetailsService {
	if schemas == nil || tenants == nil {
		panic("services.NewLegalDetailsService: schema resolver and tenant store are required")
	}
	return &LegalDetailsService{schemas: schemas, tenants: tenants}
}

// Save replaces the agency's legal details with the validated values.
func (s *LegalDetailsService) Save(ctx context.Context, tenantID domain.ID, values map[string]any) (*TenantDTO, error) {
	schema, err := s.schemas.Resolve(ctx, tenantID, LegalDetailsSchema)
	if err != nil {
		return nil, fmt.Errorf("resolve legal details form: %w", err)
	}
	if len(schema.Fields) == 0 {
		return nil, ErrLegalDetailsUnavailable
	}
	clean, fieldErrs := schema.Validate(values)
	if len(fieldErrs) > 0 {
		return nil, &LegalDetailsInvalidError{Fields: fieldErrs}
	}
	return s.tenants.SetLegalDetails(ctx, tenantID, clean)
}
