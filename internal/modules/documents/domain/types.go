package domain

// DocumentType represents the type of document
type DocumentType string

const (
	TypeInvoice         DocumentType = "invoice"
	TypeStatement       DocumentType = "statement"
	TypeLease           DocumentType = "lease"
	TypeContract        DocumentType = "contract"
	TypeReceipt         DocumentType = "receipt"
	TypeLetter          DocumentType = "letter"
	TypeNotice          DocumentType = "notice"
	TypeReport          DocumentType = "report"
	TypeWorkOrder       DocumentType = "work_order"
	TypeInspection      DocumentType = "inspection"
	TypeProposalInvoice DocumentType = "proposal_invoice"
	// TypeRenterStatement is DEPRECATED — superseded by TypeRentNotice. Kept only
	// so existing references (tests, historical data) still compile; no longer
	// produced by the render path. See docs/proposals/agency/renter-statements-and-document-culture.md §7.
	TypeRenterStatement DocumentType = "renter_statement"
	// TypeRentNotice is the renter's avis d'échéance — the customer-facing
	// per-period notice (current charge + carried arrears), distinct from the
	// internal invoice (TypeInvoice) and the owner/tax account statement
	// (TypeStatement). Numbered with the AVIS- scheme. Replaces TypeRenterStatement.
	TypeRentNotice DocumentType = "rent_notice"
	// TypeRenterAccountStatement is the renter's cumulative account statement
	// (relevé de compte) — a computed, on-demand ledger view, distinct from the
	// per-period TypeRentNotice and from the owner/tax TypeStatement.
	TypeRenterAccountStatement DocumentType = "renter_account_statement"
	// TypeMoveConditionReport is the signed move-out condition report (état des
	// lieux de sortie) — a computed, on-demand document composing the exit report
	// (move-out), the move-in entry report comparison, meter deltas, keys, general
	// comments, and the two-party (renter + agency) signatures. Prefix EDL-. The
	// comparison is folded into this report rather than being a separate document.
	// See docs/proposals/agency/move-out-inspection-and-settlement.md §3.
	TypeMoveConditionReport DocumentType = "move_condition_report"
	// TypeMoveOutSettlement is the move-out final settlement statement ("solde de
	// tout compte") — the agency-produced Ressources/Dépenses ledger with a signed
	// net balance (refund or owed). Prefix STC-. See the proposal §4.
	TypeMoveOutSettlement DocumentType = "move_out_settlement"
	// TypePayoutNotice is the message telling an owner their payout was paid, by
	// email, SMS or WhatsApp (variants email, sms, whatsapp). Not a PDF: each agency
	// can clone and reword the platform's version; the email's <title> is its subject.
	TypePayoutNotice DocumentType = "payout_notice"
	// TypeWithholdingProofRequest is the official request a renter who withholds the owner's tax gets when
	// the owner's instalment date passed without the proof (variants email, sms, whatsapp). Not a PDF, like
	// the payout notice.
	TypeWithholdingProofRequest DocumentType = "withholding_proof_request"
)

// DocumentStatus represents the status of a document
type DocumentStatus string

const (
	StatusDraft     DocumentStatus = "draft"
	StatusGenerated DocumentStatus = "generated"
	StatusSent      DocumentStatus = "sent"
	StatusArchived  DocumentStatus = "archived"
	StatusVoided    DocumentStatus = "voided"
)

// VersionStatus represents the status of a template version
type VersionStatus string

const (
	VersionDraft     VersionStatus = "draft"
	VersionPublished VersionStatus = "published"
	VersionArchived  VersionStatus = "archived"
)

// VariableType represents the type of a template variable
type VariableType string

const (
	VarString   VariableType = "string"
	VarNumber   VariableType = "number"
	VarDate     VariableType = "date"
	VarCurrency VariableType = "currency"
	VarBoolean  VariableType = "boolean"
	VarArray    VariableType = "array"
	VarObject   VariableType = "object"
)

// IsValid checks if a document type is valid
func (dt DocumentType) IsValid() bool {
	switch dt {
	case TypeInvoice, TypeStatement, TypeLease, TypeContract, TypeReceipt,
		TypeLetter, TypeNotice, TypeReport, TypeWorkOrder, TypeInspection, TypeProposalInvoice,
		TypeRenterStatement, TypeRentNotice, TypeRenterAccountStatement, TypeMoveConditionReport, TypeMoveOutSettlement,
		TypePayoutNotice, TypeWithholdingProofRequest:
		return true
	}
	return false
}

// IsValid checks if a document status is valid
func (ds DocumentStatus) IsValid() bool {
	switch ds {
	case StatusDraft, StatusGenerated, StatusSent, StatusArchived, StatusVoided:
		return true
	}
	return false
}

// IsValid checks if a version status is valid
func (vs VersionStatus) IsValid() bool {
	switch vs {
	case VersionDraft, VersionPublished, VersionArchived:
		return true
	}
	return false
}
