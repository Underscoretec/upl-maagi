package processors

import (
	"context"
	"fmt"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// Salutation (civilité) import columns: owner_salutation, owner_manager_salutation
// and renter_salutation. A bad salutation never rejects a row: it is stored empty
// and flagged with a row warning (result.Metadata["warning_*"], shown by the
// import preview, translated by the frontend from the warning key and params).
const (
	warnOwnerSalutationUnknown        = "warning_owner_salutation_unknown"
	warnOwnerSalutationIgnored        = "warning_owner_salutation_ignored"
	warnOwnerManagerSalutationUnknown = "warning_owner_manager_salutation_unknown"
	warnOwnerManagerSalutationIgnored = "warning_owner_manager_salutation_ignored"
	warnRenterSalutationUnknown       = "warning_renter_salutation_unknown"
	warnProspectSalutationUnknown     = "warning_prospect_salutation_unknown"
)

// setImportWarning records a row warning with its translation params.
func setImportWarning(result *importDomain.ProcessResult, key, message string, params map[string]string) {
	if result == nil {
		return
	}
	if result.Metadata == nil {
		result.Metadata = map[string]interface{}{}
	}
	result.Metadata[key] = message
	if params != nil {
		result.Metadata[key+"_params"] = params
	}
}

// firstNonEmpty returns the first non-blank trimmed value among the columns.
func firstNonEmpty(record map[string]string, columns ...string) string {
	for _, c := range columns {
		if v := strings.TrimSpace(record[c]); v != "" {
			return v
		}
	}
	return ""
}

// importSalutation reads a salutation column (the first of columns that has a
// value) and returns its code. An unknown value is stored empty with a warning
// under warnKey, carrying the column name and the value found.
func importSalutation(record map[string]string, result *importDomain.ProcessResult, warnKey, column string, aliases ...string) string {
	raw := firstNonEmpty(record, append([]string{column}, aliases...)...)
	if raw == "" {
		return ""
	}
	code, ok := domain.ParseSalutation(raw)
	if !ok {
		setImportWarning(result, warnKey,
			fmt.Sprintf("%s %q is not a known title; it is left empty", column, raw),
			map[string]string{"column": column, "value": raw})
		return ""
	}
	return code
}

// isRepresentedOwnerType reports whether an owner type (a category code) is addressed through a
// representative: an organisation category (company, nonprofit, joint ownership,
// ...), not a natural person (individual or sole proprietor).
func isRepresentedOwnerType(ownerType string) bool {
	code, ok := domain.ParsePartyCategory(ownerType)
	return ok && isOrganizationCategory(code)
}

// importOwnerSalutations resolves the owner's and the manager's salutation codes.
// owner_salutation on a represented owner and owner_manager_salutation without a
// manager name are ignored with a warning. record may be normalized (salutation,
// manager_salutation) or raw (owner_salutation, owner_manager_salutation).
func importOwnerSalutations(record map[string]string, ownerType, managerName string, result *importDomain.ProcessResult) (salutation, managerSalutation string) {
	salutation = importSalutation(record, result, warnOwnerSalutationUnknown, "owner_salutation", "salutation")
	if salutation != "" && isRepresentedOwnerType(ownerType) {
		setImportWarning(result, warnOwnerSalutationIgnored,
			"owner_salutation is ignored: this owner is represented by its manager",
			map[string]string{"column": "owner_salutation"})
		salutation = ""
	}
	managerSalutation = importSalutation(record, result, warnOwnerManagerSalutationUnknown, "owner_manager_salutation", "manager_salutation")
	if managerSalutation != "" && strings.TrimSpace(managerName) == "" {
		setImportWarning(result, warnOwnerManagerSalutationIgnored,
			"owner_manager_salutation is ignored: the row has no manager name",
			map[string]string{"column": "owner_manager_salutation"})
		managerSalutation = ""
	}
	return salutation, managerSalutation
}

// importRenterSalutation resolves renter_salutation: the renter's title, or the
// contact person's when the renter is a company.
func importRenterSalutation(record map[string]string, result *importDomain.ProcessResult) string {
	return importSalutation(record, result, warnRenterSalutationUnknown, "renter_salutation", "salutation")
}

// importProspectSalutation resolves prospect_salutation: the prospect's title.
func importProspectSalutation(record map[string]string, result *importDomain.ProcessResult) string {
	return importSalutation(record, result, warnProspectSalutationUnknown, "prospect_salutation", "salutation")
}

// applyOwnerSalutationsToExisting sets the file's salutations on an owner that
// the import reused instead of creating. Empty values leave the stored ones.
// Best effort: a failure is logged, never fails the row.
func applyOwnerSalutationsToExisting(ctx context.Context, svc *ownerServices.OwnerServiceFacade, ownerID, tenantID, userID domain.ID, salutation, managerSalutation string) {
	if svc == nil || (salutation == "" && managerSalutation == "") {
		return
	}
	req := ownerServices.UpdateOwnerRequest{}
	if salutation != "" {
		req.Salutation = &salutation
	}
	if managerSalutation != "" {
		req.ManagerSalutation = &managerSalutation
	}
	if _, err := svc.UpdateOwner(ctx, ownerID, req, userID, tenantID); err != nil {
		fmt.Printf("[Import] Warning: failed to update salutation of owner %s: %v\n", ownerID, err)
	}
}

// findExistingRenterID looks up the renter an import row refers to by phone, then
// email, with the same name (nameKeys as built by nameKey; none matches on contact
// alone). It lets a re-import set the salutation on a renter that already exists.
func findExistingRenterID(ctx context.Context, svc *rentalServices.RenterProfileService, tenantID domain.ID, phone, email string, nameKeys []string) (domain.ID, bool) {
	if svc == nil {
		return domain.ID{}, false
	}
	pick := func(res *rentalServices.RenterProfilesResponse, err error) (domain.ID, bool) {
		if err != nil || res == nil {
			return domain.ID{}, false
		}
		for _, rp := range res.RenterProfiles {
			if sameProfileName(nameKeys, rp) {
				return rp.ID, true
			}
		}
		return domain.ID{}, false
	}
	if phone != "" {
		if id, ok := pick(svc.SearchRenterProfilesByPhone(ctx, tenantID, phone)); ok {
			return id, true
		}
	}
	if email != "" {
		if id, ok := pick(svc.SearchRenterProfilesByEmail(ctx, tenantID, email)); ok {
			return id, true
		}
	}
	return domain.ID{}, false
}

// applyRenterSalutationToExisting sets the file's salutation on a renter that the
// import reused. Best effort, like applyOwnerSalutationsToExisting.
func applyRenterSalutationToExisting(ctx context.Context, svc *rentalServices.RenterProfileService, renterID, tenantID, userID domain.ID, salutation string) {
	if svc == nil || salutation == "" {
		return
	}
	if err := svc.SetSalutation(ctx, renterID, salutation, tenantID, userID); err != nil {
		fmt.Printf("[Import] Warning: failed to update salutation of renter %s: %v\n", renterID, err)
	}
}

// mirrorSalutationWarnings copies the salutation row warnings into the result's
// processing errors (code WARNING) so the synchronous import endpoints, which
// report processing errors but not metadata, show them too.
func mirrorSalutationWarnings(result *importDomain.ProcessResult) {
	if result == nil {
		return
	}
	for _, key := range []string{
		warnOwnerSalutationUnknown, warnOwnerSalutationIgnored,
		warnOwnerManagerSalutationUnknown, warnOwnerManagerSalutationIgnored,
		warnRenterSalutationUnknown, warnProspectSalutationUnknown,
	} {
		if msg, ok := result.Metadata[key].(string); ok && msg != "" {
			result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{Code: "WARNING", Message: msg})
		}
	}
}

// ResolveOwnerSalutations is importOwnerSalutations for endpoints that build the
// owner request themselves: it returns the codes and the warning messages.
func ResolveOwnerSalutations(record map[string]string, ownerType, managerName string) (salutation, managerSalutation string, warnings []string) {
	result := &importDomain.ProcessResult{}
	salutation, managerSalutation = importOwnerSalutations(record, ownerType, managerName, result)
	mirrorSalutationWarnings(result)
	for _, pe := range result.ProcessingErrors {
		warnings = append(warnings, pe.Message)
	}
	return salutation, managerSalutation, warnings
}
