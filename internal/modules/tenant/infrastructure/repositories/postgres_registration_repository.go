package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantsqlc "maagi/internal/modules/tenant/infrastructure/sqlc"
	tenantdb "maagi/internal/modules/tenant/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// postgres_registration_repository.go — sqlc/pgx implementation of
// interfaces.RegistrationRepository. Registrations are created pre-tenant
// (self-service sign-up) so most operations run system-scoped; inCtxRLSTx
// reproduces the retired GORM app.DB posture exactly (ambient tenant GUCs when
// present, otherwise a system tx).

// PostgresRegistrationRepository implements interfaces.RegistrationRepository.
type PostgresRegistrationRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRegistrationRepository creates a new sqlc/pgx registration repository.
func NewPostgresRegistrationRepository(pool *pgxpool.Pool) interfaces.RegistrationRepository {
	return &PostgresRegistrationRepository{pool: pool}
}

// Create creates a new registration record.
func (r *PostgresRegistrationRepository) Create(ctx context.Context, registration *tenantDomain.Registration) error {
	params, err := registrationInsertParams(registration)
	if err != nil {
		return fmt.Errorf("failed to convert registration to model: %w", err)
	}
	err = inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tenantsqlc.NewQuerier(tx).InsertRegistration(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}
	return nil
}

// FindByID retrieves a registration by its ID.
func (r *PostgresRegistrationRepository) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Registration, error) {
	var out *tenantDomain.Registration
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := tenantsqlc.NewQuerier(tx).GetRegistrationByID(ctx, idToPgUUID(id))
		if err != nil {
			return err
		}
		reg, mErr := registrationRowToDomain(row)
		out = reg
		return mErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("registration not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find registration: %w", err)
	}
	return out, nil
}

// UpdateStatus updates the status of a registration.
func (r *PostgresRegistrationRepository) UpdateStatus(ctx context.Context, id domain.ID, status tenantDomain.RegistrationStatus, resultData map[string]interface{}) error {
	var resultJSON []byte
	if resultData != nil {
		b, err := json.Marshal(resultData)
		if err != nil {
			return fmt.Errorf("failed to marshal result data: %w", err)
		}
		resultJSON = b
	}
	var completedAt pgtype.Timestamp
	if status == tenantDomain.RegistrationStatusCompleted {
		completedAt = pgTimestamp(time.Now().UTC())
	}

	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tenantsqlc.NewQuerier(tx).UpdateRegistrationStatus(ctx, tenantdb.UpdateRegistrationStatusParams{
			ID:          idToPgUUID(id),
			Status:      string(status),
			ResultData:  resultJSON,
			CompletedAt: completedAt,
			UpdatedAt:   pgTimestamp(time.Now().UTC()),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to update registration status: %w", err)
	}
	return nil
}

// FindPendingExpired finds registrations that are pending and have expired.
func (r *PostgresRegistrationRepository) FindPendingExpired(ctx context.Context) ([]*tenantDomain.Registration, error) {
	var registrations []*tenantDomain.Registration
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tenantsqlc.NewQuerier(tx).FindPendingExpiredRegistrations(ctx, tenantdb.FindPendingExpiredRegistrationsParams{
			Status:    string(tenantDomain.RegistrationStatusPending),
			ExpiresAt: pgTimestamp(time.Now()),
		})
		if err != nil {
			return err
		}
		registrations = make([]*tenantDomain.Registration, 0, len(rows))
		for i := range rows {
			reg, mErr := registrationExpiredRowToDomain(rows[i])
			if mErr != nil {
				continue // Log-and-skip, matching the GORM behaviour.
			}
			registrations = append(registrations, reg)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find expired registrations: %w", err)
	}
	return registrations, nil
}

// CountByIPAddress counts registrations from a specific IP within a time window.
func (r *PostgresRegistrationRepository) CountByIPAddress(ctx context.Context, ipAddress string, since time.Time) (int, error) {
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountRegistrationsByIPAddress(ctx, tenantdb.CountRegistrationsByIPAddressParams{
			Column1:   ipAddress,
			CreatedAt: pgTimestamp(since),
		})
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count registrations by IP: %w", err)
	}
	return int(count), nil
}

// CountByEmail counts registrations for a specific email within a time window.
func (r *PostgresRegistrationRepository) CountByEmail(ctx context.Context, email string, since time.Time) (int, error) {
	var count int64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := tenantsqlc.NewQuerier(tx).CountRegistrationsByEmail(ctx, tenantdb.CountRegistrationsByEmailParams{
			Column1:   email,
			CreatedAt: pgTimestamp(since),
		})
		count = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count registrations by email: %w", err)
	}
	return int(count), nil
}

// --- mapping ----------------------------------------------------------------

