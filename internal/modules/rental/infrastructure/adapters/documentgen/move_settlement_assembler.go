package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// MoveSettlementAssembler assembles the move-out final settlement statement — the
// "solde de tout compte" (document type move_out_settlement). EntityRef:
// "move_settlement:{moveEventID}". Options: {"language": "fr"|"en"}. Each render is
// single-language (no FR/EN mixing): template chrome and section labels are
// localized here / in the template; only agency-entered line labels are verbatim.
// See docs/proposals/agency/move-out-inspection-and-settlement.md §4.
type MoveSettlementAssembler struct {
	settlementSvc *rentalServices.LeaseSettlementService
	moveSvc       *rentalServices.MoveEventService
	logger        sharedDomain.Logger
}

// NewMoveSettlementAssembler wires the assembler onto the settlement + move-event services.
func NewMoveSettlementAssembler(settlementSvc *rentalServices.LeaseSettlementService, moveSvc *rentalServices.MoveEventService, logger sharedDomain.Logger) *MoveSettlementAssembler {
	return &MoveSettlementAssembler{settlementSvc: settlementSvc, moveSvc: moveSvc, logger: logger}
}

// SupportedEntityType returns "move_settlement" (id = the move-out event id).
func (a *MoveSettlementAssembler) SupportedEntityType() string { return "move_settlement" }

// SupportedDocumentTypes returns the move-out settlement document type.
func (a *MoveSettlementAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeMoveOutSettlement}
}

// AssembleData composes the settlement ledger + header into the template contract.
func (a *MoveSettlementAssembler) AssembleData(ctx context.Context, ref services.EntityRef, tenantID sharedDomain.ID, options map[string]interface{}) (map[string]interface{}, error) {
	// Language comes from the tenant locale (the generation service fills
	// options["language"] from req.Language, else the tenant's primary language).
	lang := "fr"
	if v, ok := options["language"].(string); ok && v == "en" {
		lang = "en"
	}
	isFR := lang != "en"

	sett, err := a.settlementSvc.GetOrDraft(ctx, tenantID, ref.EntityID, sharedDomain.ID{})
	if err != nil {
		return nil, fmt.Errorf("move settlement: %w", err)
	}

	// Header (renter / property / dates) from the move-out comparison view.
	var renterName, propertyTitle, moveInDate, moveOutDate string
	if leaseID, perr := sharedDomain.ParseID(sett.LeaseID); perr == nil {
		if view, verr := a.moveSvc.BuildLeaseComparison(ctx, tenantID, leaseID, lang); verr == nil {
			// The renter with their title (a company's name alone).
			renterName = sharedDomain.PartyDisplayName(view.RenterName, sharedDomain.TitleIfShown(ctx, tenantID, view.RenterSalutation), "", lang, false)
			propertyTitle = view.PropertyTitle
			moveInDate, moveOutDate = view.MoveInDate, view.MoveOutDate
		}
	}

	lines := make([]map[string]interface{}, 0, len(sett.Lines))
	for _, l := range sett.Lines {
		lines = append(lines, map[string]interface{}{
			"section": settlementSectionLabel(l.Section, lang),
			"label":   l.Label,
			"amount":  formatSettlementAmount(l.Amount),
		})
	}

	soldeAbs := sett.Solde.Amount
	if soldeAbs < 0 {
		soldeAbs = -soldeAbs
	}

	data := map[string]interface{}{
		"language":       lang,
		"isFR":           isFR,
		"generatedAt":    time.Now().Format("02/01/2006"),
		"renterName":     renterName,
		"propertyTitle":  propertyTitle,
		"moveInDate":     moveInDate,
		"moveOutDate":    moveOutDate,
		"depositLabel":   settlementSectionLabel("deposit", lang),
		"deposit":        formatSettlementAmount(sett.SecurityDeposit),
		"lines":          lines,
		"hasLines":       len(lines) > 0,
		"resourcesTotal": formatSettlementAmount(sett.ResourcesTotal),
		"expensesTotal":  formatSettlementAmount(sett.ExpensesTotal),
		"solde":          formatSettlementAmount(sett.Solde),
		"direction":      sett.Direction,
		"isRefund":       sett.Direction == "refund_to_renter",
		"isOwed":         sett.Direction == "owed_by_renter",
		// Amount in words is a French legal convention — provided for the FR render only.
		"amountInWordsFR": strings.ToUpper(numberToWordsFR(soldeAbs) + " francs CFA"),
	}

	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     sett.LeaseID,
		"person_name":   renterName,
		"person_type":   "renter",
		"property_name": propertyTitle,
		"lease_number":  sett.LeaseID,
	}
	return data, nil
}

// settlementSectionLabel localizes a settlement section (and the deposit row).
func settlementSectionLabel(section, lang string) string {
	fr := map[string]string{
		"deposit": "Dépôt de garantie", "unpaid_rent": "Loyer impayé", "charges": "Charges / frais",
		"utility_bills": "Solde factures", "restoration_works": "Travaux de remise en état", "other": "Autre",
	}
	en := map[string]string{
		"deposit": "Security deposit", "unpaid_rent": "Unpaid rent", "charges": "Charges / fees",
		"utility_bills": "Utility bills", "restoration_works": "Restoration works", "other": "Other",
	}
	m := fr
	if lang == "en" {
		m = en
	}
	if v, ok := m[string(section)]; ok {
		return v
	}
	return string(section)
}

// formatSettlementAmount renders a Money as a space-grouped figure + FCFA (XOF) or
// the currency code. XOF is 0-decimal, so minor units are the FCFA figure.
func formatSettlementAmount(m sharedDomain.Money) string {
	sym := "FCFA"
	if m.Currency != "" && m.Currency != "XOF" {
		sym = m.Currency
	}
	n := m.Amount
	neg := n < 0
	if neg {
		n = -n
	}
	grouped := groupThousands(n)
	if neg {
		return "-" + grouped + " " + sym
	}
	return grouped + " " + sym
}

// groupThousands formats a non-negative int64 with space thousands separators.
func groupThousands(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
	}
	for i := rem; i < len(s); i += 3 {
		if len(out) > 0 {
			out = append(out, ' ')
		}
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}
