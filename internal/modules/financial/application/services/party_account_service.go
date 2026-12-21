package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── PartyAccountService ────────────────────────────────────────────────

// PartyAccountService manages the CRUD lifecycle for PartyAccount
// aggregates. The primary-account uniqueness invariant is enforced at the
// application layer inside a single database transaction so the swap is atomic.
type PartyAccountService struct {
	repo    domain.PartyAccountRepository
	changes domain.PartyAccountChangeRepository
	tx      persistence.TxManager
	logger  sharedDomain.Logger
}

// NewPartyAccountService creates a new PartyAccountService. It
// depends on persistence.TxManager (not a *gorm.DB): the primary-account swap
// runs as a driver-agnostic unit-of-work over ctx-only repositories.
func NewPartyAccountService(
	repo domain.PartyAccountRepository,
	changes domain.PartyAccountChangeRepository,
	tx persistence.TxManager,
	logger sharedDomain.Logger,
) *PartyAccountService {
	return &PartyAccountService{
		repo:    repo,
		changes: changes,
		tx:      tx,
		logger:  logger,
	}
}

// ─── Request types ────────────────────────────────────────────────────────────

// CreatePartyAccountRequest carries inputs for Create.
// DestinationKind drives the required sub-fields in Details.
type CreatePartyAccountRequest struct {
	HolderType      string // validated to domain.HolderType
	HolderID        sharedDomain.ID
	HolderName      string
	DestinationKind string // validated to domain.DestinationKind
	DisplayLabel    string
	IsPrimary       bool
	Currency        string
	// Purposes defaults to the holder's (collection for the agency, payout
	// for everyone else).
	Purposes        []string
	BankID          *sharedDomain.ID
	ShowOnDocuments bool
	SortOrder       int
	Notes           string
	// Details carries kind-specific sub-fields. Required keys depend on kind:
	//   bank_transfer:  bank_name, account_number, account_name
	//                   (optional: iban, swift_code, routing_number, bank_code,
	//                   branch_code, rib_key)
	//   mobile_money:   provider, phone, account_name
	//   cash_pickup:    pickup_location, contact_name
	//   check_to_payee: payable_to, mailing_address
	//   wire_swift:     swift_code, bank_name, account_number, account_name
	//   other:          description
	Details map[string]interface{}
}

// UpdatePartyAccountRequest carries fields that can be updated after creation.
type UpdatePartyAccountRequest struct {
	DisplayLabel    *string
	IsPrimary       *bool
	Details         map[string]interface{}
	Purposes        []string
	BankID          *sharedDomain.ID
	ShowOnDocuments *bool
	SortOrder       *int
	Notes           *string
	Currency        *string
}

// ─── Create ───────────────────────────────────────────────────────────────────

// Create builds a PartyAccount from the request and persists it.
// When IsPrimary is true, the operation runs in a transaction that atomically
// clears the existing primary (if any) before creating the new primary.
func (s *PartyAccountService) Create(
	ctx context.Context,
	req CreatePartyAccountRequest,
	tenantID, userID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	s.logger.Info("Creating payment destination",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "holder_type", Value: req.HolderType},
		sharedDomain.Field{Key: "holder_id", Value: req.HolderID},
		sharedDomain.Field{Key: "kind", Value: req.DestinationKind},
	)

	if !domain.IsValidHolderType(req.HolderType) {
		return nil, sharedDomain.NewDomainError("invalid_holder_type",
			"holder_type must be one of: agency, owner, vendor, renter, tax_authority, other")
	}
	holderType := domain.HolderType(req.HolderType)
	purposes, err := parsePurposes(req.Purposes)
	if err != nil {
		return nil, err
	}

	if !domain.IsValidDestinationKind(req.DestinationKind) {
		return nil, sharedDomain.NewDomainError("invalid_destination_kind",
			"kind must be one of: bank_transfer, mobile_money, cash_pickup, check_to_payee, wire_swift, other")
	}
	kind := domain.DestinationKind(req.DestinationKind)

	currency := req.Currency
	if currency == "" {
		currency = "XOF"
	}

	// Build the aggregate using the kind-specific constructor.
	pd, err := s.buildDestination(tenantID, userID, holderType, req.HolderID, req.HolderName, kind, req.IsPrimary, currency, req.Details)
	if err != nil {
		return nil, err
	}

	// Override the auto-derived label if the caller supplied one.
	if req.DisplayLabel != "" {
		pd.Label = req.DisplayLabel
	}
	if len(purposes) > 0 {
		pd.Purposes = purposes
	}
	pd.BankID = req.BankID
	pd.ShowOnDocuments = req.ShowOnDocuments
	pd.SortOrder = req.SortOrder
	pd.Notes = req.Notes

	// One unit of work: the account, its demoted predecessor (when it is the
	// new default) and the history rows commit together.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if req.IsPrimary {
			existing, findErr := s.repo.FindPrimaryForHolder(txCtx, holderType, req.HolderID, kind, tenantID)
			if findErr == nil {
				// Found an existing primary — clear its flag first.
				before := *existing
				existing.IsPrimary = false
				if updateErr := s.repo.Update(txCtx, existing); updateErr != nil {
					return fmt.Errorf("failed to clear existing primary destination: %w", updateErr)
				}
				if recErr := s.recordUpdate(txCtx, &before, existing, userID); recErr != nil {
					return recErr
				}
			}
			// findErr == ErrPartyAccountNoPrimary means no existing primary — that's fine.
		}

		if createErr := s.repo.Create(txCtx, pd); createErr != nil {
			return createErr
		}
		return s.record(txCtx, pd, domain.PartyAccountChangeCreated, userID, domain.DiffPartyAccounts(nil, pd))
	})
	if err != nil {
		return nil, err
	}

	return pd, nil
}

