# REST API Review & Optimization Recommendations

> **Status (2026-09-04):** Point-in-time review against **OpenAPI v1.15.0** (609 paths). The live spec
> is now **v1.26.0** at ~617 paths, so the metrics below are the review baseline, not current numbers.
> The recommendations still stand. See **[`00-api-simplification-status.md`](./00-api-simplification-status.md)**
> for the code-verified shipped-vs-pending register and the prioritized backlog. Sections 1-3
> (RPC-style endpoints, prefer PATCH, consolidate transitions) are the ones already in flight —
> PATCH-with-action has shipped for payments, invoices, expenses, disbursements, leases, tenant-admin,
> and outbox.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-22 | Initial optimization recommendations against OpenAPI v1.15.0 — architectural findings, REST design principles, surface-reduction and async-job recommendations. |
| 2026-09-04 | Added status banner + this Revision History. Noted the v1.15.0 baseline is stale vs live v1.26.0 and cross-linked the consolidated status doc. Recommendations unchanged. |

## Executive Summary

The provided OpenAPI specification has evolved into a very large and operationally complex API surface.

### High-Level Metrics

- OpenAPI Version: `3.0.3`
- Total Paths: `609`
- Approximate Operations:
  - `GET`: 331
  - `POST`: 280
  - `PUT`: 60
  - `PATCH`: 19
  - `DELETE`: 28

### Primary Findings

The API is functionally rich, but several architectural patterns are increasing:

- Long-term maintenance cost
- Frontend integration complexity
- Backend coupling
- Documentation discoverability issues
- Versioning risk
- Permission management complexity
- Testing overhead

The API currently mixes:

- REST resource design
- RPC-style action endpoints
- Workflow orchestration
- Reporting operations
- File transport concerns
- Domain commands
- Search/query APIs

This document identifies the main optimization opportunities and proposes a revised REST-oriented structure.

---

# 1. Core Architectural Findings

## 1.1 Excessive RPC-Style Endpoints

A significant number of endpoints are action-oriented rather than resource-oriented.

### Examples Found

```text
/documents/generate
/documents/{id}/send
/documents/{id}/download
/expenses/{id}/approve
/expenses/{id}/mark-paid
/maintenance/requests/{id}/assign
/maintenance/work-orders/{id}/approve-budget
```

### Why This Becomes Problematic

Over time this causes:

- Endpoint explosion
- Inconsistent semantics
- Complex authorization matrices
- Frontend confusion
- Workflow duplication
- Difficult SDK generation
- Harder API discoverability

### Recommendation

Move toward:

- Resource state transitions
- Subresources
- Command/event resources only when necessary

---

# 2. Recommended REST Design Principles

## 2.1 Resource-Centric Modeling

### Current Pattern

```http
POST /expenses/{id}/approve
POST /expenses/{id}/reject
POST /expenses/{id}/mark-paid
```

### Recommended Pattern

```http
PATCH /expenses/{id}
```

Request:

```json
{
  "status": "approved"
}
```

Or:

```json
{
  "payment_status": "paid",
  "paid_at": "2026-05-22T10:00:00Z"
}
```

### Benefits

- Fewer endpoints
- Cleaner audit trail
- Easier permissions
- Easier frontend logic
- More reusable backend validation

---

## 2.2 Prefer PATCH Over Action Endpoints

The spec currently underuses `PATCH`.

### Current

```http
POST /engagements/{id}/activate
POST /maintenance/contractors/{id}/deactivate
```

### Recommended

```http
PATCH /engagements/{id}
PATCH /maintenance/contractors/{id}
```

Payload:

```json
{
  "status": "active"
}
```

---

## 2.3 Separate Commands from Resources

Some workflows are true commands and should remain command-oriented.

Examples:

- report generation
- file export
- invoice PDF rendering
- async imports
- AI workflows

Instead of embedding commands under resources inconsistently:

### Current

```http
POST /maintenance/reports/generate
POST /documents/generate
```

### Recommended

```http
POST /report-jobs
POST /document-jobs
```

Response:

```json
{
  "id": "job_123",
  "status": "queued"
}
```

Then:

```http
GET /report-jobs/{id}
```

---

# 3. API Surface Reduction Opportunities

## 3.1 Consolidate Status Transition Endpoints

### Existing Pattern

```text
approve
reject
cancel
activate
deactivate
archive
restore
mark-paid
assign
unassign
```

These account for a substantial portion of endpoint growth.

### Recommendation

Standardize transitions:

```http
PATCH /resource/{id}
```

With:

```json
{
  "status": "approved"
}
```

Or:

```json
{
  "assignee_id": "user_123"
}
```

---

## 3.2 Normalize Search APIs

### Current Examples

```text
/public/search/fulltext
/public/search/location
/public/search/properties
/maintenance/requests/search
/maintenance/work-orders/search
```

