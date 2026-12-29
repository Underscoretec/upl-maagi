package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// expense_links.go — property tax redesign P0.4e. Before the tax files, an agency paid an owner's property tax as an
// owner expense (imported from the owners' statements, or entered by hand). Such an expense names the owner but not
// always the property, and no tax file counts it. Linking it to the owner's tax file makes it the file's payment
// (source expense), spread over its instalments in due date order; what they do not take waits on the link until
// instalments exist (the notice is recorded) or have room.

// PaymentSourceExpense is the source of the payments a linked expense writes (tax.tax_payments.source).
const PaymentSourceExpense = "expense"

// Kinds of expense link: the expense pays a tax file, or an earlier year already covered by the DGI account
// statement (no tax file, no payment written).
const (
	ExpenseLinkTaxFile     = "tax_file"
	ExpenseLinkEarlierYear = "earlier_year"
)

// Origins of an expense link.
const (
	ExpenseLinkManual    = "manual"    // the agency chose the tax file
	ExpenseLinkSuggested = "suggested" // the agency accepted the suggested tax file
)

// Why a tax file is suggested for an expense, or why none is.
const (
	SuggestSingleFile     = "single_file"     // the owner's only open tax file of the year
	SuggestSingleProperty = "single_property" // the owner has a single property and one open tax file of the year covers it
	SuggestNoTaxFile      = "no_tax_file"     // the owner has no open tax file of the year
	SuggestChoose         = "choose"          // several tax files fit: the agency chooses
)

// Error codes of expense links.
const (
	ErrCodeExpenseLinkNotFound        = "tax.expense_link.not_found"
	ErrCodeExpenseLinkExpenseNotFound = "tax.expense_link.expense_not_found"
	ErrCodeExpenseLinkAlreadyLinked   = "tax.expense_link.already_linked"
	ErrCodeExpenseLinkFileRequired    = "tax.expense_link.file_required"
	ErrCodeExpenseLinkInvalidFile     = "tax.expense_link.invalid_file"
	// ErrCodeExpenseLinksNotApplied is a warning of POST /tax/notices: linked expenses could not pay the instalments
	// yet (they are applied the next time the tax file's instalments change or an expense is linked to it).
	ErrCodeExpenseLinksNotApplied = "tax.expense_links.not_applied"
)

// OwnerTaxFile is one of an owner's tax files, as an expense can be linked to it.
type OwnerTaxFile struct {
	ID          domain.ID
	OwnerID     domain.ID
	FiscalYear  int
	Open        bool
	AssetLabel  string
	PropertyIDs []domain.ID
}

// SuggestTaxFile picks the tax file an expense of the owner paid in year goes to: the owner's only open tax file of
// the year, else, when the owner has a single property, the only open tax file of the year that covers it. Files are
// the owner's; properties the owner's properties.
func SuggestTaxFile(year int, files []OwnerTaxFile, properties []domain.ID) (*OwnerTaxFile, string) {
	var ofYear []OwnerTaxFile
	for _, f := range files {
		if f.Open && f.FiscalYear == year {
			ofYear = append(ofYear, f)
		}
	}
	switch {
	case len(ofYear) == 0:
		return nil, SuggestNoTaxFile
	case len(ofYear) == 1:
		f := ofYear[0]
		return &f, SuggestSingleFile
	}
	if len(properties) == 1 {
		var covering []OwnerTaxFile
		for _, f := range ofYear {
			for _, p := range f.PropertyIDs {
				if p == properties[0] {
					covering = append(covering, f)
					break
				}
			}
		}
		if len(covering) == 1 {
			f := covering[0]
			return &f, SuggestSingleProperty
		}
	}
	return nil, SuggestChoose
}

// ExpenseYear is the year of the statement an expense was paid on. The imported expense carries only that date, so
// it may have paid that year or the year before (an instalment collected in October 2025 can sit on a January 2026
// statement): the agency confirms which.
func ExpenseYear(paidOn time.Time) int { return paidOn.UTC().Year() }

// ExpenseYears are the fiscal years an expense can pay: its statement's year and the year before.
func ExpenseYears(paidOn time.Time) []int {
	y := ExpenseYear(paidOn)
	return []int{y, y - 1}
}
