package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// Recovery plans (Payment Center, docs/proposals/agency/payments): an owner who owes the agency —
// expenses above what was collected for them — repays over several disbursements, on instalments
// set in an agreement. The agency owner approves the plan (financial:advance_approve, as for
// advances). Once approved, the instalments not yet due are left out of what the owner owes now,
// so the owner can be paid again: Available = balance + instalments still to come − in progress.
// No money moves: the debt stays on the owner's account and is recovered from collections as each
// instalment falls due. A plan ends when its last instalment falls due; cancelling it makes the
// whole debt due again.

// Recovery plan statuses. "completed" is not stored: an approved plan whose instalments have all
// fallen due.
const (
	RecoveryPlanRequested = "requested"
	RecoveryPlanApproved  = "approved"
	RecoveryPlanRejected  = "rejected"
	RecoveryPlanCancelled = "cancelled"
	RecoveryPlanCompleted = "completed"
)

// maxRecoveryPlanInstalments bounds a plan (ten years of monthly instalments).
const maxRecoveryPlanInstalments = 120

// RecoveryPlanInstalment is one instalment of the agreement. Amount is in minor units.
type RecoveryPlanInstalment struct {
	Seq    int       `json:"seq"`
	DueOn  time.Time `json:"due_on"`
	Amount int64     `json:"amount"`
	Due    bool      `json:"due"` // fallen due (today included)
}

// RecoveryPlan is a plan with its instalments and where it stands. Amounts are minor units.
type RecoveryPlan struct {
	ID               string                   `json:"id"`
	OwnerID          string                   `json:"owner_id"`
	OwnerName        string                   `json:"owner_name"`
	OwnerSalutation  string                   `json:"owner_salutation,omitempty"`
	Currency         string                   `json:"currency"`
	Total            int64                    `json:"total"`
	Debt             int64                    `json:"debt"` // owed when the plan was set up
	AgreementRef     string                   `json:"agreement_ref"`
	Notes            string                   `json:"notes"`
	Status           string                   `json:"status"`
	CreatedAt        time.Time                `json:"created_at"`
	CreatedByName    string                   `json:"created_by_name"`
	DecidedAt        *time.Time               `json:"decided_at,omitempty"`
	DecidedByName    string                   `json:"decided_by_name,omitempty"`
	DecisionReason   string                   `json:"decision_reason,omitempty"`
	CancelledAt      *time.Time               `json:"cancelled_at,omitempty"`
	DueSoFar         int64                    `json:"due_so_far"`
	Remaining        int64                    `json:"remaining"` // instalments still to come
	InstalmentsDue   int                      `json:"instalments_due"`
	InstalmentsTotal int                      `json:"instalments_total"`
	NextDueOn        *time.Time               `json:"next_due_on,omitempty"`
	Instalments      []RecoveryPlanInstalment `json:"instalments"`
}

// RecoveryPlanRaw is a stored plan as the store reads it (status as stored).
type RecoveryPlanRaw struct {
	RecoveryPlan
	CreatedBy string
}

// NewRecoveryPlan is what the store inserts.
type NewRecoveryPlan struct {
	OwnerID      sharedDomain.ID
	Currency     string
	Total        int64
	Debt         int64
	AgreementRef string
	Notes        string
	CreatedBy    sharedDomain.ID
	Instalments  []RecoveryPlanInstalment
}

// RecoveryPlanStore persists plans. Its methods join the caller's transaction.
type RecoveryPlanStore interface {
	LockOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) error
	HasOpenPlan(ctx context.Context, tenantID, ownerID sharedDomain.ID) (bool, error)
	Create(ctx context.Context, tenantID sharedDomain.ID, plan NewRecoveryPlan) (string, error)
	// Lock locks the plan row and returns it with its stored status; nil when not found.
	Lock(ctx context.Context, tenantID, id sharedDomain.ID) (*RecoveryPlanRaw, error)
	Decide(ctx context.Context, tenantID, id sharedDomain.ID, status, reason string, actorID sharedDomain.ID) error
	Cancel(ctx context.Context, tenantID, id sharedDomain.ID, reason string, actorID sharedDomain.ID) error
	List(ctx context.Context, tenantID sharedDomain.ID, ownerID, id *sharedDomain.ID) ([]RecoveryPlanRaw, error)
}

type recoveryPlanFunds interface {
	SummaryForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*OwnerFundsSummary, error)
}

