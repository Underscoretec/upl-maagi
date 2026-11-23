# MAAGI — End-to-End Security

Purpose: a general, system-wide view of MAAGI's security posture across the full request path and
data lifecycle — authentication, authorization, multi-tenant isolation, encryption & secrets,
transport, eventing, and the API planes — with a prioritized set of recommendations. Grounded in
source and in the companion catalogs. This is the security "map"; the detailed inventories live in
[`security-definer-catalog.md`](./security-definer-catalog.md) and [`rls-catalog.md`](./rls-catalog.md).

Related: [`critical-analysis.md`](./critical-analysis.md) §3 (security), [`api-surface.md`](./api-surface.md)
(§8 planes, §9 `/me` scoping), [`database-schema.md`](./database-schema.md), [`observability.md`](./observability.md).

---

## 1. Security architecture — the layers

```
Client ─HTTPS/JWT─▶ Gin
  1. AuthMiddleware        → validate JWT, resolve user/tenant/role
  2. Authorization         → UnifiedAuthorizationService (live) + Casbin (shadow, non-enforcing)
  3. TenantContext         → BEGIN tx; SET LOCAL app.current_tenant_id/role; SET ROLE maagi_app
  4. DataAccess + RequirePermission(resource, action)
     ▼
  Application service → Domain aggregate (invariants)
     ▼
  Repository (RLS-bound tx)  ── PostgreSQL RLS enforces tenant isolation in the DB
     ▼                          (+ SECURITY DEFINER carve-outs for pre-auth / cross-tenant)
  Vault-backed field/document encryption for PII & documents at rest
     ▼
  Transactional outbox → NATS JetStream (+ inbox dedup)
```

Defense in depth is the theme: authorization at the app layer **and** tenant isolation enforced in
the database (RLS), plus encryption at rest for sensitive data.

---

## 2. Domain-by-domain posture

### 2.1 Authentication
- Mechanisms: password (bcrypt), **OTP**, **magic links**, **passkeys / WebAuthn**, JWT access +
  refresh, password reset. Tokens are single-use, attempt-limited, constant-time compared, and
  hashed at rest (see [`design/auth.md`](./design/auth.md)).
- Pre-auth DB access uses `SECURITY DEFINER` lookups (cataloged) because no tenant RLS context
  exists yet at login.

### 2.2 Authorization
- **Live:** hand-rolled `UnifiedAuthorizationService` / `CachedPermissions.HasPermission`
  (platform-admin short-circuit → tenant policy → tenant isolation → wildcard RBAC), with a cache
  and audit trail. Per-route `RequirePermission(resource, action)`.
- **Shadow:** Casbin runs in Phase-0 **non-enforcing** shadow mode mirroring the oracle; its
  `scope` column (`own`/`region`/…) is **non-deciding**.

### 2.3 Multi-tenant isolation (RLS)
- 151 tables with RLS, 141 forced, 319 policies; canonical `tenant_isolation` policy on
  `app.current_tenant()`. App connects as non-superuser `maagi_app`. **Full inventory:**
  [`rls-catalog.md`](./rls-catalog.md).

### 2.4 RLS bypass surface (`SECURITY DEFINER`)
- 24 `SECURITY DEFINER` functions for pre-auth lookups, cross-tenant workers, and RLS helpers.
  `search_path` pinning is the key hardening; the `audit_management` trio was hardened 2026-09-23.
  **Full inventory + review checklist:** [`security-definer-catalog.md`](./security-definer-catalog.md).

### 2.5 Encryption & secrets
- **Field-level encryption** for PII (`shared/infrastructure/encryption/field_encryptor.go`;
  `encrypted_*` entities in rental/owner) and **document encryption** at rest.
- **HashiCorp Vault** provides encryption keys (`vault_key_provider.go`), a **key-rotation
  service** (`cmd/key-rotation`), and **dynamic database credentials**.
