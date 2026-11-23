package repositories

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestExpenseRepository_ImplementsInterface is a compile-time-shaped guard:
// ExpenseRepository is GORM-free (Phase B — Bundle 3) — the only constructor
// argument is the sqlc pilot pgx pool, and a nil pool is enough to prove
// interface conformance without a live database. Real behavioural coverage
// (RLS, tenant scoping, round-trip Create/Update/Delete, status transitions)
// lives in internal/shared/integration_tests/sqlc_pilot/expense_read_test.go
// and internal/modules/financial/integration_tests (Wave6/Expense tests).
func TestExpenseRepository_ImplementsInterface(t *testing.T) {
	var _ domain.ExpenseRepository = NewExpenseRepository(nil)
}
