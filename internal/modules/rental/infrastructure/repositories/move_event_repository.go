package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// MoveEventRepository implements rentalDomain.MoveEventRepository on plain pgx
// over the RLS-fenced pilot pool — hand-rolled SQL, mirroring the financial
// receipt/promise repositories. Every op runs in its own tenant-scoped tx
// (database.RunInTenantTx); photos reference the files module by id (uuid[]).
type MoveEventRepository struct {
	pilotPool *pgxpool.Pool
}

// NewMoveEventRepository builds a pgx-backed MoveEventRepository.
func NewMoveEventRepository(pilotPool *pgxpool.Pool) *MoveEventRepository {
	return &MoveEventRepository{pilotPool: pilotPool}
}

var _ rentalDomain.MoveEventRepository = (*MoveEventRepository)(nil)

const moveEventColumns = `id, tenant_id, lease_id, direction, status, scheduled_at,
	started_at, completed_at, assignee_id, notes, created_at, updated_at, created_by, updated_by`

// moveEventLocals holds the scan targets for a move_events row and builds the
// domain entity, shared by scanMoveEvent (14 base cols) and scanMoveEventWithNames
// (base + renter/property display columns).
type moveEventLocals struct {
	m                rentalDomain.MoveEvent
	id               string
	tenantID         string
	leaseID          string
	direction        string
	status           string
	assigneeID       *string
	createdBy        string
	updatedBy        string
	renterName       string
	renterSalutation string
	propTitle        string
}

func (l *moveEventLocals) baseTargets() []any {
	return []any{
		&l.id, &l.tenantID, &l.leaseID, &l.direction, &l.status, &l.m.ScheduledAt,
		&l.m.StartedAt, &l.m.CompletedAt, &l.assigneeID, &l.m.Notes, &l.m.CreatedAt, &l.m.UpdatedAt, &l.createdBy, &l.updatedBy,
	}
}

func (l *moveEventLocals) build() (*rentalDomain.MoveEvent, error) {
	var err error
	if l.m.ID, err = sharedDomain.ParseID(l.id); err != nil {
		return nil, fmt.Errorf("parse move_event id: %w", err)
	}
	if l.m.TenantID, err = sharedDomain.ParseID(l.tenantID); err != nil {
		return nil, fmt.Errorf("parse move_event tenant_id: %w", err)
	}
	if l.m.LeaseID, err = sharedDomain.ParseID(l.leaseID); err != nil {
		return nil, fmt.Errorf("parse move_event lease_id: %w", err)
	}
	if l.m.CreatedBy, err = sharedDomain.ParseID(l.createdBy); err != nil {
		return nil, fmt.Errorf("parse move_event created_by: %w", err)
	}
	if l.m.UpdatedBy, err = sharedDomain.ParseID(l.updatedBy); err != nil {
		return nil, fmt.Errorf("parse move_event updated_by: %w", err)
	}
	if l.m.AssigneeID, err = parseOptID(l.assigneeID); err != nil {
		return nil, fmt.Errorf("parse move_event assignee_id: %w", err)
	}
	l.m.Direction = rentalDomain.MoveDirection(l.direction)
	l.m.Status = rentalDomain.MoveStatus(l.status)
	l.m.RenterName = l.renterName
	l.m.RenterSalutation = l.renterSalutation
	l.m.PropertyTitle = l.propTitle
	return &l.m, nil
}

func scanMoveEvent(row pgx.Row) (*rentalDomain.MoveEvent, error) {
	var l moveEventLocals
	if err := row.Scan(l.baseTargets()...); err != nil {
		return nil, err
	}
	return l.build()
}

func scanMoveEventWithNames(row pgx.Row) (*rentalDomain.MoveEvent, error) {
	var l moveEventLocals
	if err := row.Scan(append(l.baseTargets(), &l.renterName, &l.propTitle, &l.renterSalutation)...); err != nil {
		return nil, err
	}
	return l.build()
}

