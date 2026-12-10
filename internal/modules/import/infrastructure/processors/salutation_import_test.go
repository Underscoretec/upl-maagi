package processors

import (
	"testing"

	importDomain "maagi/internal/modules/import/domain"
)

func TestImportOwnerSalutations(t *testing.T) {
	cases := []struct {
		name         string
		record       map[string]string
		ownerType    string
		manager      string
		wantSal      string
		wantMgr      string
		wantWarnings []string
	}{
		{"person owner", map[string]string{"owner_salutation": "Mme"}, "individual", "", "mrs", "", nil},
		{"bare column names", map[string]string{"salutation": "M.", "manager_salutation": "Dr"}, "individual", "Y", "mr", "dr", nil},
		{"represented owner ignores owner salutation", map[string]string{"owner_salutation": "M."}, "company", "Kouassi", "", "", []string{warnOwnerSalutationIgnored}},
		{"manager salutation kept with manager", map[string]string{"owner_manager_salutation": "Monsieur"}, "company", "Kouassi", "", "mr", nil},
		{"manager salutation without manager name", map[string]string{"owner_manager_salutation": "M."}, "company", "", "", "", []string{warnOwnerManagerSalutationIgnored}},
		{"unknown values", map[string]string{"owner_salutation": "Sir", "owner_manager_salutation": "xx"}, "individual", "Y", "", "", []string{warnOwnerSalutationUnknown, warnOwnerManagerSalutationUnknown}},
		{"empty", map[string]string{}, "individual", "", "", "", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := &importDomain.ProcessResult{}
			sal, mgr := importOwnerSalutations(c.record, c.ownerType, c.manager, result)
			if sal != c.wantSal || mgr != c.wantMgr {
				t.Fatalf("got %q,%q want %q,%q", sal, mgr, c.wantSal, c.wantMgr)
			}
			if len(result.Metadata) != 0 && len(c.wantWarnings) == 0 {
				for k := range result.Metadata {
					if len(k) > 7 && k[:8] == "warning_" && k[len(k)-7:] != "_params" {
						t.Fatalf("unexpected warning %s", k)
					}
				}
			}
			for _, w := range c.wantWarnings {
				if msg, ok := result.Metadata[w].(string); !ok || msg == "" {
					t.Errorf("missing warning %s (metadata %v)", w, result.Metadata)
				}
			}
		})
	}
}

func TestImportRenterSalutation(t *testing.T) {
	result := &importDomain.ProcessResult{}
	if got := importRenterSalutation(map[string]string{"renter_salutation": "Mlle"}, result); got != "miss" {
		t.Fatalf("got %q", got)
	}
	if len(result.Metadata) != 0 {
		t.Fatalf("unexpected warnings %v", result.Metadata)
	}
	if got := importRenterSalutation(map[string]string{"renter_salutation": "Zz"}, result); got != "" {
		t.Fatalf("got %q", got)
	}
	params, _ := result.Metadata[warnRenterSalutationUnknown+"_params"].(map[string]string)
	if params["column"] != "renter_salutation" || params["value"] != "Zz" {
		t.Fatalf("params %v", params)
	}
	mirrorSalutationWarnings(result)
	if len(result.ProcessingErrors) != 1 || result.ProcessingErrors[0].Code != "WARNING" {
		t.Fatalf("mirror: %v", result.ProcessingErrors)
	}
}

func TestSetImportWarningNilSafe(t *testing.T) {
	setImportWarning(nil, "warning_x", "m", nil)
}

func TestImportProspectSalutation(t *testing.T) {
	result := &importDomain.ProcessResult{}
	if got := importProspectSalutation(map[string]string{"prospect_salutation": "Madame"}, result); got != "mrs" {
		t.Fatalf("got %q", got)
	}
	if len(result.Metadata) != 0 {
		t.Fatalf("unexpected warnings %v", result.Metadata)
	}
	if got := importProspectSalutation(map[string]string{"prospect_salutation": "Zz"}, result); got != "" {
		t.Fatalf("got %q", got)
	}
	params, _ := result.Metadata[warnProspectSalutationUnknown+"_params"].(map[string]string)
	if params["column"] != "prospect_salutation" || params["value"] != "Zz" {
		t.Fatalf("params %v", params)
	}
	mirrorSalutationWarnings(result)
	if len(result.ProcessingErrors) != 1 || result.ProcessingErrors[0].Code != "WARNING" {
		t.Fatalf("mirror: %v", result.ProcessingErrors)
	}
}
