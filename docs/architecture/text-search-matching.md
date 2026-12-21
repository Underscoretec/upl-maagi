# Text Search Matching (French-Ready Search)

## Revision History

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-11-28 | First version, written with the implementation (branch `feat/french-search`). |

How every free-text search in MAAGI compares text, and how to write a new one. Design, alternatives and measurements: [French-ready search proposal](../proposals/architecture/search/french-accent-insensitive-search.md).

## 1. The rule

A search finds a record when the **search form** of the record's text contains the search form of what the user typed. The search form is:

1. accents removed: `é → e`, `ç → c`, `ẹ → e`, also when the text arrives decomposed (macOS input); `ø → o`, `đ → d`, `ł → l`; ligatures spelled out: `œ → oe`, `æ → ae`, `ß → ss`;
2. lower case;
3. apostrophes removed: `'`, `’`, `‘`, `ʼ`, `` ` ``, `´`;
4. hyphens, dashes and whitespace (including the non-breaking spaces French typography uses) become one space;
5. trimmed.

| Stored | Typed | Found |
|---|---|---|
| Kouamé | `kouame`, `KOUAME`, `Kouamé` | yes |
| N'Guessan, N’Guessan | `nguessan`, `N'Guessan` | yes |
| N'Guessan | `n guessan` | no (the apostrophe is removed, not turned into a space) |
| Jean-Marc | `jean marc` | yes |
| Jean-Marc | `jeanmarc` | no |
| Côte d'Ivoire | `cote divoire` | yes |
| Abc_1, 50% | `_`, `%` | only text that contains `_` or `%` |

Stored text is never changed: the search form is computed when comparing. Results are sorted on the stored text as before.

## 2. Where the rule lives

| Layer | Code |
|---|---|
| Database | `app.search_key(text)` and `app.search_pattern(text)`, migration `20261128083204_search_key.sql` |
| Go, dynamic SQL | `internal/shared/searchsql` |
| Go, list endpoints | `internal/shared/query` (`q=` and `like:` filters) uses `searchsql` |
| Frontend | `frontend/maagi-ui/src/utils/searchKey.ts` |
| Shared test cases | `internal/shared/searchsql/testdata/search_key_cases.json` |

- **`app.search_key(text)`:** the search form. `IMMUTABLE`, so it can be used in an index. It uses built-ins only (`normalize(…, NFD)`), so no extension is needed. It requires a UTF8 database.
- **`app.search_pattern(text)`:** the search form of the user's input, with the `LIKE` wildcards `\`, `%` and `_` escaped. **Escaping happens in the database**, so code always binds the text exactly as typed.

## 3. Writing a search

### Go with dynamic SQL

```go
args = append(args, filters.Search) // as typed: no "%", no ToLower, no escaping
where += " AND " + searchsql.AnyContains(
    []string{"r.first_name", "r.last_name", "COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')", "r.email"},
    fmt.Sprintf("$%d", len(args)),
)
```

- `searchsql.Contains(expr, param)` matches one expression; `AnyContains` ORs several sharing one argument; `StartsWith` is for prefix suggestions.
- `param` is the placeholder: `"$3"` for pgx, `"?"` for builders that number `?` themselves.
- `expr` is trusted SQL written by us (a column or a concatenation), never user input.
- **Names:** also search the full name (`first || ' ' || last`), so `jean marc kouame` finds a person split across the two columns.

### List endpoints built on `internal/shared/query`

Nothing to do: `SearchColumns` (the `q` parameter) and `like:` filters already use the rule. Add a full-name expression to `SearchColumns` where the entity has first and last names.

### sqlc queries

Write the predicate directly, with the user's text bound as typed:

```sql
AND (sqlc.narg('q')::text IS NULL
     OR app.search_key(r.last_name) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%')
```

Name every argument (`sqlc.arg('query')`). Passing a positional `$1` to `app.search_pattern` makes sqlc name the field `Input`. Then run `make sqlc-schema` (if a migration changed) and `make sqlc-gen`.

### Full-text search (words, plurals)

Use the `french` configuration on the search form, in both the index and the query:

```sql
to_tsvector('french', app.search_key(title || ' ' || COALESCE(description, '')))
  @@ plainto_tsquery('french', app.search_key(sqlc.arg('query')::text))
```

`contrats` finds `contrat`, and `resiliation` finds `Résiliations`. The index must use exactly the same expression (see `idx_legal_docs_search`).

### Frontend

```ts
import { matchesSearch, matchesAnySearch } from '@/utils/searchKey'

const rows = computed(() => all.value.filter(r =>
  matchesAnySearch([r.firstName, r.lastName, `${r.firstName ?? ''} ${r.lastName ?? ''}`, r.email], query.value)))
```

- `matchesSearch(text, query)` handles `null`/`undefined`, and an empty query matches everything.
- No need to lower-case the query first.

## 4. Don't

- `ILIKE '%' || $1 || '%'`, `LOWER(col) LIKE LOWER($1)`, or `"%" + q + "%"` in Go: accents and apostrophes won't match, and `%`/`_` act as wildcards.
- Escaping or lower-casing the input in Go: the database does it; doing it twice breaks `\`, `%` and `_`.
- `toLowerCase().includes(…)` in Vue/TS for user search.
- A second copy of the rule anywhere else. Change it in the three places of §2 together, and add a case to the shared JSON.

**Intended exceptions** (not user search): the audit log's raw JSON search (`event_data::text ILIKE`), the role check in `portal_reader.sql` (`'%admin%'`), and frontend checks of error-message text.

## 5. Tests

- **Changing the rule:** add the case to `search_key_cases.json`. It runs against the database function (`TestSearchKeyFunction`, migrations integration test, as `app_user`) and the frontend (`searchKey.spec.ts`). Both must pass.
- **New repository search:** an integration test with an accented, apostrophe or hyphenated name, as in `TestFrenchRenterSearch_ListWithFilters` (lease repository).
- **sqlc_pilot read tests** build their own tables: their bare databases get the two functions from the migration file (`installSearchFunctions` in `main_integration_test.go`). A test that creates its own database role must grant it `USAGE ON SCHEMA app`, as the real roles have.

## 6. Performance and indexes

- Without an index, a search computes the search form of every row: about 150 ms for 20,000 names, about 5 ms for today's largest searched table (under 1,000 rows).
- **When a searched table passes about 10,000 rows**, add a trigram index on the exact expression the query uses, in its own migration:

```sql
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_renters_last_name_search
    ON rental.renters USING gin (app.search_key(last_name) gin_trgm_ops);
```

  With an index, the same 20,000-name search took 21 ms. Check with `EXPLAIN` that the plan uses it.

## 7. Database requirements

- UTF8 encoding (`normalize()`).
- Verified on PostgreSQL 17 (today) and 18 with the builtin `C.UTF-8` locale planned for the upgrade: all shared cases pass, and sort order is unchanged.
- The runtime roles (`maagi_app`, `app_user`, `app_readonly`) have `USAGE` on schema `app` (baseline). Vault's dynamic API role grants it too.