func registrationInsertParams(reg *tenantDomain.Registration) (tenantdb.InsertRegistrationParams, error) {
	requestJSON, err := json.Marshal(reg.RequestData)
	if err != nil {
		return tenantdb.InsertRegistrationParams{}, err
	}
	var resultJSON []byte
	if reg.ResultData != nil {
		b, err := json.Marshal(reg.ResultData)
		if err != nil {
			return tenantdb.InsertRegistrationParams{}, err
		}
		resultJSON = b
	}
	return tenantdb.InsertRegistrationParams{
		ID:             idToPgUUID(reg.ID),
		Status:         string(reg.Status),
		RequestData:    json.RawMessage(requestJSON),
		ResultData:     resultJSON,
		Column5:        reg.IPAddress,
		UserAgent:      pgText(reg.UserAgent),
		FraudScore:     pgtype.Int4{Int32: int32(reg.FraudScore), Valid: true},
		BlockReason:    pgTextFromPtr(reg.BlockReason),
		TenantID:       idPtrToPgUUID(reg.TenantID),
		AdminUserID:    idPtrToPgUUID(reg.AdminUserID),
		ActivationCode: pgTextFromPtr(reg.ActivationCode),
		FailureReason:  pgTextFromPtr(reg.FailureReason),
		CreatedAt:      pgTimestamp(reg.CreatedAt),
		UpdatedAt:      pgTimestamp(reg.UpdatedAt),
		ExpiresAt:      pgTimestamp(reg.ExpiresAt),
		CompletedAt:    pgTimestampFromPtr(reg.CompletedAt),
	}, nil
}

func registrationRowToDomain(row tenantdb.GetRegistrationByIDRow) (*tenantDomain.Registration, error) {
	return buildRegistration(registrationFields{
		ID:             row.ID,
		Status:         row.Status,
		RequestData:    row.RequestData,
		ResultData:     row.ResultData,
		IPAddress:      row.IpAddress,
		UserAgent:      row.UserAgent,
		FraudScore:     row.FraudScore,
		BlockReason:    row.BlockReason,
		TenantID:       row.TenantID,
		AdminUserID:    row.AdminUserID,
		ActivationCode: row.ActivationCode,
		FailureReason:  row.FailureReason,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		ExpiresAt:      row.ExpiresAt,
		CompletedAt:    row.CompletedAt,
	})
}

func registrationExpiredRowToDomain(row tenantdb.FindPendingExpiredRegistrationsRow) (*tenantDomain.Registration, error) {
	return buildRegistration(registrationFields{
		ID:             row.ID,
		Status:         row.Status,
		RequestData:    row.RequestData,
		ResultData:     row.ResultData,
		IPAddress:      row.IpAddress,
		UserAgent:      row.UserAgent,
		FraudScore:     row.FraudScore,
		BlockReason:    row.BlockReason,
		TenantID:       row.TenantID,
		AdminUserID:    row.AdminUserID,
		ActivationCode: row.ActivationCode,
		FailureReason:  row.FailureReason,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		ExpiresAt:      row.ExpiresAt,
		CompletedAt:    row.CompletedAt,
	})
}

// registrationFields is the common column set shared by the two registration
// row shapes (GetRegistrationByIDRow / FindPendingExpiredRegistrationsRow), both
// of which select ip_address::text so IpAddress is a plain string.
type registrationFields struct {
	ID             pgtype.UUID
	Status         string
	RequestData    json.RawMessage
	ResultData     []byte
	IPAddress      string
	UserAgent      pgtype.Text
	FraudScore     pgtype.Int4
	BlockReason    pgtype.Text
	TenantID       pgtype.UUID
	AdminUserID    pgtype.UUID
	ActivationCode pgtype.Text
	FailureReason  pgtype.Text
	CreatedAt      pgtype.Timestamp
	UpdatedAt      pgtype.Timestamp
	ExpiresAt      pgtype.Timestamp
	CompletedAt    pgtype.Timestamp
}

func buildRegistration(f registrationFields) (*tenantDomain.Registration, error) {
	reg := &tenantDomain.Registration{
		ID:             pgUUIDToID(f.ID),
		Status:         tenantDomain.RegistrationStatus(f.Status),
		IPAddress:      f.IPAddress,
		UserAgent:      textVal(f.UserAgent),
		FraudScore:     int(f.FraudScore.Int32),
		BlockReason:    textPtr(f.BlockReason),
		TenantID:       pgUUIDToIDPtr(f.TenantID),
		AdminUserID:    pgUUIDToIDPtr(f.AdminUserID),
		ActivationCode: textPtr(f.ActivationCode),
		FailureReason:  textPtr(f.FailureReason),
		CreatedAt:      tsToTime(f.CreatedAt),
		UpdatedAt:      tsToTime(f.UpdatedAt),
		ExpiresAt:      tsToTime(f.ExpiresAt),
		CompletedAt:    tsToTimePtr(f.CompletedAt),
	}
	if len(f.RequestData) > 0 && string(f.RequestData) != "null" {
		if err := json.Unmarshal(f.RequestData, &reg.RequestData); err != nil {
			return nil, err
		}
	}
	if len(f.ResultData) > 0 && string(f.ResultData) != "null" {
		if err := json.Unmarshal(f.ResultData, &reg.ResultData); err != nil {
			return nil, err
		}
	}
	return reg, nil
}
