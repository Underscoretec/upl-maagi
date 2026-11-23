# Outbox Dead-Letter Queue (DLQ) Runbook

**Implements:** Bug #467 — Phase P0  
**Endpoints:** `GET/POST /api/v1/outbox/dead-letter*`, `GET /api/v1/outbox/metrics`  
**Alert metric:** `nats_outbox_dead_letter_count > 0 for 5m`  
**Access:** Platform administrator JWT required (system/admin permission)

---

## Revision History

| Date       | Change                                                              |
|------------|---------------------------------------------------------------------|
| 2026-05-18 | Initial runbook — covers DLQ listing, inspect, requeue, and discard |

---

## When the alert fires

The Grafana alert `outbox_dead_letter_count > 0 for 5 minutes` fires when at least
one outbox event has exhausted its retry budget and has been promoted to
`status = 'dead_letter'`. This means a domain event failed to publish to NATS
JetStream permanently and has **not** propagated to its downstream consumers.

Concrete impacts (examples):
- `payment.received` dead-letter — ledger posting and owner statement not updated.
- `lease.activated` dead-letter — recurring rent schedule not generated.
- `tenant.created` dead-letter — role provisioning not triggered (see Bug #461).

**Do not dismiss the alert without triaging the queue.**

---

## Step 1 — Assess the queue

List all dead-letter events:

```bash
curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/dead-letter" | jq .
```

Filter by event type:

```bash
curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/dead-letter?event_type=payment.received" | jq .
```

Filter by time range (ISO-8601):

```bash
curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/dead-letter?from=2026-05-17T00:00:00Z&to=2026-05-18T00:00:00Z" | jq .
```

Check the metrics snapshot:

```bash
curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/metrics" | jq .
```

---

## Step 2 — Inspect a specific event

```bash
EVENT_ID="<uuid-from-list>"

curl -s -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/dead-letter/$EVENT_ID" | jq .
```

Key fields to examine:
- `event_type` — which domain event
- `aggregate_id` — the affected entity (payment ID, lease ID, etc.)
- `tenant_id` — the affected tenant
- `last_error` — the full error history including any prior requeue audit notes
- `dead_lettered_at` — when it was promoted (retention window started here)
- `payload` — the raw event data (may be sensitive; treat as confidential)

---

## Step 3 — Decision tree

### Path A: Retry-friendly bug (NATS outage, transient schema mismatch)

The downstream system is now healthy and the event is structurally valid.

1. Fix the root cause (e.g., restore NATS stream, deploy schema fix).
2. Requeue the event:

```bash
curl -s -X POST \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://api.maagi.com/api/v1/outbox/dead-letter/$EVENT_ID/requeue" | jq .
```

The outbox processor will pick it up on the next LISTEN/NOTIFY tick (typically < 100ms).
Watch the `nats_outbox_dead_letter_count` gauge drop to confirm.

### Path B: Bad data / irrecoverable event

The event payload is invalid (e.g., referenced entity deleted, incorrect currency),
or the downstream handler will permanently reject it.

1. Verify the business impact (is the affected aggregate in an inconsistent state?).
2. Apply any necessary manual compensating action (e.g., manual ledger entry).
3. Discard the event with a reason documenting the decision:

```bash
curl -s -X POST \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Payment #X reprocessed manually on 2026-05-18. Event payload references deleted property."}' \
  "https://api.maagi.com/api/v1/outbox/dead-letter/$EVENT_ID/discard" | jq .
```

The `reason` field is mandatory, non-empty, and stored permanently in the audit trail.

### Path C: Transient outage — waiting for recovery

The downstream system is temporarily unavailable but will recover. No action needed yet.

1. Note the `dead_lettered_at` timestamp.
2. The event is safe for up to **30 days** (production retention) before it is purged.
3. Monitor the recovery. Once healthy, follow Path A.

---

## Step 4 — Write the incident note

After resolving, document in your incident tracker:

- Event type(s) affected
- Tenant(s) affected  
- Root cause
- Action taken (requeue / discard / compensating action)
- Who acted and when (captured automatically in `last_error` for requeues, in `discarded_by`/`discarded_at` for discards)

---

## Reference: retention windows

| Status      | Retained for                                           |
|-------------|--------------------------------------------------------|
| pending     | Until published or promoted to dead_letter             |
| published   | 7 days (dev) / 30 days (prod) via `CleanupPublishedEvents` |
| dead_letter | 7 days (dev) / 30 days (prod) via `CleanupDeadLetterEvents` |
| discarded   | Same as dead_letter — row kept until retention expires |

All window sizes are in `ProcessorConfig.DeadLetterRetention` and
`ProcessorConfig.CleanupRetention`.

---

## Grafana dashboard

The `NATS Event Metrics` dashboard (`uid: nats-events`) includes:

- **Outbox DLQ Count** gauge — `nats_outbox_dead_letter_count` (panel 11)
- **Dead-letter events by type** bar chart — `nats_outbox_messages_total{status="dead_letter"}` (panel 12)

Alert rule: `nats_outbox_dead_letter_count > 0 for 5m` — page on-call.

---

## Checklist for on-call

- [ ] Run `GET /api/v1/outbox/metrics` — note dead_letter_count
- [ ] Run `GET /api/v1/outbox/dead-letter` — list events, note event_type and tenant_id
- [ ] Inspect at least one event — check last_error for root cause clues
- [ ] Determine Path A / B / C
- [ ] Execute action (requeue or discard with mandatory reason)
- [ ] Confirm `nats_outbox_dead_letter_count` returns to 0
- [ ] Write incident note
