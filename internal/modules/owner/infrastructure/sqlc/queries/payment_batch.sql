-- owner.owner_payments insert — static write (sqlc). metadata jsonb →
-- json.RawMessage (raw JSON passed through). Bound via InTenantTx so it enlists in
-- the caller's unit-of-work. (MarkBatchApproved stays raw pgx: it targets the
-- ghost table owner.payment_batches, which is absent from the schema by design —
-- a best-effort write whose error the caller swallows.)

-- name: InsertOwnerPayment :exec
INSERT INTO owner.owner_payments
    (id, owner_id, payment_type, amount, currency, payment_date,
     payment_method, reference_number, description, status, metadata, created_by)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12);
