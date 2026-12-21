package rendering

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

// The owner statement template renders owner costs, advance recoveries in
// their own rows, how a cost was paid, and the note for lines under review.
func TestRender_OwnerStatementTemplate_AdvancesAndUnderReview(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "docs", "proposals", "agency", "templates", "owner_account_statement_modern.hbs")
	tpl, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read template: %v", err)
	}
	eng := NewHandlebarsEngine(sharedLogger.NewDefaultDomainLogger())
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"currency":      "XOF",
			"totalExpenses": int64(725000),
			"owner":         map[string]interface{}{"name": "Koutou René Kouame"},
			"expenses": []map[string]interface{}{
				{"date": "19/05/2026", "description": "Bornage contradictoire terrain Bonoua", "amount": int64(200000),
					"purpose": "owner_cost", "funded_by": "agency_advance", "channel_detail": "Orange Money"},
				{"date": "20/07/2026", "description": "Avance pour travaux", "amount": int64(525000),
					"purpose": "advance_recovery", "funded_by": "trust"},
			},
			"under_review": map[string]interface{}{"count": int64(2), "amount": int64(212000), "currency": "XOF"},
		},
		Branding: domain.NewBrandSettings(sharedDomain.MustParseID("550e8400-e29b-41d4-a716-446655440001")),
		Language: "fr",
	}
	got, err := eng.Render(string(tpl), ctx)
	if err != nil {
		t.Fatalf("Render() err = %v", err)
	}
	for _, want := range []string{
		"Bornage contradictoire terrain Bonoua",
		"Avance de l&#39;agence",
		"Orange Money",
		"Remboursement d&#39;avance &mdash; Avance pour travaux",
		"sont encore &agrave; revoir",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered statement is missing %q", want)
		}
	}
}