// Create inserts a scheduled handover.
func (r *MoveEventRepository) Create(ctx context.Context, m *rentalDomain.MoveEvent) error {
	return database.RunInTenantTx(ctx, r.pilotPool, m.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO rental.move_events (
					id, tenant_id, lease_id, direction, status, scheduled_at,
					started_at, completed_at, assignee_id, notes, created_at, updated_at, created_by, updated_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
				m.ID.String(), m.TenantID.String(), m.LeaseID.String(), string(m.Direction), string(m.Status), m.ScheduledAt,
				m.StartedAt, m.CompletedAt, optIDStr(m.AssigneeID), m.Notes, m.CreatedAt, m.UpdatedAt, m.CreatedBy.String(), m.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("create move event: %w", err)
			}
			return nil
		})
}

// FindByID returns one handover, or (nil, nil) when absent.
func (r *MoveEventRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.MoveEvent, error) {
	var out *rentalDomain.MoveEvent
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, `SELECT `+moveEventColumns+` FROM rental.move_events WHERE id = $1`, id.String())
			m, err := scanMoveEvent(row)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = m
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("load move event %s: %w", id, err)
	}
	return out, nil
}

// List returns a filtered page of handovers plus the total matching count.
func (r *MoveEventRepository) List(ctx context.Context, tenantID sharedDomain.ID, f rentalDomain.MoveEventFilter) ([]*rentalDomain.MoveEvent, int64, error) {
	var (
		events []*rentalDomain.MoveEvent
		total  int64
	)
	direction := optEnumStr((*string)(f.Direction))
	status := optEnumStr((*string)(f.Status))
	leaseID := optIDStr(f.LeaseID)
	renterID := optIDStr(f.RenterID)
	limit := f.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// $7 renter filter scopes to the renter's own leases (renter-portal) — it
	// references l.renter_id, so the count query also joins rental.leases.
	const whereSQL = `WHERE me.tenant_id = $1::uuid
		AND ($2::text IS NULL OR me.direction = $2)
		AND ($3::text IS NULL OR me.status = $3)
		AND ($4::uuid IS NULL OR me.lease_id = $4::uuid)
		AND ($5::timestamptz IS NULL OR me.scheduled_at >= $5)
		AND ($6::timestamptz IS NULL OR me.scheduled_at < $6)
		AND ($7::uuid IS NULL OR l.renter_id = $7::uuid)`

	const fromJoin = `FROM rental.move_events me
		JOIN rental.leases l ON l.id = me.lease_id AND l.tenant_id = me.tenant_id
		LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = me.tenant_id
		LEFT JOIN property.properties prop ON prop.id = l.property_id `

	// Qualified base columns + a renter/property display join (mirrors the arrears
	// reader) so the queue shows who/where without an N+1 fetch.
	const listSelect = `
		SELECT me.id, me.tenant_id, me.lease_id, me.direction, me.status, me.scheduled_at,
		       me.started_at, me.completed_at, me.assignee_id, me.notes, me.created_at, me.updated_at,
		       me.created_by, me.updated_by,
		       COALESCE(NULLIF(TRIM(COALESCE(r.first_name,'') || ' ' || COALESCE(r.last_name,'')), ''), NULLIF(r.company_name,''), '')::text AS renter_name,
		       COALESCE(prop.title, prop.property_code, '')::text AS property_title,
		       CASE WHEN COALESCE(r.renter_type::text,'individual') IN ('individual', 'individual_enterprise') THEN COALESCE(NULLIF(r.salutation,''),'') ELSE '' END::text AS renter_salutation
		` + fromJoin

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) `+fromJoin+whereSQL,
				tenantID.String(), direction, status, leaseID, f.From, f.To, renterID,
			).Scan(&total); err != nil {
				return fmt.Errorf("count move events: %w", err)
			}
			rows, err := tx.Query(ctx,
				listSelect+whereSQL+` ORDER BY COALESCE(me.scheduled_at, me.created_at) ASC LIMIT $8 OFFSET $9`,
				tenantID.String(), direction, status, leaseID, f.From, f.To, renterID, limit, f.Offset,
			)
			if err != nil {
				return fmt.Errorf("list move events: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				m, err := scanMoveEventWithNames(rows)
				if err != nil {
					return err
				}
				events = append(events, m)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

// Summary returns the workspace KPI counts for the tenant.
func (r *MoveEventRepository) Summary(ctx context.Context, tenantID sharedDomain.ID) (rentalDomain.MoveEventSummary, error) {
	var s rentalDomain.MoveEventSummary
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var mi, mo, ip, cr, ov int64
			if err := tx.QueryRow(ctx, `
				SELECT
					COUNT(*) FILTER (WHERE direction='move_in'  AND status='scheduled'),
					COUNT(*) FILTER (WHERE direction='move_out' AND status='scheduled'),
					COUNT(*) FILTER (WHERE status IN ('in_progress','inspection_done')),
					COUNT(*) FILTER (WHERE status='completed' AND completed_at >= now() - interval '30 days'),
					COUNT(*) FILTER (WHERE status IN ('scheduled','in_progress','inspection_done') AND scheduled_at < now())
				FROM rental.move_events WHERE tenant_id = $1::uuid`,
				tenantID.String(),
			).Scan(&mi, &mo, &ip, &cr, &ov); err != nil {
				return fmt.Errorf("move event summary: %w", err)
			}
			s.ScheduledMoveIns = int(mi)
			s.ScheduledMoveOuts = int(mo)
			s.InProgress = int(ip)
			s.CompletedRecent = int(cr)
			s.Overdue = int(ov)
			return nil
		})
	if err != nil {
		return rentalDomain.MoveEventSummary{}, err
	}
	return s, nil
}

// Update persists the mutable move-event fields.
func (r *MoveEventRepository) Update(ctx context.Context, m *rentalDomain.MoveEvent) error {
	return database.RunInTenantTx(ctx, r.pilotPool, m.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			ct, err := tx.Exec(ctx, `
				UPDATE rental.move_events SET
					direction = $2, status = $3, scheduled_at = $4, started_at = $5, completed_at = $6,
					assignee_id = $7, notes = $8, updated_at = $9, updated_by = $10
				WHERE id = $1`,
				m.ID.String(), string(m.Direction), string(m.Status), m.ScheduledAt, m.StartedAt, m.CompletedAt,
				optIDStr(m.AssigneeID), m.Notes, m.UpdatedAt, m.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("update move event: %w", err)
			}
			if ct.RowsAffected() == 0 {
				return fmt.Errorf("move event %s not found", m.ID)
			}
			return nil
		})
}

// SaveConditionReport upserts the report (by id) and REPLACES its line items.
func (r *MoveEventRepository) SaveConditionReport(ctx context.Context, rep *rentalDomain.ConditionReport) error {
	acceptance, err := marshalJSONBMap(rep.Acceptance)
	if err != nil {
		return err
	}
	return database.RunInTenantTx(ctx, r.pilotPool, rep.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `
				INSERT INTO rental.condition_reports (
					id, tenant_id, move_event_id, kind, signed_by, signed_at, acceptance,
					created_at, updated_at, created_by, updated_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
				ON CONFLICT (id) DO UPDATE SET
					kind = EXCLUDED.kind, signed_by = EXCLUDED.signed_by, signed_at = EXCLUDED.signed_at,
					acceptance = EXCLUDED.acceptance, updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
				rep.ID.String(), rep.TenantID.String(), rep.MoveEventID.String(), string(rep.Kind),
				optIDStr(rep.SignedBy), rep.SignedAt, acceptance, rep.CreatedAt, rep.UpdatedAt, rep.CreatedBy.String(), rep.UpdatedBy.String(),
			); err != nil {
				return fmt.Errorf("upsert condition report: %w", err)
			}
			if _, err := tx.Exec(ctx, `DELETE FROM rental.condition_report_items WHERE condition_report_id = $1`, rep.ID.String()); err != nil {
				return fmt.Errorf("clear condition report items: %w", err)
			}
			for _, it := range rep.Items {
				itemID := it.ID
				if itemID.IsEmpty() {
					itemID = sharedDomain.NewID()
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO rental.condition_report_items (
						id, tenant_id, condition_report_id, area, item, condition, notes, photo_file_ids
					) VALUES ($1,$2,$3,$4,$5,$6,$7,$8::uuid[])`,
					itemID.String(), rep.TenantID.String(), rep.ID.String(), it.Area, it.Item, it.Condition, it.Notes, idStrings(it.PhotoFileIDs),
				); err != nil {
					return fmt.Errorf("insert condition report item: %w", err)
				}
			}
			return nil
		})
}

// GetConditionReports loads a handover's condition reports with their items.
func (r *MoveEventRepository) GetConditionReports(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*rentalDomain.ConditionReport, error) {
	var reports []*rentalDomain.ConditionReport
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `
				SELECT id, tenant_id, move_event_id, kind, signed_by, signed_at, acceptance,
				       created_at, updated_at, created_by, updated_by
				FROM rental.condition_reports WHERE move_event_id = $1 ORDER BY created_at ASC`, moveEventID.String())
			if err != nil {
				return fmt.Errorf("list condition reports: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				rep, err := scanConditionReport(rows)
				if err != nil {
					return err
				}
				reports = append(reports, rep)
			}
			if err := rows.Err(); err != nil {
				return err
			}
			for _, rep := range reports {
				if err := r.loadItems(ctx, tx, rep); err != nil {
					return err
				}
				if err := r.loadSignatures(ctx, tx, rep); err != nil {
					return err
				}
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return reports, nil
}

// loadSignatures loads a report's two-party signatures.
func (r *MoveEventRepository) loadSignatures(ctx context.Context, tx pgx.Tx, rep *rentalDomain.ConditionReport) error {
	rows, err := tx.Query(ctx, `
		SELECT id, tenant_id, condition_report_id, role, method, signatory_name, signed_by, signature_file_id, signed_at, created_at, created_by
		FROM rental.condition_report_signatures WHERE condition_report_id = $1 ORDER BY created_at ASC`, rep.ID.String())
	if err != nil {
		return fmt.Errorf("list condition report signatures: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			sig       rentalDomain.ConditionReportSignature
			id        string
			tenantID  string
			reportID  string
			role      string
			method    string
			signedBy  *string
			sigFileID *string
			createdBy string
		)
		if err := rows.Scan(&id, &tenantID, &reportID, &role, &method, &sig.SignatoryName, &signedBy, &sigFileID, &sig.SignedAt, &sig.CreatedAt, &createdBy); err != nil {
			return err
		}
		if sig.ID, err = sharedDomain.ParseID(id); err != nil {
			return err
		}
		if sig.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
			return err
		}
		if sig.ConditionReportID, err = sharedDomain.ParseID(reportID); err != nil {
			return err
		}
		if createdBy != "" {
			if sig.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
				return err
			}
		}
		sig.Role = rentalDomain.SignatureRole(role)
		sig.Method = rentalDomain.SignatureMethod(method)
		if sig.SignedBy, err = parseOptID(signedBy); err != nil {
			return fmt.Errorf("parse signature signed_by: %w", err)
		}
		if sig.SignatureFileID, err = parseOptID(sigFileID); err != nil {
			return fmt.Errorf("parse signature file id: %w", err)
		}
		rep.Signatures = append(rep.Signatures, sig)
	}
	return rows.Err()
}

// UpsertConditionReportSignature records a party's signature (one per role per
// report; re-signing updates in place).
func (r *MoveEventRepository) UpsertConditionReportSignature(ctx context.Context, sig *rentalDomain.ConditionReportSignature) error {
	return database.RunInTenantTx(ctx, r.pilotPool, sig.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO rental.condition_report_signatures (
					id, tenant_id, condition_report_id, role, method, signatory_name, signed_by, signature_file_id, signed_at, created_at, created_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
				ON CONFLICT (condition_report_id, role) DO UPDATE SET
					method = EXCLUDED.method,
					signatory_name = EXCLUDED.signatory_name,
					signed_by = EXCLUDED.signed_by,
					signature_file_id = EXCLUDED.signature_file_id,
					signed_at = EXCLUDED.signed_at`,
				sig.ID.String(), sig.TenantID.String(), sig.ConditionReportID.String(), string(sig.Role), string(sig.Method),
				sig.SignatoryName, optIDStr(sig.SignedBy), optIDStr(sig.SignatureFileID), sig.SignedAt, sig.CreatedAt, sig.CreatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("upsert condition report signature: %w", err)
			}
			return nil
		})
}

