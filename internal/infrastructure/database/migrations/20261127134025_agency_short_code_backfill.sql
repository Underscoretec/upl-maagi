-- +goose Up
-- The agency's short code ({TENANT_CODE} numbering token) lives in
-- tenant.organizations.company_info.short_code. Agencies whose property codes
-- (property.properties.property_code, "<agency segment>-<segment>-<check>") all,
-- or almost all, share one 5-character leading segment get that segment as their
-- short code, so numbers read like INV-Y5CW4-2026-0001 and match the codes
-- already printed on their properties. Agencies without such a pattern are left
-- unset: the application derives a stable default from the tenant id.
-- +goose StatementBegin
WITH segs AS (
    SELECT p.tenant_id, split_part(p.property_code, '-', 1) AS seg
    FROM property.properties p
    WHERE p.property_code IS NOT NULL
      AND split_part(p.property_code, '-', 1) ~ '^[A-Z0-9]{5}$'
),
total AS (
    SELECT tenant_id, count(*) AS n FROM property.properties
    WHERE property_code IS NOT NULL GROUP BY tenant_id
),
ranked AS (
    SELECT s.tenant_id, s.seg, count(*) AS c,
           row_number() OVER (PARTITION BY s.tenant_id ORDER BY count(*) DESC, s.seg) AS rk
    FROM segs s GROUP BY s.tenant_id, s.seg
)
UPDATE tenant.organizations o
SET company_info = jsonb_set(COALESCE(o.company_info, '{}'::jsonb), '{short_code}', to_jsonb(r.seg))
FROM ranked r
JOIN total t ON t.tenant_id = r.tenant_id
WHERE r.rk = 1
  AND r.c::numeric / t.n >= 0.8
  AND o.id = r.tenant_id
  AND COALESCE(o.company_info->>'short_code', '') = '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.organizations
SET company_info = company_info - 'short_code'
WHERE company_info ? 'short_code';
-- +goose StatementEnd
