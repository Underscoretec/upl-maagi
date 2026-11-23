-- Documents module — documents.template_variables.
-- No tenant_id column, no RLS policy (scoped via template_id FK), same tx
-- posture as template_versions (ambient tx or RunInSystemTx). The REAL columns
-- are variable_name/variable_type/validation_rules(jsonb) — the retired GORM
-- model referenced non-existent columns (name/display_name/min_length/...), so
-- it was dead + broken. The sqlc repo maps the domain's core fields onto the
-- real columns and round-trips the display/validation extras through
-- validation_rules JSON (no domain data lost). See template_variable_repository.go.

-- name: FindTemplateVariableByID :one
SELECT * FROM documents.template_variables
WHERE id = $1;

-- name: FindTemplateVariablesByTemplateID :many
SELECT * FROM documents.template_variables
WHERE template_id = $1
ORDER BY variable_name ASC;

-- name: CreateTemplateVariable :exec
INSERT INTO documents.template_variables (
    id, template_id, variable_name, variable_type, description,
    is_required, default_value, validation_rules, created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9
);

-- name: UpdateTemplateVariable :execrows
UPDATE documents.template_variables
SET
    variable_name = $2,
    variable_type = $3,
    description = $4,
    is_required = $5,
    default_value = $6,
    validation_rules = $7
WHERE id = $1;

-- name: DeleteTemplateVariable :execrows
DELETE FROM documents.template_variables
WHERE id = $1;
