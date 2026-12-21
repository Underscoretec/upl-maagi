package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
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

	pool        *pgxpool.Pool
	outboxStore *outbox.OutboxStore
}

// NewConsolidatedTaxStore builds the store over the RLS-subject pgx pool (all tax repos are now
// sqlc/pgx), the consolidated tax repository, and the outbox store.
func NewConsolidatedTaxStore(pool *pgxpool.Pool, taxRepo *ConsolidatedTaxRepository, outboxStore *outbox.OutboxStore) *ConsolidatedTaxStore {
	return &ConsolidatedTaxStore{
		Tax:             taxRepo,
		Declaration:     NewSqlcTaxDeclarationRepository(pool),
		Installment:     NewSqlcTaxInstallmentRepository(pool),
		Payment:         NewSqlcTaxPaymentRepository(pool),
		Notice:          NewSqlcTaxNoticeRepository(pool),
		LegalProceeding: NewSqlcTaxLegalProceedingRepository(pool),
		pool:            pool,
		outboxStore:     outboxStore,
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

// MarkInstallmentsDue transitions the given installments to "due" and flushes their events to the
// outbox. The Phase-6 sweeper feeds this a CROSS-TENANT batch, so the work is grouped by tenant
// and each tenant's installments + events commit in one RunInTenantTx (app_user role; FORCE RLS
// requires the tenant GUC). One tenant failing does not roll back the others — the sweeper is a
// best-effort background job.
func (s *ConsolidatedTaxStore) MarkInstallmentsDue(ctx context.Context, transitioned []*domain.TaxInstallment, events []sharedDomain.DomainEvent) error {
	instByTenant := make(map[string][]*domain.TaxInstallment)
	for _, inst := range transitioned {
		t := inst.TenantID.String()
		instByTenant[t] = append(instByTenant[t], inst)
	}
	evByTenant := make(map[string][]sharedDomain.DomainEvent)
	for _, ev := range events {
		t := ev.GetTenantID().String()
		evByTenant[t] = append(evByTenant[t], ev)
	}

	for tenant, insts := range instByTenant {
		insts, evs := insts, evByTenant[tenant]
		if err := database.RunInTenantTx(ctx, s.pool, tenant, database.RoleAppUser,
			func(ctx context.Context, _ pgx.Tx) error {
				for _, inst := range insts {
					if err := s.Installment.Update(ctx, inst); err != nil {
						return fmt.Errorf("failed to update installment %s: %w", inst.ID, err)
					}
				}
				for _, event := range evs {
					if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
						return fmt.Errorf("failed to save TaxInstallmentDueEvent to outbox: %w", err)
					}
				}
				return nil
			}); err != nil {
			return err
		}
	}
	return nil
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
	if ownerType == "company" || ownerType == "joint_tenancy" {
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
				SELECT COALESCE(CASE WHEN COALESCE(NULLIF(owner_type,''),'individual') = 'individual' THEN NULLIF(salutation,'') END, '')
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

// FindPendingInstallmentsDueWithin returns every pending installment (all tenants) due within the
// next withinDays days. Cross-tenant SECURITY DEFINER read under RunInSystemTx (see the installment
// repository).
func (s *ConsolidatedTaxStore) FindPendingInstallmentsDueWithin(ctx context.Context, withinDays int) ([]*domain.TaxInstallment, error) {
	return s.Installment.FindPendingDueWithin(ctx, withinDays)
}

// FindPropertyTaxAccountsByIDsCrossTenant loads the owner tax registrations
// (tax.property_tax_accounts — the table tax.tax_installments.tax_account_id references) for the
// given ids WITHOUT tenant scoping, for the background installment-due sweeper. Reads via the
// SECURITY DEFINER function tax.list_property_tax_accounts_by_ids under RunInSystemTx (FORCE RLS,
// no tenant in scope) — no Bypass-RLS pool. Ids that do not resolve are simply absent from the map.
func (s *ConsolidatedTaxStore) FindPropertyTaxAccountsByIDsCrossTenant(ctx context.Context, ids []sharedDomain.ID) (map[sharedDomain.ID]*domain.PropertyTaxAccount, error) {
	out := make(map[sharedDomain.ID]*domain.PropertyTaxAccount, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	pgIDs := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pgIDs = append(pgIDs, idToPgUUID(id))
	}
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyTaxAccountsByIDs(ctx, pgIDs)
		if err != nil {
			return err
		}
		for _, acct := range rowsToPropertyTaxAccounts(rows) {
			out[acct.ID] = acct
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
