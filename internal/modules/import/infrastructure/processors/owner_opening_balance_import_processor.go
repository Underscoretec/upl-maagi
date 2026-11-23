package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// owner_opening_balance_import_processor.go — the OWNER PartyOpeningBalanceStrategy for the
// generic OpeningBalanceImportProcessor, mirroring the renter strategy. It seeds each owner's
// pre-window net balance from the A2 "solde propriétaires" file: a positive balance (owner owes
// the agency) posts an owner-account DEBIT; a negative balance (agency owes the owner) posts an
// owner-account CREDIT — both through OwnerAccountService (the sole owner_accounts.balance
// authority) via the OwnerOpeningBalanceSeeder port.
// See docs/proposals/agency/bulk-import/legacy-migration/owner-opening-balances-import.md.

// OwnerOpeningBalanceSeeder posts a pre-window owner opening balance to the owner's financial
// account. credit=true (agency owes owner) increases the balance; credit=false (owner owes
// agency) decreases it. Implemented in bootstrap over OwnerAccountService.PostCredit/PostDebit
// (category="opening_balance", source_type="owner_opening_balance"), idempotent on sourceRef.
type OwnerOpeningBalanceSeeder interface {
	SeedOwnerOpeningBalance(ctx context.Context, tenantID, by, ownerID domain.ID, amount domain.Money, credit bool, occurredAt time.Time, sourceRef string) error
}

// ownerLegacyResolution is the server-side legacy_owner_id → owner-UUID resolution for this
// importer (no export/bundle): it prefetches the tenant's legacy maps once per job and resolves
// legacy_owner_id via owners.metadata->>'legacy_owner_id'. Parallel to legacyLeaseResolution.
type ownerLegacyResolution struct {
	resolver legacyEntityPrefetcher
	maps     *resolvers.LegacyEntityMaps
}

func (l *ownerLegacyResolution) setResolver(r legacyEntityPrefetcher) { l.resolver = r }

func (l *ownerLegacyResolution) prefetch(ctx context.Context, job *importDomain.ImportJob, label string) error {
	l.maps = nil
	if l.resolver == nil || job == nil {
		return nil
	}
	maps, err := l.resolver.Prefetch(ctx, job.TenantID)
	if err != nil {
		return fmt.Errorf("prefetch legacy entity maps: %w", err)
	}
	l.maps = maps
	if len(maps.Duplicates) > 0 {
		fmt.Printf("WARN: %s import — %d ambiguous legacy id(s) dropped from resolution (rows referencing them will fail): %+v\n",
			label, len(maps.Duplicates), maps.Duplicates)
	}
	return nil
}

// ownerOpeningBalanceStrategy resolves the owner (by legacy_owner_id server-side, or owner_code/
// owner_email) and posts the sign-routed opening balance via the seeder.
type ownerOpeningBalanceStrategy struct {
	seeder OwnerOpeningBalanceSeeder
	// resolveOwner is the fallback owner lookup by owner_code / owner_email (UUID-or-code-or-email),
	// mirroring the disbursement importer's resolver. nil disables the non-legacy path.
	resolveOwner func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error)
	legacy       ownerLegacyResolution
}

// setLegacyResolver + prefetchLegacy satisfy the generic processor's optional legacy hooks.
func (s *ownerOpeningBalanceStrategy) setLegacyResolver(r legacyEntityPrefetcher) {
	s.legacy.setResolver(r)
}
func (s *ownerOpeningBalanceStrategy) prefetchLegacy(ctx context.Context, job *importDomain.ImportJob) error {
	return s.legacy.prefetch(ctx, job, "owner-opening-balance")
}

// NewOwnerOpeningBalanceImportProcessor builds the generic opening-balance processor wired with
// the owner strategy. resolveOwner is the by-code/email fallback (may be nil for legacy-only).
func NewOwnerOpeningBalanceImportProcessor(
	seeder OwnerOpeningBalanceSeeder,
	resolveOwner func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error),
) *OpeningBalanceImportProcessor {
	return NewOpeningBalanceImportProcessor(&ownerOpeningBalanceStrategy{
		seeder:       seeder,
		resolveOwner: resolveOwner,
	})
}

func (s *ownerOpeningBalanceStrategy) EntityType() importDomain.EntityType {
	return importDomain.EntityTypeOwnerOpeningBalances
}

func (s *ownerOpeningBalanceStrategy) DisplayName() string { return "Owner Opening Balances" }

func (s *ownerOpeningBalanceStrategy) Description() string {
	return "Seed each owner's pre-window net balance (A2 solde propriétaires). Positive → owner owes the agency (owner-account debit); negative → the agency owes the owner (owner-account credit). Run AFTER owner disbursements."
}