// record appends one history row on the caller's transaction.
func (s *PartyAccountService) record(
	ctx context.Context,
	pd *domain.PartyAccount,
	action domain.PartyAccountChangeAction,
	by sharedDomain.ID,
	changes map[string]domain.FieldChange,
) error {
	if err := s.changes.RecordChange(ctx, domain.NewPartyAccountChange(pd, action, by, changes)); err != nil {
		return fmt.Errorf("failed to record payment destination change: %w", err)
	}
	return nil
}

// recordUpdate records an "updated" row for the difference between two states,
// and nothing when they do not differ.
func (s *PartyAccountService) recordUpdate(ctx context.Context, before, after *domain.PartyAccount, by sharedDomain.ID) error {
	changes := domain.DiffPartyAccounts(before, after)
	if len(changes) == 0 {
		return nil
	}
	return s.record(ctx, after, domain.PartyAccountChangeUpdated, by, changes)
}

// ListChanges returns an account's change history, newest first. It is 404 for
// an account of another agency.
func (s *PartyAccountService) ListChanges(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.PartyAccountChange, error) {
	if _, err := s.repo.FindByID(ctx, id, tenantID); err != nil {
		return nil, err
	}
	return s.changes.ListChanges(ctx, id, tenantID)
}

// NumberChangedAt returns when each account's number last changed after its
// creation (see PartyAccountChangeRepository.LatestNumberChanges).
func (s *PartyAccountService) NumberChangedAt(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]time.Time, error) {
	return s.changes.LatestNumberChanges(ctx, tenantID, ids)
}

// RevealDetails returns the account with its full details and records, in the
// same transaction, that userID viewed them: when the view cannot be
// recorded, nothing is returned.
func (s *PartyAccountService) RevealDetails(ctx context.Context, id, tenantID, userID sharedDomain.ID) (*domain.PartyAccount, error) {
	var pd *domain.PartyAccount
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var findErr error
		pd, findErr = s.repo.FindByID(txCtx, id, tenantID)
		if findErr != nil {
			return findErr
		}
		return s.record(txCtx, pd, domain.PartyAccountChangeViewed, userID, nil)
	})
	if err != nil {
		return nil, err
	}
	return pd, nil
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

// GetByID retrieves a PartyAccount by ID, scoped to the tenant.
func (s *PartyAccountService) GetByID(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	return s.repo.FindByID(ctx, id, tenantID)
}

// ─── ListByHolder ─────────────────────────────────────────────────────────────

// ListByHolder returns all active (non-deleted) accounts of a holder.
func (s *PartyAccountService) ListByHolder(
	ctx context.Context,
	holderType domain.HolderType,
	holderID, tenantID sharedDomain.ID,
) ([]*domain.PartyAccount, error) {
	return s.repo.FindActiveByHolder(ctx, holderType, holderID, tenantID)
}

