-- +goose Up
-- Migration: Relax financial.invoices.client_id from a hard users FK to a soft reference
-- Purpose: Rental invoices are created for imported / historical renters that have
--          NO user_management.users account (renters are profiles, not users:
--          0 of 604 KCRA renters have a user_id). The fk_invoices_client →
--          user_management.users(id) constraint (added in 20251102000002) blocks
--          legacy invoice import — every inline/legacy invoice insert fails with
--          "violates foreign key constraint fk_invoices_client".
--          The GORM domain model already treats client_id as a plain indexed UUID
--          (no FK tag), and client_name / client_email are stored denormalised on
--          the invoice, so renter/portal display never needs the join. We keep the
--          index + NOT NULL and drop only the over-strict FK, making client_id a
--          soft reference that can hold a renter profile id OR a user id.
-- Date: 2026-08-08

ALTER TABLE financial.invoices DROP CONSTRAINT IF EXISTS fk_invoices_client;

-- +goose Down
-- Re-add the FK exactly as 20251102000002 defined it. NOTE: this revert only
-- succeeds if every financial.invoices.client_id already references an existing
-- user_management.users row — invoices created for user-less renters must be
-- cleared (or their renters given user accounts) before rolling back.
ALTER TABLE financial.invoices
    ADD CONSTRAINT fk_invoices_client
    FOREIGN KEY (client_id) REFERENCES user_management.users(id) ON DELETE RESTRICT;