func (s *ownerOpeningBalanceStrategy) PartyFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{Name: "owner_code", DisplayName: "Owner Code", Required: false, DataType: "string", Description: "Owner code. At least one of owner_code / owner_email / legacy_owner_id is required.", Example: "OWN-0042"},
		{Name: "owner_email", DisplayName: "Owner Email", Required: false, DataType: "string", Description: "Owner email (deprecated; prefer owner_code or legacy_owner_id).", Example: "owner@example.com"},
		{Name: "legacy_owner_id", DisplayName: "Owner (legacy id)", Required: false, DataType: "string", Description: "Legacy owner id (source idpro); resolved server-side.", Example: "42"},
	}
}

func (s *ownerOpeningBalanceStrategy) ValidatePartyRef(record map[string]string) []importDomain.ValidationError {
	if strings.TrimSpace(record["owner_code"]) == "" &&
		strings.TrimSpace(record["owner_email"]) == "" &&
		strings.TrimSpace(record["legacy_owner_id"]) == "" {
		return []importDomain.ValidationError{{Column: "owner_code", Message: "one of owner_code / owner_email / legacy_owner_id is required"}}
	}
	return nil
}

// ResolveParty maps the row to an owner: legacy_owner_id (server-side) wins; else owner_code /
// owner_email via the fallback resolver. A legacy_owner_id present but unresolved is a hard error
// (never a silent fall-through to a possibly-wrong owner).
func (s *ownerOpeningBalanceStrategy) ResolveParty(ctx context.Context, tenantID domain.ID, record map[string]string) (OpeningBalanceParty, error) {
	if legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"]); legacyOwnerID != "" && s.legacy.maps != nil {
		id, ok := s.legacy.maps.ResolveOwner(legacyOwnerID)
		if !ok {
			return OpeningBalanceParty{}, fmt.Errorf("legacy_owner_id %q did not resolve to an owner", legacyOwnerID)
		}
		return OpeningBalanceParty{ID: id}, nil
	}
	identifier := strings.TrimSpace(record["owner_code"])
	if identifier == "" {
		identifier = strings.TrimSpace(record["owner_email"])
	}
	if identifier == "" || s.resolveOwner == nil {
		return OpeningBalanceParty{}, fmt.Errorf("owner could not be resolved (no legacy_owner_id match and no owner_code/owner_email)")
	}
	ownerID, err := s.resolveOwner(ctx, tenantID, identifier)
	if err != nil || ownerID == nil {
		return OpeningBalanceParty{}, fmt.Errorf("owner %q not found: %v", identifier, err)
	}
	return OpeningBalanceParty{ID: *ownerID}, nil
}

func (s *ownerOpeningBalanceStrategy) CorrelationRef(record map[string]string, party OpeningBalanceParty) string {
	if ref := strings.TrimSpace(record["legacy_owner_id"]); ref != "" {
		return ref
	}
	return party.ID.String()
}

func (s *ownerOpeningBalanceStrategy) ReadOptions(_ *importDomain.ImportJob) {}

// SeedObligation handles a positive balance (owner owes the agency) → owner-account debit.
func (s *ownerOpeningBalanceStrategy) SeedObligation(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error) {
	return s.post(ctx, in, false)
}

// SeedCredit handles a negative balance (the agency owes the owner) → owner-account credit.
func (s *ownerOpeningBalanceStrategy) SeedCredit(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error) {
	return s.post(ctx, in, true)
}

func (s *ownerOpeningBalanceStrategy) post(ctx context.Context, in OpeningBalanceSeed, credit bool) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}
	if s.seeder == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorUnknown, "owner opening-balance seeder not wired"),
		}
		return result, nil
	}
	amount, _ := domain.NewMoney(float64(in.Amount), in.Currency)

	if in.Options.DryRun {
		result.Success, result.Action = true, importDomain.ImportActionCreated
		result.WouldCreate = map[string]interface{}{"entity": "owner_opening_balance", "owner_id": in.Party.ID.String(), "amount": in.Amount, "credit": credit}
		return result, nil
	}

	if err := s.seeder.SeedOwnerOpeningBalance(ctx, in.TenantID, in.UserID, in.Party.ID, amount, credit, in.AsOf, "owner-opening-balance-"+in.Ref); err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to seed owner opening balance: %v", err)),
		}
		return result, nil
	}
	result.Success, result.Action = true, importDomain.ImportActionCreated
	id := in.Party.ID
	result.EntityID = &id
	return result, nil
}
