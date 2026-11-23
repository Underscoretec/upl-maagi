package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

// payment_provider_credential_repository.go — domain.PaymentProviderCredentialRepository
// on sqlc/pgx over the RLS-fenced financial pool (mobile-money Phase 0). No GORM.
//
// Secrets crosscut read and write: the repository encrypts the plaintext secret
// fields (FieldEncryptor → AES-256-GCM JSON envelope in a BYTEA column) on write
// and decrypts them on read, so the domain aggregate only ever holds plaintext and
// the stored bytes are always ciphertext. Every method runs through
// database.RunInTenantTx, so tenant_isolation RLS scopes the rows.

// PaymentProviderCredentialRepository is the sqlc/pgx implementation.
type PaymentProviderCredentialRepository struct {
	pilotPool *pgxpool.Pool
	encryptor *encryption.FieldEncryptor
}

// NewPaymentProviderCredentialRepository binds the repository to the sqlc pilot
// pool and the field encryptor used for secret columns. pool + encryptor must be
// non-nil in production (see cmd/api/bootstrap/modules/financial.go).
func NewPaymentProviderCredentialRepository(
	pool *pgxpool.Pool,
	encryptor *encryption.FieldEncryptor,
) domain.PaymentProviderCredentialRepository {
	return &PaymentProviderCredentialRepository{pilotPool: pool, encryptor: encryptor}
}

// GetEnabled returns the enabled credential for provider/environment, decrypted.
// Returns domain.ErrProviderNotConfigured when no enabled row exists.
func (r *PaymentProviderCredentialRepository) GetEnabled(
	ctx context.Context,
	tenantID sharedDomain.ID,
	provider domain.PaymentProvider,
	environment domain.ProviderEnvironment,
) (*domain.PaymentProviderCredential, error) {
	var result *domain.PaymentProviderCredential
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetEnabledProviderCredential(ctx,
				financialdb.GetEnabledProviderCredentialParams{
					Provider:    string(provider),
					Environment: string(environment),
				})
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrProviderNotConfigured
			}
			if err != nil {
				return fmt.Errorf("get enabled provider credential (pgx): %w", err)
			}
			c, mErr := r.rowToDomain(row)
			if mErr != nil {
				return mErr
			}
			result = c
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// List returns all credential rows for the tenant, decrypted. Callers exposing
// these MUST mask the secrets.
func (r *PaymentProviderCredentialRepository) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
) ([]*domain.PaymentProviderCredential, error) {
	var result []*domain.PaymentProviderCredential
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListProviderCredentials(ctx)
			if err != nil {
				return fmt.Errorf("list provider credentials (pgx): %w", err)
			}
			result = make([]*domain.PaymentProviderCredential, 0, len(rows))
			for _, row := range rows {
				c, mErr := r.rowToDomain(row)
				if mErr != nil {
					return mErr
				}
				result = append(result, c)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Upsert inserts or updates the row for (tenant_id, provider, environment),
// encrypting the secret fields.
func (r *PaymentProviderCredentialRepository) Upsert(ctx context.Context, c *domain.PaymentProviderCredential) error {
	apiKey, err := r.encryptor.EncryptToBytes(c.APIKey)
	if err != nil {
		return fmt.Errorf("encrypt api_key: %w", err)
	}
	secret, err := r.encryptor.EncryptToBytes(c.SecretKey)
	if err != nil {
		return fmt.Errorf("encrypt secret: %w", err)
	}
	webhookSecret, err := r.encryptor.EncryptToBytes(c.WebhookSecret)
	if err != nil {
		return fmt.Errorf("encrypt webhook_secret: %w", err)
	}
	extraSecrets, err := r.encryptExtraSecrets(c.ExtraSecrets)
	if err != nil {
		return err
	}

	return database.RunInTenantTx(ctx, r.pilotPool, c.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := financialsqlc.NewQuerier(tx).UpsertProviderCredential(ctx,
				financialdb.UpsertProviderCredentialParams{
					ID:                     idToPgUUID(c.ID),
					TenantID:               idToPgUUID(c.TenantID),
					Provider:               string(c.Provider),
					Environment:            string(c.Environment),
					MerchantID:             c.MerchantID,
					BaseUrl:                c.BaseURL,
					EncryptedApiKey:        apiKey,
					EncryptedSecret:        secret,
					EncryptedWebhookSecret: webhookSecret,
					Enabled:                c.Enabled,
					RotatedAt:              pgTimestamptzFromPtr(c.RotatedAt),
					CreatedAt:              pgTimestamptzFromTime(c.CreatedAt),
					UpdatedAt:              pgTimestamptzFromTime(c.UpdatedAt),
					CreatedBy:              idToPgUUID(c.CreatedBy),
					UpdatedBy:              idToPgUUID(c.UpdatedBy),
					Settings:               settingsToJSONMap(c.Settings),
					EncryptedExtraSecrets:  extraSecrets,
				}); err != nil {
				return fmt.Errorf("upsert provider credential (pgx): %w", err)
			}
			return nil
		})
}

// Disable marks the credential disabled without deleting it. Returns
// domain.ErrProviderNotConfigured when no matching row exists.
func (r *PaymentProviderCredentialRepository) Disable(
	ctx context.Context,
	tenantID sharedDomain.ID,
	provider domain.PaymentProvider,
	environment domain.ProviderEnvironment,
	by sharedDomain.ID,
) error {
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).DisableProviderCredential(ctx,
				financialdb.DisableProviderCredentialParams{
					Provider:    string(provider),
					Environment: string(environment),
					UpdatedAt:   pgTimestamptzFromTime(time.Now().UTC()),
					UpdatedBy:   idToPgUUID(by),
				})
			if err != nil {
				return fmt.Errorf("disable provider credential (pgx): %w", err)
			}
			if n == 0 {
				return domain.ErrProviderNotConfigured
			}
			return nil
		})
}

