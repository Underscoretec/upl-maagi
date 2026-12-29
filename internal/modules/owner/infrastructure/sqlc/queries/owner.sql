-- owner.owners — static CRUD + lookups (sqlc). RLS-forced; bound via
-- database.RunInTenantTx/InTenantTx. Nullable text COALESCEd on read so sqlc emits
-- plain strings; metadata jsonb → domain.JSONMap (column override). Dynamic
-- List/Search stay hand-pgx. PropertiesCount enrichment stays in Go.

-- name: GetOwnerByID :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.id = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: GetOwnerByEmail :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.email = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: GetOwnerByUserID :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.user_id = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: GetOwnerByPhone :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE (o.phone = $1 OR o.secondary_phone = $1) AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: GetOwnerByEmailOrOriginalEmail :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE (o.email = $1 OR o.original_email = $1) AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: GetOwnerByOwnerCode :one
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.owner_code = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: ListOwnersByTenant :many
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.tenant_id = $1 AND o.status <> 'deleted'
ORDER BY o.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOwnersByTenant :one
SELECT COUNT(*) FROM owner.owners o WHERE o.tenant_id = $1 AND o.status <> 'deleted';

-- name: ListOwnersByStatus :many
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.status = $1 AND o.tenant_id = $2
ORDER BY o.created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountOwnersByStatus :one
SELECT COUNT(*) FROM owner.owners o WHERE o.status = $1 AND o.tenant_id = $2;

-- name: ListOwnersByVerificationStatus :many
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
WHERE o.verification_status = $1 AND o.tenant_id = $2 AND o.status <> 'deleted'
ORDER BY o.created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountOwnersByVerificationStatus :one
SELECT COUNT(*) FROM owner.owners o
WHERE o.verification_status = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: ListOwnersByPropertyCtx :many
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
JOIN owner.property_owners po ON po.owner_id = o.id
WHERE po.property_id = $1 AND po.is_active = true AND o.status <> 'deleted';

-- name: ListOwnersByProperty :many
SELECT o.id, o.tenant_id, o.created_by, o.updated_by,
       COALESCE(o.created_at,now()) AS created_at, COALESCE(o.updated_at,now()) AS updated_at,
       COALESCE(o.version,0) AS version,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.manager_name,'') AS manager_name,
       COALESCE(o.salutation,'') AS salutation, COALESCE(o.manager_salutation,'') AS manager_salutation,
       COALESCE(o.legal_form,'') AS legal_form,
       o.postal_address,
       COALESCE(o.display_name,'') AS display_name,
       o.email, COALESCE(o.phone,'') AS phone, COALESCE(o.secondary_phone,'') AS secondary_phone,
       COALESCE(o.original_email,'') AS original_email, COALESCE(o.email_is_synthetic,false) AS email_is_synthetic,
       o.owner_code, o.owner_code_version,
       COALESCE(o.owner_type,'') AS owner_type, COALESCE(o.status,'active') AS status,
       COALESCE(o.verification_status,'pending') AS verification_status,
       COALESCE(o.id_verification_status,'pending') AS id_verification_status,
       o.user_id, COALESCE(o.invitation_status,'none') AS invitation_status,
       COALESCE(o.profession,'') AS profession, COALESCE(o.nationality,'') AS nationality,
       o.date_of_birth, COALESCE(o.place_of_birth,'') AS place_of_birth,
       o.passport_number_encrypted, o.national_id_encrypted, o.tax_id_encrypted, o.identity_key_version,
       COALESCE(o.address_street,'') AS address_street, COALESCE(o.address_city,'') AS address_city,
       COALESCE(o.address_postal_code,'') AS address_postal_code, COALESCE(o.address_country,'') AS address_country,
       COALESCE(o.tax_management_preference,'agency') AS tax_management_preference,
       COALESCE(o.default_commission_type,'percentage') AS default_commission_type,
       COALESCE(o.default_commission_value,0) AS default_commission_value,
       COALESCE(o.metadata,'{}'::jsonb) AS metadata
FROM owner.owners o
JOIN owner.property_owners po ON po.owner_id = o.id
WHERE po.property_id = $1 AND po.tenant_id = $2 AND po.is_active = true AND o.status <> 'deleted';

-- name: OwnerCodeExists :one
SELECT COUNT(*) FROM owner.owners o
WHERE o.owner_code = $1 AND o.tenant_id = $2 AND o.status <> 'deleted';

-- name: CountOwnerActiveProperties :one
SELECT COUNT(*) FROM owner.property_owners po
JOIN property.properties p ON p.id = po.property_id
WHERE po.owner_id = $1 AND po.is_active = true;

-- name: SoftDeleteOwner :execrows
-- A deleted owner has status 'deleted' and its deletion time in deleted_at (readers filter on either).
UPDATE owner.owners SET status='deleted', deleted_at=now(), updated_at=now()
WHERE id=$1 AND tenant_id=$2 AND status <> 'deleted';

-- name: LinkOwnerUserByEmail :execrows
UPDATE owner.owners SET user_id=$1, updated_at=NOW()
WHERE tenant_id=$2 AND user_id IS NULL AND LOWER(email)=LOWER($3);

-- name: CreateOwner :exec
INSERT INTO owner.owners
    (id, tenant_id, created_by, updated_by, created_at, updated_at, version,
     first_name, last_name, company_name, manager_name,
     email, phone, secondary_phone, original_email, email_is_synthetic,
     owner_code, owner_code_version,
     owner_type, status, verification_status, id_verification_status,
     user_id, invitation_status, profession, nationality, date_of_birth, place_of_birth,
     passport_number_encrypted, national_id_encrypted, tax_id_encrypted, identity_key_version,
     address_street, address_city, address_postal_code, address_country,
     tax_management_preference, default_commission_type, default_commission_value,
     metadata, salutation, manager_salutation, legal_form, postal_address, display_name)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
     $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41,$42,
     sqlc.narg('legal_form'), sqlc.narg('postal_address'), sqlc.narg('display_name'));

-- name: UpdateOwner :execrows
UPDATE owner.owners SET
    updated_by = $2, updated_at = $3, version = $4,
    first_name = $5, last_name = $6, company_name = $7, manager_name = $8,
    email = $9, phone = $10, secondary_phone = $11, original_email = $12, email_is_synthetic = $13,
    owner_code = $14, owner_code_version = $15,
    owner_type = $16, status = $17, verification_status = $18, id_verification_status = $19,
    user_id = $20, invitation_status = $21, profession = $22, nationality = $23,
    date_of_birth = $24, place_of_birth = $25,
    passport_number_encrypted = $26, national_id_encrypted = $27, tax_id_encrypted = $28,
    identity_key_version = $29,
    address_street = $30, address_city = $31, address_postal_code = $32, address_country = $33,
    tax_management_preference = $34, default_commission_type = $35, default_commission_value = $36,
    metadata = $37,
    salutation = $39, manager_salutation = $40, legal_form = sqlc.narg('legal_form'),
    postal_address = sqlc.narg('postal_address'), display_name = sqlc.narg('display_name')
WHERE id = $1 AND tenant_id = $38;
