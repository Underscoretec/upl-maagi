-- +goose Up
-- The agency's reference for an engagement (ENG-0248), from the agency's
-- "engagement" numbering scheme. Existing engagements are numbered in the order
-- they were created, and each agency's counter continues after them.
ALTER TABLE engagement.engagements ADD COLUMN IF NOT EXISTS reference text;

CREATE UNIQUE INDEX IF NOT EXISTS uq_engagements_tenant_reference
    ON engagement.engagements (tenant_id, reference) WHERE reference IS NOT NULL;

-- +goose StatementBegin
WITH numbered AS (
    SELECT id, row_number() OVER (PARTITION BY tenant_id ORDER BY created_at, id) AS n
    FROM engagement.engagements
    WHERE reference IS NULL
)
UPDATE engagement.engagements e
SET reference = 'ENG-' || lpad(numbered.n::text, greatest(4, length(numbered.n::text)), '0')
FROM numbered
WHERE e.id = numbered.id;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO tenant.numbering_sequence_counters (tenant_id, document_type, scope_key, next_value, updated_at)
SELECT tenant_id, 'engagement', 'global', count(*) + 1, now()
FROM engagement.engagements
GROUP BY tenant_id
ON CONFLICT (tenant_id, document_type, scope_key)
    DO UPDATE SET next_value = GREATEST(tenant.numbering_sequence_counters.next_value, EXCLUDED.next_value);
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS engagement.uq_engagements_tenant_reference;
ALTER TABLE engagement.engagements DROP COLUMN IF EXISTS reference;
DELETE FROM tenant.numbering_sequence_counters WHERE document_type = 'engagement';