// rowToDomain maps a sqlc row to the domain aggregate, DECRYPTING the secret
// columns. A NULL/empty encrypted column decrypts to "".
func (r *PaymentProviderCredentialRepository) rowToDomain(
	row financialdb.FinancialPaymentProviderCredential,
) (*domain.PaymentProviderCredential, error) {
	apiKey, err := r.encryptor.DecryptFromBytes(row.EncryptedApiKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt api_key: %w", err)
	}
	secret, err := r.encryptor.DecryptFromBytes(row.EncryptedSecret)
	if err != nil {
		return nil, fmt.Errorf("decrypt secret: %w", err)
	}
	webhookSecret, err := r.encryptor.DecryptFromBytes(row.EncryptedWebhookSecret)
	if err != nil {
		return nil, fmt.Errorf("decrypt webhook_secret: %w", err)
	}
	extraSecrets, err := r.decryptExtraSecrets(row.EncryptedExtraSecrets)
	if err != nil {
		return nil, err
	}

	c := &domain.PaymentProviderCredential{
		Provider:      domain.PaymentProvider(row.Provider),
		Environment:   domain.ProviderEnvironment(row.Environment),
		MerchantID:    row.MerchantID,
		BaseURL:       row.BaseUrl,
		APIKey:        apiKey,
		SecretKey:     secret,
		WebhookSecret: webhookSecret,
		Settings:      settingsFromJSONMap(row.Settings),
		ExtraSecrets:  extraSecrets,
		Enabled:       row.Enabled,
		RotatedAt:     pgTimestamptzPtr(row.RotatedAt),
	}
	c.ID = pgUUIDToID(row.ID)
	c.TenantID = pgUUIDToID(row.TenantID)
	c.CreatedBy = pgUUIDToID(row.CreatedBy)
	c.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if t := pgTimestamptzPtr(row.CreatedAt); t != nil {
		c.CreatedAt = *t
	}
	if t := pgTimestamptzPtr(row.UpdatedAt); t != nil {
		c.UpdatedAt = *t
	}
	return c, nil
}

// encryptExtraSecrets stores the provider-specific secrets as ONE encrypted JSON
// object (the same FieldEncryptor envelope as the fixed secret columns). An empty
// map is stored as NULL.
func (r *PaymentProviderCredentialRepository) encryptExtraSecrets(m map[string]string) ([]byte, error) {
	if len(m) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal extra secrets: %w", err)
	}
	enc, err := r.encryptor.EncryptToBytes(string(raw))
	if err != nil {
		return nil, fmt.Errorf("encrypt extra secrets: %w", err)
	}
	return enc, nil
}

// decryptExtraSecrets is the inverse of encryptExtraSecrets; NULL reads as an
// empty map, as an empty fixed secret column reads as "".
func (r *PaymentProviderCredentialRepository) decryptExtraSecrets(b []byte) (map[string]string, error) {
	out := map[string]string{}
	if len(b) == 0 {
		return out, nil
	}
	plain, err := r.encryptor.DecryptFromBytes(b)
	if err != nil {
		return nil, fmt.Errorf("decrypt extra secrets: %w", err)
	}
	if plain == "" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(plain), &out); err != nil {
		return nil, fmt.Errorf("unmarshal extra secrets: %w", err)
	}
	return out, nil
}

// settingsToJSONMap / settingsFromJSONMap convert the non-secret settings to and
// from the JSONB column. Non-string JSON values are rendered with fmt.
func settingsToJSONMap(m map[string]string) sharedDomain.JSONMap {
	out := sharedDomain.JSONMap{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func settingsFromJSONMap(m sharedDomain.JSONMap) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		} else if v != nil {
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}