// OwnerRecoveryPlanService sets up and decides recovery plans.
type OwnerRecoveryPlanService struct {
	store RecoveryPlanStore
	funds recoveryPlanFunds
	tx    persistence.TxManager
	now   func() time.Time
}

// NewOwnerRecoveryPlanService builds the service.
func NewOwnerRecoveryPlanService(store RecoveryPlanStore, funds recoveryPlanFunds) *OwnerRecoveryPlanService {
	return &OwnerRecoveryPlanService{store: store, funds: funds, now: time.Now}
}

// WithTxManager runs each change in one transaction (the owner lock is held for its duration).
func (s *OwnerRecoveryPlanService) WithTxManager(tx persistence.TxManager) *OwnerRecoveryPlanService {
	s.tx = tx
	return s
}

func (s *OwnerRecoveryPlanService) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(context.Context) error) error {
	if s.tx == nil {
		return fn(ctx)
	}
	return s.tx.WithinTenantTx(ctx, tenantID.String(), fn)
}

// CreateRecoveryPlanInput is a plan as proposed: the agreement's instalments.
type CreateRecoveryPlanInput struct {
	OwnerID      sharedDomain.ID
	AgreementRef string
	Notes        string
	Instalments  []RecoveryPlanInstalment // DueOn and Amount (minor units)
}

func planError(code, msg string) error { return sharedDomain.NewDomainError(code, msg) }