- Data-migration tools exist (`cmd/encrypt-data`, `cmd/encrypt-documents`).

### 2.6 Transport & network
- HTTPS at the edge; JWT bearer auth. CORS is hand-rolled (allowlist echo). Trusted-proxy CIDRs set.
- Internal gRPC exists but its **auth interceptors are disabled** (TODO) — treat as not
  production-ready. Per the ConnectRPC direction it should be **turned off** (S1), not completed;
  future RPC auth is a Connect interceptor, not this server's.

### 2.7 Eventing & data integrity
- Transactional **outbox** guarantees events aren't emitted for rolled-back writes; **inbox**
  dedups at-least-once delivery. Immutable double-entry ledger; append-only enforced by revoking
  the app role's ledger writes.

### 2.8 Audit
- `audit_management` schema with tenant isolation and monthly partitioning; audit interceptor
  ingestion. **Gap:** payload masking is currently a no-op (see S4).

---

## 3. Risk register (prioritized)

Severity reflects exposure × impact for a multi-tenant system holding financial + PII data.

| ID | Severity | Finding | Evidence |
|---|---|---|---|
| **S1** | Med (was High) | **Unused gRPC server listens with auth disabled** — when `grpc_server_enabled` is true (the default in `feature_flags.json`) the server binds `:9090` with its auth interceptor TODO'd out and token validation returning empty user/roles. Given the **ConnectRPC direction** ([`grpc-inter-module-assessment.md`](./grpc-inter-module-assessment.md), [`connectrpc-adoption-path.md`](./connectrpc-adoption-path.md)) this server is slated to be **retired, not completed** — so the fix is to **turn it off**, a trivial config change, which removes the exposure. | `internal/grpc/server/server.go:133,141`; `auth_server.go`; `cmd/api/main.go:288`; `feature_flags.json: grpc_server_enabled` |
| **S2** | High | **Audit payload masking is a no-op** — sensitive fields persist unmasked in the audit store (compliance/leak risk) | audit enricher (see `design/audit.md`) |
| **S3** | High | **Weak password policy** — only `len < 6` enforced; no complexity/length/breach check | `user/domain/user.go:59,176,201` |
| **S4** | Med-High | **Two authorization systems; the scoped one is non-enforcing** — Casbin shadow + `scope` non-deciding, so PBAC `own/region/...` scoping is not enforced; divergence risk | `shared/authz/model.conf`; `unified_authorization.go` |
| **S5** | Med-High | **`/me` portal scope is handler-enforced, with a `user_id == owner_id` legacy fallback** — no single chokepoint; fail-open hazard | `owner_portal_handler.go: getOwnerIDFromUserContext` |
| **S6** | Med | **No global rate limiting / lockout** on auth (login/OTP/magic-link) or search — brute-force & scraping exposure | route files; only realtime hub has a limiter |
| **S7** | Med | **Payment webhooks on the JWT/public plane** — inbound provider calls should use signature verification, not tenant JWT | financial `/webhook`; `lookup_payment_tenant_by_reference` |
| **S8** | Med | **Broad `SECURITY DEFINER` surface** (24 fns) — RLS-bypass escalation surface; keep pinned/minimal | [`security-definer-catalog.md`](./security-definer-catalog.md) |
| **S9** | Med | **Admin/ops endpoints share the public listener** — `SystemAdminOnly` gated but not network-separated | [`api-surface.md`](./api-surface.md) §8 |
| **S10** | Low-Med | **RLS enabled ≠ forced on ~10 tables**; verify intent | [`rls-catalog.md`](./rls-catalog.md) A2 |
| **S11** | Low-Med | **Dev DB password in migration** (`maagi_password`) — must be overridden in prod (CI does) | `20260201160000_enable_rls_tenant_isolation.sql` |

---

## 4. Recommendations (roadmap)

