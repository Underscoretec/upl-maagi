# French-Ready Search: Accents, Apostrophes and Hyphens

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | First version: findings, normalisation rules, database and frontend design, French full-text search, implementation plan. Priority: **must**. |
| 0.2 | 2026-11-28 | Implemented on `feat/french-search`. No `unaccent` extension: `app.search_key` uses the built-in `normalize()`. Wildcards escaped in the database (`app.search_pattern`). `LOWER(...) LIKE` call sites added to the scope. Trigram indexes deferred. Results on KCRA data. |
| 0.3 | 2026-11-28 | Developer guide written: [Text Search Matching](../../../architecture/text-search-matching.md). Search functions verified on PostgreSQL 18 (builtin `C.UTF-8`). |

## 1. Problem

Search treats text byte by byte, so French and West African names are hard to find:

- **Accents.** Searching `kouame` doesn't find `Kouamé`, and `cote` doesn't find `Côte`. On the KCRA dev data, accents appear in **18% of renters** (114 of 620), **18% of owners** (22 of 121) and **29% of properties** (54 of 189).
- **Apostrophes and hyphens.** `NGuessan`, `N’Guessan` (typographic apostrophe) and `N'Guessan` are different strings, and so are `Jean-Marc` and `Jean Marc`. **33 renters** have an apostrophe in their name (N'Dri, N'Guessan, N'Gouan…) and **44** a hyphen.
- **Full-text search is configured for English.** The only full-text search, owner legal documents (`portal_legal_document.sql` and its index), uses the `english` configuration on French text, so French words don't match their plural or verb forms, and stop words are wrong.
- **Wildcards aren't escaped.** User input goes into `ILIKE '%…%'` unescaped, so `_` matches any character and `%` matches anything.

Where search happens today:
- `ILIKE` in **16 sqlc query files** (descriptions, references, property codes, names, titles, renter codes, notes…);
- **28 Go files**, mostly dynamic filters in the search module (`postgres_search_repository_filters.go`: names, email, city, region, neighbourhood…);
- about **51 frontend files** filter lists in the browser (`toLowerCase().includes(…)`), for example the engagement property picker.

## 2. Normalisation rule (one definition, used everywhere)

The search key of a text is computed in this order:

1. Unicode-decompose and **remove diacritics** (é→e, ç→c, ô→o, œ→oe).
2. **Lower-case.**
3. **Remove apostrophes** (`'` and `’`) and turn **hyphens and runs of whitespace into a single space**.
4. Trim.

So `N’Guessan`, `N'Guessan`, `NGuessan` and `nguessan` all become `nguessan`, and `Jean-Marc KOUAMÉ` becomes `jean marc kouame`. Searching compares the key of the input with the key of the column (contains). The original text is stored and displayed unchanged.

The backend and the frontend implement the **same rule**, with shared test cases (§6) so they can't drift.

## 3. Database design

- **No extension.** The `unaccent` extension was the first idea, but migrations run as `migration_role`, which can't create extensions (the static guard `migration_role_runnable_test.go` refuses `CREATE EXTENSION`). It would have meant a manual superuser step in every environment.
- **Function:** `app.search_key(text) RETURNS text`:
  - `LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT`, `SET search_path TO 'pg_catalog'` (house convention);
  - implements §2 with built-ins: `normalize(input, NFD)` and dropping the combining marks (U+0300–U+036F), a small `translate` for letters that don't decompose (ø, đ, ł, ħ, ı), ligatures (œ, æ, ß), `lower`, then `regexp_replace` for apostrophes, hyphens and spaces (including the non-breaking spaces French typography uses);
  - `normalize()` is `IMMUTABLE`, so the function can be indexed. The database encoding must be UTF8.
  - A first version used one `translate()` with a 497-character map: about 60 µs per value, 1.2 s for 20,000 names. The `normalize()` version gives the same results about 30 times faster.
- **Pattern:** `app.search_pattern(text)` returns the search form of the user's input with `\`, `%` and `_` escaped. Escaping in the database means callers bind the text as typed, and no caller can forget it (fixes the wildcard bug).
- **Predicate:** `app.search_key(col) LIKE '%' || app.search_pattern($q) || '%'`.
- **Indexes: deferred.** Measured on 20,000 synthetic names: 150 ms without an index, 21 ms with a GIN trigram index on `app.search_key(name)`. The largest searched tables have under 1,000 rows (about 5 ms), so no index now. Add one (`CONCURRENTLY`, `NO TRANSACTION` migration) when a searched table passes about 10,000 rows.
- **Multi-field names:** where search matches "first last" (`CONCAT(first_name, ' ', last_name)`), the key is computed on the concatenation, so `jean marc kouame` matches across fields.
- **Full-text search (legal documents):** the built-in `french` configuration applied to the search form: `to_tsvector('french', app.search_key(title || ' ' || description))`, and the same for the query. The index was rebuilt on that expression. `contrat`/`contrats` and `résiliation`/`resiliation` match. Mixed English text still matches on exact words.

## 4. Backend design

- **One helper for dynamic SQL:** package `internal/shared/searchsql`, with `Contains(expr, param)`, `AnyContains(exprs, param)` and `StartsWith(expr, param)`. They produce the predicate, and the caller binds the user's text as typed. The shared list-query builder (`internal/shared/query`, used for `q` and `like:` filters) uses it, so every list endpoint built on it is covered.
- **Name searches** also match the full name across first and last name (`jean marc kouame`).
- **Scope found during implementation:** besides `ILIKE`, about 15 Go and sqlc sites used `LOWER(col) LIKE LOWER(…)`, including owner, property, renter and agency search. They're converted too.
- **Not converted:** the audit log search (raw JSON text) and the role check in `portal_reader.sql` (`'%admin%'`).
- **sqlc queries:** 18 query files change `col ILIKE '%' || $1 || '%'` (and `LOWER(col) LIKE`) to the predicate in §3, and `make sqlc-gen` regenerates the Go code. The schema input is regenerated with `make sqlc-schema`, never by hand.
- Ordering of results is unchanged (sorting uses the stored text, see the Postgres upgrade locale decision).

## 5. Frontend design

- `src/utils/searchKey.ts`: `searchKey(s)` implementing §2 (`normalize('NFD')`, strip the combining marks, the same small letter and ligature map, lower-case, apostrophes, hyphens and spaces), `matchesSearch(text, query)` and `matchesAnySearch(texts, query)`.
- All 136 in-browser filters (`toLowerCase().includes(…)`) use `matchesSearch`, except four that check error messages.
- No visible change other than finding more results. Input stays as typed.

## 6. Tests

A shared table of cases (backend integration test and frontend unit test use the same list):

| Stored | Query | Match |
|---|---|---|
| Kouamé | kouame, KOUAME, Kouamé | yes |
| N'Guessan | nguessan, N’Guessan, n guessan | yes, yes, no |
| Jean-Marc | jean marc, jeanmarc | yes, no |
| Côte d'Ivoire | cote divoire, Côte | yes, yes |
| Abc_1 | `_` | only literal underscores |
| 50% | `%` | only literal percent signs |

Legal documents: `résiliation` finds a document titled "Résiliations du contrat", and `contrats` finds "contrat".

## 7. Implementation plan

Independent of the Postgres upgrade: everything works on today's Postgres 17. Planned as the next code PR.

| # | Item | Status | Notes |
|---|---|---|---|
| S.1 | Migration: `CREATE EXTENSION unaccent`; `app.search_key`; `app.french_unaccent` text search configuration | ✅ | done; no extension, see §3 |
| S.2 | Shared test cases (§6) as a fixture file used by Go and TS tests | ✅ | done: `internal/shared/searchsql/testdata/search_key_cases.json` |
| S.3 | Go helper `searchsql` (predicate + escaped pattern) with unit tests | ✅ | done |
| S.4 | Search module filters → helper (owners, renters, properties, locations) | ✅ | done |
| S.5 | The 16 sqlc query files → `app.search_key` predicate; `make sqlc-gen`, `make sqlc-schema` | ✅ | done (plus the `LOWER(...) LIKE` queries) |
| S.6 | Remaining Go `ILIKE` call sites → helper | ✅ | done |
| S.7 | Legal documents full-text search → `app.french_unaccent` (query and index) | ✅ | done (built-in `french` on the search form) |
| S.8 | Trigram indexes on `app.search_key(...)` for the large tables (`CONCURRENTLY`, `NO TRANSACTION` migration) | ⏸ | deferred until a searched table passes ~10,000 rows (§3) |
| S.9 | Frontend `searchKey`/`matchesSearch` + unit tests; pickers and list filters first, then the rest of the ~51 call sites | ✅ | done |
| S.10 | Live check on dev with KCRA data: accented, apostrophe and hyphen names found from the global search, renter list, owner list, property picker | 🟡 | checked in SQL on a copy of the KCRA tables (§8); live check through the app pending |

## 8. Results on KCRA data (2026-11-28)

On a throwaway copy of the dev renters, owners and properties (the dev database wasn't changed), each name with an accent, apostrophe or hyphen was searched the way a user types it (no accents, no apostrophes):

| Names | Count | Found before | Found now |
|---|---|---|---|
| Renter first and last names | 169 | 0 | 169 |
| Owner last names | 14 | 0 | 14 |
| Property titles | 18 | 1 | 18 |

`nguessan` finds 14 renters (N'Guessan, N’Guessan…); before, 0.