### Problems

- Search semantics vary
- Different query structures
- Difficult frontend abstraction
- Inconsistent pagination

### Recommended

Use collection filtering:

```http
GET /maintenance/work-orders
```

Query:

```http
?status=open&assigned_to=user_1&search=leak
```

### Advanced Search

Only create dedicated search endpoints for:

- full-text indexing
- Elasticsearch-backed relevance
- AI semantic search
- geo search

Recommended:

```http
POST /search/work-orders
```

---

## 3.3 Standardize File Handling

### Current Examples

```text
/files/{id}/download
/documents/{id}/download
/templates/{id}/preview
```

### Recommendation

Use signed URLs and metadata resources.

### Suggested Model

```http
GET /files/{id}
```

Returns:

```json
{
  "id": "file_1",
  "download_url": "https://...",
  "expires_at": "..."
}
```

### Benefits

- CDN compatibility
- Better browser support
- Reduced backend load
- Simpler auth delegation

---

# 4. Resource Hierarchy Recommendations

## 4.1 Reduce Deep Domain Nesting

### Current Examples

```text
/maintenance/contractors/onboarding/{id}/reject
/maintenance/work-orders/{id}/approve-budget
```

### Problems

- Hard to navigate
- Repeated domain naming
- Difficult SDK grouping
- Harder versioning

### Recommended

Flatten primary resources:

```http
/work-orders/{id}
/contractor-onboarding/{id}
```

Use tags/groups in OpenAPI for organization rather than path nesting.

---

## 4.2 Use Subresources Carefully

Subresources are useful when ownership is explicit.

Good:

```http
/properties/{id}/leases
/leases/{id}/payments
```

Avoid:

```http
/properties/{id}/leases/{leaseId}/payments/{paymentId}/adjustments
```

Recommendation:

Keep nesting depth <= 2.

---

# 5. Naming Standardization

## 5.1 Standardize Resource Names

Ensure consistency:

### Recommended Rules

- plural nouns
- kebab-case
- avoid verbs
- avoid mixed naming styles

### Good

```text
/work-orders
/ledger-adjustments
/property-owners
```

### Avoid

```text
/mark-paid
/generate-report
/post-pending-payments
```

---

# 6. HTTP Method Recommendations

## 6.1 POST Overuse

The API heavily relies on POST.

### Recommendation Matrix

| Operation | Recommended Method |
|---|---|
| Create resource | POST |
| Partial update | PATCH |
| Full replacement | PUT |
| Read | GET |
| Delete | DELETE |
| Idempotent status update | PATCH |
| Async command | POST |

---

## 6.2 Increase PATCH Usage

Current PATCH usage appears low relative to workflow complexity.

This indicates many updates are implemented as command endpoints instead of resource modifications.

Recommendation:

- Use PATCH extensively for status/state changes
- Reserve POST for creation or non-idempotent operations

---

# 7. Pagination & Query Standardization

## 7.1 Unify List Responses

Recommended response envelope:

```json
{
  "data": [],
  "meta": {
    "next_cursor": "abc",
    "prev_cursor": null,
    "count": 20
  }
}
```

Avoid raw arrays at the root.

---

## 7.2 Standard Query Parameters

Recommended conventions:

```http
?limit=20
&cursor=abc
&sort=-created_at
&filter[status]=open
&search=water leak
```

### Benefits

- Predictable frontend SDKs
- Easier API gateway handling
- Easier documentation
- Consistent caching

---

# 8. Async Workflow Recommendations

The API includes many operational workflows:

- imports
- reports
- exports
- generation
- validations

These should follow a consistent async job pattern.

## Recommended Pattern

### Create Job

```http
POST /import-jobs
```

### Poll Status

```http
GET /import-jobs/{id}
```

### Cancel Job

```http
DELETE /import-jobs/{id}
```

### Retrieve Output

```http
GET /import-jobs/{id}/result
```

---

# 9. Reporting API Recommendations

Reporting endpoints appear fragmented.

### Current Pattern

```text
/maintenance/reports/generate
/maintenance/reports/{report_id}/export
```

### Recommended Architecture

## Reporting Resource

```http
POST /reports
```

Payload:

```json
{
  "type": "maintenance-summary",
  "filters": {
    "property_id": "prop_1"
  },
  "format": "pdf"
}
```

Then:

```http
GET /reports/{id}
```

Benefits:

- unified reporting engine
- easier permissions
- reusable infrastructure
- async scalability
- queue compatibility

---

# 10. Domain-Driven API Boundary Recommendations

The API appears to have grown organically across domains.

Recommendation:

Split by bounded contexts.

## Suggested Domains

### Core Leasing

```text
/properties
/leases
/tenants
/owners
```

### Accounting

```text
/invoices
/payments
/ledger-entries
/disbursements
```

### Maintenance

