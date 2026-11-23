package routes

import (
	"context"

	ownerApplication "maagi/internal/modules/owner/application"
	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerRepositoryAdapter adapts the domain repository to the import service interface
type OwnerRepositoryAdapter struct {
	repo ownerDomain.OwnerRepository
}

func NewOwnerRepositoryAdapter(repo ownerDomain.OwnerRepository) ownerApplication.OwnerRepository {
	return &OwnerRepositoryAdapter{repo: repo}
}

func (a *OwnerRepositoryAdapter) Save(ctx context.Context, owner *ownerDomain.Owner) error {
	return a.repo.Create(ctx, owner)
}

func (a *OwnerRepositoryAdapter) FindByEmail(ctx context.Context, email string, tenantID domain.ID) (*ownerDomain.Owner, error) {
	return a.repo.GetByEmail(ctx, tenantID, email)
}

func (a *OwnerRepositoryAdapter) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	return a.repo.Update(ctx, owner)
}

// BankAccountRepositoryAdapter adapts the bank account repository to the import service interface
type BankAccountRepositoryAdapter struct {
	repo ownerInterfaces.BankAccountRepository
}

func NewBankAccountRepositoryAdapter(repo ownerInterfaces.BankAccountRepository) ownerApplication.BankAccountRepository {
	return &BankAccountRepositoryAdapter{repo: repo}
}

func (a *BankAccountRepositoryAdapter) Save(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	return a.repo.Create(ctx, account)
}

func (a *BankAccountRepositoryAdapter) FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	return a.repo.FindByOwner(ctx, ownerID)
}
