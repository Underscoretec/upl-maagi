package services

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
)

type fixedLanguage string

func (l fixedLanguage) GetPrimaryLanguage(context.Context, domain.ID) string { return string(l) }

// A finalized statement renders in the agency's document language (English or French), French when the agency's
// language is unknown or unset.
func TestStatementDocumentLanguage(t *testing.T) {
	cases := []struct {
		name     string
		resolver fixedLanguage
		wired    bool
		want     string
	}{
		{"english agency", "en", true, "en"},
		{"french agency", "fr", true, "fr"},
		{"unsupported language", "es", true, "fr"},
		{"unset language", "", true, "fr"},
		{"no resolver", "", false, "fr"},
	}
	for _, c := range cases {
		s := &OwnerStatementService{}
		if c.wired {
			s.SetTenantLanguageResolver(c.resolver)
		}
		if got := s.statementDocumentLanguage(context.Background(), domain.NewID()); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