// GetPrimary returns the holder's active default account of one kind
// (ErrPartyAccountNoPrimary when there is none).
func (s *PartyAccountService) GetPrimary(
	ctx context.Context,
	holderType domain.HolderType,
	holderID sharedDomain.ID,
	kind domain.DestinationKind,
	tenantID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	return s.repo.FindPrimaryForHolder(ctx, holderType, holderID, kind, tenantID)
}

// ─── Update ───────────────────────────────────────────────────────────────────

// Update applies mutable field edits to an existing PartyAccount.
// When IsPrimary is set to true, the primary-swap runs in a transaction.
func (s *PartyAccountService) Update(
	ctx context.Context,
	id sharedDomain.ID,
	edits UpdatePartyAccountRequest,
	tenantID, userID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	var pd *domain.PartyAccount
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var findErr error
		pd, findErr = s.repo.FindByID(txCtx, id, tenantID)
		if findErr != nil {
			return findErr
		}
		before := *pd

		if edits.DisplayLabel != nil {
			pd.Label = *edits.DisplayLabel
		}
		if edits.Purposes != nil {
			purposes, perr := parsePurposes(edits.Purposes)
			if perr != nil {
				return perr
			}
			if len(purposes) == 0 {
				return sharedDomain.NewDomainError("invalid_purposes", "an account needs at least one purpose")
			}
			pd.Purposes = purposes
		}
		if edits.BankID != nil {
			pd.BankID = edits.BankID
		}
		if edits.ShowOnDocuments != nil {
			pd.ShowOnDocuments = *edits.ShowOnDocuments
		}
		if edits.SortOrder != nil {
			pd.SortOrder = *edits.SortOrder
		}
		if edits.Notes != nil {
			pd.Notes = *edits.Notes
		}
		if edits.Currency != nil && *edits.Currency != "" {
			pd.Currency = *edits.Currency
		}
		pd.UpdatedBy = userID
		pd.UpdatedAt = time.Now().UTC()

		if edits.Details != nil {
			// Responses show numbers masked: a form that sends them back
			// unchanged keeps the stored numbers.
			details := before.KeepStoredNumbers(edits.Details)
			// Re-build details via the same kind-specific constructor to re-validate.
			rebuilt, buildErr := s.buildDestination(pd.TenantID, userID, pd.HolderType, pd.HolderID, pd.HolderName, pd.Kind, pd.IsPrimary, pd.Currency, details)
			if buildErr != nil {
				return buildErr
			}
			pd.Details = rebuilt.Details
		}

		if edits.IsPrimary != nil && *edits.IsPrimary && !pd.IsPrimary {
			// New primary: atomic swap.
			existing, findErr := s.repo.FindPrimaryForHolder(txCtx, pd.HolderType, pd.HolderID, pd.Kind, tenantID)
			if findErr == nil && existing.ID != pd.ID {
				demotedBefore := *existing
				existing.IsPrimary = false
				if updateErr := s.repo.Update(txCtx, existing); updateErr != nil {
					return fmt.Errorf("failed to clear existing primary: %w", updateErr)
				}
				if recErr := s.recordUpdate(txCtx, &demotedBefore, existing, userID); recErr != nil {
					return recErr
				}
			}
			pd.IsPrimary = true
		} else if edits.IsPrimary != nil {
			pd.IsPrimary = *edits.IsPrimary
		}

		if updateErr := s.repo.Update(txCtx, pd); updateErr != nil {
			return fmt.Errorf("failed to update payment destination: %w", updateErr)
		}
		return s.recordUpdate(txCtx, &before, pd, userID)
	})
	if err != nil {
		return nil, err
	}
	return pd, nil
}

// ─── Verify ───────────────────────────────────────────────────────────────────

// Verify marks a PartyAccount as verified. The verification is
// idempotent — calling it on an already-verified destination updates the
// timestamp and verifier but does not error.
func (s *PartyAccountService) Verify(
	ctx context.Context,
	id sharedDomain.ID,
	method string,
	tenantID, userID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	if method == "" {
		method = "manual"
	}

	var pd *domain.PartyAccount
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var findErr error
		pd, findErr = s.repo.FindByID(txCtx, id, tenantID)
		if findErr != nil {
			return findErr
		}
		var previous interface{}
		if pd.VerificationMethod != "" {
			previous = pd.VerificationMethod
		}

		pd.MarkVerified(method, time.Now().UTC(), userID)

		if updateErr := s.repo.Update(txCtx, pd); updateErr != nil {
			return fmt.Errorf("failed to persist verification: %w", updateErr)
		}
		return s.record(txCtx, pd, domain.PartyAccountChangeVerified, userID, map[string]domain.FieldChange{
			"verification_method": {From: previous, To: method},
		})
	})
	if err != nil {
		return nil, err
	}
	return pd, nil
}

