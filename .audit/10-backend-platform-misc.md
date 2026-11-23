# Backend platform / misc audit (wave 2) — prefix `PLT-`

## Status: complete

Commit audited: `4a1761f32`. Static only; nothing run. Cross-references use IDs from the other Phase 1 reports (AUTH, TEN, AZA, AZB, RLEA, ROPS, ENV).

## 1. Scope covered

| # | Area | What was read | Depth |
|---|---|---|---|
| 1 | Realtime | `realtime/{routes,handlers/websocket_handler,handlers/sse_handler,hub/*}`, `bootstrap/modules/realtime.go`, the event envelope and Core-NATS publish (`nats_event_bus.go`), outbox processor, event payloads carrying secrets, nginx/Traefik log + routing config | deep |
| 2 | Messaging delivery + notifications | `messaging/{application/events, application/services/{announcement,conversation}_service, infrastructure/{notifications,jobs}, sqlc/queries, domain/announcement}`, `bootstrap/modules/messaging.go`, `notifications/{routes, handlers/notification_handler, application/services/notification_service, infrastructure/{email,sms}}`, baseline DDL of the messaging tables | deep on delivery, medium on CRUD |
| 3 | Health / metrics / audit / outbox admin | `register_routes.go:231-300`, health routes + `tenant_health_handlers.go`, telemetry middleware + population writers, `outbox_routes.go` + outbox handlers, event-catalog routes, `SystemAdminOnlyMiddleware`, `audit_middleware.go`, audit masking | medium |
| 4 | Property business logic | `property_routes.go`, `property_code_service.go`, ownership/code handlers, `TransferOwnership`, CSV export, `property_pgx_writer.go`, file-upload handler | medium/shallow |
| 5 | Sales + engagement | `sales_routes.go`, `sales_offer_service.go` (`AcceptOffer`), `sale_completed_handler.go`, `financial_adapter.go`, sales-commission ledger derivation, engagement commission adapters, the two commission migrations | medium |
| 6 | Tax | River job, `MarkInstallmentsDue`, store, reminder service, scheduler action handler, notification handler (delivery path), money columns (baseline), assessment math, `formatMoney`, installment-due expense handler | medium |
| 7 | Reporting / search / scheduling / entitlement | reporting routes, `report_execution_store.go`, rollup handler, aggregator SQL (skim), analytics wiring, search repository/service/handler, scheduler dispatch + executor + run-now/run-due, `RequireModule` usage | medium |

Skipped / shallow items are listed in section 9.

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| PLT-01 | Critical | Realtime | WebSocket hub relays every tenant's domain events (full envelope, incl. password-reset URLs and invitation tokens) to any authenticated user who subscribes | Confirmed |
| PLT-02 | Critical | Search | SQL injection in `ORDER BY` via `sort_by` on `/api/v1/search*`; error text is returned to the caller | Confirmed (injection); Likely (cross-tenant reach) |
| PLT-03 | Critical | Sales / Money | `AcceptOffer` posts the full sale price as agency cash-in AND commission revenue | Confirmed |
| PLT-04 | High | Realtime | Topic authorization is bypassed by the `>` / `*` wildcard; role checks use strings no real role carries | Confirmed |
| PLT-05 | High | Realtime | Any authenticated user can crash (map race) or freeze (self-deadlock) the in-process hub | Likely |
| PLT-06 | High | Messaging / Email | Announcement and message emails inject raw title/sender name into HTML and into the `Subject:` header (CRLF); chains with AZA-02 | Confirmed |
| PLT-07 | High | Tax / Scheduling | Tax reminder schedules ignore the schedule's tenant: each run notifies owners of every tenant; reachable by renter/owner tokens via AZA-04 | Likely |
| PLT-08 | Medium | Realtime / AuthN | WS and SSE accept a bare JWT in the query string: no revocation, no expiry on open sockets, token lands in gin and nginx logs | Confirmed |
| PLT-09 | Medium | Realtime SSE | Owner/renter dashboard streams deliver all tenant payment, maintenance, notification and report events to any persona | Confirmed |
| PLT-10 | Medium | Messaging | Announcement audience is unvalidated and resolved with the bypass-RLS user repo (cross-tenant recipients); `property` vs `specific_properties` mismatch | Confirmed |
| PLT-11 | Medium | Messaging / Events | Announcement/conversation events are published after commit with errors swallowed; delivery failures are swallowed and marked processed | Confirmed |
| PLT-12 | Medium | Notifications | `POST /notifications[/bulk]` is an open mail relay: caller-chosen recipient, raw HTML, unlimited volume | Confirmed |
| PLT-13 | Medium | Tax / Money | Tax installment-due → owner expense handler: read-then-create idempotency, fail-open, no inbox, non-unique index → duplicate owner charges | Confirmed |
| PLT-14 | Medium | Scheduling | River retry re-runs side-effecting action handlers (at-least-once, no idempotency); handler errors are swallowed | Confirmed |
| PLT-15 | Medium | Reporting | `/api/v1/analytics/*` serve hard-coded mock figures in USD | Confirmed |
| PLT-16 | Medium | Exports | CSV exports (property export, agency roll-up) have no formula-injection neutralisation | Confirmed |
| PLT-17 | Medium | Property | Whole-row last-write-wins property updates (version never persisted); ownership transfer does not validate the new owner | Confirmed |
| PLT-18 | Medium | Search | Search exposes renter income/credit score and owner tax IDs to every staff role; Redis cache key ignores filters | Confirmed |
| PLT-19 | Medium | Health / Outbox | Platform-admin gates (outbox, event catalog, tenant health) are role-name matches: amplifier for TEN-01; cross-tenant event store | Confirmed |
| PLT-20 | Medium | Entitlement | Plan-module gating is wired on one route group only (`vendors`); fails open | Confirmed |
| PLT-21 | Low | Realtime | `CheckOrigin` uses substring matching and accepts an empty Origin | Confirmed |
| PLT-22 | Low | Realtime | No connection caps; hub counters visible to every authenticated user | Confirmed |
| PLT-23 | Low | Messaging DB | `messages`, `conversation_participants`, `announcement_acknowledgments` have no tenant column or RLS; SQL comments say otherwise | Confirmed |
| PLT-24 | Low | Health | Public `/health` discloses version and commit; `/metrics` is unauthenticated (cluster-internal only); `security_events` keeps IPs indefinitely | Confirmed |
| PLT-25 | Low | Tax / Money | Float tax math truncates; `formatMoney` hard-codes XOF/XAF then `/100`; vestigial duplicate money columns | Confirmed |
| PLT-26 | Low | Engagement / Money | Fixed commission is a float in "major units" consumed as minor units; silent XOF fallback; engagement saved before rule sync | Confirmed |
| PLT-27 | Low | Email | Subject not RFC 2047-encoded; announcement emails ignore notification preferences and have no unsubscribe | Confirmed |
| PLT-28 | Low | Audit | Audit middleware is wired only on auth and owner routes; no audit read API | Confirmed |
| PLT-29 | Info | Dead / stub code | SMS/push/WhatsApp providers, notification webhooks, message-notification handler, property unit/status handlers, property listing handlers, compliance report handler are stubs or unwired | Confirmed |

