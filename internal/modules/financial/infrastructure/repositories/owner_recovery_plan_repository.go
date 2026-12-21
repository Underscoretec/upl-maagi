package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnerRecoveryPlanRepository stores recovery plans (owner_recovery_plans.sql). Every method joins
// the caller's transaction. It implements services.RecoveryPlanStore.
type OwnerRecoveryPlanRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerRecoveryPlanRepository builds the repository.
func NewOwnerRecoveryPlanRepository(pilotPool *pgxpool.Pool) *OwnerRecoveryPlanRepository {
	return &OwnerRecoveryPlanRepository{pilotPool: pilotPool}
}

var _ services.RecoveryPlanStore = (*OwnerRecoveryPlanRepository)(nil)

func (r *OwnerRecoveryPlanRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, tx pgx.Tx, q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(ctx, tx, financialsqlc.NewQuerier(tx))
		})
}

// LockOwner takes the owner's lock for the rest of the transaction: the same key as the
// disbursement gate, so a plan and a disbursement for one owner are worked out one at a time.
func (r *OwnerRecoveryPlanRepository) LockOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(ctx context.Context, tx pgx.Tx, _ financialdb.Querier) error {
		_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, tenantID.String()+":"+ownerID.String())
		return err
	})
}

// HasOpenPlan reports whether the owner has a plan waiting for approval or still running.
func (r *OwnerRecoveryPlanRepository) HasOpenPlan(ctx context.Context, tenantID, ownerID sharedDomain.ID) (bool, error) {
	var open bool
	err := r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		var err error
		open, err = q.HasOpenOwnerRecoveryPlan(ctx, financialdb.HasOpenOwnerRecoveryPlanParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
		})
		return err
	})
	return open, err
}

// Create inserts the plan and its instalments.
func (r *OwnerRecoveryPlanRepository) Create(ctx context.Context, tenantID sharedDomain.ID, plan services.NewRecoveryPlan) (string, error) {
	var id string
	err := r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		planID, err := q.CreateOwnerRecoveryPlan(ctx, financialdb.CreateOwnerRecoveryPlanParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(plan.OwnerID), Currency: plan.Currency,
			TotalAmount: plan.Total, DebtAmount: plan.Debt, AgreementRef: plan.AgreementRef, Notes: plan.Notes,
			CreatedBy: idToPgUUID(plan.CreatedBy),
		})
		if err != nil {
			return err
		}
		for _, inst := range plan.Instalments {
			if err := q.InsertOwnerRecoveryPlanInstalment(ctx, financialdb.InsertOwnerRecoveryPlanInstalmentParams{
				TenantID: idToPgUUID(tenantID), PlanID: planID, Seq: int32(inst.Seq),
				DueOn: pgtype.Date{Time: inst.DueOn, Valid: true}, Amount: inst.Amount,
			}); err != nil {
				return err
			}
		}
		id = fundsUUIDString(planID)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("create recovery plan: %w", err)
	}
	return id, nil
}

// Lock locks the plan row; nil when there is no such plan.
func (r *OwnerRecoveryPlanRepository) Lock(ctx context.Context, tenantID, id sharedDomain.ID) (*services.RecoveryPlanRaw, error) {
	var out *services.RecoveryPlanRaw
	err := r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		row, err := q.LockOwnerRecoveryPlan(ctx, financialdb.LockOwnerRecoveryPlanParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		out = &services.RecoveryPlanRaw{CreatedBy: fundsUUIDString(row.CreatedBy)}
		out.ID, out.OwnerID, out.Status, out.Total = fundsUUIDString(row.ID), fundsUUIDString(row.OwnerID), row.Status, row.TotalAmount
		return nil
	})
	return out, err
}

// Decide approves or rejects a plan waiting for approval.
func (r *OwnerRecoveryPlanRepository) Decide(ctx context.Context, tenantID, id sharedDomain.ID, status, reason string, actorID sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		return q.DecideOwnerRecoveryPlan(ctx, financialdb.DecideOwnerRecoveryPlanParams{
			Status: status, ActorID: idToPgUUID(actorID), Reason: reason, TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		})
	})
}

// Cancel withdraws a plan waiting for approval or ends an approved one.
func (r *OwnerRecoveryPlanRepository) Cancel(ctx context.Context, tenantID, id sharedDomain.ID, reason string, actorID sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		return q.CancelOwnerRecoveryPlan(ctx, financialdb.CancelOwnerRecoveryPlanParams{
			ActorID: idToPgUUID(actorID), Reason: reason, TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id),
		})
	})
}

// List returns plans with their instalments, newest first.
func (r *OwnerRecoveryPlanRepository) List(ctx context.Context, tenantID sharedDomain.ID, ownerID, id *sharedDomain.ID) ([]services.RecoveryPlanRaw, error) {
	out := []services.RecoveryPlanRaw{}
	err := r.run(ctx, tenantID, func(ctx context.Context, _ pgx.Tx, q financialdb.Querier) error {
		params := financialdb.ListOwnerRecoveryPlansParams{TenantID: idToPgUUID(tenantID)}
		if ownerID != nil {
			params.OwnerID = idToPgUUID(*ownerID)
		}
		if id != nil {
			params.ID = idToPgUUID(*id)
		}
		rows, err := q.ListOwnerRecoveryPlans(ctx, params)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]pgtype.UUID, len(rows))
		index := map[string]int{}
		for i, row := range rows {
			ids[i] = row.ID
			p := services.RecoveryPlanRaw{CreatedBy: fundsUUIDString(row.CreatedBy)}
			p.ID, p.OwnerID, p.OwnerName = fundsUUIDString(row.ID), fundsUUIDString(row.OwnerID), row.OwnerName
			p.OwnerSalutation = row.OwnerSalutation
			p.Currency, p.Total, p.Debt = row.Currency, row.TotalAmount, row.DebtAmount
			p.AgreementRef, p.Notes, p.Status = row.AgreementRef, row.Notes, row.Status
			p.CreatedAt, p.CreatedByName = row.CreatedAt.Time.UTC(), row.CreatedByName
			p.DecidedByName, p.DecisionReason = row.DecidedByName, row.DecisionReason
			if row.DecidedAt.Valid {
				t := row.DecidedAt.Time.UTC()
				p.DecidedAt = &t
			}
			if row.CancelledAt.Valid {
				t := row.CancelledAt.Time.UTC()
				p.CancelledAt = &t
			}
			index[p.ID] = i
			out = append(out, p)
		}
		insts, err := q.ListOwnerRecoveryPlanInstalments(ctx, financialdb.ListOwnerRecoveryPlanInstalmentsParams{
			TenantID: idToPgUUID(tenantID), PlanIds: ids,
		})
		if err != nil {
			return err
		}
		for _, inst := range insts {
			i := index[fundsUUIDString(inst.PlanID)]
			out[i].Instalments = append(out[i].Instalments, services.RecoveryPlanInstalment{
				Seq: int(inst.Seq), DueOn: inst.DueOn.Time.UTC(), Amount: inst.Amount,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list recovery plans: %w", err)
	}
	return out, nil
}
