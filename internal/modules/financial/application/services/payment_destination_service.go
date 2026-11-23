package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── PaymentDestinationService ────────────────────────────────────────────────

// PaymentDestinationService manages the CRUD lifecycle for PaymentDestination
// aggregates. The primary-account uniqueness invariant is enforced at the
// application layer inside a single database transaction so the swap is atomic.
type PaymentDestinationService struct {
	repo   domain.PaymentDestinationRepository
	tx     persistence.TxManager
	logger sharedDomain.Logger
}

// NewPaymentDestinationService creates a new PaymentDestinationService. It
// depends on persistence.TxManager (not a *gorm.DB): the primary-account swap
// runs as a driver-agnostic unit-of-work over ctx-only repositories.
func NewPaymentDestinationService(
	repo domain.PaymentDestinationRepository,
	tx persistence.TxManager,
	logger sharedDomain.Logger,
) *PaymentDestinationService {
	return &PaymentDestinationService{
		repo:   repo,
		tx:     tx,
		logger: logger,
	}
}

// ─── Request types ────────────────────────────────────────────────────────────

// CreatePaymentDestinationRequest carries inputs for Create.
// DestinationKind drives the required sub-fields in Details.
type CreatePaymentDestinationRequest struct {
	PayeeType       string // validated to domain.PayeeType
	PayeeID         sharedDomain.ID
	PayeeName       string
	DestinationKind string // validated to domain.DestinationKind
	DisplayLabel    string
	IsPrimary       bool
	Currency        string
	// Details carries kind-specific sub-fields. Required keys depend on kind:
	//   bank_transfer:  bank_name, account_number, account_name
	//   mobile_money:   provider, phone, account_name
	//   cash_pickup:    pickup_location, contact_name
	//   check_to_payee: payable_to, mailing_address
	//   wire_swift:     swift_code, bank_name, account_number, account_name
	//   other:          description
	Details map[string]interface{}
}

// UpdatePaymentDestinationRequest carries fields that can be updated after creation.
type UpdatePaymentDestinationRequest struct {
	DisplayLabel *string
	IsPrimary    *bool
	Details      map[string]interface{}
}

// ─── Create ───────────────────────────────────────────────────────────────────