func (r *MoveEventRepository) loadItems(ctx context.Context, tx pgx.Tx, rep *rentalDomain.ConditionReport) error {
	rows, err := tx.Query(ctx, `
		SELECT id, area, item, condition, notes, photo_file_ids
		FROM rental.condition_report_items WHERE condition_report_id = $1 ORDER BY created_at ASC`, rep.ID.String())
	if err != nil {
		return fmt.Errorf("list condition report items: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			it     rentalDomain.ConditionReportItem
			itemID string
			photos []string
		)
		if err := rows.Scan(&itemID, &it.Area, &it.Item, &it.Condition, &it.Notes, &photos); err != nil {
			return err
		}
		if it.ID, err = sharedDomain.ParseID(itemID); err != nil {
			return fmt.Errorf("parse condition item id: %w", err)
		}
		if it.PhotoFileIDs, err = parseIDs(photos); err != nil {
			return fmt.Errorf("parse condition item photos: %w", err)
		}
		rep.Items = append(rep.Items, it)
	}
	return rows.Err()
}

// AddMeterReading inserts one reading.
func (r *MoveEventRepository) AddMeterReading(ctx context.Context, m *rentalDomain.MeterReading) error {
	return database.RunInTenantTx(ctx, r.pilotPool, m.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO rental.meter_readings (
					id, tenant_id, move_event_id, utility, value, unit, read_at, photo_file_id,
					created_at, updated_at, created_by, updated_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				m.ID.String(), m.TenantID.String(), m.MoveEventID.String(), m.Utility, m.Value, m.Unit, m.ReadAt, optIDStr(m.PhotoFileID),
				m.CreatedAt, m.UpdatedAt, m.CreatedBy.String(), m.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("add meter reading: %w", err)
			}
			return nil
		})
}

