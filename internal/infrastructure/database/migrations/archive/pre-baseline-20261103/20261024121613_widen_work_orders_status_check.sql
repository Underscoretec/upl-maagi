-- +goose Up
-- Migration: Widen work_orders.status CHECK to include 'scheduled' and 'rejected'
-- Purpose: The domain state machine (maintenance/domain/work_order.go) defines
--          WorkOrderStatusScheduled = "scheduled" and WorkOrderStatusRejected =
--          "rejected", but the original CHECK (20250828120008_maintenance_tables.sql)
--          only permitted pending/assigned/in_progress/on_hold/completed/cancelled.
--          So the `schedule` work-order transition (PATCH /maintenance/work-orders/:id
--          {"action":"schedule"} -> status "scheduled") fails with
--          `violates check constraint "work_orders_status_check"` and the status
--          never persists. Domain/schema drift — a shipped transition broken at the
--          DB layer. Reconcile the constraint with the full domain enum.
-- Date: 2026-10-24

ALTER TABLE maintenance.work_orders
    DROP CONSTRAINT IF EXISTS work_orders_status_check;

ALTER TABLE maintenance.work_orders
    ADD CONSTRAINT work_orders_status_check
    CHECK (status IN (
        'pending',
        'assigned',
        'scheduled',
        'in_progress',
        'on_hold',
        'completed',
        'cancelled',
        'rejected'
    ));

-- +goose Down
ALTER TABLE maintenance.work_orders
    DROP CONSTRAINT IF EXISTS work_orders_status_check;

ALTER TABLE maintenance.work_orders
    ADD CONSTRAINT work_orders_status_check
    CHECK (status IN (
        'pending',
        'assigned',
        'in_progress',
        'on_hold',
        'completed',
        'cancelled'
    ));