// Create builds a PaymentDestination from the request and persists it.
// When IsPrimary is true, the operation runs in a transaction that atomically
// clears the existing primary (if any) before creating the new primary.
func (s *PaymentDestinationService) Create(
	ctx context.Context,
	req CreatePaymentDestinationRequest,
	tenantID, userID sharedDomain.ID,
) (*domain.PaymentDestination, error) {
	s.logger.Info("Creating payment destination",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "payee_type", Value: req.PayeeType},
		sharedDomain.Field{Key: "payee_id", Value: req.PayeeID},
		sharedDomain.Field{Key: "kind", Value: req.DestinationKind},
	)

	if !domain.IsValidPayeeType(req.PayeeType) {
		return nil, sharedDomain.NewDomainError("invalid_payee_type",
			"payee_type must be one of: owner, vendor, renter, tax_authority, other")
	}
	payeeType := domain.PayeeType(req.PayeeType)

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
	pd, err := s.buildDestination(tenantID, userID, payeeType, req.PayeeID, req.PayeeName, kind, req.IsPrimary, currency, req.Details)
	if err != nil {
		return nil, err
	}

	// Override the auto-derived label if the caller supplied one.
	if req.DisplayLabel != "" {
		pd.Label = req.DisplayLabel
	}

	if !req.IsPrimary {
		// Simple path: no primary-swap needed.
		if createErr := s.repo.Create(ctx, pd); createErr != nil {
			return nil, createErr
		}
		return pd, nil
	}

	// IsPrimary == true: atomically clear the old primary and create the new one.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Check for existing primary.
		existing, findErr := s.repo.FindPrimaryForPayee(txCtx, payeeType, req.PayeeID, tenantID)
		if findErr == nil {
			// Found an existing primary — clear its flag first.
			existing.IsPrimary = false
			if updateErr := s.repo.Update(txCtx, existing); updateErr != nil {
				return fmt.Errorf("failed to clear existing primary destination: %w", updateErr)
			}
		}
		// findErr == ErrPaymentDestinationNoPrimary means no existing primary — that's fine.

		if createErr := s.repo.Create(txCtx, pd); createErr != nil {
			return createErr
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return pd, nil
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

// GetByID retrieves a PaymentDestination by ID, scoped to the tenant.
func (s *PaymentDestinationService) GetByID(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
) (*domain.PaymentDestination, error) {
	return s.repo.FindByID(ctx, id, tenantID)
}

// ─── ListByPayee ──────────────────────────────────────────────────────────────

// ListByPayee returns all active (non-deleted) destinations for a payee.
func (s *PaymentDestinationService) ListByPayee(
	ctx context.Context,
	payeeType domain.PayeeType,
	payeeID, tenantID sharedDomain.ID,
) ([]*domain.PaymentDestination, error) {
	return s.repo.FindActiveByPayee(ctx, payeeType, payeeID, tenantID)
}

// ─── Update ───────────────────────────────────────────────────────────────────

// Update applies mutable field edits to an existing PaymentDestination.
// When IsPrimary is set to true, the primary-swap runs in a transaction.
func (s *PaymentDestinationService) Update(
	ctx context.Context,
	id sharedDomain.ID,
	edits UpdatePaymentDestinationRequest,
	tenantID, userID sharedDomain.ID,
) (*domain.PaymentDestination, error) {
	pd, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if edits.DisplayLabel != nil {
		pd.Label = *edits.DisplayLabel
	}

	if edits.Details != nil {
		// Re-build details via the same kind-specific constructor to re-validate.
		rebuilt, buildErr := s.buildDestination(pd.TenantID, userID, pd.PayeeType, pd.PayeeID, pd.PayeeName, pd.Kind, pd.IsPrimary, pd.Currency, edits.Details)
		if buildErr != nil {
			return nil, buildErr
		}
		pd.Details = rebuilt.Details
	}

	settingPrimary := edits.IsPrimary != nil && *edits.IsPrimary && !pd.IsPrimary

	if !settingPrimary {
		if edits.IsPrimary != nil {
			pd.IsPrimary = *edits.IsPrimary
		}
		if updateErr := s.repo.Update(ctx, pd); updateErr != nil {
			return nil, fmt.Errorf("failed to update payment destination: %w", updateErr)
		}
		return pd, nil
	}

	// New primary: atomic swap.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		existing, findErr := s.repo.FindPrimaryForPayee(txCtx, pd.PayeeType, pd.PayeeID, tenantID)
		if findErr == nil && existing.ID != pd.ID {
			existing.IsPrimary = false
			if updateErr := s.repo.Update(txCtx, existing); updateErr != nil {
				return fmt.Errorf("failed to clear existing primary: %w", updateErr)
			}
		}
		pd.IsPrimary = true
		if updateErr := s.repo.Update(txCtx, pd); updateErr != nil {
			return fmt.Errorf("failed to update destination as primary: %w", updateErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return pd, nil
}

// ─── Verify ───────────────────────────────────────────────────────────────────

// Verify marks a PaymentDestination as verified. The verification is
// idempotent — calling it on an already-verified destination updates the
// timestamp and verifier but does not error.
func (s *PaymentDestinationService) Verify(
	ctx context.Context,
	id sharedDomain.ID,
	method string,
	tenantID, userID sharedDomain.ID,
) (*domain.PaymentDestination, error) {
	pd, err := s.repo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if method == "" {
		method = "manual"
	}

	pd.MarkVerified(method, time.Now().UTC(), userID)

	if updateErr := s.repo.Update(ctx, pd); updateErr != nil {
		return nil, fmt.Errorf("failed to persist verification: %w", updateErr)
	}

	return pd, nil
}

// ─── SoftDelete ───────────────────────────────────────────────────────────────

// SoftDelete deactivates the destination identified by id within the tenant.
// The row is retained for audit and disbursement snapshot purposes.
func (s *PaymentDestinationService) SoftDelete(
	ctx context.Context,
	id, tenantID, userID sharedDomain.ID,
) error {
	return s.repo.SoftDelete(ctx, id, tenantID, userID)
}

// ─── Internal builder ─────────────────────────────────────────────────────────

// buildDestination dispatches to the correct kind-specific domain constructor.
func (s *PaymentDestinationService) buildDestination(
	tenantID, createdBy sharedDomain.ID,
	payeeType domain.PayeeType,
	payeeID sharedDomain.ID,
	payeeName string,
	kind domain.DestinationKind,
	isPrimary bool,
	currency string,
	details map[string]interface{},
) (*domain.PaymentDestination, error) {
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
			tenantID, createdBy, payeeType, payeeID, payeeName,
			domain.BankAccountDetails{
				BankName:      str("bank_name"),
				AccountNumber: str("account_number"),
				AccountName:   str("account_name"),
				IBAN:          str("iban"),
				SwiftCode:     str("swift_code"),
				RoutingNumber: str("routing_number"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindMobileMoney:
		return domain.NewMobileMoneyDestination(
			tenantID, createdBy, payeeType, payeeID, payeeName,
			domain.MobileMoneyDetails{
				Provider:    str("provider"),
				Phone:       str("phone"),
				AccountName: str("account_name"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindCashPickup:
		return domain.NewCashPickupDestination(
			tenantID, createdBy, payeeType, payeeID, payeeName,
			domain.CashPickupDetails{
				PickupLocation: str("pickup_location"),
				ContactName:    str("contact_name"),
				ContactPhone:   str("contact_phone"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindCheckToPayee:
		return domain.NewCheckToPayeeDestination(
			tenantID, createdBy, payeeType, payeeID, payeeName,
			domain.CheckToPayeeDetails{
				PayableTo:      str("payable_to"),
				MailingAddress: str("mailing_address"),
			},
			isPrimary, currency,
		)

	case domain.DestinationKindWireSwift:
		return domain.NewWireSwiftDestination(
			tenantID, createdBy, payeeType, payeeID, payeeName,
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
			tenantID, createdBy, payeeType, payeeID, payeeName,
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