Counts: **Critical 3 · High 4 · Medium 13 · Low 8 · Info 1** (29).

## 3. Findings

### PLT-01 | Critical | Realtime | WebSocket hub relays every tenant's domain events, including password-reset URLs and invitation tokens, to any authenticated user who subscribes
**Evidence:**
- Entry: `/api/v1/realtime/ws` has no gin auth middleware, only a JWT signature/expiry check inside the handler and no persona/role check (`realtime_routes.go:77`, `websocket_handler.go:101-123`).
- Subscription: `isAuthorizedForTopic` returns true for any topic that does not start with `admin.`/`system.`/`tenant.`/contain `health` (`hub/client.go:291-336`), so `{"type":"subscribe","topic":"user.>"}` (or `">"`) is accepted.
- Broadcast: the hub subscribes Core NATS to `property.> listing.> user.> rental.> maintenance.> financial.> notification.> document.> shared.> import.> kpi.> tenant.> admin.> …` (`hub/websocket_hub.go:297-317`), builds the WS message **without a `TenantID`** (`:358-365`, `Data: transformedData` = the whole NATS envelope), and `handleBroadcast` sends a message with an empty tenant to **every client of every tenant** whose topic matches (`:257-292`, "Broadcast to all clients subscribed to the topic").
- Source of secrets: the event bus publishes the full envelope to Core NATS (`nats_event_bus.go:363-365`, comment "WebSocket hub delivery"); `user.password_reset_requested` carries `reset_url` with the plaintext token (`auth/domain/password_reset_events.go:55-65`, built at `password_reset_service.go:159`); `user.invitation.created` carries `token` and `invitation_url` (`user/domain/team_invitation_events.go:93-98`). Outbox processor re-publishes the stored payload unchanged (`outbox/processor.go:310`).
**Impact:** Any logged-in user of any agency, a renter included (`/realtime/ws` is outside the persona gate), can stay connected and receive: reset links for any user of any tenant (account takeover of agency admins, owners, the platform administrator), team-invitation tokens, and the full payload of every property, lease, payment, maintenance, tenant-lifecycle and KPI event across all tenants. This is both a cross-tenant data leak and an authentication bypass. It widens AUTH-13 from "anyone with outbox/NATS access" to "any authenticated websocket client".
**Confidence:** Confirmed (full call path traced). Not runtime-tested: needs a live NATS to observe the delivery.
**Suggested direction:** Stamp every relayed event with its tenant and deliver only to that tenant's clients; subscribe by server-side allow-list per role instead of client-chosen patterns; remove secrets (URLs, tokens) from event payloads.

### PLT-02 | Critical | Search | SQL injection in `ORDER BY` through `sort_by` on `/api/v1/search*`
**Evidence:** `search_handler.go:37,727` copies the JSON/form `sort_by` straight into `SearchQuery.SortBy`; `search_service.go:291-319` (`validateQuery`) and `:321-336` (`normalizeQuery`) do not check it; `postgres_search_repository_order.go:9-18`:
```go
orderBy := "created_at"
if query.SortBy != "" { orderBy = query.SortBy }
return fmt.Sprintf("%s %s", orderBy, direction)
```
is concatenated into SQL at `postgres_search_repository.go:153` (`" ORDER BY p." + …`), `:205` and `:258` (properties, sales listings, rental listings). Owner and renter order clauses use allow-lists (`..._order.go:38-90`); only this one does not. Errors are returned verbatim: `presentation.SendErrorResponse` sets `details = err.Error()` (`presentation/errors.go:59-61`) and the search handler returns the repository error (`search_handler.go:175`).
**Impact:** Any staff token (renters/owners are stopped by the persona gate, `search_routes.go` group has `DataAccessMiddleware`) can inject expressions into the query: boolean/time/error-based extraction with `pg_sleep`, scalar subqueries and calls to the SECURITY DEFINER lookups the app role may execute. pgx's extended protocol blocks stacked statements, and RLS limits direct reads to the caller's tenant, but several tables in reach have **no RLS** (`messaging.messages`, `conversation_participants`, `announcement_acknowledgments`, `reporting.report_executions`, `messaging.event_inbox/outbox` per the map and PLT-23) so other tenants' messages, report results and event payloads are readable by blind extraction. Raw DB error text makes extraction trivial.
**Confidence:** Confirmed for the injection. Likely for cross-tenant reach (depends on `app_user` SELECT grants on the non-RLS tables; verify with `\dp`).
**Suggested direction:** Replace the free-form `SortBy` with a per-entity allow-list (as the owner/renter order clauses already do) and stop returning DB error text to clients.

### PLT-03 | Critical | Sales / Money | `AcceptOffer` posts the full sale price as agency cash-in and commission revenue
**Evidence:** `sales_offer_service.go:296-329` builds `CreateTransactionRequest{Category: CategorySalesCommission, Amount: amount /* = offer.OfferAmount */, CommissionRate: listing.CommissionRate}`. `transaction_service.go:267-283` computes `CommissionAmount` from the rate but the ledger event copies the full amount (`financial/domain/events.go:402-404` `Amount: tx.Amount`). `ledger_projector_derive.go:132-160` (`deriveSalesCommission`) posts `t.Amount` to **both** the agency cash bucket and the agency commission-revenue bucket and never reads `CommissionAmount`. The derive comment itself describes "commission income earned", i.e. it expects `Amount` to be the commission.
**Impact:** Accepting a 50,000,000 XOF offer credits the agency with 50,000,000 XOF of cash and 50,000,000 XOF of commission revenue instead of rate × price, and the agency never held that cash. Agency KPIs, month-end close and any derived payout base are overstated by the full price on every sale. No idempotency key (the `(tenant, source_type, source_id)` unique index only covers `invoice`/`payment_allocation`, baseline line ~18279), so a retried request after a later failure could double-post. The ledger agent noted only placeholder account ids for this category (FLED report); the amount semantics are new.
**Confidence:** Confirmed (service → event → projector traced; no runtime test).
**Suggested direction:** Pass the computed commission (integer minor units, rounded) as the transaction amount, or make the projector use `CommissionAmount` for this category; add an idempotency key on `sales_offer`.

