-- +goose Up
-- +goose StatementBegin

-- Migration: Copy existing property listing data to dedicated sales schema
-- Purpose: Migrate sales listing data from property schema to dedicated sales schema
-- Date: 2026-02-22
-- Note: This is a data migration, not a schema change. Old tables are kept as read-only archive.

-- 1. Copy sales listings (preserve IDs for FK integrity)
INSERT INTO sales.listings (
    id, tenant_id, property_id,
    listing_type, status, title, description,
    asking_price, minimum_offer, commission_rate,
    contact_info, viewing_rules, marketing_channels, featured_until,
    view_count, inquiry_count, viewing_count,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    sl.id,
    sl.tenant_id,
    sl.property_id,
    COALESCE(sl.listing_type, 'sale'),
    CASE
        WHEN sl.status = 'rented' THEN 'sold'
        WHEN sl.status IN ('draft', 'active', 'paused', 'sold', 'expired', 'withdrawn') THEN sl.status
        ELSE 'draft'
    END,
    COALESCE(sl.description, 'Imported listing'),  -- title (old schema had no title)
    sl.description,
    COALESCE(sl.price, '{"amount": 0, "currency": "XOF"}'),
    sl.minimum_offer,
    COALESCE(sl.commission_rate, 0),
    -- Build contact_info JSON from embedded fields
    jsonb_build_object(
        'name', COALESCE(sl.contact_name, ''),
        'phone', COALESCE(sl.contact_phone, ''),
        'email', COALESCE(sl.contact_email, ''),
        'whatsapp', COALESCE(sl.contact_whatsapp, ''),
        'preferred_contact', COALESCE(sl.preferred_contact, '')
    ),
    -- Build viewing_rules JSON from embedded fields
    jsonb_build_object(
        'viewing_days', COALESCE(sl.viewing_days, ''),
        'start_time', COALESCE(sl.viewing_start_time, ''),
        'end_time', COALESCE(sl.viewing_end_time, ''),
        'notice_required', COALESCE(sl.notice_required, 24),
        'max_group_size', COALESCE(sl.max_group_size, 5),
        'requires_approval', COALESCE(sl.requires_approval, false),
        'special_notes', COALESCE(sl.special_notes, '')
    ),
    COALESCE(sl.marketing_channels, '[]'),
    sl.featured_until,
    COALESCE(sl.view_count, 0),
    COALESCE(sl.inquiry_count, 0),
    COALESCE(sl.viewing_count, 0),
    sl.created_by,
    COALESCE(sl.updated_by, sl.created_by),
    sl.created_at,
    COALESCE(sl.updated_at, sl.created_at),
    1  -- version
FROM property.sales_listings sl
WHERE NOT EXISTS (SELECT 1 FROM sales.listings WHERE id = sl.id);

-- 2. Copy sales offers
INSERT INTO sales.offers (
    id, tenant_id, listing_id,
    buyer_name, buyer_id,
    offer_amount, status, conditions, cash_offer, financing_type,
    down_payment, counter_amount,
    submitted_at, expires_at, responded_at,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    so.id,
    so.tenant_id,
    so.listing_id,
    'Imported buyer',  -- old schema had no buyer_name
    so.buyer_id,
    COALESCE(so.offer_amount, '{"amount": 0, "currency": "XOF"}'),
    COALESCE(so.status, 'pending'),
    so.message,  -- old schema stored conditions as "message"
    COALESCE(so.cash_offer, false),
    so.financing_type,
    so.down_payment,
    so.counter_offer,  -- old column name was counter_offer
    so.offer_date,     -- submitted_at
    so.expiry_date,    -- expires_at
    so.response_date,  -- responded_at
    so.created_by,
    COALESCE(so.updated_by, so.created_by),
    so.created_at,
    COALESCE(so.updated_at, so.created_at),
    1  -- version
FROM property.sales_offers so
WHERE so.listing_id IN (SELECT id FROM sales.listings)
AND NOT EXISTS (SELECT 1 FROM sales.offers WHERE id = so.id);

-- 3. Copy sales-related viewings
INSERT INTO sales.viewings (
    id, tenant_id, listing_id,
    viewer_name, viewer_id,
    scheduled_at, duration_minutes, viewing_type, status,
    feedback, rating,
    created_by, updated_by, created_at, updated_at, version
)
SELECT
    pv.id,
    pv.tenant_id,
    pv.listing_id,
    COALESCE(pv.viewer_name, 'Unknown'),
    pv.viewer_id,
    pv.scheduled_at,
    COALESCE(pv.duration, 30),  -- old column name was "duration"
    COALESCE(pv.viewing_type, 'in_person'),
    COALESCE(pv.status, 'scheduled'),
    pv.feedback,
    pv.rating,
    pv.created_by,
    COALESCE(pv.updated_by, pv.created_by),
    pv.created_at,
    COALESCE(pv.updated_at, pv.created_at),
    1  -- version
FROM property.property_viewings pv
WHERE pv.listing_id IN (SELECT id FROM sales.listings)
AND NOT EXISTS (SELECT 1 FROM sales.viewings WHERE id = pv.id);

-- 4. Backfill engagement_id on sales.listings from existing sales engagements
UPDATE sales.listings sl
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.tenant_id = sl.tenant_id
AND e.property_id = sl.property_id
AND e.engagement_type = 'sales'
AND e.status IN ('active', 'draft')
AND sl.engagement_id IS NULL;

-- 5. Backfill engagement_id on sales.offers from their listing
UPDATE sales.offers so
SET engagement_id = sl.engagement_id
FROM sales.listings sl
WHERE sl.id = so.listing_id
AND sl.engagement_id IS NOT NULL
AND so.engagement_id IS NULL;

-- 6. Backfill engagement_id on sales.viewings from their listing
UPDATE sales.viewings sv
SET engagement_id = sl.engagement_id
FROM sales.listings sl
WHERE sl.id = sv.listing_id
AND sl.engagement_id IS NOT NULL
AND sv.engagement_id IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Data migration rollback: remove migrated data (only records that came from property tables)
DELETE FROM sales.viewings WHERE id IN (SELECT id FROM property.property_viewings);
DELETE FROM sales.offers WHERE id IN (SELECT id FROM property.sales_offers);
DELETE FROM sales.listings WHERE id IN (SELECT id FROM property.sales_listings);
-- +goose StatementEnd
