package documentgen

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// MoveInspectionReportAssembler assembles the signed move-out condition report —
// the "état des lieux de sortie" (document type move_condition_report). EntityRef
// format: "move_inspection:{leaseID}". Options: {"language": "fr"|"en"}. It
// composes the exit report (move-out), the move-in entry report comparison, meter
// deltas, keys, general comments, and the two-party signatures — the comparison is
// folded into this report (there is no separate comparison document). See
// docs/proposals/agency/move-out-inspection-and-settlement.md §3.
type MoveInspectionReportAssembler struct {
	moveService *rentalServices.MoveEventService
	logger      sharedDomain.Logger
}

// NewMoveInspectionReportAssembler wires the assembler onto the move-event service.
func NewMoveInspectionReportAssembler(moveService *rentalServices.MoveEventService, logger sharedDomain.Logger) *MoveInspectionReportAssembler {
	return &MoveInspectionReportAssembler{moveService: moveService, logger: logger}
}

// SupportedEntityType returns "move_inspection" (id = lease id).
func (a *MoveInspectionReportAssembler) SupportedEntityType() string {
	return "move_inspection"
}

// SupportedDocumentTypes returns the move-condition-report document type.
func (a *MoveInspectionReportAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeMoveConditionReport}
}

// AssembleData composes the exit report for the lease and projects it into the
// move_condition_report template's data contract.
func (a *MoveInspectionReportAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	lang := "fr"
	if v, ok := options["language"].(string); ok && v != "" {
		lang = v
	}

	view, err := a.moveService.BuildLeaseComparison(ctx, tenantID, ref.EntityID, lang)
	if err != nil {
		return nil, fmt.Errorf("move inspection report: %w", err)
	}

	rows := make([]map[string]interface{}, 0, len(view.Rows))
	for _, r := range view.Rows {
		rows = append(rows, map[string]interface{}{
			"area": r.Area, "item": r.Item, "entry": r.Entry, "exit": r.Exit,
			"changed": r.Changed, "notes": r.Notes,
		})
	}
	meters := make([]map[string]interface{}, 0, len(view.Meters))
	for _, m := range view.Meters {
		meters = append(meters, map[string]interface{}{
			"utility": m.Utility, "entry": m.Entry, "exit": m.Exit, "delta": m.Delta,
		})
	}
	keys := make([]map[string]interface{}, 0, len(view.Keys))
	for _, k := range view.Keys {
		// Pre-localize the whole key line so the template needs no nested eq.
		action := map[bool]string{true: "rendue", false: "remise"}[k.Action == "returned"]
		if lang == "en" {
			action = map[bool]string{true: "returned", false: "handed over"}[k.Action == "returned"]
		}
		keys = append(keys, map[string]interface{}{
			"keyLine": fmt.Sprintf("%s × %d — %s", k.Label, k.Count, action),
		})
	}

	// Signatures by role so the template can place renter vs agency blocks.
	var renterSig, agencySig map[string]interface{}
	for _, s := range view.Signatures {
		entry := map[string]interface{}{"name": s.Name, "method": s.Method, "signed_at": s.SignedAt}
		if s.Role == "renter" {
			renterSig = entry
		} else if s.Role == "agency" {
			agencySig = entry
		}
	}

	data := map[string]interface{}{
		"language":    view.Language,
		"isFR":        view.Language != "en",
		"generatedAt": time.Now().Format("02/01/2006"),
		// The renter with their title (a company's name alone).
		"renterName":      sharedDomain.PartyDisplayName(view.RenterName, sharedDomain.TitleIfShown(ctx, tenantID, view.RenterSalutation), "", view.Language, false),
		"propertyTitle":   view.PropertyTitle,
		"leaseRef":        view.LeaseID,
		"moveInDate":      view.MoveInDate,
		"moveOutDate":     view.MoveOutDate,
		"hasEntry":        view.HasEntry,
		"hasExit":         view.HasExit,
		"entrySigned":     view.EntrySigned,
		"changedCount":    view.ChangedCount,
		"commentGeneral":  view.CommentGeneral,
		"rows":            rows,
		"meters":          meters,
		"keys":            keys,
		"hasRows":         len(rows) > 0,
		"hasMeters":       len(meters) > 0,
		"hasKeys":         len(keys) > 0,
		"hasComment":      view.CommentGeneral != "",
		"renterSignature": renterSig,
		"agencySignature": agencySig,
	}

	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     ref.EntityID.String(),
		"person_name":   view.RenterName,
		"person_type":   "renter",
		"property_name": view.PropertyTitle,
		"lease_number":  view.LeaseID,
	}

	return data, nil
}