// GetMeterReadings loads a handover's meter readings.
func (r *MoveEventRepository) GetMeterReadings(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*rentalDomain.MeterReading, error) {
	var readings []*rentalDomain.MeterReading
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `
				SELECT id, tenant_id, move_event_id, utility, value, unit, read_at, photo_file_id,
				       created_at, updated_at, created_by, updated_by
				FROM rental.meter_readings WHERE move_event_id = $1 ORDER BY created_at ASC`, moveEventID.String())
			if err != nil {
				return fmt.Errorf("list meter readings: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				m, err := scanMeterReading(rows)
				if err != nil {
					return err
				}
				readings = append(readings, m)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return readings, nil
}

// AddKeyCustody inserts one key custody record.
func (r *MoveEventRepository) AddKeyCustody(ctx context.Context, k *rentalDomain.KeyCustody) error {
	return database.RunInTenantTx(ctx, r.pilotPool, k.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO rental.key_custody (
					id, tenant_id, move_event_id, label, count, holder_id, action, occurred_at,
					created_at, updated_at, created_by, updated_by
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				k.ID.String(), k.TenantID.String(), k.MoveEventID.String(), k.Label, k.Count, optIDStr(k.HolderID), string(k.Action), k.OccurredAt,
				k.CreatedAt, k.UpdatedAt, k.CreatedBy.String(), k.UpdatedBy.String(),
			)
			if err != nil {
				return fmt.Errorf("add key custody: %w", err)
			}
			return nil
		})
}