### PLT-04 | High | Realtime | Topic authorization is bypassed by wildcard patterns and its role checks never match real roles
**Evidence:** `isAuthorizedForTopic` inspects the literal subscribe string (`client.go:291-336`) while delivery matches patterns: `matchTopic` returns true for `pattern == "*" || pattern == ">"` (`websocket_hub.go:613`) and for `x.>` prefixes. `{"topic":">"}` therefore passes the check (not `admin.`-prefixed, no `health`) and also receives the transformed `admin.health.*`, `admin.tenant.*` and `admin.system.health.alert` topics (`transformNATSSubjectToWebSocketTopic`, `:641-708`). `hasRole("admin"|"system_admin"|"ops_manager"|…)` compares against `claims.Role` (the primary role *name*, e.g. "Agency Administrator", `websocket_handler.go:174`), which no seeded role equals (same dead-check class as AZB-08), so the intended admin gate admits nobody legitimate and the bypass admits everybody.
**Impact:** Tenant-lifecycle events (names, domains, suspensions, onboarding), system-health alerts and per-tenant health data reach every connected user; the admin dashboard feed has no effective boundary. A tenant-created role literally named `admin`/`agent` (TEN-01 / AUTH-21 class) is treated as hub admin and may also publish to any topic.
**Confidence:** Confirmed.
**Suggested direction:** Authorize on the matched topic at delivery time (per client, per role), reject wildcard subscriptions outside an allow-list, and key admin topics on the platform-admin check used elsewhere.

### PLT-05 | High | Realtime | Any authenticated user can crash or freeze the in-process hub
**Evidence:** (a) `Client.topics` is a plain map written by the read-pump goroutine (`client.go:197,221`) and iterated by the hub goroutine under only `h.mu.RLock` (`websocket_hub.go:583-601`): concurrent map iteration/write is a fatal runtime error, not a recoverable panic. (b) `handleBroadcast` runs on the hub's own goroutine (`Run`, `:167-168`) and, when a client's 256-slot send buffer is full, does `h.unregister <- client` (`:269-272`, `:286-289`) on an **unbuffered** channel (`:131`) whose only receiver is that same goroutine: permanent self-deadlock. (c) `unregisterClient` closes `client.send` (`:226`) while `sendMessage`/`BroadcastToUser` can still write to it.
**Impact:** One client that subscribes to `>` and stops reading (or a burst such as `import.record.processed` fan-out) can freeze real-time delivery for all tenants; a subscribe/unsubscribe loop while events flow can kill the whole API process, since the hub runs inside it. No per-user connection cap (PLT-22).
**Confidence:** Likely (race and deadlock are structural; probability depends on event rate).
**Suggested direction:** Guard `topics` with a mutex or confine it to the hub goroutine, make eviction non-blocking, and cap connections.

### PLT-06 | High | Messaging / Email | Announcement and message emails inject raw user text into HTML and the `Subject:` header
**Evidence:** `buildAnnouncementEmailBody` formats `req.Title` unescaped into `<title>` and `<h1>` (`email_notification_adapter.go:552,559`); `buildAnnouncementSubject` puts it in the subject (`:514-523`); `buildMessageEmailBody` puts `senderName` in `<h1>` and the subject (`:600`, `:84`). `EmailService.prepareMessage` writes `"Subject: %s\r\n"` with no CR/LF stripping (`email_service.go:89`), and `isValidEmail` checks only one `@`, a dot and lengths (`:141-170`). Title has `binding:"required"` only (`dtos.go:178`); no length or character limit. Creating and publishing announcements has no persona gate (AZA-02). `net/smtp.SendMail` validates only the envelope addresses, not the message.
**Impact:** A renter or owner token (AZA-02), or any staff role, can publish an announcement to "all users" with email channel: every user of the agency receives an email from the agency's authenticated sender carrying attacker HTML (links, fake login blocks) and injected headers (`Reply-To`, `Content-Type`, or a blank line that replaces the whole body). The same applies to the sender name in message notifications and to `POST /notifications` (PLT-12).
**Confidence:** Confirmed (code path); delivery needs `SMTP` configured.
**Suggested direction:** HTML-escape every interpolated value (use `html/template`), strip CR/LF and RFC 2047-encode headers in `prepareMessage`, validate recipient addresses with `net/mail`.

### PLT-07 | High | Tax / Scheduling | Tax reminder schedules ignore the schedule's tenant and notify owners of every tenant
**Evidence:** `TaxScheduleActionHandler.Handle` uses `schedule.TenantID` only for logging, then calls `reminderService.ProcessUpcomingPaymentReminders(ctx, days, type)` / overdue / escalation with no tenant (`tax/integration/scheduler_action_handler.go:61-160`). The reader scans all tenants through a SECURITY DEFINER query under `RunInSystemTx` (`tax_reminder_reader.go:62-66`), then publishes one outbox event per installment (`tax_reminder_service.go:92-130`); `TaxNotificationHandler` emails the owner (`tax_notification_handler.go:97-108`). Event ids are random, so inbox dedup never collapses repeats. `RunNow`/`RunAllDue` verify the schedule's tenant but then execute the global handler, and `?force=true` bypasses `CanRun` (`tenant_schedule_handler_execution.go:51-60,106-125`).
**Impact:** With N tenants holding a tax-reminder schedule each run produces N× duplicate reminder emails to all owners; a tenant's own offsets (`reminder_days`) trigger notifications for every other tenant and no tenant can opt out. Because schedule routes are open to renter/owner tokens (AZA-04), such a token can loop `run-now?force=true` and generate unlimited reminder events and emails for **all** tenants' owners.
**Confidence:** Likely (needs a tenant schedule of type `tax_due_reminder`, defined in `configs/reference/schedule_definitions.json:734`; email path traced to `SendEmail`).
**Suggested direction:** Pass the schedule's tenant into the reminder queries, make reminders idempotent per (installment, reminder type, day), and require a permission on run-now.

### PLT-08 | Medium | Realtime / AuthN | WS and SSE accept a bare JWT in the URL: no revocation, no expiry on open sockets, token in logs
**Evidence:** `ValidateToken` is signature + expiry only (`authentication_service.go:482-499`); `RequireAuthWithQueryToken` adds the `?token=` fallback (`auth_middleware.go:405-456`); `HandleWebSocket` never re-checks after the upgrade, and the pump loop keeps the socket alive via pongs (`client.go:62-108`). No session lookup, tenant-status or persona check (RLEA-16, AZB-07 pattern). `gin.Default()` logs `path?query` (`router.go:21`); nginx logs `$request` including the query string (`nginx.conf:17-19`); the audit middleware stores `RawQuery` (AUTH-13), though it is not mounted on the realtime group.
**Impact:** Logout, deactivation, role removal and tenant suspension do not close sockets; a leaked log line yields a 24 h bearer token for the API, and WS/SSE tokens are the ones most likely to end up in proxy logs. Suspended-tenant users keep receiving events.
**Confidence:** Confirmed.
**Suggested direction:** Use a short-lived single-use ticket for WS/SSE, scrub query strings in access logs, close sockets on token expiry and on user/tenant status change.

