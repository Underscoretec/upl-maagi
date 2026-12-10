-- rental.prospects — prospect lifecycle. FORCE RLS; bound via rentalsqlc.NewQuerier
-- to a RunInTenantTx tx. jsonb columns (status_history, interested_properties,
-- budget_range, source_details, personal_info, employment_info, references,
-- documents, tags, metadata) → json.RawMessage. The domain maps a subset of the
-- 41 columns — legacy budget_min/budget_max/currency are never written by the
-- domain (kept at DB default); version is gorm:"-".

-- name: CreateProspect :exec
INSERT INTO rental.prospects (
    id, tenant_id, email, first_name, last_name, phone_number, status,
    status_history, interested_properties, desired_move_date, budget_range,
    source, source_details, referrer_id, personal_info, employment_info,
    "references", documents, consent_credit_check, consent_given_at,
    application_submitted_at, vetting_started_at, approved_at,
    converted_to_renter_at, rejected_at, lease_created_at, payment_received_at,
    keys_handed_over_at, lease_id, renter_profile_id, notes, tags, metadata,
    created_by, updated_by, created_at, updated_at, engagement_type, salutation
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
    $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39
);

-- name: UpdateProspect :exec
UPDATE rental.prospects SET
    email = $2, first_name = $3, last_name = $4, phone_number = $5, status = $6,
    status_history = $7, interested_properties = $8, desired_move_date = $9,
    budget_range = $10, source = $11, source_details = $12, referrer_id = $13,
    personal_info = $14, employment_info = $15, "references" = $16, documents = $17,
    consent_credit_check = $18, consent_given_at = $19, application_submitted_at = $20,
    vetting_started_at = $21, approved_at = $22, converted_to_renter_at = $23,
    rejected_at = $24, lease_created_at = $25, payment_received_at = $26,
    keys_handed_over_at = $27, lease_id = $28, renter_profile_id = $29, notes = $30,
    tags = $31, metadata = $32, updated_by = $33, updated_at = $34,
    engagement_type = $35, salutation = $36
WHERE id = $1;

-- name: UpsertProspect :exec
-- Save semantics: the domain always sets id, and the service uses Save to both
-- create and update, so this is an upsert. created_at/created_by are preserved on
-- conflict (autoCreateTime parity).
INSERT INTO rental.prospects (
    id, tenant_id, email, first_name, last_name, phone_number, status,
    status_history, interested_properties, desired_move_date, budget_range,
    source, source_details, referrer_id, personal_info, employment_info,
    "references", documents, consent_credit_check, consent_given_at,
    application_submitted_at, vetting_started_at, approved_at,
    converted_to_renter_at, rejected_at, lease_created_at, payment_received_at,
    keys_handed_over_at, lease_id, renter_profile_id, notes, tags, metadata,
    created_by, updated_by, created_at, updated_at, engagement_type, salutation
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
    $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39
)
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id, email = EXCLUDED.email,
    first_name = EXCLUDED.first_name, last_name = EXCLUDED.last_name,
    phone_number = EXCLUDED.phone_number, status = EXCLUDED.status,
    status_history = EXCLUDED.status_history,
    interested_properties = EXCLUDED.interested_properties,
    desired_move_date = EXCLUDED.desired_move_date, budget_range = EXCLUDED.budget_range,
    source = EXCLUDED.source, source_details = EXCLUDED.source_details,
    referrer_id = EXCLUDED.referrer_id, personal_info = EXCLUDED.personal_info,
    employment_info = EXCLUDED.employment_info, "references" = EXCLUDED."references",
    documents = EXCLUDED.documents, consent_credit_check = EXCLUDED.consent_credit_check,
    consent_given_at = EXCLUDED.consent_given_at,
    application_submitted_at = EXCLUDED.application_submitted_at,
    vetting_started_at = EXCLUDED.vetting_started_at, approved_at = EXCLUDED.approved_at,
    converted_to_renter_at = EXCLUDED.converted_to_renter_at,
    rejected_at = EXCLUDED.rejected_at, lease_created_at = EXCLUDED.lease_created_at,
    payment_received_at = EXCLUDED.payment_received_at,
    keys_handed_over_at = EXCLUDED.keys_handed_over_at, lease_id = EXCLUDED.lease_id,
    renter_profile_id = EXCLUDED.renter_profile_id, notes = EXCLUDED.notes,
    tags = EXCLUDED.tags, metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at,
    engagement_type = EXCLUDED.engagement_type, salutation = EXCLUDED.salutation;

-- name: DeleteProspect :exec
DELETE FROM rental.prospects WHERE id = $1;

-- name: GetProspectByID :many
SELECT * FROM rental.prospects WHERE id = $1 LIMIT 1;

-- name: GetProspectByIDTenant :many
SELECT * FROM rental.prospects WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetProspectByEmail :many
SELECT * FROM rental.prospects WHERE email = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetProspectByPhone :many
SELECT * FROM rental.prospects WHERE phone_number = $1 AND tenant_id = $2 LIMIT 1;

-- name: FindProspectsByStatus :many
SELECT * FROM rental.prospects WHERE status = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: CountProspectsByStatus :one
SELECT count(*) FROM rental.prospects WHERE status = $1 AND tenant_id = $2;

-- name: FindProspectsByApplicationDateRange :many
SELECT * FROM rental.prospects
WHERE tenant_id = $1 AND application_submitted_at BETWEEN $2 AND $3
ORDER BY application_submitted_at DESC;

-- name: FindProspectsNeedingFollowUp :many
SELECT * FROM rental.prospects
WHERE tenant_id = $1 AND status = $2 AND created_at < $3 AND application_submitted_at IS NULL
ORDER BY created_at ASC;

-- name: ListProspects :many
SELECT * FROM rental.prospects WHERE tenant_id = $1 ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountProspects :one
SELECT count(*) FROM rental.prospects WHERE tenant_id = $1;

-- name: CountDuplicateProspectEmail :one
SELECT count(*) FROM rental.prospects WHERE email = $1 AND tenant_id = $2 AND id != $3;

-- name: CountDuplicateProspectPhone :one
SELECT count(*) FROM rental.prospects WHERE phone_number = $1 AND tenant_id = $2 AND id != $3;
