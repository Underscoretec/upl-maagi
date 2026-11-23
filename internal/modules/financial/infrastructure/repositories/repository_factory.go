package repositories

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
)

// RepositoryFactory creates all financial repositories, all backed by the
// dedicated RLS-fenced sqlc/pgx pool (app.PilotPgxPool).
type RepositoryFactory struct {
	pilotPool *pgxpool.Pool
}

// NewRepositoryFactory creates a new repository factory over the always-on
// sqlc/pgx pool.
func NewRepositoryFactory(pilotPool *pgxpool.Pool) *RepositoryFactory {
	return &RepositoryFactory{pilotPool: pilotPool}
}

// CreateInvoiceRepository creates an invoice repository. Invoice is fully
// off GORM (Phase B, Bundle 4) — it takes only the pgx pilot pool, which must
// be non-nil in production.
func (f *RepositoryFactory) CreateInvoiceRepository() domain.InvoiceRepository {
	return NewInvoiceRepository(f.pilotPool)
}

// CreatePaymentRepository creates a payment repository
func (f *RepositoryFactory) CreatePaymentRepository() domain.PaymentRepository {
	return NewPaymentRepository(f.pilotPool)
}

// CreateTransactionRepository creates a transaction repository
func (f *RepositoryFactory) CreateTransactionRepository() domain.TransactionRepository {
	return NewTransactionRepository(f.pilotPool)
}

// CreateCommissionRepository creates a commission repository
func (f *RepositoryFactory) CreateCommissionRepository() domain.CommissionRepository {
	return NewCommissionRepository(f.pilotPool)
}

// CreateRevenueRepository creates a revenue repository.
// Phase B: revenue is GORM-free — pgx pool only (no db param).
func (f *RepositoryFactory) CreateRevenueRepository() domain.RevenueRepository {
	return NewRevenueRepository(f.pilotPool)
}

// CreateRecurringScheduleRepository creates a recurring schedule repository.
// Phase B: recurring invoice schedule is GORM-free — pgx pool only (no db param).
func (f *RepositoryFactory) CreateRecurringScheduleRepository() domain.RecurringInvoiceScheduleRepository {
	return NewRecurringScheduleRepository(f.pilotPool)
}

// CreateRenterAccountRepository creates a renter account repository
func (f *RepositoryFactory) CreateRenterAccountRepository() domain.RenterAccountRepository {
	return NewRenterAccountRepository(f.pilotPool)
}

// CreateOwnerAccountRepository creates an owner account repository
func (f *RepositoryFactory) CreateOwnerAccountRepository() domain.OwnerAccountRepository {
	return NewOwnerAccountRepository(f.pilotPool)
}

// CreateLedgerRepository creates a ledger repository
func (f *RepositoryFactory) CreateLedgerRepository() domain.LedgerRepository {
	return NewLedgerRepository(f.pilotPool)
}

// CreateAgencyAccountRepository creates an agency account repository
func (f *RepositoryFactory) CreateAgencyAccountRepository() domain.AgencyAccountRepository {
	return NewAgencyAccountRepository(f.pilotPool)
}

// CreateAllRepositories creates all repositories at once
func (f *RepositoryFactory) CreateAllRepositories() (
	domain.InvoiceRepository,
	domain.PaymentRepository,
	domain.TransactionRepository,
	domain.CommissionRepository,
	domain.RevenueRepository,
) {
	return f.CreateInvoiceRepository(),
		f.CreatePaymentRepository(),
		f.CreateTransactionRepository(),
		f.CreateCommissionRepository(),
		f.CreateRevenueRepository()
}