```text
/work-orders
/maintenance-requests
/vendors
```

### Communications

```text
/messages
/notifications
/templates
```

### Platform

```text
/files
/reports
/import-jobs
/audit-events
```

This improves:

- team ownership
- SDK modularization
- future microservice extraction
- documentation organization
- testing strategy

---

# 11. OpenAPI Specification Recommendations

## 11.1 Introduce Reusable Response Schemas

Likely duplication exists across:

- paginated responses
- validation errors
- standard metadata
- success responses

### Recommendation

Use:

```yaml
components:
  schemas:
```

Extensively for:

- pagination
- error envelopes
- audit metadata
- money objects
- address objects
- actor/user references

---

## 11.2 Standardize Error Responses

Recommended structure:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request",
    "details": [
      {
        "field": "email",
        "message": "Invalid format"
      }
    ],
    "request_id": "req_123"
  }
}
```

---

## 11.3 Add Idempotency Support

For critical POST endpoints:

- payments
- invoices
- imports
- external syncs

Support:

```http
Idempotency-Key
```

---

# 12. Security & Authorization Recommendations

## 12.1 Centralize Permission Modeling

The large number of action endpoints likely creates permission sprawl.

### Recommendation

Move toward:

```text
resource + action + scope
```

Example:

```text
expense.update
expense.approve
invoice.send
maintenance.assign
```

Avoid embedding permissions into endpoint structure.

---

# 13. Event-Driven Architecture Opportunities

Many workflows appear event-oriented.

Examples:

- invoice sent
- expense approved
- maintenance assigned
- lease activated

Recommendation:

Emit domain events internally.

Example:

```text
invoice.sent
expense.approved
maintenance.request.created
```

Benefits:

- notifications
- audit logging
- analytics
- integrations
- automation rules
- AI workflows

---

# 14. Recommended Revised API Structure

## Example Future Structure

```text
/auth
/users
/properties
/owners
/tenants
/leases
/payments
/invoices
/ledger-entries
/work-orders
/maintenance-requests
/vendors
/files
/reports
/import-jobs
/export-jobs
/notifications
/templates
/audit-events
```

---

# 15. Endpoint Refactoring Examples

## Example 1 — Expenses

### Current

```text
POST /expenses/{id}/approve
POST /expenses/{id}/reject
POST /expenses/{id}/mark-paid
```

### Recommended

```http
PATCH /expenses/{id}
```

```json
{
  "status": "approved",
  "payment_status": "paid"
}
```

---

## Example 2 — Maintenance Assignment

### Current

```text
POST /maintenance/requests/{id}/assign
```

### Recommended

```http
PATCH /maintenance-requests/{id}
```

```json
{
  "assigned_vendor_id": "vendor_123"
}
```

---

## Example 3 — Reports

### Current

```text
POST /maintenance/reports/generate
POST /maintenance/reports/{report_id}/export
```

### Recommended

```http
POST /reports
GET /reports/{id}
```

---

# 16. Migration Strategy

A full rewrite is unnecessary.

## Recommended Incremental Approach

### Phase 1

- Freeze new RPC endpoint creation
- Introduce API design guidelines
- Standardize pagination/errors

### Phase 2

- Add REST-first alternatives
- Mark old endpoints deprecated
- Introduce PATCH conventions

### Phase 3

- Consolidate duplicated actions
- Introduce async job framework
- Normalize reporting APIs

### Phase 4

- Version legacy endpoints
- Remove deprecated operations gradually

---

# 17. Practical Recommendations for a SaaS Team

## Keep Pragmatism

Pure REST is not required.

Good SaaS APIs commonly include:

- command endpoints
- async jobs
- exports
- AI workflows
- webhooks
- bulk operations

The goal is consistency and maintainability.

---

## Recommended Golden Rules

### Use Resource Endpoints For

- CRUD
- state transitions
- ownership relationships
- filtering/searching

### Use Command Endpoints For

- async jobs
- exports
- AI operations
- workflow orchestration
- integrations

---

# 18. Priority Recommendations

## Highest Impact Improvements

### 1. Standardize PATCH Updates

This alone can dramatically reduce endpoint count.

### 2. Introduce Unified Job Architecture

Especially for:

- reports
- imports
- exports
- generation

### 3. Normalize Search & Pagination

Critical for frontend simplicity.

### 4. Flatten Deeply Nested Domains

Improves discoverability and maintainability.

### 5. Create API Governance Rules

Prevent future API sprawl.

---

# 19. Final Assessment

The API demonstrates a mature and feature-rich SaaS platform, but the specification has accumulated operational complexity typical of fast-growing products.

The biggest opportunity is not reducing functionality.

It is:

- reducing semantic inconsistency
- consolidating state transitions
- introducing stronger resource modeling
- standardizing async workflows
- improving long-term evolvability

The API can be substantially simplified while preserving all business capabilities.