### PLT-09 | Medium | Realtime SSE | Owner/renter dashboard streams over-deliver inside a tenant
**Evidence:** `StreamOwnerDashboard` and `StreamRenterDashboard` subscribe to `maintenance.request.>`, `maintenance.work_order.>`, `payment.>`, `notification.>` (+ `messaging.message.>`) and filter only on the envelope `tenant_id` (`sse_handler.go:470-491, 543-565`); there is no per-user filter (contrast `maintenanceEventVisible`, which `StreamMaintenanceUpdates` uses, `:339-358`) and either stream is open to any role. `StreamReports` subscribes to `analytics.report.<tenant>.*` and relays the payload verbatim, including `result_url` (`:653-671`; publisher `agency_rollup_event_handler.go:383-437`). The persona gate does not cover `/realtime/sse`. `StreamNotifications/Messaging/PropertyUpdates/FinancialUpdates` subscribe to subjects with a tenant segment that no publisher emits (events are plain `property.created` etc., `getEventSubject`), so they are dead today, but would leak tenant-wide if a publisher is added.
**Impact:** A renter sees every maintenance request and payment event of the agency (other renters' names, units, amounts) and every staff report completion with its download URL; an owner sees the same.
**Confidence:** Confirmed (payload content of the live streams depends on event publishers).
**Suggested direction:** Apply the same visibility function as the maintenance stream to every persona stream, and give personas only their own subjects.

### PLT-10 | Medium | Messaging | Announcement audience is unvalidated and resolved through the bypass-RLS user repository
**Evidence:** `convertTargetAudience` copies `type`, `property_ids`, `user_ids` unchecked (`announcement_handler.go:639-648`); `SetTargetAudience` validates nothing (`announcement.go:253-257`). Delivery uses `UserIDs` as the recipient list whenever non-empty, regardless of `type` (`announcement_delivery_handler.go:148-151`; `email_notification_adapter.go:275-292`) and resolves each with `userRepository.FindByID`, which here is the auth module's `NewSuperUserRepository(SuperPgxPool)` (`register_routes.go:547-552`, `auth.go:97`, `user_repository.go:50-60`, `users.sql:48-49` = `SELECT * … WHERE id = $1`). The domain type is `"property"` (`announcement.go:75`) but the adapter switches on `"specific_properties"` (`:303`), so property-targeted announcements email nobody.
**Impact:** An announcement can target user ids of another tenant: their emails/phones are resolved and messaged with attacker-chosen content (needs the UUID). Property-targeted announcements silently fail. SMS is unimplemented today (PLT-29), so impact is email only.
**Confidence:** Confirmed.
**Suggested direction:** Validate type/ids against the caller's tenant at creation and resolve recipients through a tenant-scoped repository.

### PLT-11 | Medium | Messaging / Events | Events published after commit with errors swallowed; failed deliveries are marked processed
**Evidence:** `eventBus.Publish` errors are ignored with comments `// Log error but don't fail` (`announcement_service.go:89-95, 208-214, 370-374`; `conversation_service.go:110-122, 237-247`); scheduled announcements are set to `published` before the event is emitted (`:358-378`); the delivery handler swallows notification errors (`announcement_delivery_handler.go:158-166`) and returns nil, so the inbox records the event as done. No outbox is used for these events.
**Impact:** A NATS blip or SMTP outage leaves an urgent announcement "published" but never delivered, with no retry; conversation/message events are lost the same way. Duplicate sends are not a risk (status flips first; inbox dedup by event id).
**Confidence:** Confirmed.
**Suggested direction:** Write the event through the outbox in the same transaction, and return errors from delivery so the inbox retries.

### PLT-12 | Medium | Notifications | `POST /notifications` and `/bulk` are an open mail relay
**Evidence:** Routes are gated only by `notifications:create` (`notification_routes.go:42-43`), held by `property_agent`, `leasing_agent`, `maintenance_coordinator`, `property_manager`, `agency_staff`, `collections_agent` (role template lines 229, 273, 312, 494, 520, 544). The handler passes caller-supplied `recipient_email`/`recipient_phone`, `title`, `message` and `template_id` (`notification_handler.go:58-74`); the service never ties the address to `recipient_id` or the tenant, sends the message as raw HTML (`deliverEmailNotification`, `notification_service.go:536-551`, `IsHTML: true`) with `Title` as the unsanitised subject (PLT-06), accepts 1000 per call synchronously (`:167-175`), and ignores its `NotificationServiceConfig` rate limit (the struct is never read, `:33-53`).
**Impact:** Any of those staff roles can send arbitrary HTML email to arbitrary addresses from the platform sender, in volume: spam/phishing relay and sender-reputation damage for every tenant. SMS/push are stubs (PLT-29) so SMS toll fraud is latent.
**Confidence:** Confirmed.
**Suggested direction:** Restrict recipients to users of the tenant, escape bodies, enforce per-tenant volume limits, and move bulk sends to a queue.

### PLT-13 | Medium | Tax / Money | Installment-due → owner expense creation can duplicate
**Evidence:** `TaxInstallmentDueExpenseHandler` checks `expenseService.List(source_type, source_id)` then creates the expense; on a lookup error it logs and **proceeds** (`tax_installment_due_expense_handler.go` `handleTyped`); it is registered without the inbox store (`financial_events.go:186-192`); the index on `(tenant_id, source_type, source_id)` is non-unique (`idx_expenses_tenant_source`, baseline line 17343). The expense is borne by the owner (`BearerOwner`) and flows to owner statements.
**Impact:** Redelivery or concurrent consumers create two property-tax expenses for one installment, double-charging the owner on the next statement.
**Confidence:** Confirmed (concurrency Likely).
**Suggested direction:** Wrap in the inbox and add a partial unique index on `(tenant_id, source_type, source_id)` for tax-sourced expenses.

### PLT-14 | Medium | Scheduling | Retried River jobs re-run side-effecting handlers
**Evidence:** `executeWorker.Work` returns an error when `ExecuteScheduleNow` fails (`schedule_dispatch.go:128-138`), and `ExecuteScheduleNow` returns an error if the post-handler event publish fails (`schedule_executor.go` `executeScheduleNowInner`, tail), after the action handler (statements, invoice documents, reminders) already ran. River retries the job and the whole sequence repeats; handler failures themselves are swallowed (`_ = execution.Fail`, no error returned), so those are never retried.
**Impact:** Duplicated owner statements, rent documents and reminders after a transient publish failure; failed handlers are silently dropped. Combined with PLT-07 the duplication multiplies.
**Confidence:** Confirmed.
**Suggested direction:** Make the execution record the idempotency key (skip handlers already completed for the claimed run) and separate "handler failed" from "event publish failed".

### PLT-15 | Medium | Reporting | `/api/v1/analytics/*` return hard-coded mock numbers
**Evidence:** `reporting_routes.go:69` wires `repositories.NewMockDataAggregator()` into `AnalyticsService`; `mock_data_aggregator.go:82-110` returns constants such as `TotalRevenue 250000 USD`, `InvoiceCount 150`; `Aggregate` returns `{"total_revenue":100000.0,"count":50}` (`:66-79`). The legacy UI calls `/analytics/comprehensive` and `/analytics/property` (`maagi-ui/src/services/analyticsService.ts:220,263`).
**Impact:** Users of those screens see the same fabricated figures (in USD, for XOF agencies) as real analytics; decisions are made on fiction.
**Confidence:** Confirmed.
**Suggested direction:** Retire the endpoints or back them with the real KPI readers; do not ship mock aggregators in the composition root.

### PLT-16 | Medium | Exports | CSV exports lack formula-injection neutralisation
**Evidence:** `escapeCSVField` only doubles quotes (`property_handler.go:82-93`), so a title/address/owner name starting with `=`, `+`, `-` or `@` is emitted as a live formula; `property_code`, `owner_code` and the enum fields are written unquoted (`property_handler_crud.go:782-833`). The roll-up CSV writer has no sanitisation either (`reporting/api/csv/writer.go`). Export is capped at 10,000 rows and has no per-role column filter (`property_handler_crud.go:712-714`).
**Impact:** Staff-entered (or imported) names become formulas when an administrator opens the file in Excel (data exfiltration via `HYPERLINK`, DDE). Renter/owner names in the roll-up reports come from import or portal edits.
**Confidence:** Confirmed.
**Suggested direction:** Prefix cells starting with `= + - @ \t \r` with `'` in one shared CSV helper.

### PLT-17 | Medium | Property | Property updates are whole-row last-write-wins; ownership transfer is unchecked
**Evidence:** The pgx writer notes `version` is never persisted (`property_pgx_writer.go:28-31`) and `UpdateOnTx` rewrites every mutable column from the loaded aggregate (`:71-102`) with no version predicate. `PropertyService.TransferOwnership` only requires a non-empty `new_owner_id` (`property.go:816-833`); it does not check the owner exists in the tenant, has no active lease/pending statement check, and the emitted event is never published (RLEA-10). Route-level authz is AZB-03.
**Impact:** Concurrent edits (status event vs. staff update, two staff) silently overwrite each other; a transfer to a foreign or non-owner UUID succeeds (FK checks bypass RLS, RLEA-11 pattern), re-pointing statements and payouts.
**Confidence:** Confirmed.
**Suggested direction:** Persist and check `version` in the UPDATE; validate the new owner against the tenant in the service.

### PLT-18 | Medium | Search | Sensitive fields to every staff role; cache key ignores filters
**Evidence:** `/search/owners` and `/search/renters` have no permission gate and return `tax_id`, `monthly_income`, `credit_score`, `employment_status`, emergency contacts (`postgres_search_repository.go:319-386`). `generateCacheKey` hashes only tenant, types, query text, sort, limit, offset and GPS (`search_service.go:353-372`) with a 1 h default TTL (`:70-75`), so two requests with different property/price/owner filters share a cached result.
**Impact:** Any staff role (e.g. maintenance coordinator) can read renter credit data and owner tax ids; users get wrong results for filtered searches until the TTL expires. The cache is tenant-scoped, so no cross-tenant leak.
**Confidence:** Confirmed.
**Suggested direction:** Gate owner/renter search on the owner/renter read permissions, and include all filters and the role in the cache key.

### PLT-19 | Medium | Health / Outbox | Platform-admin gates are role-name matches (TEN-01 amplifier)
**Evidence:** `SystemAdminOnlyMiddleware` → `isSystemAdmin` compares the claim strings to `"Platform Administrator"`, `"platform_administrator"`, `"System Admin"`, `"system_admin"`, … (`data_access.go:296-305, 451-494`). It guards `/admin/outbox/*` (list/inspect DLQ, `?tenant_id=` filter, replay a published event; `outbox_routes.go:34-45`, `outbox_events_handler.go`), `/admin/events/catalog/*` (`events.go:103-123`) and all `/health/tenants/*` and `/health/platform/*` endpoints (`tenant_health_handlers.go:221-250`). These read cross-tenant data on the super pool.
**Impact:** Anyone who can obtain a role with one of those names (TEN-01: agency admins can create/rename roles) reaches cross-tenant outbox rows, can replay any published event (re-running handlers) and reads platform analytics. No new bug, but it widens TEN-01's blast radius; `AZA-09` already covers `/health/outbox|inbox` being open to personas.
**Confidence:** Confirmed (gate); impact depends on TEN-01.
**Suggested direction:** Gate on a permission/flag that cannot be created by tenants, not on a display name.

### PLT-20 | Medium | Entitlement | Plan-module gating is applied to one route group
**Evidence:** `RequireModule` is mounted only on the vendor routes (`financial_routes.go:369`); no other route group uses it; the middleware fails open when the checker is nil (`plan_module.go:38-43`). `configs/reference/plans.json` disables `tax`, `move` and `insights` on `starter`; enforcement of those relies on the starter role templates lacking `tax:*` permissions, not on route gating, and `move` routes (renter move, move events, settlements) are auth-only (ROPS/RLEA) and so reachable on any plan.
**Impact:** A starter-plan tenant can use `move`-module features and any ungated route of disabled modules; a missing/unwired checker disables the vendor gate silently.
**Confidence:** Confirmed.
**Suggested direction:** Mount `RequireModule` per module group and fail closed.

### PLT-21 | Low | Realtime | Weak `CheckOrigin`
**Evidence:** `websocket_handler.go:57-94`: empty Origin allowed; `strings.Contains(origin,"localhost")`, `"127.0.0.1"`, `"10.89.0"`, suffixes `.ts.net`/`.tailscale.com` allowed; `SERVER_ENV|APP_ENV == development` allows all (staging sets `APP_ENV=production`, so ENV-01 does not flip it).
**Impact:** `https://localhost.evil.test` or any `*.ts.net` node passes. No credential rides the handshake (token in URL), so cross-site hijacking needs a stolen token; low.
**Confidence:** Confirmed. **Suggested direction:** Exact-match the configured origins.

### PLT-22 | Low | Realtime | No connection limits; hub counters exposed
**Evidence:** `HandleWebSocket` registers unlimited clients per user/tenant (`websocket_handler.go:170-196`); the per-client rate limiter keys on the client id and allows 100 messages/min (`client.go:50`, `rate_limiter.go`); `/ws/info` and `/realtime/metrics` return global `active_connections`, totals and errors to any authenticated user, renters included (`realtime_routes.go:80,121`).
**Impact:** Memory/goroutine exhaustion by one user; platform load visible to all.
**Confidence:** Confirmed. **Suggested direction:** Cap per user/tenant, restrict metrics to platform admins.

### PLT-23 | Low | Messaging DB | Child tables without tenant column or RLS; comments claim otherwise
**Evidence:** Baseline DDL: `messaging.messages`, `conversation_participants`, `announcement_acknowledgments` have no `tenant_id` and no policy; only `conversations`, `announcements`, `message_templates`, `tenant_schedules` have `tenant_isolation`. `message.sql:1-2` says messages are "tenant-scoped via its conversation's RLS" and `conversation.sql:1-5` says participants are "tenant-scoped (messaging.* RLS)": both false. By-id queries (`GetMessageByID`, `UpdateMessage`, `SoftDeleteMessage`, `GetParticipant`, `GetAcknowledgment`) carry no tenant predicate. Per-query trace: `SendMessage`, `GetMessages`, `MarkMessagesAsRead`, `AddParticipant`, `RemoveParticipant`, announcement ack/list all check the parent conversation/announcement with the caller's tenant first; `DeleteMessage` loads the message by id, then checks the conversation, so a foreign message id yields "conversation not found" instead of "message not found" (existence oracle); `Mute/Unmute` act on the caller's own participant row only. `StartConversation`/`AddParticipant` accept arbitrary user ids (not tenant-checked). `DeleteMessage` lets any tenant user delete system messages (`SenderID == nil`).
**Impact:** No cross-tenant read/write found through the HTTP paths, but isolation is purely service-layer and false comments invite regressions; these tables are exposed to PLT-02.
**Confidence:** Confirmed. **Suggested direction:** Add `tenant_id` + RLS to the child tables, fix the comments.

### PLT-24 | Low | Health | Disclosure and retention
**Evidence:** `/health` returns `version`, `build_time`, `git_commit` (`register_routes.go:235-244`); `/health/db` and `/health/ready` return generic text (good). `/metrics` is unauthenticated (`:268-297`) with gRPC method names, NATS gauges and a sales counter labelled with the first 8 characters of the tenant UUID (`sales_offer_service.go:20-27`); nginx and Traefik forward only `/api` and `/ws`, and the API port is bound to `127.0.0.1` in production (`docker-compose.production-app.yml:86-88`), so exposure is cluster-internal. `health.security_events` stores `ip_address` and `user_id` with no retention sweep (only `api_call_logs` has one, 7 days, `health_telemetry.go:79`); telemetry stores `c.FullPath()` (route pattern, no ids or query), which is good.
**Impact:** Minor fingerprinting; indefinite IP retention.
**Confidence:** Confirmed. **Suggested direction:** Drop build metadata from the public probe, add a retention sweep.

### PLT-25 | Low | Tax / Money | Float math and hard-coded exponents
**Evidence:** Assessment tax `int64(float64(value) * taxRate)` truncates (`consolidated_tax_account.go:278`); `formatMoney` special-cases XOF/XAF and divides everything else by 100 (`tax_statement_service.go:671-681`); collection rates use float division (display only). `tax.tax_installments`/`tax_declarations` keep both `*_amount bigint` columns and `jsonb` money, but the sqlc queries read and write only the jsonb (`tax_installment.sql:11-26`); the bigint columns stay 0 and have no readers (checked across `internal/` and `cmd/`). Jsonb money has no DB constraint on sign or currency.
**Impact:** Sub-unit under-assessment; wrong display for any other zero-exponent currency; confusion for anyone querying the vestigial columns.
**Confidence:** Confirmed. **Suggested direction:** Use the shared money exponent table and round half-up; drop or backfill the unused columns.

### PLT-26 | Low | Engagement / Money | Fixed commission handling
**Evidence:** `engagement.commission_amount numeric` is documented as "major units" (`20261112082139_engagement_commission_type.sql`), is a `*float64` in Go, and `commissionFor` treats it as minor units with `int64(commissionValue)` (`owner_statement_commission.go:53-66`); percent branch truncates (`:67`). The rule-sync adapter defaults currency to `"XOF"` when the tenant lookup fails (`engagement_commission_sync_adapter.go:35-42`). The engagement is saved before the commission rule is created (`engagement_service.go:151-170`), and rule validation (0-100 %, `commission_rule.go:179-182`) can reject afterwards, leaving the engagement holding a value the payout path (`engagement_commission_adapter.go:91-110`) still reads.
**Impact:** Correct for XOF/XAF only; other currencies mis-scale; a failed sync leaves two sources disagreeing. `commission_rules` itself is well formed (basis points, FORCE RLS).
**Confidence:** Confirmed. **Suggested direction:** Store minor units, validate before saving, fail instead of defaulting the currency.

### PLT-27 | Low | Email | Encoding and consent
**Evidence:** `Subject` is written raw, no RFC 2047 encoding (`email_service.go:89`); announcement emails go through `SendBulkEmail` directly (no preference check; the preference lookup exists only in `NotificationService.SendNotification`, `notification_service.go:63-78`); no unsubscribe link or text alternative in the HTML bodies; bulk sends sleep 100 ms per message inside the event handler (`email_service_send.go:89-92`).
**Impact:** Garbled non-ASCII subjects (the announcement subject prefixes emoji), consent/compliance gaps, long-held handler.
**Confidence:** Confirmed. **Suggested direction:** Encode headers, honour preferences, add unsubscribe.

### PLT-28 | Low | Audit | Narrow audit coverage
**Evidence:** `AuditMiddleware` is built once (`register_routes.go:509`) and mounted only in `auth/interfaces/http/routes.go:17,84` and `owner/interfaces/http/routes.go:22`; the audit module exposes no HTTP read endpoints (the compliance report handler is not routed); request bodies are not stored (good); `metadata.query` is unmasked (AUTH-13). Money, rental, property and tax mutations rely on domain events only.
**Impact:** No generic who-changed-what trail for most business data; nothing queryable by tenants.
**Confidence:** Confirmed. **Suggested direction:** Decide the audit scope explicitly and add it to the mutation routes that need it.

### PLT-29 | Info | Dead / stub code
- SMS: only the `mock` provider works, Twilio/AWS/Orange/MTN return "not implemented" (`sms_service.go:100-110`); WhatsApp likewise (`whatsapp_service.go:70`); push sends to an empty token list (`notification_service.go:589-608`). SMS cost abuse is therefore latent.
- `POST /api/v1/notifications/webhooks/{email,sms,push}/:provider` are public stubs that ignore the body and return 200 (`notification_routes.go:124-159`); the template endpoints return 501.
- `MessageNotificationHandler` is never registered (only `AnnouncementDeliveryHandler`, `messaging.go:272`).
- Property: listing/viewing handlers and `rental_listing_repository` have no routes (`property_routes.go` registers none), `UnitStatusEventHandler`/`PropertyStatusEventHandler` are never constructed (grep), so unit occupancy is not driven by lease events from this module.
- `SaleCompletedHandler` consumes `sales.transaction.completed` and does nothing (`sale_completed_handler.go:60-100`); `SalesFinancialAdapter` (float commission math) has no caller.
- Property-code service: codes are hash-derived, `PropertyCodeExists` runs under RLS so it cannot see other tenants' codes while the column is globally unique (TEN-08); 32^10 space makes a collision unlikely. `ReservePropertyCode` only checks existence (not atomic).

## 4. AuthZ matrix (route groups in this slice; rows already covered by AZA/AZB are referenced, not repeated)

Legend: ✅ blocked, ❌ reachable, ⚠️ partial. Vendor tokens are refused at login (`authentication_service.go:511`), so the vendor column is ✅ everywhere ("no token").

| Route group | Route-level gate | Handler/service check | renter | owner | vendor | other tenant |
|---|---|---|---|---|---|---|
| `GET /realtime/ws` (token in query) | none (handler validates JWT only) `realtime_routes.go:77` | none; topics client-chosen `client.go:291` | ❌ connect + subscribe | ❌ | ✅ | ❌ receives all tenants' events (PLT-01) |
| `GET /realtime/ws/info`, `/realtime/metrics` | `RequireAuth` | none | ❌ global counters | ❌ | ✅ | ⚠️ counters are global |
| `GET /realtime/sse/{owner,renter}-dashboard` | `RequireAuthWithQueryToken`, no persona gate | tenant filter only | ❌ all tenant events | ❌ | ✅ | ✅ (envelope tenant filter) |
| `GET /realtime/sse/{maintenance,financial}` | same | persona-aware `maintenanceEventVisible`; financial `isStaff` | ✅ (persona filter / 403) | ✅ | ✅ | ✅ |
| `GET /realtime/sse/{notifications,messaging,properties,announcements}` | same | tenant-segment subjects (mostly dead) | ⚠️ dead today | ⚠️ | ✅ | ✅ |
| `GET /realtime/sse/reports` | same | tenant wildcard, relays `result_url` | ❌ | ❌ | ✅ | ✅ |
| `POST /notifications`, `/bulk` | `notifications:create` | none on recipient | ✅ (no perm; persona gate) | ✅ (no perm) | ✅ | ✅ (tenant from ctx) — but any holder sends to anyone (PLT-12) |
| `GET/PUT /notifications/*`, `/preferences/*` | auth + persona (owner allowed) | recipient == caller, tenant checked `notification_service.go:246-263` | ✅ (persona) | ⚠️ own only | ✅ | ✅ |
| `GET /notifications/stats` | `reports:view` | tenant from ctx | ✅ | ✅ | ✅ | ✅ |
| `POST /notifications/webhooks/*`, `GET /notifications/health` | public | stub, body ignored | n/a | n/a | n/a | n/a |
| `GET /health`, `/health/db`, `/health/ready`, `/metrics` | public | none | ❌ | ❌ | ❌ | ❌ (non-sensitive; PLT-24) |
| `GET /api/v1/health/{outbox,inbox}` | `RequireAuth` | none | ❌ (AZA-09) | ❌ | ✅ | ⚠️ global counters |
| `/api/v1/health/{tenants,platform}/*` | `SystemAdminOnly` (role-name match) | none | ✅ | ✅ | ✅ | ⚠️ via TEN-01 (PLT-19) |
| `/api/v1/admin/outbox/*`, `/admin/events/catalog/*` | `SystemAdminOnly` | none | ✅ | ✅ | ✅ | ⚠️ via TEN-01 (PLT-19) |
| `POST /search*`, `GET /search/*` | auth B + `DataAccessMiddleware` persona gate | none; no permission | ✅ (persona) | ✅ | ✅ | ❌ SQLi (PLT-02) |
| `/analytics/*` | auth A + persona | none (mock data) | ✅ | ✅ | ✅ | ✅ |
| `/reporting/jobs*` | `reports:view` + persona | tenant on every query; any `reports:view` holder reads any job | ✅ | ✅ | ✅ | ✅ (`report_execution_store.go` explicit predicates) |
| `/reporting/{financial-summary,transaction-stats,commission-stats}` | `financial:read` | — | ✅ | ✅ | ✅ | ✅ |
| `/reporting/anomalies` | `system:admin` permission | — | ✅ | ✅ | ✅ | ✅ |
| `/schedules/*` | auth only (AZA-04) | tenant check `FindByIDAndTenant`; `?force=true` | ❌ (AZA-04) | ❌ | ✅ | ✅ tenant-checked, but tax handler acts globally (PLT-07) |
| `/messaging` (`/announcements`, `/conversations`, `/message-templates`) | auth + `TenantContext`, no persona gate (AZA-02/03) | parent checks (PLT-23) | ❌ (AZA-02/03) | ❌ | ✅ | ✅ |
| `/properties*`, `/units*` | auth B + persona (AZB-03) | version not persisted; transfer unchecked (PLT-17) | ✅ (persona) | ✅ | ✅ | ✅ tenant-checked |
| `/properties/export` | persona only | 10,000 rows, CSV injection (PLT-16) | ✅ | ✅ | ✅ | ✅ |
| `/sales/*`, `/engagements/*` | auth A + persona, 0 permission gates (AZA-07) | offer accept not atomic (PLT-03) | ✅ | ✅ | ✅ | ✅ tenant on every repo call |
| `/tax/*` | AZB-05 | reminders global (PLT-07) | ✅ | ✅ | ✅ | ✅ |

## 5. Cross-module leads (one line each)
1. **Events/secrets**: any event type carrying a token or URL is now reachable from the websocket hub; renter-invitation, magic-link and registration-activation events (`rental/domain/renter_activation.go`, `tenant/application/services/self_registration_service.go`, `auth/domain/magic_link.go`) should be checked for the same payload pattern.
2. **Financial ledger**: `deriveSalesCommission` semantics (PLT-03) belong in the FLED report; also re-check other derive functions that use `t.Amount` where the caller may pass a principal (`owner_period_payout` uses `NetAmount`, sales does not).
3. **TEN-06 + sales**: handlers map service errors to 400 (`sales_offer_handler.go:112-116`), which commits the per-request UoW; `AcceptOffer` can therefore commit "offer accepted, listing sold, no commission transaction" when the financial step fails before any SQL (e.g. `commission_rate_too_high`).
4. **Scheduler**: `scheduling.ScheduleTriggeredEvent` payloads include the schedule `config` and are relayed by the hub (`shared.>`/`admin.>` families); worth a check of what config holds.
5. **Auth module repo**: `authModule.GetUserRepository()` is the bypass-RLS repo and is handed to messaging and tax notification handlers; every consumer that calls `FindByID` with an id from an event or request is cross-tenant by construction.
6. **Persona gate coverage**: add `/realtime/*` to the persona-gated group (or enforce the grants in the hub); `routes.yaml` already lists `/api/v1/realtime/sse*` for renter/owner but the realtime group never evaluates them.
7. **Error disclosure**: `presentation.SendErrorResponse` writes `err.Error()` into `details` for every caller (`errors.go:59-61`); this is the systemic cause behind TEN-10, AUTH-17, RLEA-20, ROPS-15 and makes PLT-02 error-based.
8. **Frontend (Phase 3)**: legacy UI consumes the mock `/analytics/*` endpoints; check which screens, and whether `maagi-ui-final` uses them.

## 6. Doc vs code mismatches
- `message.sql:1-2` and `conversation.sql:1-5` claim messages and participants are tenant-scoped by RLS; the baseline has no such policies (PLT-23).
- `report_execution_store.go:24-30` correctly says RLS is off for `report_executions` and relies on explicit predicates (verified true for every query).
- `realtime_routes.go:117-121` says `/realtime/metrics` "matches the spec"; it returns hub-wide counters to all authenticated users.
- `SendBulkNotifications` doc/config suggests rate limiting (`EnableRateLimit`, `RateLimit` fields); nothing reads them.
- `sales_offer_service.go:225-228` documents AcceptOffer as creating the "financial transaction via TransactionService … causing the LedgerProjector to materialise the paired LedgerEntries"; the pair posts the sale price, not the commission (PLT-03).
- `deriveSalesCommission` doc says "Leg 0 buyer/agency pays, Leg 1 commission income earned" with both legs `t.Amount`; the engagement/commission docs treat `Amount` as the commission.
- `engagement.commission_amount` comment says major units; `commissionFor` treats it as minor units (PLT-26).
- CLAUDE.md lists a `property_management` schema and says migrations run through `GooseStartupCoordinator`; unchanged from the map (not re-verified here).

## 7. Not verified statically and why
- **Delivery of Core-NATS copies to the hub** (PLT-01) and slow-consumer behaviour: needs a running NATS and a WS client.
- **`app_user` grants on the non-RLS tables** that make PLT-02 cross-tenant (`messaging.messages`, `reporting.report_executions`, `messaging.event_inbox/outbox`): needs `\dp` on a migrated database.
- **SMTP header handling** by the real relay (PLT-06): some MTAs reject or re-fold injected headers.
- **Tax schedule definitions seeded and active** in a given environment (PLT-07): the reference JSON has them, DB state unknown.
- **Staging JWT/log retention** for the query-token exposure (PLT-08): depends on host log rotation (ENV-03).
- **Frontend rendering** of notification/announcement HTML and of WS `chat.message` payloads (stored-XSS question) is Phase 3.

## 8. Positive observations (verified)
- Announcement delivery is idempotent per event id (inbox) and status flips before the event is published; no double-send path found.
- Report execution store: every statement carries an explicit `tenant_id` predicate; aggregator SQL uses numbered parameters; owner/renter search order clauses use allow-lists.
- Telemetry stores the route pattern (not the raw URL) and prunes `api_call_logs` after 7 days; `/health/db` and `/health/ready` return generic error text.
- Notifications read/update paths check tenant and recipient; webhook stubs read no input.
- `commission_rules` migration uses integer basis points, FORCE RLS and a tenant-keyed policy.
- Tax installment transition batches by tenant and writes events through the outbox in the same tenant transaction.

## 9. Skipped / shallow (for the orchestrator to schedule)
- **Property (area 4)**: `property_service.go` create/update/delete paths, `property_bulk_service`, `property_import_service`, `property_search_service`, `property_analytics_service`, `unit_service`/`unit_handler` occupancy rules, property image/document file-key checks (delegated to the files module, AZA-06), `property_viewing_repository` and rental-listing application PII (no routes registered, so reachability was judged nil but not read line by line).
- **Sales/engagement (area 5)**: offer/listing/viewing state-machine guards in `domain/{offer,listing,viewing}.go`, `sales_listing_service`, auto-listing handler and engagement paused/closed handlers (read only for structure), engagement service validation of commission rate range beyond the rule service, reversal of a posted commission when an accepted offer is withdrawn.
- **Tax (area 6)**: assessment/declaration/penalty and payment-allocation computation (`consolidated_tax_account.go`, `tax_payment` allocation, `country_config.ValidatePenalty`), `tax_statement_service` beyond `formatMoney`, legal-proceeding and tax-document file keys, `tax_reports_reader` SQL, HTML escaping in tax notification emails.
- **Reporting/search (area 7)**: KPI snapshot cross-tenant aggregation (`kpi_reader`, `kpi_tracker_service`, `agency_kpi_snapshots`), `kpi_maintenance_subscriber` tenant source, `analytics_handler`/validation, `owner_disbursements` and `expenses_by_bearer` aggregators, `result_cleanup_service`, control-center services, search suggestions/analytics endpoints and the Redis cache repository key prefix, `entitlement.go` quota adapters.
- **Messaging/notifications (area 2)**: template CRUD handler/service, announcement `GetForUser` audience SQL, message size/content limits, `realtime_message_handler`, `schedule_notification_handler`, push/in-app services, preference handlers.
- **Health/audit (area 3)**: `health_metric_service`, `service_health_service`, platform-analytics SQL (all SystemAdmin-gated), `audit_service`/enricher/repository internals (no HTTP surface).
