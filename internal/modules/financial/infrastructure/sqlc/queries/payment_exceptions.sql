-- Payment Center "Approvals and exceptions": the records that need a person, read from advances and
-- disbursements. Owners waiting for clearance or owing the agency come from the owner funds read
-- model in the service. Only who handles each item is stored (payment_exception_assignments).

-- name: ListPaymentExceptionRecords :many
SELECT * FROM (
    -- Advances waiting for the agency owner.
    SELECT 'advance_approval'::text AS kind,
           oa.id AS entity_id,
           'owner'::text AS payee_type,
           oa.owner_id AS payee_id,
           COALESCE(NULLIF(oac.owner_name, ''), NULLIF(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') = 'individual' THEN TRIM(BOTH ' ' FROM COALESCE(own.first_name, '') || ' ' || COALESCE(own.last_name, '')) ELSE COALESCE(own.company_name, '') END, ''), '')::text AS payee_name,
           COALESCE(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(own.salutation, '') END, '')::text AS payee_salutation,
           (oa.principal_amount->>'amount')::bigint AS amount,
           COALESCE(oa.principal_amount->>'currency', 'XOF')::text AS currency,
           oa.created_at AS since,
           COALESCE(pb.reference, '')::text AS reference,
           pb.id AS batch_id,
           ''::text AS detail,
           ''::text AS description,
           ''::text AS category
    FROM financial.owner_advances oa
    LEFT JOIN financial.owner_accounts oac
           ON oac.owner_id = oa.owner_id AND oac.tenant_id = oa.tenant_id AND oac.closed_at IS NULL
    LEFT JOIN owner.owners own ON own.id = oa.owner_id AND own.tenant_id = oa.tenant_id
    LEFT JOIN financial.payment_batch_rows r ON r.advance_id = oa.id AND r.tenant_id = oa.tenant_id
    LEFT JOIN financial.payment_batches pb ON pb.id = r.batch_id AND pb.tenant_id = r.tenant_id
    WHERE oa.tenant_id = sqlc.arg(tenant_id) AND oa.status = 'requested'

    UNION ALL

    -- Recovery plans waiting for the agency owner; the detail is the number of instalments.
    SELECT 'recovery_plan'::text,
           rp.id,
           'owner'::text,
           rp.owner_id,
           COALESCE(NULLIF(oac.owner_name, ''), NULLIF(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') = 'individual' THEN TRIM(BOTH ' ' FROM COALESCE(own.first_name, '') || ' ' || COALESCE(own.last_name, '')) ELSE COALESCE(own.company_name, '') END, ''), '')::text,
           COALESCE(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(own.salutation, '') END, '')::text,
           rp.total_amount,
           rp.currency,
           rp.created_at,
           rp.agreement_ref,
           NULL::uuid,
           (SELECT COUNT(*) FROM financial.owner_recovery_plan_instalments i WHERE i.plan_id = rp.id)::text,
           ''::text,
           ''::text
    FROM financial.owner_recovery_plans rp
    LEFT JOIN financial.owner_accounts oac
           ON oac.owner_id = rp.owner_id AND oac.tenant_id = rp.tenant_id AND oac.closed_at IS NULL
    LEFT JOIN owner.owners own ON own.id = rp.owner_id AND own.tenant_id = rp.tenant_id
    WHERE rp.tenant_id = sqlc.arg(tenant_id) AND rp.status = 'requested'

    UNION ALL

    -- Disbursements waiting for a signature, a bank transfer with no bank details, and payments that
    -- failed recently.
    SELECT CASE
               WHEN d.status = 'failed' THEN 'failed_payment'
               -- No bank account on the disbursement and none on the payee: sending uses the payee's
               -- default account when they have one.
               WHEN d.method = 'bank_transfer' AND d.destination_id IS NULL AND NOT EXISTS (SELECT 1 FROM financial.party_accounts pa
                    WHERE pa.tenant_id = d.tenant_id AND pa.holder_type = d.payee_type AND pa.holder_id = d.payee_id
                      AND pa.kind = 'bank_transfer' AND pa.active AND pa.deleted_at IS NULL
                      AND 'payout' = ANY(pa.purposes)) THEN 'missing_bank'
               ELSE 'signature'
           END::text,
           d.id,
           d.payee_type,
           d.payee_id,
           COALESCE(NULLIF(d.payee_snapshot->>'name', ''), NULLIF(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') = 'individual' THEN TRIM(BOTH ' ' FROM COALESCE(own.first_name, '') || ' ' || COALESCE(own.last_name, '')) ELSE COALESCE(own.company_name, '') END, ''), '')::text,
           COALESCE(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(own.salutation, '') END, '')::text,
           (d.amount->>'amount')::bigint,
           COALESCE(d.amount->>'currency', 'XOF')::text,
           COALESCE(d.failed_at, d.signature_requested_at, d.created_at),
           COALESCE(pb.reference, NULLIF(d.reference, ''), '')::text,
           pb.id,
           COALESCE(d.failure_reason, '')::text,
           ''::text,
           ''::text
    FROM financial.disbursement d
    LEFT JOIN owner.owners own ON d.payee_type = 'owner' AND own.id = d.payee_id AND own.tenant_id = d.tenant_id
    LEFT JOIN financial.payment_batch_rows r ON r.disbursement_id = d.id AND r.tenant_id = d.tenant_id
    LEFT JOIN financial.payment_batches pb ON pb.id = r.batch_id AND pb.tenant_id = r.tenant_id
    WHERE d.tenant_id = sqlc.arg(tenant_id)
      AND (d.status = 'pending_signature'
           OR (d.status = 'draft' AND d.method = 'bank_transfer' AND d.destination_id IS NULL AND NOT EXISTS (SELECT 1 FROM financial.party_accounts pa
                    WHERE pa.tenant_id = d.tenant_id AND pa.holder_type = d.payee_type AND pa.holder_id = d.payee_id
                      AND pa.kind = 'bank_transfer' AND pa.active AND pa.deleted_at IS NULL
                      AND 'payout' = ANY(pa.purposes)))
           OR (d.status = 'failed' AND d.failed_at >= sqlc.arg(failed_since)::timestamptz))

    UNION ALL

    -- Imported statement lines to sort out (the review bucket); the detail is why, the category what
    -- the import suggested.
    SELECT 'statement_line'::text,
           ri.id,
           'owner'::text,
           ri.owner_id,
           COALESCE(NULLIF(oac.owner_name, ''), NULLIF(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') = 'individual' THEN TRIM(BOTH ' ' FROM COALESCE(own.first_name, '') || ' ' || COALESCE(own.last_name, '')) ELSE COALESCE(own.company_name, '') END, ''), '')::text,
           COALESCE(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(own.salutation, '') END, '')::text,
           (ri.amount->>'amount')::bigint,
           COALESCE(ri.amount->>'currency', 'XOF')::text,
           ri.occurred_on::timestamptz,
           COALESCE(ri.source_ref, '')::text,
           NULL::uuid,
           ri.reason::text,
           ri.description::text,
           COALESCE(ri.proposed->>'category', '')::text
    FROM financial.review_items ri
    LEFT JOIN financial.owner_accounts oac
           ON oac.owner_id = ri.owner_id AND oac.tenant_id = ri.tenant_id AND oac.closed_at IS NULL
    LEFT JOIN owner.owners own ON own.id = ri.owner_id AND own.tenant_id = ri.tenant_id
    WHERE ri.tenant_id = sqlc.arg(tenant_id) AND ri.status IN ('pending', 'asked')
) items
ORDER BY since;

-- name: ListPaymentExceptionAssignments :many
-- Everything stored per item: who handles it, its note, and whether it was resolved or dismissed
-- (and at which amount).
SELECT a.item_key,
       a.assignee_id,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), '')::text AS assignee_name,
       a.note,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', nu.first_name, nu.last_name)), ''), '')::text AS note_by_name,
       a.note_at,
       COALESCE(a.resolution, '')::text AS resolution,
       a.resolved_amount,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', ru.first_name, ru.last_name)), ''), '')::text AS resolved_by_name,
       a.resolved_at
FROM financial.payment_exception_assignments a
LEFT JOIN identity.users u ON u.id = a.assignee_id
LEFT JOIN identity.users nu ON nu.id = a.note_by
LEFT JOIN identity.users ru ON ru.id = a.resolved_by
WHERE a.tenant_id = sqlc.arg(tenant_id);

-- name: UpsertPaymentExceptionAssignment :exec
INSERT INTO financial.payment_exception_assignments (tenant_id, item_key, assignee_id, assigned_by)
VALUES (sqlc.arg(tenant_id), sqlc.arg(item_key), sqlc.arg(assignee_id), sqlc.arg(assigned_by))
ON CONFLICT (tenant_id, item_key)
DO UPDATE SET assignee_id = EXCLUDED.assignee_id, assigned_by = EXCLUDED.assigned_by, assigned_at = now();

-- name: DeletePaymentExceptionAssignment :exec
-- Back to the agency queue; the note and the resolution stay.
UPDATE financial.payment_exception_assignments
SET assignee_id = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND item_key = sqlc.arg(item_key);

-- name: UpsertPaymentExceptionNote :exec
INSERT INTO financial.payment_exception_assignments (tenant_id, item_key, note, note_by, note_at)
VALUES (sqlc.arg(tenant_id), sqlc.arg(item_key), sqlc.arg(note), sqlc.arg(note_by), now())
ON CONFLICT (tenant_id, item_key)
DO UPDATE SET note = EXCLUDED.note, note_by = EXCLUDED.note_by, note_at = now();

-- name: UpsertPaymentExceptionResolution :exec
-- resolution NULL reopens the item.
INSERT INTO financial.payment_exception_assignments (tenant_id, item_key, resolution, resolved_amount, resolved_by, resolved_at)
VALUES (sqlc.arg(tenant_id), sqlc.arg(item_key), sqlc.narg(resolution), sqlc.narg(resolved_amount), sqlc.narg(resolved_by),
        CASE WHEN sqlc.narg(resolution)::text IS NULL THEN NULL ELSE now() END)
ON CONFLICT (tenant_id, item_key)
DO UPDATE SET resolution = EXCLUDED.resolution, resolved_amount = EXCLUDED.resolved_amount,
              resolved_by = EXCLUDED.resolved_by, resolved_at = EXCLUDED.resolved_at;
