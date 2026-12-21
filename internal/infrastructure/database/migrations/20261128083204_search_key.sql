-- +goose Up
-- Accent-, case-, apostrophe- and hyphen-insensitive search (French and West
-- African names): app.search_key(text) is the one normalisation rule, mirrored
-- by the frontend's searchKey() and checked against the same test cases
-- (internal/shared/searchsql/testdata/search_key_cases.json).
--
--   1. accents removed: Unicode decomposition (NFD) then the combining marks
--      dropped (é->e, ç->c, ẹ->e); letters that don't decompose mapped
--      (ø->o, đ->d, ł->l), ligatures spelled out (œ->oe, æ->ae, ß->ss);
--   2. lower case;
--   3. apostrophes removed (N'Guessan, N’Guessan -> nguessan);
--   4. hyphens and whitespace (including French non-breaking spaces) -> one space;
--   5. trimmed.
--
-- normalize() is built in and IMMUTABLE, so the function is indexable and needs
-- no extension (migration_role can create it). The database encoding must be
-- UTF8.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.search_key(input text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    SET search_path TO 'pg_catalog'
    AS $$
    SELECT btrim(regexp_replace(regexp_replace(
        lower(replace(replace(replace(replace(replace(replace(
            translate(regexp_replace(normalize(input, NFD), '[\u0300-\u036f]', '', 'g'),
                'øØđĐłŁħĦı', 'ooddllhhi'),
            'Œ', 'oe'), 'œ', 'oe'), 'Æ', 'ae'), 'æ', 'ae'), 'ß', 'ss'), 'ẞ', 'ss')),
        '[''’‘ʼ`´]', '', 'g'),
        '[-‐‑‒–—[:space:]\u00a0\u202f]+', ' ', 'g'))
$$;
-- +goose StatementEnd

-- The search form of a user's query, with LIKE wildcards escaped so "%" and "_"
-- match only themselves:
--   app.search_key(column) LIKE '%' || app.search_pattern($1) || '%'
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.search_pattern(input text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    SET search_path TO 'pg_catalog'
    AS $$
    SELECT replace(replace(replace(app.search_key(input), '\', '\\'), '%', '\%'), '_', '\_')
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION app.search_key(text) IS 'Search form of a text: no diacritics, lower case, no apostrophes, hyphens and whitespace as single spaces.';
COMMENT ON FUNCTION app.search_pattern(text) IS 'Search form of a query with LIKE wildcards escaped: search_key(col) LIKE ''%'' || search_pattern($1) || ''%''.';

-- Owner legal documents: French full-text search on the search form, so
-- "resiliation" finds "Résiliations" and "contrats" finds "contrat".
DROP INDEX IF EXISTS owner.idx_legal_docs_search;
CREATE INDEX idx_legal_docs_search ON owner.legal_documents
    USING gin (to_tsvector('french'::regconfig, app.search_key((document_title)::text || ' ' || COALESCE(document_description, ''))));

-- +goose Down
DROP INDEX IF EXISTS owner.idx_legal_docs_search;
CREATE INDEX idx_legal_docs_search ON owner.legal_documents
    USING gin (to_tsvector('english'::regconfig, (((document_title)::text || ' '::text) || COALESCE(document_description, ''::text))));
DROP FUNCTION IF EXISTS app.search_pattern(text);
DROP FUNCTION IF EXISTS app.search_key(text);