### P0 — close the high-severity gaps (days)
- **Disable the unused gRPC server (S1):** set `grpc_server_enabled: false` so nothing binds `:9090`
  with auth off. This is a one-line config change and the correct action given the **ConnectRPC
  direction** — the loopback gRPC server is being **retired, not completed** (see
  [`connectrpc-adoption-path.md`](./connectrpc-adoption-path.md),
  [`grpc-inter-module-assessment.md`](./grpc-inter-module-assessment.md)). Do **not** invest in
  wiring its auth interceptor; when ConnectRPC is adopted at the edge, authentication/authorization
  is wired fresh as a Connect interceptor sharing the Casbin decision (S4). Until then, keep the
  server off in every environment.
- **Implement audit masking (S2):** redact PII/financial fields before persistence; add a test
  asserting no sensitive value survives; document retention/access.
- **Raise the password floor (S3):** ≥12 chars + breached-password check (HIBP k-anonymity or local
  blocklist); consider argon2id for new hashes. Small change in `user/domain/user.go`.

### P1 — enforce scope & harden the edges (1–3 weeks)
- **Finish the Casbin cutover + enable `scope` enforcement (S4)**, then delete the hand-rolled
  authorizer so exactly one enforced authz decision exists.
- **`/me` self-service chokepoint (S5):** one `SelfServiceContext` middleware that resolves and
  injects `owner_id`/`renter_id`; fail closed; delete the `user_id == owner_id` fallback; add a
  persona gate; never trust an ID from the path. (See [`api-surface.md`](./api-surface.md) §9.)
- **Global rate limiting + lockout (S6):** Redis token bucket, stricter buckets on `auth/*` and
  `search/*`, account lockout on repeated failures.
- **Webhook plane (S7):** move provider webhooks off the JWT path to a provider-signature-verified
  plane with idempotency keys and (where supported) IP allowlists.

### P2 — reduce surface & tidy (ongoing)
- **`SECURITY DEFINER` guard (S8):** add the automated `search_path`-pinning + catalog-parity test
  from [`security-definer-catalog.md`](./security-definer-catalog.md) §4.
- **Network-separate admin/ops planes (S9):** bind them to an internal listener not exposed by the
  public ingress; add an `InternalOnly` middleware. (See [`api-surface.md`](./api-surface.md) §8.)
- **RLS force audit (S10):** confirm the ~10 enabled-not-forced tables are intentional; add the
  RLS-coverage test from [`rls-catalog.md`](./rls-catalog.md) §5.
- **Secrets hygiene (S11):** CI secrets scan (gitleaks/trufflehog); assert prod never falls back to
  dev/superuser DB creds; verify JWT secret strength.

### Cross-cutting
- **Observability of security events:** emit and alert on auth-failure spikes, authz-deny rates,
  webhook-signature failures, and audit-write failures (ties to
  [`observability.md`](./observability.md) R-obs-3/5).

---

## 5. What is strong (keep)

- Database-enforced tenant isolation via RLS (the right, defense-in-depth choice).
- Vault-backed field/document encryption with key rotation and dynamic DB credentials.
- Modern auth options (passkeys/WebAuthn, OTP, magic links) with sound token hygiene.
- Transactional outbox + immutable, append-only ledger.
- A maturing posture: the Casbin shadow mode and the recent `SECURITY DEFINER` `search_path`
  hardening show the team is actively closing gaps.

---

## 6. Inventories & references

- [`security-definer-catalog.md`](./security-definer-catalog.md) — every RLS-bypassing function.
- [`rls-catalog.md`](./rls-catalog.md) — RLS coverage, policy patterns, audit checklist.
- [`critical-analysis.md`](./critical-analysis.md) §3 — original security assessment.
- [`api-surface.md`](./api-surface.md) — planes, `/me` scoping, webhooks.
- [`design/auth.md`](./design/auth.md), [`design/user.md`](./design/user.md),
  [`design/tenant.md`](./design/tenant.md) — identity domain detail.
