-- maintenance.contractors — FORCE row-level security. Every query is bound to a
-- tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
-- scopes every row exactly like the retired raw-pgx path. Mirrors
-- domain.ContractorRepository. The domain aggregate maps to a SUBSET of the wide
-- table; SELECT * returns the shared model and the repo mapper reads only the
-- columns it owns.

-- name: CreateContractor :exec
INSERT INTO maintenance.contractors (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    company_name, contact_name, email, phone, secondary_phone,
    address, website, license_number, license_expiry, insurance_info,
    tax_id, business_type, specialties, service_areas, certifications,
    availability_schedule, emergency_available,
    rating, completed_jobs, status, verified, verified_at,
    hourly_rate, minimum_charge, payment_terms, contract_start_date, contract_end_date,
    preferred_vendor, preferred_contact_method, documents, notes, tags
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14, $15, $16,
    $17, $18, $19, $20, $21,
    $22, $23,
    $24, $25, $26, $27, $28,
    $29, $30, $31, $32, $33,
    $34, $35, $36, $37, $38
);

-- name: UpdateContractor :execrows
UPDATE maintenance.contractors SET
    updated_at = $2,
    updated_by = $3,
    company_name = $4,
    contact_name = $5,
    email = $6,
    phone = $7,
    secondary_phone = $8,
    address = $9,
    website = $10,
    license_number = $11,
    license_expiry = $12,
    insurance_info = $13,
    tax_id = $14,
    business_type = $15,
    specialties = $16,
    service_areas = $17,
    certifications = $18,
    availability_schedule = $19,
    emergency_available = $20,
    rating = $21,
    completed_jobs = $22,
    status = $23,
    verified = $24,
    verified_at = $25,
    hourly_rate = $26,
    minimum_charge = $27,
    payment_terms = $28,
    contract_start_date = $29,
    contract_end_date = $30,
    preferred_vendor = $31,
    preferred_contact_method = $32,
    documents = $33,
    notes = $34,
    tags = $35
WHERE id = $1;

-- name: DeleteContractor :execrows
DELETE FROM maintenance.contractors WHERE id = $1;

-- name: GetContractorByID :one
SELECT * FROM maintenance.contractors WHERE id = $1 LIMIT 1;

-- name: GetContractorByIDWithTenant :one
SELECT * FROM maintenance.contractors WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetContractorByEmail :one
SELECT * FROM maintenance.contractors WHERE email = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetContractorByPhone :one
SELECT * FROM maintenance.contractors WHERE phone = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetContractorByLicenseNumber :one
SELECT * FROM maintenance.contractors WHERE license_number = $1 AND tenant_id = $2 LIMIT 1;

-- name: FindContractorsByStatus :many
SELECT * FROM maintenance.contractors
WHERE status = $1 AND tenant_id = $2
ORDER BY company_name ASC;

-- name: FindContractorsBySpecialty :many
SELECT * FROM maintenance.contractors
WHERE specialties @> sqlc.arg('specialty')::jsonb AND tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC;

-- name: FindContractorsByServiceArea :many
SELECT * FROM maintenance.contractors
WHERE service_areas @> sqlc.arg('service_area')::jsonb AND tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC;

-- name: FindContractorsByBusinessType :many
SELECT * FROM maintenance.contractors
WHERE business_type = $1 AND tenant_id = $2
ORDER BY company_name ASC;

-- name: FindContractorsAvailableForEmergency :many
SELECT * FROM maintenance.contractors
WHERE status = $1 AND emergency_available = true AND tenant_id = $2
ORDER BY company_name ASC;

-- name: FindContractorsAvailableForCategory :many
SELECT * FROM maintenance.contractors
WHERE status = sqlc.arg('status') AND specialties @> sqlc.arg('specialty')::jsonb AND tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC;

-- name: FindContractorsByRatingRange :many
SELECT * FROM maintenance.contractors
WHERE rating BETWEEN sqlc.arg('min_rating') AND sqlc.arg('max_rating') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY rating DESC;

-- name: FindTopRatedContractors :many
SELECT * FROM maintenance.contractors
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY rating DESC, completed_jobs DESC
LIMIT sqlc.arg('lim');

-- name: FindPreferredVendors :many
SELECT * FROM maintenance.contractors
WHERE preferred_vendor = true AND tenant_id = $1
ORDER BY company_name ASC;

