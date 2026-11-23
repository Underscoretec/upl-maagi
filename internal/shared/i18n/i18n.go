// Package i18n provides backend internationalization using go-i18n.
//
// Usage:
//
//	i18n.Init()  // call once at startup
//	msg := i18n.T("fr", "RentLineItemDescription", map[string]interface{}{"Month": "Avr 2026"})
//	msg := i18n.TPlural("fr", "ReminderSubjectDue", 3, map[string]interface{}{"Count": 3})
package i18n

import (
	"embed"
	"fmt"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed messages/*.toml
var messageFiles embed.FS

var bundle *i18n.Bundle

// Init initializes the i18n bundle with embedded message files.
// Call once at application startup.
func Init() {
	bundle = i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	// Load embedded message files
	entries, err := messageFiles.ReadDir("messages")
	if err != nil {
		panic(fmt.Sprintf("i18n: failed to read embedded message files: %v", err))
	}
	for _, entry := range entries {
		data, readErr := messageFiles.ReadFile("messages/" + entry.Name())
		if readErr != nil {
			panic(fmt.Sprintf("i18n: failed to read %s: %v", entry.Name(), readErr))
		}
		bundle.MustParseMessageFileBytes(data, entry.Name())
	}
}

// T translates a message key for the given locale with template data.
// Returns the message ID as fallback if the key is not found.
func T(lang string, messageID string, data map[string]interface{}) string {
	if bundle == nil {
		return messageID
	}
	localizer := i18n.NewLocalizer(bundle, lang, "en")
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: data,
	})
	if err != nil {
		return messageID
	}
	return msg
}

// TPlural translates a message key with plural support.
// The count determines which plural form is used (one vs other).
func TPlural(lang string, messageID string, count int, data map[string]interface{}) string {
	if bundle == nil {
		return messageID
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	data["Count"] = count

	localizer := i18n.NewLocalizer(bundle, lang, "en")
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		PluralCount:  count,
		TemplateData: data,
	})
	if err != nil {
		return messageID
	}
	return msg
}

// LangFromAcceptHeader extracts the primary language tag from an
// Accept-Language header value (e.g. "fr-FR,fr;q=0.9,en;q=0.8" → "fr").
// Returns "en" when the header is empty or the primary tag is unknown.
// Only "en" and "fr" are supported; anything else falls back to "en".
func LangFromAcceptHeader(header string) string {
	if header == "" {
		return "en"
	}
	// Grab the first language tag (before the first comma or semicolon)
	tag := header
	if i := len(tag); i > 0 {
		for _, sep := range []byte{',', ';'} {
			for j := 0; j < len(tag); j++ {
				if tag[j] == sep {
					tag = tag[:j]
					break
				}
			}
		}
	}
	// Normalise: "fr-FR" → "fr"
	if len(tag) >= 2 {
		tag = tag[:2]
	}
	switch tag {
	case "fr":
		return "fr"
	default:
		return "en"
	}
}

// ResolveLanguage returns the first non-empty language from the chain.
// Priority: explicit > user preference > tenant default > "en".
func ResolveLanguage(explicit, userLang, tenantLang string) string {
	for _, lang := range []string{explicit, userLang, tenantLang} {
		if lang != "" {
			return lang
		}
	}
	return "en"
}

// FormatMonthYear formats a time as "Mon YYYY" in the given locale.
// Example: FormatMonthYear(time.Date(2026,4,1,...), "fr") → "Avr 2026"
func FormatMonthYear(t time.Time, lang string) string {
	monthKey := monthKeys[t.Month()]
	monthName := T(lang, monthKey, nil)
	return fmt.Sprintf("%s %d", monthName, t.Year())
}

// FormatMonthOnly formats just the month name in the given locale.
func FormatMonthOnly(t time.Time, lang string) string {
	monthKey := monthKeys[t.Month()]
	return T(lang, monthKey, nil)
}

// FormatDate formats a date as "Month Day, Year" in the given locale.
// English: "January 2, 2026" → "January 2, 2026"
// French:  "January 2, 2026" → "2 Janvier 2026"
func FormatDate(t time.Time, lang string) string {
	monthKey := monthFullKeys[t.Month()]
	monthName := T(lang, monthKey, nil)
	if lang == "fr" {
		return fmt.Sprintf("%d %s %d", t.Day(), monthName, t.Year())
	}
	return fmt.Sprintf("%s %d, %d", monthName, t.Day(), t.Year())
}

// FormatDateTime formats a date+time in the given locale.
// English: "January 2, 2026 15:04:05"
// French:  "2 Janvier 2026 15:04:05"
func FormatDateTime(t time.Time, lang string) string {
	return fmt.Sprintf("%s %s", FormatDate(t, lang), t.Format("15:04:05"))
}

var monthKeys = map[time.Month]string{
	time.January:   "MonthJan",
	time.February:  "MonthFeb",
	time.March:     "MonthMar",
	time.April:     "MonthApr",
	time.May:       "MonthMay",
	time.June:      "MonthJun",
	time.July:      "MonthJul",
	time.August:    "MonthAug",
	time.September: "MonthSep",
	time.October:   "MonthOct",
	time.November:  "MonthNov",
	time.December:  "MonthDec",
}

var monthFullKeys = map[time.Month]string{
	time.January:   "MonthFullJan",
	time.February:  "MonthFullFeb",
	time.March:     "MonthFullMar",
	time.April:     "MonthFullApr",
	time.May:       "MonthFullMay",
	time.June:      "MonthFullJun",
	time.July:      "MonthFullJul",
	time.August:    "MonthFullAug",
	time.September: "MonthFullSep",
	time.October:   "MonthFullOct",
	time.November:  "MonthFullNov",
	time.December:  "MonthFullDec",
}
