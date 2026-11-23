package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// OpeningBalanceCreditSeeder seeds a party's pre-window standing credit on the
// trust ledger (agency cash + agency renter_credit) AND in the per-client detail
// (renter_credit_entries), idempotently. Implemented in bootstrap over the
// renter-credit repo + the ledger service. See renter-credit-lifecycle.md.
type OpeningBalanceCreditSeeder interface {
	SeedRenterOpeningCredit(ctx context.Context, tenantID, by, clientID domain.ID, amount domain.Money, occurredAt time.Time, sourceRef string) error
}

// renterOpeningBalanceStrategy is the renter PartyOpeningBalanceStrategy: a
// positive balance (renter owes) becomes an opening-balance arrears invoice; a
// negative balance (agency owes the renter) becomes an on-ledger renter credit.
type renterOpeningBalanceStrategy struct {
	writer   LegacyInvoiceWriter
	resolver InvoiceClientResolver
	seeder   OpeningBalanceCreditSeeder

	// legacy provides server-side legacy-id resolution (no export/bundle): when a row carries legacy ids
	// and lease_id is blank, the lease is resolved via the per-job prefetch and passed to the resolver.
	legacy legacyLeaseResolution

	idMode      financialServices.LegacyIDMode
	onCollision financialServices.CollisionPolicy
}

// setLegacyResolver + prefetchLegacy satisfy the generic processor's optional legacy hooks.
func (s *renterOpeningBalanceStrategy) setLegacyResolver(r legacyEntityPrefetcher) {
	s.legacy.setResolver(r)
}
func (s *renterOpeningBalanceStrategy) prefetchLegacy(ctx context.Context, job *importDomain.ImportJob) error {
	return s.legacy.prefetch(ctx, job, "renter-opening-balance")
}

// NewRenterOpeningBalanceImportProcessor builds the generic opening-balance
// processor wired with the renter strategy. Returns the generic processor so the
// registry/bootstrap treat it like any other ImportProcessor.
func NewRenterOpeningBalanceImportProcessor(writer LegacyInvoiceWriter, resolver InvoiceClientResolver, seeder OpeningBalanceCreditSeeder) *OpeningBalanceImportProcessor {
	return NewOpeningBalanceImportProcessor(&renterOpeningBalanceStrategy{
		writer:      writer,
		resolver:    resolver,
		seeder:      seeder,
		idMode:      financialServices.LegacyIDRegenerate,
		onCollision: financialServices.CollisionError,
	})
}

func (s *renterOpeningBalanceStrategy) EntityType() importDomain.EntityType {
	return importDomain.EntityTypeRenterOpeningBalances
}

func (s *renterOpeningBalanceStrategy) DisplayName() string { return "Renter Opening Balances" }

func (s *renterOpeningBalanceStrategy) Description() string {
	return "Seed each renter-unit's pre-window net balance (e.g. Dec 2025). Positive → an opening-balance arrears invoice; negative → a standing renter credit on the trust ledger. Run AFTER leases/invoices and BEFORE renter payments."
}

func (s *renterOpeningBalanceStrategy) PartyFields() []importDomain.TemplateField {
	return []importDomain.TemplateField{
		{Name: "renter_code", DisplayName: "Renter Code", Required: false, DataType: "string", Description: "Renter code. At least one of lease_id / renter_code is required.", Example: "RNT-0042"},
		{Name: "lease_id", DisplayName: "Lease ID", Required: false, DataType: "string", Description: "Lease UUID or number.", Example: "L-KCRA-1042"},
		{Name: "legacy_renter_id", DisplayName: "Renter (legacy id)", Required: false, DataType: "string", Description: "Legacy renter id (correlation only).", Example: "657"},
		{Name: "legacy_unit_id", DisplayName: "Unit (legacy id)", Required: false, DataType: "string", Description: "Legacy unit id (correlation only; distinguishes a renter's multiple units).", Example: "261"},
	}
}

func (s *renterOpeningBalanceStrategy) ValidatePartyRef(record map[string]string) []importDomain.ValidationError {
	// A legacy lease reference (legacy_lease_id / legacy_lease_number, or legacy_renter_id + legacy_unit_id)
	// is resolved server-side (no export/bundle), so it satisfies the party requirement on its own.
	if strings.TrimSpace(record["lease_id"]) == "" && strings.TrimSpace(record["renter_code"]) == "" && !hasLegacyLeaseRef(record) {
		return []importDomain.ValidationError{{Column: "renter_code", Message: "one of lease_id / renter_code / legacy ids is required"}}
	}
	return nil
}

