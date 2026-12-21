package domain

import "strings"

// Salutation codes (civilité). A party stores one of these language-neutral codes;
// documents print them per document language (SalutationLabel). Empty means none.
const (
	SalutationMr   = "mr"
	SalutationMrs  = "mrs"
	SalutationMiss = "miss"
	SalutationDr   = "dr"
	SalutationMe   = "me"
	SalutationPr   = "pr"
)

// ErrCodeInvalidSalutation is the API error code returned for an unknown
// salutation code; the frontend localizes it.
const ErrCodeInvalidSalutation = "invalid_salutation"

// salutationInputs maps a normalized file/user input (lower case, no accents, no
// trailing dot) to its code.
var salutationInputs = map[string]string{
	"m": SalutationMr, "monsieur": SalutationMr, "mr": SalutationMr, "mister": SalutationMr,
	"mme": SalutationMrs, "madame": SalutationMrs, "mrs": SalutationMrs,
	"mlle": SalutationMiss, "mademoiselle": SalutationMiss, "miss": SalutationMiss,
	"dr": SalutationDr, "docteur": SalutationDr, "doctor": SalutationDr,
	"me": SalutationMe, "maitre": SalutationMe,
	"pr": SalutationPr, "professeur": SalutationPr, "prof": SalutationPr, "professor": SalutationPr,
}

var salutationAccents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "ô", "o", "ö", "o", "ù", "u", "û", "u", "ü", "u", "ç", "c",
)

// ParseSalutation maps a file or user input ("M.", "Madame", "Mlle", "Maître"...)
// to a salutation code. Case, accents and a trailing dot are ignored. An empty
// input yields ("", true) (no salutation); an unknown value yields ("", false).
func ParseSalutation(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", true
	}
	s = salutationAccents.Replace(strings.ToLower(s))
	s = strings.TrimSpace(strings.TrimRight(s, "."))
	code, ok := salutationInputs[s]
	return code, ok
}

// IsValidSalutationCode reports whether code is one of the stored codes. The empty
// string is valid (no salutation).
func IsValidSalutationCode(code string) bool {
	switch code {
	case "", SalutationMr, SalutationMrs, SalutationMiss, SalutationDr, SalutationMe, SalutationPr:
		return true
	}
	return false
}

var salutationLabelsFR = map[string]string{
	SalutationMr: "M.", SalutationMrs: "Mme", SalutationMiss: "Mlle",
	SalutationDr: "Dr", SalutationMe: "Me", SalutationPr: "Pr",
}

var salutationLabelsEN = map[string]string{
	SalutationMr: "Mr", SalutationMrs: "Mrs", SalutationMiss: "Miss",
	SalutationDr: "Dr", SalutationPr: "Prof.", // "me" has no English form
}

// SalutationLabel renders a salutation code for a document language ("fr" prints
// French forms; any other language prints English). An empty or unknown code, and
// "me" in English, render as "".
func SalutationLabel(code, lang string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "fr") {
		return salutationLabelsFR[code]
	}
	return salutationLabelsEN[code]
}

// SalutationPtr returns the code as a pointer for API responses: nil (JSON null)
// when empty.
func SalutationPtr(code string) *string {
	if code == "" {
		return nil
	}
	return &code
}