// ─── SoftDelete ───────────────────────────────────────────────────────────────

// SoftDelete deactivates the destination identified by id within the tenant.
// The row is retained for audit and disbursement snapshot purposes.
func (s *PartyAccountService) SoftDelete(
	ctx context.Context,
	id, tenantID, userID sharedDomain.ID,
) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		pd, err := s.repo.FindByID(txCtx, id, tenantID)
		if err != nil {
			return err
		}
		pd.SoftDelete(userID)
		if err := s.repo.Update(txCtx, pd); err != nil {
			return fmt.Errorf("failed to remove payment destination: %w", err)
		}
		return s.record(txCtx, pd, domain.PartyAccountChangeRemoved, userID, nil)
	})
}

// ─── Internal builder ─────────────────────────────────────────────────────────

// buildDestination dispatches to the correct kind-specific domain constructor.
func (s *PartyAccountService) buildDestination(
	tenantID, createdBy sharedDomain.ID,
	holderType domain.HolderType,
	holderID sharedDomain.ID,
	holderName string,
	kind domain.DestinationKind,
	isPrimary bool,
	currency string,
	details map[string]interface{},
) (*domain.PartyAccount, error) {
	str := func(key string) string {
		if details == nil {
			return ""
		}
		v, ok := details[key]
		if !ok {
			return ""
		}
		s, _ := v.(string)
		return s
	}

	switch kind {
	case domain.DestinationKindBankTransfer:
		return domain.NewBankAccountDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.BankAccountDetails{
				BankName:      str("bank_name"),
				AccountNumber: str("account_number"),
				AccountName:   str("account_name"),
				IBAN:          str("iban"),
				SwiftCode:     str("swift_code"),
				RoutingNumber: str("routing_number"),
				BankCode:      str("bank_code"),
				BranchCode:    str("branch_code"),
				RIBKey:        str("rib_key"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindMobileMoney:
		return domain.NewMobileMoneyDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.MobileMoneyDetails{
				Provider:    str("provider"),
				Phone:       str("phone"),
				AccountName: str("account_name"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindCashPickup:
		return domain.NewCashPickupDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.CashPickupDetails{
				PickupLocation: str("pickup_location"),
				ContactName:    str("contact_name"),
				ContactPhone:   str("contact_phone"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindCheckToPayee:
		return domain.NewCheckToPayeeDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.CheckToPayeeDetails{
				PayableTo:      str("payable_to"),
				MailingAddress: str("mailing_address"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindWireSwift:
		return domain.NewWireSwiftDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.WireSwiftDetails{
				SwiftCode:        str("swift_code"),
				BankName:         str("bank_name"),
				AccountNumber:    str("account_number"),
				AccountName:      str("account_name"),
				IntermediaryBank: str("intermediary_bank"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindOther:
		return domain.NewOtherDestination(
			tenantID, createdBy, holderType, holderID, holderName,
			domain.OtherDestinationDetails{
				Description: str("description"),
			},
			isPrimary, currency,
		)

	default:
		return nil, sharedDomain.NewDomainError("invalid_destination_kind",
			"kind must be one of: bank_transfer, mobile_money, cash_pickup, check_to_payee, wire_swift, other")
	}
}

// parsePurposes validates purposes given as strings (nil ⇒ nil, the
// holder's default).
func parsePurposes(in []string) ([]domain.AccountPurpose, error) {
	if in == nil {
		return nil, nil
	}
	out := make([]domain.AccountPurpose, 0, len(in))
	seen := map[string]bool{}
	for _, p := range in {
		if !domain.IsValidAccountPurpose(p) {
			return nil, sharedDomain.NewDomainError("invalid_purpose", "purposes must be collection or payout")
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, domain.AccountPurpose(p))
		}
	}
	return out, nil
}
