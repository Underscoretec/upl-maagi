-- name: GetWorkflowDefinitionByType :one
-- Mirrors WorkflowDefinitionRepository.GetByWorkflowType (no is_active filter —
-- matches the GORM First() by workflow_type). tenant.workflow_definitions has no
-- RLS (GLOBAL); the repo binds this to database.RunInSystemTx.
SELECT * FROM tenant.workflow_definitions
WHERE workflow_type = $1;

-- name: GetWorkflowDefinitionByID :one
SELECT * FROM tenant.workflow_definitions
WHERE id = $1;

-- name: ListActiveWorkflowDefinitions :many
-- Mirrors List(): active only, ordered by module then workflow_type.
SELECT * FROM tenant.workflow_definitions
WHERE is_active = true
ORDER BY module ASC, workflow_type ASC;

-- name: ListAllWorkflowDefinitions :many
-- Mirrors ListAll(): active and inactive, ordered by module then workflow_type.
SELECT * FROM tenant.workflow_definitions
ORDER BY module ASC, workflow_type ASC;

-- name: CreateWorkflowDefinition :exec
INSERT INTO tenant.workflow_definitions (
    id, workflow_type, name, module, version, config, is_active, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
);

-- name: UpdateWorkflowDefinition :execrows
-- Mirrors Update(): only the mutable fields (name, version, config, is_active,
-- updated_at) WHERE id.
UPDATE tenant.workflow_definitions SET
    name = $2,
    version = $3,
    config = $4,
    is_active = $5,
    updated_at = $6
WHERE id = $1;
