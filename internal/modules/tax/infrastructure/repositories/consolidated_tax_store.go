package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ConsolidatedTaxStore bundles the gorm repositories, transactional
// write-with-outbox units of work, and a couple of cross-schema raw reads that
// ConsolidatedTaxService needs. Housing all of this in infrastructure keeps the
// application service free of a persistence driver: the service holds only this
// store and calls its exported repositories for ctx-only reads/writes and its
// methods below for the transactional and raw-SQL paths.
type ConsolidatedTaxStore struct {
	Tax             *ConsolidatedTaxRepository
	Declaration     *SqlcTaxDeclarationRepository
	Installment     *SqlcTaxInstallmentRepository
	Payment         interfaces.TaxPaymentRepository
	Notice          *SqlcTaxNoticeRepository
	LegalProceeding *SqlcTaxLegalProceedingRepository
	// InstallmentPayment records the payments applied to an instalment and recomputes what it is paid.
	InstallmentPayment *SqlcInstallmentPaymentRepository

	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

// NewConsolidatedTaxStore builds the store over the RLS-subject pgx pool (all tax repos are now
// sqlc/pgx), the consolidated tax repository, and the outbox store.
func NewConsolidatedTaxStore(pool *pgxpool.Pool, taxRepo *ConsolidatedTaxRepository, outboxStore *outbox.OutboxStore) *ConsolidatedTaxStore {
	return &ConsolidatedTaxStore{
		Tax:                taxRepo,
		Declaration:        NewSqlcTaxDeclarationRepository(pool),
		Installment:        NewSqlcTaxInstallmentRepository(pool),
		Payment:            NewSqlcTaxPaymentRepository(pool),
		Notice:             NewSqlcTaxNoticeRepository(pool),
		LegalProceeding:    NewSqlcTaxLegalProceedingRepository(pool),
		InstallmentPayment: NewSqlcInstallmentPaymentRepository(pool),
		pool:               pool,
		outboxStore:        outboxStore,
	}
}

// CreateTaxAccountWithEvents saves a tax account and flushes its pending domain events to the
// outbox atomically. The write + the outbox inserts share ONE pgx tx (RunInTenantTx): the
// repository's InTenantTx and SaveEventCtx both enlist in the ambient tx carried in ctx — unlike
// the prior GORM path, where the account write ran on its own autocommit connection outside the
// outbox tx.
func (s *ConsolidatedTaxStore) CreateTaxAccountWithEvents(ctx context.Context, account *domain.TaxAccount) error {
	return database.RunInTenantTx(ctx, s.pool, account.TenantID.String(), role(ctx),
		func(ctx context.Context, _ pgx.Tx) error {
			if err := s.Tax.CreateTaxAccount(ctx, account); err != nil {
				return err
			}
			for _, event := range account.GetEvents() {
				if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
					return fmt.Errorf("failed to save event to outbox: %w", err)
				}
			}
			account.ClearEvents()
			return nil
		})
}

// UpdateTaxAccountWithEvent updates a tax account and flushes an event to the outbox atomically.
func (s *ConsolidatedTaxStore) UpdateTaxAccountWithEvent(ctx context.Context, account *domain.TaxAccount, event sharedDomain.DomainEvent) error {
	return database.RunInTenantTx(ctx, s.pool, account.TenantID.String(), role(ctx),
		func(ctx context.Context, _ pgx.Tx) error {
			if err := s.Tax.UpdateTaxAccount(ctx, account); err != nil {
				return err
			}
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		})
}

// CreateAssessmentWithEvent saves a property tax assessment and flushes an event to the outbox atomically.
func (s *ConsolidatedTaxStore) CreateAssessmentWithEvent(ctx context.Context, assessment *domain.PropertyTaxAssessment, event sharedDomain.DomainEvent) error {
	return database.RunInTenantTx(ctx, s.pool, assessment.TenantID.String(), role(ctx),
		func(ctx context.Context, _ pgx.Tx) error {
			if err := s.Tax.CreatePropertyTaxAssessment(ctx, assessment); err != nil {
				return err
			}
			if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
			return nil
		})
}

// LookupOwnerName resolves an owner's display name by owner code ("" when not
// found), used to enrich statement/report output. Tenant-scoped read on owner.owners
// (FORCE RLS) via InTenantTx.
func (s *ConsolidatedTaxStore) LookupOwnerName(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	var firstName, lastName, companyName, ownerType string
	err := database.InTenantTx(ctx, s.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(company_name, ''), owner_type
				FROM owner.owners WHERE tenant_id = $1 AND owner_code = $2`,
				tenantID.String(), ownerCode).Scan(&firstName, &lastName, &companyName, &ownerType)
		})
	if err != nil {
		return ""
	}
	if sharedDomain.IsOrganizationCategory(ownerType) {
		if companyName != "" {
			return companyName
		}
	}
	name := firstName
	if lastName != "" {
		if name != "" {
			name += " "
		}
		name += lastName
	}
	return name
}

// LookupOwnerSalutation returns the owner's title code when the owner is an individual;
// empty for a company or any other non-individual, or when not found.
func (s *ConsolidatedTaxStore) LookupOwnerSalutation(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	var salutation string
	err := database.InTenantTx(ctx, s.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(CASE WHEN COALESCE(NULLIF(owner_type,''),'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(salutation,'') END, '')
				FROM owner.owners WHERE tenant_id = $1 AND owner_code = $2`,
				tenantID.String(), ownerCode).Scan(&salutation)
		})
	if err != nil {
		return ""
	}
	return salutation
}

// LookupPropertyName resolves a property title by ID ("" when not found). Tenant-scoped
// read on property.properties (FORCE RLS) via InTenantTx.
func (s *ConsolidatedTaxStore) LookupPropertyName(ctx context.Context, tenantID sharedDomain.ID, propertyID sharedDomain.ID) string {
	var title string
	err := database.InTenantTx(ctx, s.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(title, '') FROM property.properties WHERE tenant_id = $1 AND id = $2`,
				tenantID.String(), propertyID.String()).Scan(&title)
		})
	if err != nil {
		return ""
	}
	return title
}

