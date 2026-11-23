-- name: LookupOcrCache :one
-- Mirrors GORMCache.Lookup: newest matching row for (file_hash, document_type)
-- within the TTL window. RLS scopes tenant (tenant_isolation on ocr.ocr_cache),
-- so no explicit tenant_id predicate — matching the GORM path bound to the
-- request RLS connection. ORDER BY created_at DESC + LIMIT 1 makes the "most
-- recent within cutoff" deterministic (GORM First() had no explicit order).
SELECT id, tenant_id, file_hash, document_type, result_json, created_at
FROM ocr.ocr_cache
WHERE file_hash = $1 AND document_type = $2 AND created_at > $3
ORDER BY created_at DESC
LIMIT 1;

-- name: InsertOcrCacheIfAbsent :exec
-- Mirrors GORMCache.Store's raw INSERT ... ON CONFLICT DO NOTHING (idempotent
-- under the (tenant_id, file_hash, document_type) unique constraint when a
-- concurrent extraction races to store the same document).
INSERT INTO ocr.ocr_cache (id, tenant_id, file_hash, document_type, result_json, created_at)
VALUES ($1, $2, $3, $4, $5, NOW())
ON CONFLICT (tenant_id, file_hash, document_type) DO NOTHING;
