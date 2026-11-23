package repositories

// lease_settlement_repository.go — pgx (pilot pool) repo for the move-out final
// settlement aggregate (solde de tout compte). RLS-fenced; Money stored as JSONB
// via the Money value object's driver.Valuer/sql.Scanner.

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/infrastructure/database"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// LeaseSettlementRepository is the pgx implementation.
type LeaseSettlementRepository struct {
	pilotPool *pgxpool.Pool
}

// NewLeaseSettlementRepository constructs the repo.
func NewLeaseSettlementRepository(pilotPool *pgxpool.Pool) *LeaseSettlementRepository {
	return &LeaseSettlementRepository{pilotPool: pilotPool}
}

const settlementSelect = `
	SELECT id, tenant_id, lease_id, move_event_id, renter_id, property_id, security_deposit,
	       status, refund_deadline, exit_inspection_ref, notes, finalized_at,
	       created_at, updated_at, created_by, updated_by
	FROM rental.lease_settlements `

// FindByMoveEvent returns the settlement for a move-out (nil if none).
func (r *LeaseSettlementRepository) FindByMoveEvent(ctx context.Context, tenantID, moveEventID sharedDomain.ID) (*rentalDomain.LeaseSettlement, error) {
	return r.findOne(ctx, tenantID, `WHERE tenant_id = $1::uuid AND move_event_id = $2::uuid`, tenantID.String(), moveEventID.String())
}

