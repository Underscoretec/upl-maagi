-- +goose Up
-- +goose StatementBegin

-- Migration: Create sales schema and tables
-- Purpose: Dedicated sales module schema (Proposal A -- mirrors rental module)
-- Date: 2026-02-21

-- ============================================================
-- 1. Create sales schema
-- ============================================================
CREATE SCHEMA IF NOT EXISTS sales;

-- ============================================================
-- 2. sales.listings -- Sales listing aggregate root
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.listings (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    property_id         UUID NOT NULL,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Listing details
    listing_type        VARCHAR(20) NOT NULL DEFAULT 'sale',
    status              VARCHAR(20) NOT NULL DEFAULT 'draft'
                        CHECK (status IN ('draft', 'active', 'paused', 'sold', 'expired', 'withdrawn')),
    title               VARCHAR(500),
    description         TEXT,

    -- Pricing (JSONB for multi-currency support)
    asking_price        JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    minimum_offer       JSONB,

    -- Commission
    commission_rate     DECIMAL(5,2),
    commission_type     VARCHAR(20) DEFAULT 'percentage',

    -- Property features (denormalized for search)
    bedrooms            INTEGER,
    bathrooms           INTEGER,
    area_sqm            DECIMAL(10,2),
    year_built          INTEGER,
    features            JSONB DEFAULT '[]',
    photos              JSONB DEFAULT '[]',

    -- Publication
    published           BOOLEAN DEFAULT false,
    published_at        TIMESTAMP WITH TIME ZONE,

    -- Contact
    contact_info        JSONB DEFAULT '{}',
    viewing_rules       JSONB DEFAULT '{}',

    -- Marketing
    marketing_channels  JSONB DEFAULT '[]',
    featured_until      TIMESTAMP WITH TIME ZONE,

    -- Stats
    view_count          INTEGER DEFAULT 0,
    inquiry_count       INTEGER DEFAULT 0,
    viewing_count       INTEGER DEFAULT 0,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_listings_tenant_id ON sales.listings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_property_id ON sales.listings(property_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_engagement_id ON sales.listings(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_status ON sales.listings(status);
CREATE INDEX IF NOT EXISTS idx_sales_listings_published ON sales.listings(published) WHERE published = true;

COMMENT ON TABLE sales.listings IS 'Sales listings linked to sales engagements';
COMMENT ON COLUMN sales.listings.engagement_id IS 'FK to the sales engagement that mandates this listing';

-- ============================================================
-- 3. sales.offers -- Purchase offers on a listing
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.offers (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Buyer info
    buyer_name          VARCHAR(255) NOT NULL,
    buyer_phone         VARCHAR(50),
    buyer_email         VARCHAR(255),
    buyer_id            UUID,

    -- Offer details
    offer_amount        JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'accepted', 'rejected', 'countered', 'withdrawn', 'expired')),
    conditions          TEXT,
    cash_offer          BOOLEAN DEFAULT false,
    financing_type      VARCHAR(50),
    down_payment        JSONB,

    -- Counter offer
    counter_amount      JSONB,

    -- Timestamps
    submitted_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at          TIMESTAMP WITH TIME ZONE,
    responded_at        TIMESTAMP WITH TIME ZONE,

    -- Notes
    agent_notes         TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_offers_tenant_id ON sales.offers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_listing_id ON sales.offers(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_engagement_id ON sales.offers(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_offers_status ON sales.offers(status);

COMMENT ON TABLE sales.offers IS 'Purchase offers linked to sales listings';

-- ============================================================
-- 4. sales.viewings -- Property viewings for sales
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.viewings (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Viewer info
    viewer_name         VARCHAR(255) NOT NULL,
    viewer_phone        VARCHAR(50),
    viewer_email        VARCHAR(255),
    viewer_id           UUID,

    -- Scheduling
    scheduled_at        TIMESTAMP WITH TIME ZONE NOT NULL,
    duration_minutes    INTEGER DEFAULT 30,
    viewing_type        VARCHAR(20) DEFAULT 'in_person'
                        CHECK (viewing_type IN ('in_person', 'virtual', 'self_guided')),
    status              VARCHAR(20) NOT NULL DEFAULT 'scheduled'
                        CHECK (status IN ('scheduled', 'confirmed', 'completed', 'cancelled', 'no_show')),

    -- Feedback
    feedback            TEXT,
    rating              INTEGER CHECK (rating BETWEEN 1 AND 5),

    -- Notes
    agent_notes         TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_viewings_tenant_id ON sales.viewings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_listing_id ON sales.viewings(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_engagement_id ON sales.viewings(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_scheduled_at ON sales.viewings(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_sales_viewings_status ON sales.viewings(status);

COMMENT ON TABLE sales.viewings IS 'Property viewings for sales listings';

-- ============================================================
-- 5. sales.transactions -- Sale completion records
-- ============================================================
CREATE TABLE IF NOT EXISTS sales.transactions (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    listing_id          UUID NOT NULL REFERENCES sales.listings(id) ON DELETE CASCADE,
    offer_id            UUID REFERENCES sales.offers(id) ON DELETE SET NULL,
    engagement_id       UUID REFERENCES engagement.engagements(id) ON DELETE SET NULL,

    -- Transaction details
    sale_price          JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    commission_amount   JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    commission_rate     DECIMAL(5,2),
    status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'in_progress', 'completed', 'cancelled')),

    -- Parties
    buyer_name          VARCHAR(255),
    buyer_id            UUID,
    seller_id           UUID,

    -- Dates
    closing_date        TIMESTAMP WITH TIME ZONE,
    completed_at        TIMESTAMP WITH TIME ZONE,

    -- Notes
    notes               TEXT,

    -- Audit
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version             INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_sales_transactions_tenant_id ON sales.transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_listing_id ON sales.transactions(listing_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_engagement_id ON sales.transactions(engagement_id);
CREATE INDEX IF NOT EXISTS idx_sales_transactions_status ON sales.transactions(status);

COMMENT ON TABLE sales.transactions IS 'Sale completion records linking listing, offer, and financial outcome';

-- ============================================================
-- 6. RLS Policies -- Tenant isolation (standardized pattern)
-- ============================================================
ALTER TABLE sales.listings ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.offers ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.offers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.viewings ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.viewings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE sales.transactions ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.transactions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON sales.transactions;
DROP POLICY IF EXISTS tenant_isolation ON sales.viewings;
DROP POLICY IF EXISTS tenant_isolation ON sales.offers;
DROP POLICY IF EXISTS tenant_isolation ON sales.listings;
DROP TABLE IF EXISTS sales.transactions;
DROP TABLE IF EXISTS sales.viewings;
DROP TABLE IF EXISTS sales.offers;
DROP TABLE IF EXISTS sales.listings;
DROP SCHEMA IF EXISTS sales;
-- +goose StatementEnd
