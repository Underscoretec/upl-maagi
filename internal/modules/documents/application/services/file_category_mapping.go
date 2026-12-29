package services

import (
	documentsDomain "maagi/internal/modules/documents/domain"
	fileServices "maagi/internal/modules/files/application/services"
)

// MapDocumentTypeToFileCategory maps a document type to the corresponding
// file category used by the Files module. It references the file-category
// constants via the files SERVICE re-export (fileServices) rather than
// files/domain, so documents does not couple to another module's domain.
func MapDocumentTypeToFileCategory(docType documentsDomain.DocumentType) fileServices.FileCategory {
	switch docType {
	case documentsDomain.TypeInvoice,
		documentsDomain.TypeProposalInvoice,
		documentsDomain.TypeReceipt,
		documentsDomain.TypeStatement,
		documentsDomain.TypeTaxStatement,
		documentsDomain.TypeRentNotice,
		documentsDomain.TypeRenterAccountStatement,
		documentsDomain.TypeMoveOutSettlement:
		return fileServices.FileCategoryFinancialDocument

	case documentsDomain.TypeContract:
		return fileServices.FileCategoryContractDocument

	case documentsDomain.TypeLease:
		return fileServices.FileCategoryLeaseDocument

	case documentsDomain.TypeNotice, documentsDomain.TypeLetter:
		return fileServices.FileCategoryLegalDocument

	case documentsDomain.TypeInspection, documentsDomain.TypeMoveConditionReport:
		return fileServices.FileCategoryPropertyInspection

	case documentsDomain.TypeWorkOrder:
		return fileServices.FileCategoryPropertyDocument

	case documentsDomain.TypeReport:
		return fileServices.FileCategoryOther

	default:
		return fileServices.FileCategoryOther
	}
}