// Create proposes a plan for an owner who owes the agency. It waits for the agency owner.
func (s *OwnerRecoveryPlanService) Create(ctx context.Context, in CreateRecoveryPlanInput, tenantID, actorID sharedDomain.ID) (*RecoveryPlan, error) {
	n := len(in.Instalments)
	if n == 0 || n > maxRecoveryPlanInstalments {
		return nil, planError("recovery_plan_instalments_invalid", "a plan has between 1 and 120 instalments")
	}
	today := dateOnly(s.now())
	var total int64
	instalments := make([]RecoveryPlanInstalment, n)
	for i, inst := range in.Instalments {
		due := dateOnly(inst.DueOn)
		if inst.Amount <= 0 {
			return nil, planError("recovery_plan_instalments_invalid", "every instalment needs an amount")
		}
		if due.Before(today) {
			return nil, planError("recovery_plan_instalment_in_past", "instalments cannot fall due before today")
		}
		if i > 0 && !due.After(instalments[i-1].DueOn) {
			return nil, planError("recovery_plan_instalments_order", "instalments fall due one after the other")
		}
		instalments[i] = RecoveryPlanInstalment{Seq: i + 1, DueOn: due, Amount: inst.Amount}
		total += inst.Amount
	}

	var id string
	err := s.inTx(ctx, tenantID, func(ctx context.Context) error {
		if err := s.store.LockOwner(ctx, tenantID, in.OwnerID); err != nil {
			return err
		}
		open, err := s.store.HasOpenPlan(ctx, tenantID, in.OwnerID)
		if err != nil {
			return err
		}
		if open {
			return planError("recovery_plan_exists", "the owner already has a recovery plan")
		}
		debt, currency, err := s.owed(ctx, tenantID, in.OwnerID)
		if err != nil {
			return err
		}
		if debt <= 0 {
			return planError("recovery_plan_nothing_owed", "the owner does not owe the agency")
		}
		if total > debt {
			return planError("recovery_plan_exceeds_debt", "the instalments add up to more than the owner owes")
		}
		id, err = s.store.Create(ctx, tenantID, NewRecoveryPlan{
			OwnerID: in.OwnerID, Currency: currency, Total: total, Debt: debt,
			AgreementRef: strings.TrimSpace(in.AgreementRef), Notes: strings.TrimSpace(in.Notes),
			CreatedBy: actorID, Instalments: instalments,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, tenantID, sharedDomain.MustParseID(id))
}

// owed is what the owner owes the agency now (instalments of an approved plan not yet due
// excluded), in minor units, with the account currency.
func (s *OwnerRecoveryPlanService) owed(ctx context.Context, tenantID, ownerID sharedDomain.ID) (int64, string, error) {
	sum, err := s.funds.SummaryForOwner(ctx, tenantID, ownerID)
	if err != nil {
		return 0, "", err
	}
	if sum == nil {
		return 0, "", nil
	}
	return -(sum.Balance + sum.Deferred), sum.Currency, nil
}

// Recovery plan actions (PATCH /owner-recovery-plans/{id}).
const (
	RecoveryPlanActionApprove = "approve"
	RecoveryPlanActionReject  = "reject"
	RecoveryPlanActionCancel  = "cancel"
)

// Act approves, rejects or cancels a plan. Approving and rejecting are the agency owner's
// (financial:advance_approve, on ctx via WithAdvanceApprover); a plan waiting for approval can also
// be withdrawn by whoever proposed it; an approved plan is cancelled by the agency owner only.
func (s *OwnerRecoveryPlanService) Act(ctx context.Context, tenantID, id sharedDomain.ID, action, reason string, actorID sharedDomain.ID) (*RecoveryPlan, error) {
	reason = strings.TrimSpace(reason)
	approver := canApproveAdvances(ctx)
	err := s.inTx(ctx, tenantID, func(ctx context.Context) error {
		plan, err := s.store.Lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if plan == nil {
			return sharedDomain.NewNotFoundError("recovery plan", id.String())
		}
		switch action {
		case RecoveryPlanActionApprove, RecoveryPlanActionReject:
			if !approver {
				return planError("recovery_plan_approver_required", "only the agency owner approves recovery plans")
			}
			if plan.Status != RecoveryPlanRequested {
				return planError("recovery_plan_not_pending", "the plan is not waiting for approval")
			}
			if action == RecoveryPlanActionReject {
				return s.store.Decide(ctx, tenantID, id, RecoveryPlanRejected, reason, actorID)
			}
			ownerID := sharedDomain.MustParseID(plan.OwnerID)
			if err := s.store.LockOwner(ctx, tenantID, ownerID); err != nil {
				return err
			}
			// What is owed may have dropped since the plan was proposed (rent came in): a plan
			// for more than is owed would release money the owner does not have.
			debt, _, err := s.owed(ctx, tenantID, ownerID)
			if err != nil {
				return err
			}
			if plan.Total > debt {
				return planError("recovery_plan_exceeds_debt", "the owner now owes less than the plan; set up a new plan")
			}
			return s.store.Decide(ctx, tenantID, id, RecoveryPlanApproved, reason, actorID)
		case RecoveryPlanActionCancel:
			switch plan.Status {
			case RecoveryPlanRequested:
				if !approver && plan.CreatedBy != actorID.String() {
					return planError("recovery_plan_approver_required", "only the agency owner or whoever proposed the plan can withdraw it")
				}
			case RecoveryPlanApproved:
				if !approver {
					return planError("recovery_plan_approver_required", "only the agency owner cancels an approved plan")
				}
			default:
				return planError("recovery_plan_closed", "the plan is already closed")
			}
			return s.store.Cancel(ctx, tenantID, id, reason, actorID)
		default:
			return planError("recovery_plan_action_invalid", "expected approve, reject or cancel")
		}
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, tenantID, id)
}

// Get returns one plan.
func (s *OwnerRecoveryPlanService) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*RecoveryPlan, error) {
	plans, err := s.store.List(ctx, tenantID, nil, &id)
	if err != nil {
		return nil, err
	}
	if len(plans) == 0 {
		return nil, sharedDomain.NewNotFoundError("recovery plan", id.String())
	}
	p := s.build(plans[0])
	return &p, nil
}

// List returns plans, newest first, optionally for one owner.
func (s *OwnerRecoveryPlanService) List(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID) ([]RecoveryPlan, error) {
	raws, err := s.store.List(ctx, tenantID, ownerID, nil)
	if err != nil {
		return nil, err
	}
	out := make([]RecoveryPlan, 0, len(raws))
	for _, raw := range raws {
		out = append(out, s.build(raw))
	}
	return out, nil
}

// build works out where a plan stands today from its instalments.
func (s *OwnerRecoveryPlanService) build(raw RecoveryPlanRaw) RecoveryPlan {
	p := raw.RecoveryPlan
	today := dateOnly(s.now())
	p.DueSoFar, p.InstalmentsDue, p.NextDueOn = 0, 0, nil
	p.InstalmentsTotal = len(p.Instalments)
	for i := range p.Instalments {
		inst := &p.Instalments[i]
		inst.Due = !inst.DueOn.After(today)
		if inst.Due {
			p.DueSoFar += inst.Amount
			p.InstalmentsDue++
		} else if p.NextDueOn == nil {
			d := inst.DueOn
			p.NextDueOn = &d
		}
	}
	p.Remaining = p.Total - p.DueSoFar
	if p.Status == RecoveryPlanApproved && p.Remaining == 0 {
		p.Status = RecoveryPlanCompleted
	}
	if p.Instalments == nil {
		p.Instalments = []RecoveryPlanInstalment{}
	}
	return p
}
