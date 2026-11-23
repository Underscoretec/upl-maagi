// export_test.go exposes internal methods for white-box testing.
// This file is compiled only when running tests (it lives in the 'services' package,
// not 'services_test', so it can access unexported identifiers).
package services

import (
	"context"

	"maagi/internal/modules/documents/domain"
)

// ExportGetTemplate calls the unexported getTemplate method so that tests in the
// services_test package can exercise the template-selection logic in isolation.
func ExportGetTemplate(s *DocumentGenerationService, ctx context.Context, req GenerateDocumentRequest) (*domain.Template, error) {
	return s.getTemplate(ctx, req)
}
