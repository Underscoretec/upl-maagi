# Complete Fix for Invoice Table Schema Alignment

The issue is that the `financial.invoices` table schema doesn't match the Invoice domain model. The migration failed due to PostgreSQL syntax constraints.

## 🚨 Critical Issues Found:
1. Missing `version` column (for aggregate root versioning)
2. Missing `external_id` column 
3. Money fields expect JSON format but table has DECIMAL columns
4. Missing embedded address fields (`client_street`, `client_city`, etc.)
5. Missing client information fields (`client_id`, `client_name`, etc.)
6. Missing recurring schedule relationship fields
7. Missing various domain-specific fields

## Quick Solution

**Fixed Migration Files:**
- `20251031000002_align_invoices_with_domain.sql` (comprehensive with foreign keys - fixed syntax)
- `20251031000003_invoices_essential_columns.sql` (essential columns only - safer option)

**Recommended: Use the essential columns migration first**
```bash
# This should work without syntax errors
# Run: 20251031000003_invoices_essential_columns.sql
```

**Manual SQL (Quick Test)**
If you want to test manually first:

```sql
-- Add the most critical missing columns
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS external_id VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS title VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_name VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_email VARCHAR(255);

-- Add essential JSON Money fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS subtotal_amount JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tax_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS total_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS outstanding_amount JSONB DEFAULT '{"amount":0,"currency":"XOF"}';

-- Add recurring schedule fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS recurring_schedule_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS schedule_occurrence INTEGER;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS status_history JSONB DEFAULT '[]';
```

## What Was Fixed in Migration:
- Removed problematic `ADD CONSTRAINT IF NOT EXISTS` syntax
- Used proper PostgreSQL `DO` blocks for conditional constraint creation
- Created alternative migration without foreign keys for easier deployment

## After Applying the Fix:

Test the manual trigger again:

```bash
curl -X POST http://localhost:8080/api/v1/recurring-schedules/trigger-generation \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 🎯 The essential columns migration should resolve the immediate issues and let invoice generation work!