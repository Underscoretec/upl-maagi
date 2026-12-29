package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// TaxExpense is a paid property tax expense borne by an owner (P0.4e), with its link when it has one.
type TaxExpense struct {
	ExpenseID       domain.ID
	OwnerID         domain.ID
	OwnerName       string
	OwnerSalutation string
	Description     string
	Amount          int64
	Currency        string
	PaidOn          time.Time
	// PaidWithAdvance: an advance to the owner funded the payment (recovered from rent on its own).
	PaidWithAdvance bool
	Link            *ExpenseLinkView
}

// ExpenseLinkView is an active link of an expense to a tax file, with what it applied to the file's instalments.
type ExpenseLinkView struct {
	ID         domain.ID
	Kind       string    // tax_file, earlier_year
	DossierID  domain.ID // empty for earlier_year
	FiscalYear int
	AssetLabel string
	Origin     string
	Applied    int64
}

// ExpenseLink is a link of an expense to a tax file.
type ExpenseLink struct {
	ID        domain.ID
	TenantID  domain.ID
	ExpenseID domain.ID
	Kind      string    // tax_file, earlier_year
	DossierID domain.ID // empty for earlier_year
	OwnerID   domain.ID
	Amount    int64
	Currency  string
	PaidOn    time.Time
	Origin    string
	Status    string
	CreatedBy domain.ID
}

// PendingExpenseLink is an active link of a tax file with what it applied so far.
type PendingExpenseLink struct {
	ID        domain.ID
	ExpenseID domain.ID
	Amount    int64
	Currency  string
	PaidOn    time.Time
	Applied   int64
}

// ExpenseLinkRepository stores expense links and reads what linking needs. Every method joins the caller's
// transaction.
type ExpenseLinkRepository interface {
	// TaxExpenses lists the agency's paid property tax expenses borne by owners, optionally of one owner or one expense.
	TaxExpenses(ctx context.Context, tenantID domain.ID, ownerID, expenseID *domain.ID) ([]TaxExpense, error)
	// OwnerTaxFiles lists the owners' tax files.
	OwnerTaxFiles(ctx context.Context, tenantID domain.ID, ownerIDs []domain.ID) ([]taxDomain.OwnerTaxFile, error)
	// OwnerProperties lists each owner's properties.
	OwnerProperties(ctx context.Context, tenantID domain.ID, ownerIDs []domain.ID) (map[domain.ID][]domain.ID, error)
	// LegacyInstalmentsWithoutFile counts open instalments of the old model that have no tax file.
	LegacyInstalmentsWithoutFile(ctx context.Context, tenantID domain.ID) (int64, error)
	// Insert stores a link; false when the expense already has an active link.
	Insert(ctx context.Context, l *ExpenseLink) (bool, error)
	// Get returns a link, nil when not found.
	Get(ctx context.Context, tenantID, id domain.ID) (*ExpenseLink, error)
	// Lock locks an active link; false when it is not active.
	Lock(ctx context.Context, tenantID, id domain.ID) (bool, error)
	// Pending lists a tax file's active links, locked, oldest payment first.
	Pending(ctx context.Context, tenantID, dossierID domain.ID) ([]PendingExpenseLink, error)
	// SetUnlinked ends an active link.
	SetUnlinked(ctx context.Context, tenantID, id, by domain.ID) error
}
