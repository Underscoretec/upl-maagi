package rendering

import (
	"testing"

	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

// The agency object reaches templates as agency.*, and a contract that sends
// its own data.agency sees the legal details and accounts alongside its keys.
func TestRender_AgencyObject(t *testing.T) {
	eng := NewHandlebarsEngine(sharedLogger.NewDefaultDomainLogger())
	agency := map[string]interface{}{
		"name":       "AGIRE Group",
		"legal":      map[string]interface{}{"summary": "SARL au capital de 1 000 000 FCFA"},
		"collection": map[string]interface{}{"bank": map[string]interface{}{"rib": "CI121 01301 030416607001 71"}},
	}

	out, err := eng.Render(`{{agency.name}}|{{agency.legal.summary}}|{{agency.collection.bank.rib}}`,
		&RenderContext{Data: map[string]interface{}{}, Agency: agency})
	if err != nil {
		t.Fatal(err)
	}
	if want := "AGIRE Group|SARL au capital de 1 000 000 FCFA|CI121 01301 030416607001 71"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}

	contract := map[string]interface{}{"agency": map[string]interface{}{"name": "Contract name", "rccm": "CI-ABJ-2005-B-3439"}}
	out, err = eng.Render(`{{data.agency.name}}|{{data.agency.rccm}}|{{data.agency.collection.bank.rib}}|{{agency.name}}`,
		&RenderContext{Data: contract, Agency: agency})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Contract name|CI-ABJ-2005-B-3439|CI121 01301 030416607001 71|Contract name"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}
