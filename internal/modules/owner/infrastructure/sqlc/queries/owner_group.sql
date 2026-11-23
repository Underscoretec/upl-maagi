-- Owner groups + members — static CRUD (sqlc). Dynamic List stays hand-pgx.
-- owner_groups.rules is jsonb → domain.JSONMap (default override). RLS-forced.

-- name: CreateOwnerGroup :exec
INSERT INTO owner.owner_groups (
    id, tenant_id, name, description, group_type, status, rules,
    is_system, created_by, updated_by, created_at, updated_at, version
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13);

-- name: GetOwnerGroupByID :one
SELECT g.id, g.tenant_id, g.name, COALESCE(g.description,'') AS description,
       g.group_type, g.status, g.rules, COALESCE(g.is_system,false) AS is_system,
       g.created_by, g.updated_by, g.created_at, g.updated_at, COALESCE(g.version,0) AS version,
       (SELECT COUNT(*) FROM owner.owner_group_members m
          WHERE m.group_id = g.id AND m.membership_type <> 'excluded') AS member_count
FROM owner.owner_groups g
WHERE g.id = $1 AND g.tenant_id = $2;

-- name: UpdateOwnerGroup :execrows
UPDATE owner.owner_groups SET
    name = $1, description = $2, group_type = $3, status = $4, rules = $5,
    is_system = $6, updated_by = $7, updated_at = $8, version = version + 1
WHERE id = $9 AND tenant_id = $10 AND version = $11;

-- name: DeleteOwnerGroup :exec
DELETE FROM owner.owner_groups WHERE id = $1 AND tenant_id = $2;

-- name: AddOwnerGroupMember :exec
INSERT INTO owner.owner_group_members (
    id, group_id, owner_id, tenant_id, membership_type, added_by, added_at
) VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: RemoveOwnerGroupMember :exec
DELETE FROM owner.owner_group_members WHERE group_id = $1 AND owner_id = $2;

-- name: ListOwnerGroupMembers :many
SELECT m.id, m.group_id, m.owner_id, m.tenant_id, m.membership_type, m.added_by, m.added_at,
       COALESCE(o.first_name,'') AS first_name, COALESCE(o.last_name,'') AS last_name,
       COALESCE(o.company_name,'') AS company_name, COALESCE(o.email,'') AS email,
       COALESCE(o.owner_type,'') AS owner_type
FROM owner.owner_group_members m
LEFT JOIN owner.owners o ON o.id = m.owner_id
WHERE m.group_id = $1
ORDER BY m.added_at ASC;

-- name: ListOwnerGroupsByOwner :many
SELECT g.id, g.tenant_id, g.name, COALESCE(g.description,'') AS description,
       g.group_type, g.status, g.rules, COALESCE(g.is_system,false) AS is_system,
       g.created_by, g.updated_by, g.created_at, g.updated_at, COALESCE(g.version,0) AS version,
       (SELECT COUNT(*) FROM owner.owner_group_members mm
          WHERE mm.group_id = g.id AND mm.membership_type <> 'excluded') AS member_count
FROM owner.owner_groups g
JOIN owner.owner_group_members m ON m.group_id = g.id
WHERE g.tenant_id = $1 AND m.owner_id = $2
  AND m.membership_type <> 'excluded' AND g.status = $3;
