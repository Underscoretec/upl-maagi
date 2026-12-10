package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// payment_pgx_writer.go holds the pgx WRITE implementations for
// PaymentRepository — kept separate from the read path (payment_sqlc_reader.go)
// and the (now removed) GORM path. Each *OnTx primitive runs on a caller-owned
// pgx.Tx; each *Ctx sibling opens (or enlists in) a tenant-scoped unit-of-work
// via database.InTenantTx. The column set mirrors the gorm-tagged fields on
// domain.Payment exactly — paymentToCreateParams/paymentToUpdateParams are the
// write inverse of paymentRowToDomain. Non-pointer IDs (PayerID/PayeeID) map via
// idToPgUUID (Valid always true — a zero ID persists as the zero uuid, matching
// the transaction writer precedent); *ID fields map via optionalPgUUID (nil ⇒
// SQL NULL).

// encodePaymentProviderDetails is the write inverse of
// decodePaymentProviderDetails: marshals the provider-details struct to jsonb.
func encodePaymentProviderDetails(d domain.PaymentProviderDetails) (json.RawMessage, error) {
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, fmt.Errorf("marshal provider_details: %w", err)
	}
	return raw, nil
}

func paymentToCreateParams(p *domain.Payment) (financialdb.CreatePaymentParams, error) {
	providerDetails, err := encodePaymentProviderDetails(p.ProviderDetails)
	if err != nil {
		return financialdb.CreatePaymentParams{}, err
	}
	tags, err := marshalJSONSlice(p.Tags)
	if err != nil {
		return financialdb.CreatePaymentParams{}, fmt.Errorf("payment tags: %w", err)
	}

	return financialdb.CreatePaymentParams{
		ID:        idToPgUUID(p.ID),
		TenantID:  idToPgUUID(p.TenantID),
		CreatedAt: pgTimestamptzFromTime(p.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(p.UpdatedAt),
		CreatedBy: idToPgUUID(p.CreatedBy),
		UpdatedBy: idToPgUUID(p.UpdatedBy),

		PaymentNumber:     p.PaymentReference,
		ExternalReference: pgText(p.ExternalReference),

		AmountJson:  p.Amount,
		Currency:    pgText(p.Currency),
		Description: pgText(p.Description),

		PayerID:    idToPgUUID(p.PayerID),
		PayeeID:    idToPgUUID(p.PayeeID),
		PayerEmail: pgText(p.PayerEmail),
		PayerPhone: pgText(p.PayerPhone),

		PaymentMethod:   pgText(string(p.PaymentMethod)),
		Provider:        pgText(p.Provider),
		ProviderDetails: providerDetails,

		Status:        pgText(string(p.Status)),
		StatusHistory: json.RawMessage(p.StatusHistory),

		InitiatedAt: pgTimestamptzFromTime(p.InitiatedAt),
		ProcessedAt: pgTimestamptzFromPtr(p.ProcessedAt),
		CompletedAt: pgTimestamptzFromPtr(p.CompletedAt),
		ExpiresAt:   pgTimestamptzFromPtr(p.ExpiresAt),

		PropertyID: optionalPgUUID(p.PropertyID),
		ContractID: optionalPgUUID(p.ContractID),
		InvoiceID:  optionalPgUUID(p.InvoiceID),

		CollectionAccountID: optionalPgUUID(p.CollectionAccountID),

		PaymentType:          string(p.PaymentType),
		Category:             pgText(p.Category),
		Tags:                 tags,
		Metadata:             json.RawMessage(p.Metadata),
		PaymentMethodDetails: json.RawMessage(p.PaymentMethodDetails),

		IpAddress:         pgText(p.IPAddress),
		UserAgent:         pgText(p.UserAgent),
		DeviceFingerprint: pgText(p.DeviceFingerprint),
		ComplianceChecks:  json.RawMessage(p.ComplianceChecks),

		ErrorCode:     pgText(p.ErrorCode),
		ErrorMessage:  pgText(p.ErrorMessage),
		FailureReason: pgText(p.FailureReason),
		RetryCount:    pgInt4(p.RetryCount),
		NextRetryAt:   pgTimestamptzFromPtr(p.NextRetryAt),
	}, nil
}

func paymentToUpdateParams(p *domain.Payment) (financialdb.UpdatePaymentParams, error) {
	providerDetails, err := encodePaymentProviderDetails(p.ProviderDetails)
	if err != nil {
		return financialdb.UpdatePaymentParams{}, err
	}
	tags, err := marshalJSONSlice(p.Tags)
	if err != nil {
		return financialdb.UpdatePaymentParams{}, fmt.Errorf("payment tags: %w", err)
	}

	return financialdb.UpdatePaymentParams{
		PaymentNumber:     p.PaymentReference,
		ExternalReference: pgText(p.ExternalReference),

		AmountJson:  p.Amount,
		Currency:    pgText(p.Currency),
		Description: pgText(p.Description),

		PayerID:    idToPgUUID(p.PayerID),
		PayeeID:    idToPgUUID(p.PayeeID),
		PayerEmail: pgText(p.PayerEmail),
		PayerPhone: pgText(p.PayerPhone),

		PaymentMethod:   pgText(string(p.PaymentMethod)),
		Provider:        pgText(p.Provider),
		ProviderDetails: providerDetails,

		Status:        pgText(string(p.Status)),
		StatusHistory: json.RawMessage(p.StatusHistory),

		InitiatedAt: pgTimestamptzFromTime(p.InitiatedAt),
		ProcessedAt: pgTimestamptzFromPtr(p.ProcessedAt),
		CompletedAt: pgTimestamptzFromPtr(p.CompletedAt),
		ExpiresAt:   pgTimestamptzFromPtr(p.ExpiresAt),

		PropertyID: optionalPgUUID(p.PropertyID),
		ContractID: optionalPgUUID(p.ContractID),
		InvoiceID:  optionalPgUUID(p.InvoiceID),

		PaymentType:          string(p.PaymentType),
		Category:             pgText(p.Category),
		Tags:                 tags,
		Metadata:             json.RawMessage(p.Metadata),
		PaymentMethodDetails: json.RawMessage(p.PaymentMethodDetails),

		IpAddress:         pgText(p.IPAddress),
		UserAgent:         pgText(p.UserAgent),
		DeviceFingerprint: pgText(p.DeviceFingerprint),
		ComplianceChecks:  json.RawMessage(p.ComplianceChecks),

		ErrorCode:     pgText(p.ErrorCode),
		ErrorMessage:  pgText(p.ErrorMessage),
		FailureReason: pgText(p.FailureReason),
		RetryCount:    pgInt4(p.RetryCount),
		NextRetryAt:   pgTimestamptzFromPtr(p.NextRetryAt),

		UpdatedAt: pgTimestamptzFromTime(p.UpdatedAt),
		UpdatedBy: idToPgUUID(p.UpdatedBy),
		ID:        idToPgUUID(p.ID),
	}, nil
}

// CreateOnTx inserts a payment on the caller's pgx transaction.
func (r *PaymentRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, p *domain.Payment) error {
	params, err := paymentToCreateParams(p)
	if err != nil {
		return err
	}
	if err := financialsqlc.NewQuerier(tx).CreatePayment(ctx, params); err != nil {
		return fmt.Errorf("failed to create payment (pgx): %w", err)
	}
	return nil
}

// CreateCtx opens (or enlists in) a tenant-scoped unit-of-work and inserts.
func (r *PaymentRepository) CreateCtx(ctx context.Context, p *domain.Payment) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, p)
		})
}