// GetKeyCustody loads a handover's key custody records.
func (r *MoveEventRepository) GetKeyCustody(ctx context.Context, moveEventID, tenantID sharedDomain.ID) ([]*rentalDomain.KeyCustody, error) {
	var keys []*rentalDomain.KeyCustody
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `
				SELECT id, tenant_id, move_event_id, label, count, holder_id, action, occurred_at,
				       created_at, updated_at, created_by, updated_by
				FROM rental.key_custody WHERE move_event_id = $1 ORDER BY created_at ASC`, moveEventID.String())
			if err != nil {
				return fmt.Errorf("list key custody: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				k, err := scanKeyCustody(rows)
				if err != nil {
					return err
				}
				keys = append(keys, k)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return keys, nil
}

// ── scan helpers ─────────────────────────────────────────────────────────────

func scanConditionReport(row pgx.Row) (*rentalDomain.ConditionReport, error) {
	var (
		rep         rentalDomain.ConditionReport
		id          string
		tenantID    string
		moveEventID string
		kind        string
		signedBy    *string
		acceptance  []byte
		createdBy   string
		updatedBy   string
	)
	if err := row.Scan(&id, &tenantID, &moveEventID, &kind, &signedBy, &rep.SignedAt, &acceptance,
		&rep.CreatedAt, &rep.UpdatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	var err error
	if rep.ID, err = sharedDomain.ParseID(id); err != nil {
		return nil, err
	}
	if rep.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, err
	}
	if rep.MoveEventID, err = sharedDomain.ParseID(moveEventID); err != nil {
		return nil, err
	}
	if rep.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
		return nil, err
	}
	if rep.UpdatedBy, err = sharedDomain.ParseID(updatedBy); err != nil {
		return nil, err
	}
	if rep.SignedBy, err = parseOptID(signedBy); err != nil {
		return nil, err
	}
	if len(acceptance) > 0 {
		if err := json.Unmarshal(acceptance, &rep.Acceptance); err != nil {
			return nil, fmt.Errorf("parse acceptance: %w", err)
		}
	}
	rep.Kind = rentalDomain.ConditionReportKind(kind)
	return &rep, nil
}

