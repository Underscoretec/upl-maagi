package documentgen

import (
	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// BuildAccountStatementPreviewRequest builds the GenerateDocumentRequest for
// the no-persist Renter Account Statement HTML preview (statements workspace
// review drawer — see renter_handler_account_statement.go's
// PreviewRenterAccountStatement / PreviewMyAccountStatement). Isolated here,
// under infrastructure/adapters (the sanctioned cross-module seam — see
// internal/architecture/cross_module_coupling_test.go), so the
// presentation/handlers layer never has to import documents/domain directly
// just to reference TypeRenterAccountStatement.
func BuildAccountStatementPreviewRequest(
	tenantID, renterID, userID sharedDomain.ID,
	data map[string]interface{},
) documentsServices.GenerateDocumentRequest {
	entityRef := "renter:" + renterID.String()
	return documentsServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: documentsDomain.TypeRenterAccountStatement,
		EntityRef:    &entityRef,
		Language:     "fr",
		GeneratedBy:  userID,
		Data:         data,
	}
}