func (s *renterOpeningBalanceStrategy) ResolveParty(ctx context.Context, tenantID domain.ID, record map[string]string) (OpeningBalanceParty, error) {
	leaseIdentifier, err := s.legacy.effectiveLeaseIdentifier(record)
	if err != nil {
		return OpeningBalanceParty{}, err
	}
	client, err := s.resolver.ResolveInvoiceClient(ctx, tenantID, leaseIdentifier, record["renter_code"])
	if err != nil {
		return OpeningBalanceParty{}, err
	}
	return OpeningBalanceParty{ID: client.ClientID, DisplayName: client.ClientName, Email: client.ClientEmail, LeaseID: client.LeaseID}, nil
}

func (s *renterOpeningBalanceStrategy) CorrelationRef(record map[string]string, party OpeningBalanceParty) string {
	ref := strings.TrimSpace(record["legacy_renter_id"]) + "-" + strings.TrimSpace(record["legacy_unit_id"])
	if ref == "-" {
		return party.ID.String()
	}
	return ref
}

func (s *renterOpeningBalanceStrategy) ReadOptions(job *importDomain.ImportJob) {
	s.idMode = financialServices.LegacyIDRegenerate
	s.onCollision = financialServices.CollisionError
	if job == nil {
		return
	}
	if v, ok := job.Options["legacy_invoice_id_mode"].(string); ok {
		if m := financialServices.LegacyIDMode(strings.ToLower(strings.TrimSpace(v))); m == financialServices.LegacyIDPreserve || m == financialServices.LegacyIDRegenerate {
			s.idMode = m
		}
	}
}

// SeedObligation creates the opening-balance arrears invoice (renter owes).
func (s *renterOpeningBalanceStrategy) SeedObligation(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}
	legacyID := "SOLDE-" + in.AsOf.Format("20060102") + "-" + in.Ref
	total, _ := domain.NewMoney(float64(in.Amount), in.Currency)

	if in.Options.DryRun {
		result.Success, result.Action = true, importDomain.ImportActionCreated
		result.WouldCreate = map[string]interface{}{"entity": "opening_balance_invoice", "legacy_id": legacyID, "amount": in.Amount}
		return result, nil
	}

	spec := financialServices.LegacyInvoiceSpec{
		TenantID: in.TenantID, By: in.UserID,
		ClientID: in.Party.ID, ClientName: in.Party.DisplayName, ClientEmail: in.Party.Email,
		LegacyID:    legacyID,
		Type:        financialDomain.InvoiceTypeRental,
		BillingRole: financialDomain.BillingRoleOpeningBalance,
		Currency:    in.Currency,
		LeaseID:     in.Party.LeaseID,
		IssueDate:   in.AsOf,
		DueDate:     in.AsOf,
		TotalAmount: &total,
		Notes:       strings.TrimSpace(in.Record["notes"]),
	}
	res, err := s.writer.UpsertLegacyInvoice(ctx, spec, financialServices.UpsertOptions{IDMode: s.idMode, OnCollision: s.onCollision})
	if err != nil {
		if isDuplicateLeasePeriodInvoice(err) {
			result.Success, result.Action = true, importDomain.ImportActionSkipped
			result.Metadata = map[string]interface{}{"skip_reason": "opening-balance invoice already imported", "identifier": legacyID}
			return result, nil
		}
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to seed opening-balance invoice: %v", err)),
		}
		return result, nil
	}
	result.Success, result.Action = true, importDomain.ImportActionCreated
	if res.Invoice != nil {
		id := res.Invoice.ID
		result.EntityID = &id
	}
	return result, nil
}

// SeedCredit seeds the standing renter credit on the trust ledger (agency owes).
func (s *renterOpeningBalanceStrategy) SeedCredit(ctx context.Context, in OpeningBalanceSeed) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}
	if s.seeder == nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorUnknown, "opening-credit seeder not wired"),
		}
		return result, nil
	}
	credit, _ := domain.NewMoney(float64(in.Amount), in.Currency)

	if in.Options.DryRun {
		result.Success, result.Action = true, importDomain.ImportActionCreated
		result.WouldCreate = map[string]interface{}{"entity": "renter_opening_credit", "client_id": in.Party.ID.String(), "amount": in.Amount}
		return result, nil
	}

	if err := s.seeder.SeedRenterOpeningCredit(ctx, in.TenantID, in.UserID, in.Party.ID, credit, in.AsOf, "opening-credit-"+in.Ref); err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to seed opening credit: %v", err)),
		}
		return result, nil
	}
	result.Success, result.Action = true, importDomain.ImportActionCreated
	id := in.Party.ID
	result.EntityID = &id
	return result, nil
}