func scanMeterReading(row pgx.Row) (*rentalDomain.MeterReading, error) {
	var (
		m           rentalDomain.MeterReading
		id          string
		tenantID    string
		moveEventID string
		photoID     *string
		createdBy   string
		updatedBy   string
	)
	if err := row.Scan(&id, &tenantID, &moveEventID, &m.Utility, &m.Value, &m.Unit, &m.ReadAt, &photoID,
		&m.CreatedAt, &m.UpdatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	var err error
	if m.ID, err = sharedDomain.ParseID(id); err != nil {
		return nil, err
	}
	if m.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, err
	}
	if m.MoveEventID, err = sharedDomain.ParseID(moveEventID); err != nil {
		return nil, err
	}
	if m.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
		return nil, err
	}
	if m.UpdatedBy, err = sharedDomain.ParseID(updatedBy); err != nil {
		return nil, err
	}
	if m.PhotoFileID, err = parseOptID(photoID); err != nil {
		return nil, err
	}
	return &m, nil
}

func scanKeyCustody(row pgx.Row) (*rentalDomain.KeyCustody, error) {
	var (
		k           rentalDomain.KeyCustody
		id          string
		tenantID    string
		moveEventID string
		holderID    *string
		action      string
		createdBy   string
		updatedBy   string
	)
	if err := row.Scan(&id, &tenantID, &moveEventID, &k.Label, &k.Count, &holderID, &action, &k.OccurredAt,
		&k.CreatedAt, &k.UpdatedAt, &createdBy, &updatedBy); err != nil {
		return nil, err
	}
	var err error
	if k.ID, err = sharedDomain.ParseID(id); err != nil {
		return nil, err
	}
	if k.TenantID, err = sharedDomain.ParseID(tenantID); err != nil {
		return nil, err
	}
	if k.MoveEventID, err = sharedDomain.ParseID(moveEventID); err != nil {
		return nil, err
	}
	if k.CreatedBy, err = sharedDomain.ParseID(createdBy); err != nil {
		return nil, err
	}
	if k.UpdatedBy, err = sharedDomain.ParseID(updatedBy); err != nil {
		return nil, err
	}
	if k.HolderID, err = parseOptID(holderID); err != nil {
		return nil, err
	}
	k.Action = rentalDomain.KeyAction(action)
	return &k, nil
}

// ── small helpers ────────────────────────────────────────────────────────────

func optIDStr(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	s := id.String()
	return &s
}

func optEnumStr(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

func parseOptID(s *string) (*sharedDomain.ID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func idStrings(ids []sharedDomain.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !id.IsEmpty() {
			out = append(out, id.String())
		}
	}
	return out
}

func parseIDs(ss []string) ([]sharedDomain.ID, error) {
	out := make([]sharedDomain.ID, 0, len(ss))
	for _, s := range ss {
		id, err := sharedDomain.ParseID(s)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func marshalJSONBMap(m map[string]any) ([]byte, error) {
	if len(m) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal acceptance: %w", err)
	}
	return b, nil
}