// UpdateOnTx persists changes to an existing payment on the caller's pgx tx.
func (r *PaymentRepository) UpdateOnTx(ctx context.Context, tx pgx.Tx, p *domain.Payment) error {
	params, err := paymentToUpdateParams(p)
	if err != nil {
		return err
	}
	if _, err := financialsqlc.NewQuerier(tx).UpdatePayment(ctx, params); err != nil {
		return fmt.Errorf("failed to update payment (pgx): %w", err)
	}
	return nil
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *PaymentRepository) UpdateCtx(ctx context.Context, p *domain.Payment) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, p)
		})
}

// DeleteCtx hard-deletes a payment by id (RLS scopes tenant via the ctx tenant).
func (r *PaymentRepository) DeleteCtx(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := financialsqlc.NewQuerier(tx).DeletePayment(ctx, idToPgUUID(id)); err != nil {
				return fmt.Errorf("failed to delete payment (pgx): %w", err)
			}
			return nil
		})
}

// BulkUpdateStatusCtx sets the status (and optionally failure_reason) for a set
// of payments in one statement.
func (r *PaymentRepository) BulkUpdateStatusCtx(ctx context.Context, paymentIDs []sharedDomain.ID, status domain.PaymentStatus, reason string) error {
	if len(paymentIDs) == 0 {
		return nil
	}
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := financialsqlc.NewQuerier(tx).BulkUpdatePaymentStatus(ctx, financialdb.BulkUpdatePaymentStatusParams{
				Status: pgText(string(status)),
				Reason: reason,
				Ids:    idsToPgUUIDs(paymentIDs),
			}); err != nil {
				return fmt.Errorf("failed to bulk update payment status (pgx): %w", err)
			}
			return nil
		})
}

// BulkCancelCtx cancels pending/processing payments in one statement.
func (r *PaymentRepository) BulkCancelCtx(ctx context.Context, paymentIDs []sharedDomain.ID, reason string) error {
	if len(paymentIDs) == 0 {
		return nil
	}
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := financialsqlc.NewQuerier(tx).BulkCancelPayments(ctx, financialdb.BulkCancelPaymentsParams{
				Reason: pgText(reason),
				Ids:    idsToPgUUIDs(paymentIDs),
			}); err != nil {
				return fmt.Errorf("failed to bulk cancel payments (pgx): %w", err)
			}
			return nil
		})
}

// DeleteOldPaymentsCtx deletes terminal payments older than the cutoff, capped
// at limit, and returns the number of rows deleted.
func (r *PaymentRepository) DeleteOldPaymentsCtx(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	var affected int64
	err := database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).DeleteOldPayments(ctx, financialdb.DeleteOldPaymentsParams{
				OlderThan: pgTimestamptzFromTime(olderThan),
				RowLimit:  int32(limit),
			})
			if err != nil {
				return fmt.Errorf("failed to delete old payments (pgx): %w", err)
			}
			affected = n
			return nil
		})
	return affected, err
}

// idsToPgUUIDs maps a slice of domain IDs to pgtype.UUID for = ANY($1::uuid[]).
func idsToPgUUIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}
