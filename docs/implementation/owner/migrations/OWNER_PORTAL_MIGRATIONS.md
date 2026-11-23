# Owner Portal Database Migrations

**Last Updated:** October 22, 2025

## Overview

This document tracks all database migrations related to the Owner Portal enhancements, implementing the requirements from `docs/proposals/owner/OWNER_PORTAL_PROPOSAL.md`.

## Migration Files

### 1. 20251022140000_owner_portal_enhancements.sql

**Date Created:** October 22, 2025
**Status:** ✅ Ready for deployment
**Schema:** `owner`

**Purpose:**
Implements core database tables required for the Owner Portal redesign, enabling property owners to access financial data, legal documents, and communicate with agency managers.

**Tables Created:**

#### `owner.tenant_payment_status`
**Purpose:** Privacy-protected tenant payment tracking visible to property owners

**Key Features:**
- Sanitized tenant names (e.g., "John D." instead of full name)
- NO tenant contact information (phone/email)
- Payment status tracking (paid, pending, overdue)
- Days overdue calculation
- Property and lease information

**Privacy Enforcement:**
- `tenant_display_name` column stores only first name + last initial
- Backend service layer sanitizes full names before inserting
- NO references to tenant contact details

**Indexes:**
- `idx_tenant_payment_owner` - Fast owner lookups
- `idx_tenant_payment_property` - Filter by property
- `idx_tenant_payment_status_filter` - Filter by payment status
- `idx_tenant_payment_month` - Sort by month/year

#### `owner.legal_documents`
**Purpose:** Repository of legal and contractual documents accessible to owners

**Document Types:**
- Management agreements/mandates
- Lease contracts
- Court commissioner deeds
- Court rulings
- Tax documents
- Inspection reports
- Other legal documents

**Key Features:**
- File storage with URL reference
- File integrity verification (SHA-256 hash)
- Full-text search support (GIN index)
- Tag-based categorization
- Property association
- Upload tracking

**Indexes:**
- `idx_legal_docs_owner` - Owner lookups
- `idx_legal_docs_property` - Property-specific docs
- `idx_legal_docs_type` - Filter by document type
- `idx_legal_docs_uploaded` - Sort by upload date
- `idx_legal_docs_search` - Full-text search

#### `owner.owner_messages`
**Purpose:** Communication thread between owners and agency managers

**Key Features:**
- Bidirectional messaging (owner ↔ agency)
- Message threading (parent-child relationships)
- Multiple delivery methods (email, WhatsApp, SMS, internal)
- Delivery status tracking
- File attachments support
- Property/tenant context references

**Privacy Note:**
- Messages are ONLY between owner and agency
- NO direct owner-to-tenant communication
- Tenant references are internal IDs only

**Indexes:**
- `idx_messages_owner` - Owner's message history
- `idx_messages_sender` - Messages by sender
- `idx_messages_recipient` - Messages to recipient
- `idx_messages_created` - Chronological sorting
- `idx_messages_thread` - Message threading
- `idx_messages_unread` - Unread message filtering

#### `owner.owner_activities`
**Purpose:** Activity timeline showing all significant events for owners

**Activity Types:**
- Payment events
- Maintenance updates
- Document uploads
- Tax notices
- Agency communications
- Property status changes

**Key Features:**
- Generic entity referencing
- Severity levels (info, warning, error, success)
- Property association
- Metadata extensibility (JSONB)
- Audit trail (created_by tracking)

**Indexes:**
- `idx_activities_owner` - Owner's activity feed
- `idx_activities_date` - Chronological display
- `idx_activities_type` - Filter by activity type
- `idx_activities_property` - Property-specific activities
- `idx_activities_severity` - Urgent items filtering

## Deployment Instructions

### Pre-Deployment Checklist

- [ ] Review migration file for syntax errors
- [ ] Test on development database
- [ ] Verify no conflicting migrations
- [ ] Backup production database
- [ ] Notify team of deployment window

### Automatic Deployment (Recommended)

Migrations run automatically on application startup via Goose:

```bash
# Rebuild and start application
make build
make run-local

# Migration will run automatically
# Check logs for: "Successfully applied migration: 20251022140000"
```

### Manual Deployment (If Needed)

```bash
# Apply migration manually
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db \
  < internal/infrastructure/database/migrations/20251022140000_owner_portal_enhancements.sql
```

### Post-Deployment Verification

```bash
# Verify tables exist
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
SELECT table_name FROM information_schema.tables
WHERE table_schema = 'owner'
AND table_name IN ('tenant_payment_status', 'legal_documents', 'owner_messages', 'owner_activities')
ORDER BY table_name;"

# Verify indexes
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
SELECT tablename, indexname FROM pg_indexes
WHERE schemaname = 'owner'
AND tablename IN ('tenant_payment_status', 'legal_documents', 'owner_messages', 'owner_activities')
ORDER BY tablename, indexname;"

# Check foreign key constraints
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
SELECT
    tc.table_name,
    kcu.column_name,
    ccu.table_name AS foreign_table_name,
    ccu.column_name AS foreign_column_name
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage AS ccu ON ccu.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY'
AND tc.table_schema = 'owner'
AND tc.table_name IN ('tenant_payment_status', 'legal_documents', 'owner_messages', 'owner_activities');"
```

## Rollback Procedure

**⚠️ WARNING:** Rollback will delete all data in these tables. Ensure backups exist.

### Automatic Rollback (Goose)

```bash
# Rollback last migration
goose -dir internal/infrastructure/database/migrations down
```

### Manual Rollback

```bash
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db <<EOF
DROP TABLE IF EXISTS owner.owner_activities CASCADE;
DROP TABLE IF EXISTS owner.owner_messages CASCADE;
DROP TABLE IF EXISTS owner.legal_documents CASCADE;
DROP TABLE IF EXISTS owner.tenant_payment_status CASCADE;
EOF
```

## Next Steps

1. ✅ Migration file created
2. ⏳ Deploy migration to development
3. ⏳ Create backend service layer
4. ⏳ Implement API endpoints
5. ⏳ Create frontend composables
6. ⏳ Build UI components

## References

- **Migration File:** `internal/infrastructure/database/migrations/20251022140000_owner_portal_enhancements.sql`
- **Proposal:** `docs/proposals/owner/OWNER_PORTAL_PROPOSAL.md`
- **Clarifications:** `docs/proposals/owner/CLARIFICATIONS.md`
- **API Standards:** `docs/implementation/owner/API_RESPONSE_STANDARDS.md`

---

**Document Version:** 1.0
**Last Migration:** 20251022140000