-- name: FindContractorsWithExpiringInsurance :many
SELECT * FROM maintenance.contractors
WHERE (insurance_info->>'has_insurance')::boolean IS TRUE
  AND insurance_info->>'expiry_date' IS NOT NULL
  AND (insurance_info->>'expiry_date')::timestamptz <= sqlc.arg('cutoff')::timestamptz
  AND (insurance_info->>'expiry_date')::timestamptz > now()
  AND tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC;

-- name: FindContractorsWithExpiredInsurance :many
SELECT * FROM maintenance.contractors
WHERE (insurance_info->>'has_insurance')::boolean IS TRUE
  AND insurance_info->>'expiry_date' IS NOT NULL
  AND (insurance_info->>'expiry_date')::timestamptz < now()
  AND tenant_id = $1
ORDER BY company_name ASC;

-- name: FindContractorsNeedingPerformanceReview :many
SELECT * FROM maintenance.contractors
WHERE completed_jobs > 0 AND tenant_id = $1
ORDER BY company_name ASC;

-- name: FindInactiveContractors :many
SELECT * FROM maintenance.contractors
WHERE (last_job_date IS NULL OR last_job_date < sqlc.arg('cutoff')) AND tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC;

-- name: ListContractors :many
SELECT * FROM maintenance.contractors
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY company_name ASC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');

-- name: CountContractors :one
SELECT count(*) FROM maintenance.contractors WHERE tenant_id = $1;

-- name: CountContractorsByStatus :one
SELECT count(*) FROM maintenance.contractors WHERE status = $1 AND tenant_id = $2;

-- name: CountContractorsBySpecialty :one
SELECT count(*) FROM maintenance.contractors
WHERE specialties @> sqlc.arg('specialty')::jsonb AND tenant_id = sqlc.arg('tenant_id');

-- name: SearchContractors :many
SELECT * FROM maintenance.contractors
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('available_status')::text IS NULL OR status = sqlc.narg('available_status'))
  AND (sqlc.narg('business_type')::text IS NULL OR business_type = sqlc.narg('business_type'))
  AND (sqlc.narg('specialties')::text[] IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements_text(specialties) s WHERE s = ANY(sqlc.narg('specialties'))))
  AND (sqlc.narg('service_area')::text IS NULL OR service_areas @> jsonb_build_array(sqlc.narg('service_area')::text))
  AND (sqlc.narg('emergency_available')::boolean IS NULL OR emergency_available = sqlc.narg('emergency_available'))
  AND (sqlc.narg('min_rating')::float8 IS NULL OR rating >= sqlc.narg('min_rating'))
  AND (sqlc.narg('max_rating')::float8 IS NULL OR rating <= sqlc.narg('max_rating'))
  AND (sqlc.narg('preferred_only')::boolean IS NOT TRUE OR preferred_vendor = true)
  AND (sqlc.narg('email')::text IS NULL OR email = sqlc.narg('email'))
  AND (sqlc.narg('phone')::text IS NULL OR phone = sqlc.narg('phone'))
  AND (sqlc.narg('last_job_after')::timestamptz IS NULL OR last_job_date >= sqlc.narg('last_job_after'))
  AND (sqlc.narg('last_job_before')::timestamptz IS NULL OR last_job_date <= sqlc.narg('last_job_before'))
  AND (sqlc.narg('search')::text IS NULL OR (app.search_key(company_name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(contact_name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(email) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'))
ORDER BY
  CASE WHEN sqlc.narg('sort_by')::text = 'company_name' AND sqlc.narg('sort_dir')::text <> 'desc' THEN company_name END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'company_name' AND sqlc.narg('sort_dir')::text = 'desc' THEN company_name END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'rating' AND sqlc.narg('sort_dir')::text <> 'desc' THEN rating END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'rating' AND sqlc.narg('sort_dir')::text = 'desc' THEN rating END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'completed_jobs' AND sqlc.narg('sort_dir')::text <> 'desc' THEN completed_jobs END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'completed_jobs' AND sqlc.narg('sort_dir')::text = 'desc' THEN completed_jobs END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text <> 'desc' THEN created_at END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text = 'desc' THEN created_at END DESC NULLS LAST,
  company_name ASC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');