// FindByID returns a settlement by id (nil if absent).
func (r *LeaseSettlementRepository) FindByID(ctx context.Context, tenantID, id sharedDomain.ID) (*rentalDomain.LeaseSettlement, error) {
	return r.findOne(ctx, tenantID, `WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID.String(), id.String())
}

func (r *LeaseSettlementRepository) findOne(ctx context.Context, tenantID sharedDomain.ID, where string, args ...any) (*rentalDomain.LeaseSettlement, error) {
	var s *rentalDomain.LeaseSettlement
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, settlementSelect+where, args...)
			loaded, err := scanLeaseSettlement(row)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if err := r.loadLines(ctx, tx, loaded); err != nil {
				return err
			}
			s = loaded
			return nil
		})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *LeaseSettlementRepository) loadLines(ctx context.Context, tx pgx.Tx, s *rentalDomain.LeaseSettlement) error {
	rows, err := tx.Query(ctx, `
		SELECT id, tenant_id, settlement_id, section, label, amount, source, bareme_ref,
		       evidence_file_id, work_order_id, created_at, updated_at, created_by, updated_by
		FROM rental.lease_settlement_lines WHERE settlement_id = $1 ORDER BY created_at ASC`, s.ID.String())
	if err != nil {
		return fmt.Errorf("list settlement lines: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			l           rentalDomain.SettlementLine
			id          string
			tenantID    string
			settID      string
			section     string
			source      string
			evidence    *string
			workOrder   *string
			createdBy   string
			updatedBy   string
		)
		if err := rows.Scan(&id, &tenantID, &settID, &section, &l.Label, &l.Amount, &source, &l.BaremeRef,
			&evidence, &workOrder, &l.CreatedAt, &l.UpdatedAt, &createdBy, &updatedBy); err != nil {
			return err
		}
		if l.ID, err = sharedDomain.ParseID(id); err != nil {
			return err
		}
		if l.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
			return err
		}
		if l.SettlementID, err = sharedDomain.ParseID(settID); err != nil {
			return err
		}
		if createdBy != "" {
			l.CreatedBy, _ = sharedDomain.ParseID(createdBy)
		}
		if updatedBy != "" {
			l.UpdatedBy, _ = sharedDomain.ParseID(updatedBy)
		}
		l.Section = rentalDomain.SettlementSection(section)
		l.Source = rentalDomain.SettlementLineSource(source)
		if l.EvidenceFileID, err = parseOptID(evidence); err != nil {
			return err
		}
		if l.WorkOrderID, err = parseOptID(workOrder); err != nil {
			return err
		}
		s.Lines = append(s.Lines, l)
	}
	return rows.Err()
}

// Upsert saves the settlement and replaces its lines in one tx.
func (r *LeaseSettlementRepository) Upsert(ctx context.Context, s *rentalDomain.LeaseSettlement) error {
	return database.RunInTenantTx(ctx, r.pilotPool, s.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO rental.lease_settlements (
					id, tenant_id, lease_id, move_event_id, renter_id, property_id, security_deposit,
					status, refund_deadline, exit_inspection_ref, notes, finalized_at,
					created_at, updated_at, created_by, updated_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
				ON CONFLICT (id) DO UPDATE SET
					move_event_id = EXCLUDED.move_event_id,
					renter_id = EXCLUDED.renter_id,
					property_id = EXCLUDED.property_id,
					security_deposit = EXCLUDED.security_deposit,
					status = EXCLUDED.status,
					refund_deadline = EXCLUDED.refund_deadline,
					exit_inspection_ref = EXCLUDED.exit_inspection_ref,
					notes = EXCLUDED.notes,
					finalized_at = EXCLUDED.finalized_at,
					updated_at = EXCLUDED.updated_at,
					updated_by = EXCLUDED.updated_by`,
				s.ID.String(), s.TenantID.String(), s.LeaseID.String(), optIDStr(s.MoveEventID), optIDStr(&s.RenterID), optIDStr(&s.PropertyID), s.SecurityDeposit,
				string(s.Status), s.RefundDeadline, s.ExitInspectionRef, s.Notes, s.FinalizedAt,
				s.CreatedAt, s.UpdatedAt, s.CreatedBy.String(), s.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("upsert lease settlement: %w", err)
			}
			// Replace lines.
			if _, err := tx.Exec(ctx, `DELETE FROM rental.lease_settlement_lines WHERE settlement_id = $1`, s.ID.String()); err != nil {
				return fmt.Errorf("clear settlement lines: %w", err)
			}
			for _, l := range s.Lines {
				if _, err := tx.Exec(ctx, `
					INSERT INTO rental.lease_settlement_lines (
						id, tenant_id, settlement_id, section, label, amount, source, bareme_ref,
						evidence_file_id, work_order_id, created_at, updated_at, created_by, updated_by
					) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
					l.ID.String(), s.TenantID.String(), s.ID.String(), string(l.Section), l.Label, l.Amount, string(l.Source), l.BaremeRef,
					optIDStr(l.EvidenceFileID), optIDStr(l.WorkOrderID), l.CreatedAt, l.UpdatedAt, l.CreatedBy.String(), l.UpdatedBy.String(),
				); err != nil {
					return fmt.Errorf("insert settlement line: %w", err)
				}
			}
			return nil
		})
}

func scanLeaseSettlement(row pgx.Row) (*rentalDomain.LeaseSettlement, error) {
	var (
		s          rentalDomain.LeaseSettlement
		id         string
		tenantID   string
		leaseID    string
		moveEvent  *string
		renterID   *string
		propertyID *string
		status     string
		createdBy  string
		updatedBy  string
	)
	if err := row.Scan(&id, &tenantID, &leaseID, &moveEvent, &renterID, &propertyID, &s.SecurityDeposit,
		&status, &s.RefundDeadline, &s.ExitInspectionRef, &s.Notes, &s.FinalizedAt,
		&s.CreatedAt, &s.UpdatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	var err error
	if s.ID, err = sharedDomain.ParseID(id); err != nil {
		return nil, err
	}
	if s.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, err
	}
	if s.LeaseID, err = sharedDomain.ParseID(leaseID); err != nil {
		return nil, err
	}
	if s.MoveEventID, err = parseOptID(moveEvent); err != nil {
		return nil, err
	}
	if rid, perr := parseOptID(renterID); perr == nil && rid != nil {
		s.RenterID = *rid
	}
	if pid, perr := parseOptID(propertyID); perr == nil && pid != nil {
		s.PropertyID = *pid
	}
	if createdBy != "" {
		s.CreatedBy, _ = sharedDomain.ParseID(createdBy)
	}
	if updatedBy != "" {
		s.UpdatedBy, _ = sharedDomain.ParseID(updatedBy)
	}
	s.Status = rentalDomain.SettlementStatus(status)
	return &s, nil
}
