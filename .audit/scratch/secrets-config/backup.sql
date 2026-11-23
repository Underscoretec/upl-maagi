--
-- PostgreSQL database dump
--

\restrict pommo6e2AM8EVs4m6taIrT7462bbaOnN3OfuQUhus4LRaquTWgcZcwUrC0UYeCY

-- Dumped from database version 17.6
-- Dumped by pg_dump version 17.6

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: auth; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA auth;


ALTER SCHEMA auth OWNER TO maggi_user;

--
-- Name: files; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA files;


ALTER SCHEMA files OWNER TO maggi_user;

--
-- Name: financial; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA financial;


ALTER SCHEMA financial OWNER TO maggi_user;

--
-- Name: maintenance; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA maintenance;


ALTER SCHEMA maintenance OWNER TO maggi_user;

--
-- Name: notifications; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA notifications;


ALTER SCHEMA notifications OWNER TO maggi_user;

--
-- Name: owner; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA owner;


ALTER SCHEMA owner OWNER TO maggi_user;

--
-- Name: property; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA property;


ALTER SCHEMA property OWNER TO maggi_user;

--
-- Name: rental; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA rental;


ALTER SCHEMA rental OWNER TO maggi_user;

--
-- Name: reporting; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA reporting;


ALTER SCHEMA reporting OWNER TO maggi_user;

--
-- Name: tax; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA tax;


ALTER SCHEMA tax OWNER TO maggi_user;

--
-- Name: tenant; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA tenant;


ALTER SCHEMA tenant OWNER TO maggi_user;

--
-- Name: user_management; Type: SCHEMA; Schema: -; Owner: maggi_user
--

CREATE SCHEMA user_management;


ALTER SCHEMA user_management OWNER TO maggi_user;

--
-- Name: btree_gin; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS btree_gin WITH SCHEMA public;


--
-- Name: EXTENSION btree_gin; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION btree_gin IS 'support for indexing common datatypes in GIN';


--
-- Name: uuid-ossp; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;


--
-- Name: EXTENSION "uuid-ossp"; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION "uuid-ossp" IS 'generate universally unique identifiers (UUIDs)';


--
-- Name: tenant_status; Type: TYPE; Schema: auth; Owner: maggi_user
--

CREATE TYPE auth.tenant_status AS ENUM (
    'active',
    'suspended',
    'inactive',
    'trial'
);


ALTER TYPE auth.tenant_status OWNER TO maggi_user;

--
-- Name: user_status; Type: TYPE; Schema: auth; Owner: maggi_user
--

CREATE TYPE auth.user_status AS ENUM (
    'active',
    'inactive',
    'suspended',
    'pending_verification'
);


ALTER TYPE auth.user_status OWNER TO maggi_user;

--
-- Name: user_type; Type: TYPE; Schema: auth; Owner: maggi_user
--

CREATE TYPE auth.user_type AS ENUM (
    'system_admin',
    'agency_admin',
    'agent',
    'owner',
    'tenant',
    'client'
);


ALTER TYPE auth.user_type OWNER TO maggi_user;

--
-- Name: commission_status; Type: TYPE; Schema: financial; Owner: maggi_user
--

CREATE TYPE financial.commission_status AS ENUM (
    'pending',
    'approved',
    'paid',
    'cancelled'
);


ALTER TYPE financial.commission_status OWNER TO maggi_user;

--
-- Name: invoice_status; Type: TYPE; Schema: financial; Owner: maggi_user
--

CREATE TYPE financial.invoice_status AS ENUM (
    'draft',
    'sent',
    'paid',
    'partial_paid',
    'overdue',
    'cancelled'
);


ALTER TYPE financial.invoice_status OWNER TO maggi_user;

--
-- Name: payment_method; Type: TYPE; Schema: financial; Owner: maggi_user
--

CREATE TYPE financial.payment_method AS ENUM (
    'mobile_money',
    'bank_transfer',
    'cash',
    'check',
    'card'
);


ALTER TYPE financial.payment_method OWNER TO maggi_user;

--
-- Name: payment_status; Type: TYPE; Schema: financial; Owner: maggi_user
--

CREATE TYPE financial.payment_status AS ENUM (
    'pending',
    'processing',
    'completed',
    'failed',
    'cancelled',
    'refunded'
);


ALTER TYPE financial.payment_status OWNER TO maggi_user;

--
-- Name: workflow_state; Type: TYPE; Schema: financial; Owner: maggi_user
--

CREATE TYPE financial.workflow_state AS ENUM (
    'created',
    'validating',
    'processing',
    'completed',
    'failed',
    'cancelled',
    'expired'
);


ALTER TYPE financial.workflow_state OWNER TO maggi_user;

--
-- Name: furnishing_type; Type: TYPE; Schema: property; Owner: maggi_user
--

CREATE TYPE property.furnishing_type AS ENUM (
    'unfurnished',
    'semi_furnished',
    'fully_furnished'
);


ALTER TYPE property.furnishing_type OWNER TO maggi_user;

--
-- Name: listing_status; Type: TYPE; Schema: property; Owner: maggi_user
--

CREATE TYPE property.listing_status AS ENUM (
    'draft',
    'active',
    'inactive',
    'sold',
    'rented',
    'expired',
    'cancelled'
);


ALTER TYPE property.listing_status OWNER TO maggi_user;

--
-- Name: property_condition; Type: TYPE; Schema: property; Owner: maggi_user
--

CREATE TYPE property.property_condition AS ENUM (
    'excellent',
    'good',
    'fair',
    'poor',
    'needs_renovation'
);


ALTER TYPE property.property_condition OWNER TO maggi_user;

--
-- Name: property_type; Type: TYPE; Schema: property; Owner: maggi_user
--

CREATE TYPE property.property_type AS ENUM (
    'house',
    'apartment',
    'land',
    'commercial',
    'office'
);


ALTER TYPE property.property_type OWNER TO maggi_user;

--
-- Name: revenue_category; Type: TYPE; Schema: public; Owner: maggi_user
--

CREATE TYPE public.revenue_category AS ENUM (
    'sales',
    'rentals',
    'commissions',
    'fees',
    'other'
);


ALTER TYPE public.revenue_category OWNER TO maggi_user;

--
-- Name: transaction_type; Type: TYPE; Schema: public; Owner: maggi_user
--

CREATE TYPE public.transaction_type AS ENUM (
    'sale',
    'rental',
    'commission',
    'fee',
    'refund',
    'transfer'
);


ALTER TYPE public.transaction_type OWNER TO maggi_user;

--
-- Name: agency_type; Type: TYPE; Schema: tenant; Owner: maggi_user
--

CREATE TYPE tenant.agency_type AS ENUM (
    'independent_agency',
    'franchise',
    'network',
    'brokerage'
);


ALTER TYPE tenant.agency_type OWNER TO maggi_user;

--
-- Name: onboarding_stage; Type: TYPE; Schema: tenant; Owner: maggi_user
--

CREATE TYPE tenant.onboarding_stage AS ENUM (
    'company_info',
    'admin_user',
    'payment',
    'configuration',
    'completed'
);


ALTER TYPE tenant.onboarding_stage OWNER TO maggi_user;

--
-- Name: tenant_status; Type: TYPE; Schema: tenant; Owner: maggi_user
--

CREATE TYPE tenant.tenant_status AS ENUM (
    'active',
    'suspended',
    'inactive',
    'onboarding',
    'trial'
);


ALTER TYPE tenant.tenant_status OWNER TO maggi_user;

--
-- Name: update_updated_at_column(); Type: FUNCTION; Schema: public; Owner: maggi_user
--

CREATE FUNCTION public.update_updated_at_column() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;


ALTER FUNCTION public.update_updated_at_column() OWNER TO maggi_user;

--
-- Name: update_updated_at_column(); Type: FUNCTION; Schema: tenant; Owner: maggi_user
--

CREATE FUNCTION tenant.update_updated_at_column() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;


ALTER FUNCTION tenant.update_updated_at_column() OWNER TO maggi_user;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: policies; Type: TABLE; Schema: auth; Owner: maggi_user
--

CREATE TABLE auth.policies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    name character varying(255) NOT NULL,
    resource character varying(100) NOT NULL,
    effect character varying(20) DEFAULT 'allow'::character varying,
    conditions jsonb,
    description text
);


ALTER TABLE auth.policies OWNER TO maggi_user;

--
-- Name: sessions; Type: TABLE; Schema: auth; Owner: maggi_user
--

CREATE TABLE auth.sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    user_id uuid NOT NULL,
    session_id character varying(255) NOT NULL,
    refresh_token text,
    expires_at timestamp with time zone NOT NULL,
    is_active boolean DEFAULT true,
    user_agent text,
    ip_address character varying(45),
    last_used_at timestamp with time zone DEFAULT now()
);


ALTER TABLE auth.sessions OWNER TO maggi_user;

--
-- Name: owner_audit_logs; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_audit_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    action character varying(100) NOT NULL,
    entity_type character varying(50) NOT NULL,
    entity_id uuid,
    old_values jsonb,
    new_values jsonb,
    ip_address inet,
    user_agent text,
    session_id character varying(100),
    performed_by uuid,
    performed_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    tenant_id uuid NOT NULL
);


ALTER TABLE owner.owner_audit_logs OWNER TO maggi_user;

--
-- Name: TABLE owner_audit_logs; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_audit_logs IS 'Comprehensive audit trail for all owner-related actions';


--
-- Name: owner_bank_accounts; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_bank_accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    account_name character varying(200) NOT NULL,
    bank_name character varying(200) NOT NULL,
    account_number character varying(50) NOT NULL,
    iban character varying(50),
    swift_code character varying(20),
    branch_code character varying(20),
    account_type character varying(20) DEFAULT 'checking'::character varying,
    currency character varying(3) DEFAULT 'XOF'::character varying,
    is_primary boolean DEFAULT false,
    status character varying(20) DEFAULT 'active'::character varying,
    rib_document_id uuid,
    verification_status character varying(20) DEFAULT 'pending'::character varying,
    verified_at timestamp without time zone,
    verified_by uuid,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT owner_bank_accounts_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'suspended'::character varying])::text[])))
);


ALTER TABLE owner.owner_bank_accounts OWNER TO maggi_user;

--
-- Name: TABLE owner_bank_accounts; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_bank_accounts IS 'Bank account information for property owners';


--
-- Name: owner_communications; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_communications (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    communication_type character varying(20) NOT NULL,
    direction character varying(10) NOT NULL,
    subject character varying(255),
    content text,
    status character varying(20) DEFAULT 'sent'::character varying,
    related_entity_type character varying(50),
    related_entity_id uuid,
    attachments jsonb DEFAULT '[]'::jsonb,
    sent_at timestamp without time zone,
    delivered_at timestamp without time zone,
    read_at timestamp without time zone,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT owner_communications_communication_type_check CHECK (((communication_type)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying, 'whatsapp'::character varying, 'phone'::character varying, 'letter'::character varying, 'meeting'::character varying])::text[]))),
    CONSTRAINT owner_communications_direction_check CHECK (((direction)::text = ANY ((ARRAY['inbound'::character varying, 'outbound'::character varying])::text[]))),
    CONSTRAINT owner_communications_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'sent'::character varying, 'delivered'::character varying, 'failed'::character varying, 'read'::character varying])::text[])))
);


ALTER TABLE owner.owner_communications OWNER TO maggi_user;

--
-- Name: TABLE owner_communications; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_communications IS 'Communication history and tracking with owners';


--
-- Name: owner_documents; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_documents (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    document_type character varying(50) NOT NULL,
    document_category character varying(50),
    document_name character varying(255) NOT NULL,
    file_path character varying(500) NOT NULL,
    file_size bigint,
    mime_type character varying(100),
    file_hash character varying(64),
    is_verified boolean DEFAULT false,
    verified_by uuid,
    verified_at timestamp without time zone,
    expiry_date date,
    reminder_date date,
    is_mandatory boolean DEFAULT false,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by uuid,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_file_size CHECK ((file_size > 0))
);


ALTER TABLE owner.owner_documents OWNER TO maggi_user;

--
-- Name: TABLE owner_documents; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_documents IS 'Document storage and management for owners';


--
-- Name: owner_insurances; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_insurances (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    property_id uuid NOT NULL,
    insurance_type character varying(50) NOT NULL,
    insurance_company character varying(200) NOT NULL,
    policy_number character varying(100) NOT NULL,
    coverage_amount numeric(15,2),
    premium_amount numeric(10,2),
    premium_currency character varying(3) DEFAULT 'XOF'::character varying,
    payment_frequency character varying(20),
    effective_date date NOT NULL,
    expiry_date date NOT NULL,
    renewal_date date,
    auto_renew boolean DEFAULT false,
    status character varying(20) DEFAULT 'active'::character varying,
    policy_document_id uuid,
    last_claim_date date,
    total_claims_amount numeric(15,2) DEFAULT 0,
    notes text,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_insurance_dates CHECK ((expiry_date > effective_date)),
    CONSTRAINT owner_insurances_payment_frequency_check CHECK (((payment_frequency)::text = ANY ((ARRAY['monthly'::character varying, 'quarterly'::character varying, 'semi-annual'::character varying, 'annual'::character varying])::text[]))),
    CONSTRAINT owner_insurances_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'expired'::character varying, 'cancelled'::character varying, 'pending_renewal'::character varying])::text[])))
);


ALTER TABLE owner.owner_insurances OWNER TO maggi_user;

--
-- Name: TABLE owner_insurances; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_insurances IS 'Insurance policy tracking for owner properties';


--
-- Name: owner_statement_items; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_statement_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    statement_id uuid NOT NULL,
    item_type character varying(20) NOT NULL,
    category character varying(50) NOT NULL,
    description text NOT NULL,
    property_id uuid,
    amount numeric(15,2) NOT NULL,
    quantity integer DEFAULT 1,
    unit_price numeric(15,2),
    tax_amount numeric(15,2) DEFAULT 0,
    reference_number character varying(100),
    transaction_date date NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT owner_statement_items_item_type_check CHECK (((item_type)::text = ANY ((ARRAY['income'::character varying, 'expense'::character varying])::text[])))
);


ALTER TABLE owner.owner_statement_items OWNER TO maggi_user;

--
-- Name: TABLE owner_statement_items; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_statement_items IS 'Line items for detailed statement breakdown';


--
-- Name: owner_statements; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owner_statements (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id uuid NOT NULL,
    statement_number character varying(50) NOT NULL,
    statement_type character varying(20) DEFAULT 'monthly'::character varying,
    statement_period_start date NOT NULL,
    statement_period_end date NOT NULL,
    total_rent_collected numeric(15,2) DEFAULT 0,
    total_expenses numeric(15,2) DEFAULT 0,
    total_maintenance numeric(15,2) DEFAULT 0,
    total_taxes numeric(15,2) DEFAULT 0,
    commission_amount numeric(15,2) DEFAULT 0,
    previous_balance numeric(15,2) DEFAULT 0,
    adjustments numeric(15,2) DEFAULT 0,
    net_amount numeric(15,2) DEFAULT 0,
    currency character varying(3) DEFAULT 'XOF'::character varying,
    payment_status character varying(20) DEFAULT 'pending'::character varying,
    payment_date date,
    payment_method character varying(50),
    transfer_reference character varying(100),
    bank_account_id uuid,
    property_ids uuid[] DEFAULT '{}'::uuid[],
    statement_document_id uuid,
    transfer_order_id uuid,
    prepared_by uuid,
    prepared_at timestamp without time zone,
    reviewed_by uuid,
    reviewed_at timestamp without time zone,
    approved_by uuid,
    approved_at timestamp without time zone,
    notes text,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_statement_period CHECK ((statement_period_end >= statement_period_start)),
    CONSTRAINT owner_statements_payment_status_check CHECK (((payment_status)::text = ANY ((ARRAY['pending'::character varying, 'scheduled'::character varying, 'processing'::character varying, 'completed'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[]))),
    CONSTRAINT owner_statements_statement_type_check CHECK (((statement_type)::text = ANY ((ARRAY['monthly'::character varying, 'quarterly'::character varying, 'annual'::character varying, 'custom'::character varying])::text[])))
);


ALTER TABLE owner.owner_statements OWNER TO maggi_user;

--
-- Name: TABLE owner_statements; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owner_statements IS 'Financial statements and payment records for owners';


--
-- Name: owners; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.owners (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    owner_type character varying(20) NOT NULL,
    first_name character varying(100),
    last_name character varying(100),
    company_name character varying(200),
    manager_name character varying(200),
    email character varying(255) NOT NULL,
    phone character varying(50),
    profession character varying(100),
    nationality character varying(100),
    date_of_birth date,
    place_of_birth character varying(200),
    address_street character varying(255),
    address_city character varying(100),
    address_postal_code character varying(20),
    address_country character varying(100),
    tax_management_preference character varying(20) DEFAULT 'agency_managed'::character varying,
    default_commission_type character varying(20) DEFAULT 'percentage'::character varying,
    default_commission_value numeric(10,2),
    status character varying(20) DEFAULT 'active'::character varying,
    verification_status character varying(20) DEFAULT 'pending'::character varying,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by uuid,
    updated_by uuid,
    version integer DEFAULT 0,
    CONSTRAINT check_legal_entity_fields CHECK ((((owner_type)::text <> 'legal_entity'::text) OR ((company_name IS NOT NULL) AND (manager_name IS NOT NULL)))),
    CONSTRAINT check_natural_person_fields CHECK ((((owner_type)::text <> 'natural_person'::text) OR ((first_name IS NOT NULL) AND (last_name IS NOT NULL)))),
    CONSTRAINT owners_default_commission_type_check CHECK (((default_commission_type)::text = ANY ((ARRAY['percentage'::character varying, 'fixed'::character varying])::text[]))),
    CONSTRAINT owners_owner_type_check CHECK (((owner_type)::text = ANY ((ARRAY['natural_person'::character varying, 'legal_entity'::character varying])::text[]))),
    CONSTRAINT owners_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'suspended'::character varying])::text[]))),
    CONSTRAINT owners_tax_management_preference_check CHECK (((tax_management_preference)::text = ANY ((ARRAY['self_managed'::character varying, 'agency_managed'::character varying])::text[]))),
    CONSTRAINT owners_verification_status_check CHECK (((verification_status)::text = ANY ((ARRAY['pending'::character varying, 'verified'::character varying, 'rejected'::character varying])::text[])))
);


ALTER TABLE owner.owners OWNER TO maggi_user;

--
-- Name: TABLE owners; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.owners IS 'Property owners with personal and contact information';


--
-- Name: COLUMN owners.owner_type; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON COLUMN owner.owners.owner_type IS 'Type of owner: individual or company';


--
-- Name: COLUMN owners.verification_status; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON COLUMN owner.owners.verification_status IS 'Verification status: pending, verified, rejected';


--
-- Name: property_owners; Type: TABLE; Schema: owner; Owner: maggi_user
--

CREATE TABLE owner.property_owners (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    property_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    ownership_percentage numeric(5,2) DEFAULT 100.00,
    commission_type character varying(20),
    commission_value numeric(10,2),
    management_start_date date NOT NULL,
    management_end_date date,
    management_agreement_id uuid,
    mandate_document_id uuid,
    status character varying(20) DEFAULT 'active'::character varying,
    notes text,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT check_management_dates CHECK (((management_end_date IS NULL) OR (management_end_date > management_start_date))),
    CONSTRAINT property_owners_commission_type_check CHECK (((commission_type)::text = ANY ((ARRAY['percentage'::character varying, 'fixed'::character varying])::text[]))),
    CONSTRAINT property_owners_ownership_percentage_check CHECK (((ownership_percentage > (0)::numeric) AND (ownership_percentage <= (100)::numeric))),
    CONSTRAINT property_owners_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'terminated'::character varying])::text[])))
);


ALTER TABLE owner.property_owners OWNER TO maggi_user;

--
-- Name: TABLE property_owners; Type: COMMENT; Schema: owner; Owner: maggi_user
--

COMMENT ON TABLE owner.property_owners IS 'Many-to-many relationship between properties and owners with commission settings';


--
-- Name: properties; Type: TABLE; Schema: property; Owner: maggi_user
--

CREATE TABLE property.properties (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    title character varying(500) NOT NULL,
    description text,
    property_type character varying(50) NOT NULL,
    property_status character varying(50) DEFAULT 'available'::character varying,
    address jsonb,
    neighborhood character varying(255),
    city character varying(255) NOT NULL,
    region character varying(255),
    country character varying(255) DEFAULT 'Senegal'::character varying,
    latitude numeric(10,8),
    longitude numeric(11,8),
    total_area numeric(10,2),
    living_area numeric(10,2),
    land_area numeric(10,2),
    bedrooms integer DEFAULT 0,
    bathrooms integer DEFAULT 0,
    floors integer DEFAULT 1,
    parking_spaces integer DEFAULT 0,
    year_built integer,
    condition character varying(50) DEFAULT 'good'::character varying,
    furnishing character varying(50) DEFAULT 'unfurnished'::character varying,
    features jsonb,
    utilities_electricity boolean DEFAULT true,
    utilities_water boolean DEFAULT true,
    utilities_gas boolean DEFAULT false,
    utilities_internet boolean DEFAULT false,
    utilities_cable_tv boolean DEFAULT false,
    utilities_waste_collection boolean DEFAULT true,
    owner_id uuid NOT NULL,
    manager_id uuid,
    purchase_price jsonb,
    current_value jsonb,
    title_deed_number character varying(255),
    title_deed_date date,
    land_certificate character varying(255),
    tax_id character varying(255),
    zoning_type character varying(255),
    building_permit character varying(255),
    compliance_status character varying(255),
    legal_restrictions jsonb,
    last_inspection_at timestamp with time zone
);


ALTER TABLE property.properties OWNER TO maggi_user;

--
-- Name: property_documents; Type: TABLE; Schema: property; Owner: maggi_user
--

CREATE TABLE property.property_documents (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    property_id uuid NOT NULL,
    document_type character varying(50) NOT NULL,
    title character varying(255) NOT NULL,
    file_name character varying(255) NOT NULL,
    file_size bigint,
    mime_type character varying(100),
    file_url character varying(500) NOT NULL,
    uploaded_by uuid NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now(),
    expires_at timestamp with time zone,
    is_verified boolean DEFAULT false,
    verified_by uuid,
    verified_at timestamp with time zone
);


ALTER TABLE property.property_documents OWNER TO maggi_user;

--
-- Name: property_images; Type: TABLE; Schema: property; Owner: maggi_user
--

CREATE TABLE property.property_images (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    property_id uuid NOT NULL,
    image_type character varying(50) NOT NULL,
    title character varying(255),
    description text,
    file_name character varying(255) NOT NULL,
    file_size bigint,
    image_url character varying(500) NOT NULL,
    thumbnail_url character varying(500),
    width integer,
    height integer,
    is_primary boolean DEFAULT false,
    sort_order integer DEFAULT 0,
    uploaded_by uuid NOT NULL,
    uploaded_at timestamp with time zone DEFAULT now()
);


ALTER TABLE property.property_images OWNER TO maggi_user;

--
-- Name: commissions; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.commissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    commission_number character varying(100) NOT NULL,
    agent_id uuid NOT NULL,
    agent_name character varying(255) NOT NULL,
    transaction_id uuid NOT NULL,
    base_amount bigint NOT NULL,
    base_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    commission_rate numeric(5,4) NOT NULL,
    commission_amount bigint NOT NULL,
    commission_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    status financial.commission_status DEFAULT 'pending'::financial.commission_status NOT NULL,
    status_history jsonb,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL,
    due_date timestamp with time zone NOT NULL,
    paid_date timestamp with time zone,
    payment_id uuid,
    payment_reference character varying(100),
    metadata jsonb,
    notes text
);


ALTER TABLE public.commissions OWNER TO maggi_user;

--
-- Name: TABLE commissions; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.commissions IS 'Commission calculations and payments for agents';


--
-- Name: COLUMN commissions.commission_amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.commissions.commission_amount IS 'Commission amount in smallest currency unit (cents/centimes)';


--
-- Name: invoice_items; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.invoice_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    name character varying(255) NOT NULL,
    description text,
    quantity numeric(10,4) DEFAULT 1.0000 NOT NULL,
    unit_price bigint NOT NULL,
    unit_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    line_total bigint NOT NULL,
    line_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    tax_rate numeric(5,4) DEFAULT 0.0000,
    tax_amount bigint DEFAULT 0,
    item_category character varying(100),
    item_code character varying(100),
    metadata jsonb
);


ALTER TABLE public.invoice_items OWNER TO maggi_user;

--
-- Name: TABLE invoice_items; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.invoice_items IS 'Line items for invoices';


--
-- Name: invoices; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.invoices (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    invoice_number character varying(100) NOT NULL,
    external_id character varying(255),
    title character varying(500) NOT NULL,
    description text,
    currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    subtotal_amount bigint DEFAULT 0 NOT NULL,
    subtotal_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    tax_amount bigint DEFAULT 0,
    tax_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    discount_amount bigint DEFAULT 0,
    discount_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    total_amount bigint DEFAULT 0 NOT NULL,
    total_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    paid_amount bigint DEFAULT 0,
    paid_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    outstanding_amount bigint DEFAULT 0,
    outstanding_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    client_id uuid NOT NULL,
    client_name character varying(255) NOT NULL,
    client_email character varying(255),
    client_phone character varying(50),
    client_street text,
    client_city character varying(100),
    client_state character varying(100),
    client_country character varying(100),
    client_postal_code character varying(20),
    billing_street text,
    billing_city character varying(100),
    billing_state character varying(100),
    billing_country character varying(100),
    billing_postal_code character varying(20),
    status financial.invoice_status DEFAULT 'draft'::financial.invoice_status NOT NULL,
    status_history jsonb,
    issue_date timestamp with time zone NOT NULL,
    due_date timestamp with time zone NOT NULL,
    sent_date timestamp with time zone,
    paid_date timestamp with time zone,
    cancelled_date timestamp with time zone,
    tax_rate numeric(5,4) DEFAULT 0.0000,
    notes text,
    terms_conditions text,
    property_id uuid,
    service_type character varying(100),
    billing_period_start timestamp with time zone,
    billing_period_end timestamp with time zone,
    metadata jsonb
);


ALTER TABLE public.invoices OWNER TO maggi_user;

--
-- Name: TABLE invoices; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.invoices IS 'Invoice management for billing and accounting';


--
-- Name: COLUMN invoices.subtotal_amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.invoices.subtotal_amount IS 'Subtotal amount in smallest currency unit (cents/centimes)';


--
-- Name: COLUMN invoices.total_amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.invoices.total_amount IS 'Total amount in smallest currency unit (cents/centimes)';


--
-- Name: payment_workflows; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.payment_workflows (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    workflow_id character varying(100) NOT NULL,
    payment_id uuid NOT NULL,
    current_state financial.workflow_state DEFAULT 'created'::financial.workflow_state NOT NULL,
    previous_state financial.workflow_state,
    state_history jsonb,
    workflow_type character varying(100) NOT NULL,
    steps_completed integer DEFAULT 0,
    total_steps integer DEFAULT 1 NOT NULL,
    initiated_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone,
    completed_at timestamp with time zone,
    retry_count integer DEFAULT 0,
    max_retries integer DEFAULT 3,
    last_error text,
    metadata jsonb,
    context jsonb
);


ALTER TABLE public.payment_workflows OWNER TO maggi_user;

--
-- Name: TABLE payment_workflows; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.payment_workflows IS 'Payment processing workflow state management';


--
-- Name: payments; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.payments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    payment_reference character varying(100) NOT NULL,
    external_reference character varying(255),
    amount bigint NOT NULL,
    currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    description text,
    payment_method financial.payment_method NOT NULL,
    payer_id uuid,
    payer_name character varying(255),
    payer_email character varying(255),
    payer_phone character varying(50),
    payee_id uuid NOT NULL,
    payee_name character varying(255),
    status financial.payment_status DEFAULT 'pending'::financial.payment_status NOT NULL,
    status_history jsonb,
    invoice_id uuid,
    property_id uuid,
    contract_id uuid,
    initiated_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone,
    completed_at timestamp with time zone,
    expires_at timestamp with time zone,
    provider_id character varying(100),
    provider_reference character varying(255),
    provider_fee_amount bigint DEFAULT 0,
    provider_fee_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    processing_time interval,
    provider_data jsonb,
    compliance_checks jsonb,
    fraud_score numeric(3,2),
    retry_count integer DEFAULT 0,
    max_retries integer DEFAULT 3,
    last_error text,
    failure_reason text,
    metadata jsonb,
    notes text
);


ALTER TABLE public.payments OWNER TO maggi_user;

--
-- Name: TABLE payments; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.payments IS 'Payment processing and tracking';


--
-- Name: COLUMN payments.amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.payments.amount IS 'Payment amount in smallest currency unit (cents/centimes)';


--
-- Name: permissions; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.permissions (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    description text,
    resource text NOT NULL,
    action text NOT NULL,
    scope text DEFAULT 'tenant'::text
);


ALTER TABLE public.permissions OWNER TO maggi_user;

--
-- Name: policies; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.policies (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    name text NOT NULL,
    description text,
    effect text NOT NULL,
    rules jsonb,
    conditions jsonb,
    is_active boolean DEFAULT true
);


ALTER TABLE public.policies OWNER TO maggi_user;

--
-- Name: revenues; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.revenues (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    revenue_number character varying(100) NOT NULL,
    amount bigint NOT NULL,
    currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    category public.revenue_category NOT NULL,
    source character varying(100) NOT NULL,
    description text,
    transaction_id uuid,
    property_id uuid,
    agent_id uuid,
    revenue_date timestamp with time zone DEFAULT now() NOT NULL,
    recognition_date timestamp with time zone DEFAULT now() NOT NULL,
    is_recurring boolean DEFAULT false,
    recurring_frequency character varying(50),
    next_expected_date timestamp with time zone,
    is_projected boolean DEFAULT false,
    confidence_score numeric(3,2),
    metadata jsonb,
    notes text
);


ALTER TABLE public.revenues OWNER TO maggi_user;

--
-- Name: TABLE revenues; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.revenues IS 'Revenue recognition and tracking';


--
-- Name: COLUMN revenues.amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.revenues.amount IS 'Revenue amount in smallest currency unit (cents/centimes)';


--
-- Name: role_permissions; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.role_permissions (
    permission_id uuid NOT NULL,
    role_id uuid NOT NULL
);


ALTER TABLE public.role_permissions OWNER TO maggi_user;

--
-- Name: roles; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.roles (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    name text NOT NULL,
    description text,
    is_system boolean DEFAULT false
);


ALTER TABLE public.roles OWNER TO maggi_user;

--
-- Name: sessions; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.sessions (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    session_id text NOT NULL,
    refresh_token text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    is_active boolean DEFAULT true,
    user_agent text,
    ip_address text,
    last_used_at timestamp with time zone
);


ALTER TABLE public.sessions OWNER TO maggi_user;

--
-- Name: transactions; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.transactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    transaction_number character varying(100) NOT NULL,
    external_id character varying(255),
    transaction_type public.transaction_type NOT NULL,
    amount bigint NOT NULL,
    currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    description text NOT NULL,
    from_party_id uuid,
    from_party_name character varying(255),
    to_party_id uuid,
    to_party_name character varying(255),
    property_id uuid,
    agent_id uuid,
    client_id uuid,
    invoice_id uuid,
    payment_id uuid,
    transaction_date timestamp with time zone DEFAULT now() NOT NULL,
    value_date timestamp with time zone,
    commission_rate numeric(5,4),
    commission_amount bigint DEFAULT 0,
    commission_currency character(3) DEFAULT 'XOF'::bpchar NOT NULL,
    is_commission_paid boolean DEFAULT false,
    status character varying(50) DEFAULT 'pending'::character varying NOT NULL,
    status_history jsonb,
    requires_approval boolean DEFAULT false,
    approved_by uuid,
    approved_at timestamp with time zone,
    metadata jsonb,
    notes text
);


ALTER TABLE public.transactions OWNER TO maggi_user;

--
-- Name: TABLE transactions; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON TABLE public.transactions IS 'Financial transactions including sales, commissions, and transfers';


--
-- Name: COLUMN transactions.amount; Type: COMMENT; Schema: public; Owner: maggi_user
--

COMMENT ON COLUMN public.transactions.amount IS 'Transaction amount in smallest currency unit (cents/centimes)';


--
-- Name: user_activities; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.user_activities (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    action text NOT NULL,
    resource text NOT NULL,
    resource_id uuid,
    category text NOT NULL,
    severity text NOT NULL,
    description text,
    changes jsonb,
    old_values jsonb,
    new_values jsonb,
    ip_address text,
    user_agent text,
    session_id text,
    request_id text,
    location jsonb,
    device_info jsonb,
    duration bigint,
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    status text NOT NULL,
    error_message text,
    error_code text,
    property_id uuid,
    lease_id uuid,
    invoice_id uuid,
    work_order_id uuid,
    risk_score numeric DEFAULT 0,
    security_flags jsonb,
    tags text[],
    metadata jsonb,
    compliance_flags text[],
    audit_trail jsonb
);


ALTER TABLE public.user_activities OWNER TO maggi_user;

--
-- Name: user_roles; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.user_roles (
    user_id uuid NOT NULL,
    role_id uuid NOT NULL
);


ALTER TABLE public.user_roles OWNER TO maggi_user;

--
-- Name: users; Type: TABLE; Schema: public; Owner: maggi_user
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0,
    email text,
    password_hash text NOT NULL,
    first_name text NOT NULL,
    last_name text NOT NULL,
    phone text,
    user_type text NOT NULL,
    status text DEFAULT 'active'::text,
    last_login_at timestamp with time zone,
    email_verified_at timestamp with time zone,
    preferred_language text DEFAULT 'fr'::text,
    metadata jsonb
);


ALTER TABLE public.users OWNER TO maggi_user;

--
-- Name: organizations; Type: TABLE; Schema: tenant; Owner: maggi_user
--

CREATE TABLE tenant.organizations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    name character varying(255) NOT NULL,
    domain character varying(100),
    status auth.tenant_status DEFAULT 'active'::auth.tenant_status,
    settings jsonb,
    company_info jsonb
);


ALTER TABLE tenant.organizations OWNER TO maggi_user;

--
-- Name: tenants; Type: TABLE; Schema: tenant; Owner: maggi_user
--

CREATE TABLE tenant.tenants (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    name character varying(255) NOT NULL,
    domain character varying(100) NOT NULL,
    agency_type tenant.agency_type DEFAULT 'independent_agency'::tenant.agency_type,
    admin_user_id uuid,
    status tenant.tenant_status DEFAULT 'active'::tenant.tenant_status,
    subscription jsonb,
    onboarding_state jsonb,
    settings jsonb,
    company_info jsonb,
    billing_info jsonb,
    payment_methods jsonb DEFAULT '[]'::jsonb,
    localization jsonb,
    branding jsonb,
    integrations jsonb DEFAULT '[]'::jsonb
);


ALTER TABLE tenant.tenants OWNER TO maggi_user;

--
-- Name: TABLE tenants; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON TABLE tenant.tenants IS 'Multi-tenant organizations (agencies) in the system';


--
-- Name: COLUMN tenants.domain; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.domain IS 'Unique subdomain or custom domain for the tenant';


--
-- Name: COLUMN tenants.subscription; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.subscription IS 'Subscription plan and billing information';


--
-- Name: COLUMN tenants.onboarding_state; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.onboarding_state IS 'Current state of the onboarding process';


--
-- Name: COLUMN tenants.settings; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.settings IS 'Tenant-specific configuration and preferences';


--
-- Name: COLUMN tenants.company_info; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.company_info IS 'Company details including legal name, address, registration numbers';


--
-- Name: COLUMN tenants.billing_info; Type: COMMENT; Schema: tenant; Owner: maggi_user
--

COMMENT ON COLUMN tenant.tenants.billing_info IS 'Billing address and payment method information';


--
-- Name: permissions; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.permissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    name character varying(255) NOT NULL,
    resource character varying(100) NOT NULL,
    action character varying(100) NOT NULL,
    description text,
    scope character varying(50) DEFAULT 'tenant'::character varying
);


ALTER TABLE user_management.permissions OWNER TO maggi_user;

--
-- Name: role_permissions; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.role_permissions (
    role_id uuid NOT NULL,
    permission_id uuid NOT NULL
);


ALTER TABLE user_management.role_permissions OWNER TO maggi_user;

--
-- Name: roles; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.roles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    name character varying(255) NOT NULL,
    display_name character varying(255),
    description text,
    is_system boolean DEFAULT false
);


ALTER TABLE user_management.roles OWNER TO maggi_user;

--
-- Name: user_activities; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.user_activities (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    tenant_id uuid NOT NULL,
    version bigint DEFAULT 0 NOT NULL,
    user_id uuid NOT NULL,
    action character varying(255) NOT NULL,
    resource character varying(255) NOT NULL,
    resource_id uuid,
    category character varying(50) NOT NULL,
    severity character varying(20) NOT NULL,
    description text,
    changes jsonb DEFAULT '[]'::jsonb,
    old_values jsonb DEFAULT '{}'::jsonb,
    new_values jsonb DEFAULT '{}'::jsonb,
    ip_address inet,
    user_agent text,
    session_id character varying(255),
    request_id character varying(255),
    location jsonb,
    device_info jsonb,
    duration bigint,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    status character varying(20) DEFAULT 'started'::character varying NOT NULL,
    error_message text,
    error_code character varying(100),
    property_id uuid,
    lease_id uuid,
    invoice_id uuid,
    work_order_id uuid,
    risk_score numeric(5,2) DEFAULT 0.0,
    security_flags jsonb DEFAULT '[]'::jsonb,
    tags text[] DEFAULT '{}'::text[],
    metadata jsonb DEFAULT '{}'::jsonb,
    compliance_flags text[] DEFAULT '{}'::text[],
    audit_trail jsonb DEFAULT '[]'::jsonb,
    CONSTRAINT user_activities_category_check CHECK (((category)::text = ANY ((ARRAY['auth'::character varying, 'property'::character varying, 'rental'::character varying, 'financial'::character varying, 'maintenance'::character varying, 'user'::character varying, 'system'::character varying, 'security'::character varying, 'compliance'::character varying, 'integration'::character varying])::text[]))),
    CONSTRAINT user_activities_risk_score_check CHECK (((risk_score >= (0)::numeric) AND (risk_score <= (100)::numeric))),
    CONSTRAINT user_activities_severity_check CHECK (((severity)::text = ANY ((ARRAY['info'::character varying, 'warning'::character varying, 'error'::character varying, 'critical'::character varying])::text[]))),
    CONSTRAINT user_activities_status_check CHECK (((status)::text = ANY ((ARRAY['started'::character varying, 'completed'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[])))
);


ALTER TABLE user_management.user_activities OWNER TO maggi_user;

--
-- Name: user_roles; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.user_roles (
    user_id uuid NOT NULL,
    role_id uuid NOT NULL
);


ALTER TABLE user_management.user_roles OWNER TO maggi_user;

--
-- Name: TABLE user_roles; Type: COMMENT; Schema: user_management; Owner: maggi_user
--

COMMENT ON TABLE user_management.user_roles IS 'Junction table linking users to their roles';


--
-- Name: users; Type: TABLE; Schema: user_management; Owner: maggi_user
--

CREATE TABLE user_management.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid,
    updated_by uuid,
    tenant_id uuid,
    version bigint DEFAULT 0,
    email character varying(255) NOT NULL,
    password_hash character varying(255) NOT NULL,
    first_name character varying(100),
    last_name character varying(100),
    phone character varying(50),
    user_type auth.user_type DEFAULT 'client'::auth.user_type,
    status auth.user_status DEFAULT 'active'::auth.user_status,
    email_verified_at timestamp with time zone,
    last_login_at timestamp with time zone,
    preferred_language character varying(10) DEFAULT 'en'::character varying,
    metadata jsonb
);


ALTER TABLE user_management.users OWNER TO maggi_user;

--
-- Name: TABLE users; Type: COMMENT; Schema: user_management; Owner: maggi_user
--

COMMENT ON TABLE user_management.users IS 'System users with authentication and profile information';


--
-- Name: COLUMN users.email; Type: COMMENT; Schema: user_management; Owner: maggi_user
--

COMMENT ON COLUMN user_management.users.email IS 'Email address stored as text field';


--
-- Name: COLUMN users.password_hash; Type: COMMENT; Schema: user_management; Owner: maggi_user
--

COMMENT ON COLUMN user_management.users.password_hash IS 'Bcrypt hashed password (demo password is "password123" for all users)';


--
-- Name: COLUMN users.phone; Type: COMMENT; Schema: user_management; Owner: maggi_user
--

COMMENT ON COLUMN user_management.users.phone IS 'Phone number stored as text field';


--
-- Data for Name: policies; Type: TABLE DATA; Schema: auth; Owner: maggi_user
--

COPY auth.policies (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, resource, effect, conditions, description) FROM stdin;
\.


--
-- Data for Name: sessions; Type: TABLE DATA; Schema: auth; Owner: maggi_user
--

COPY auth.sessions (id, created_at, updated_at, created_by, updated_by, tenant_id, version, user_id, session_id, refresh_token, expires_at, is_active, user_agent, ip_address, last_used_at) FROM stdin;
aab64a6e-3905-450d-af06-fa200bb234c1	2025-08-25 04:18:41.64578+00	2025-08-25 04:18:41.64578+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	b08c3b3c-2558-41f3-8252-93070d6eac15	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDAzMjEsImlhdCI6MTc1NjA5NTUyMX0.jvv1JRRrhSriBdEcSzTKetimA6b1pbRpwIiyjh_NwNo	2025-09-01 04:18:41.644656+00	t			2025-08-25 04:18:41.644658+00
af23830d-4ef9-4a78-80c2-dc65cbaac61b	2025-08-25 04:20:17.265698+00	2025-08-25 04:20:17.265698+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	40a95779-ce46-4aad-9871-6e08a9bebcdf	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDA0MTcsImlhdCI6MTc1NjA5NTYxN30.Dt9cAP5V1naeTTVR3uBdlbEFQlAvJJAMUW4pBl025kQ	2025-09-01 04:20:17.264669+00	t			2025-08-25 04:20:17.264671+00
e653fd1c-8edc-4123-b7fb-2db9a7d9968f	2025-08-25 04:20:32.595723+00	2025-08-25 04:20:32.595723+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	1b99aa4e-2115-4e51-b3f1-b47417d0ce0e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDA0MzIsImlhdCI6MTc1NjA5NTYzMn0.ShJyWu-vznLASGwrUUgpWyQZHyLybIR9qZjQGNgsN68	2025-09-01 04:20:32.594828+00	t			2025-08-25 04:20:32.594829+00
fd619fd8-033b-4ab6-b165-74a2176ac13e	2025-08-25 04:55:13.809517+00	2025-08-25 04:55:13.809517+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	fbf829f8-b1e2-4a20-a32e-9f42c797acfa	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI1MTMsImlhdCI6MTc1NjA5NzcxM30.0VDNY1GoTTXL0DYRhKYU8_2nPfU6YC1F_Hel-EJ1vfA	2025-09-01 04:55:13.809206+00	t			2025-08-25 04:55:13.809213+00
8db66257-d401-43da-bc4b-519825bfa50e	2025-08-25 04:56:51.253628+00	2025-08-25 04:56:51.253628+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	933780dc-6b73-45ca-97fc-9f9ff5a64eb6	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI2MTEsImlhdCI6MTc1NjA5NzgxMX0.mel8iBg-Noxr5IMLS_vn4eYtAIOTkqTqJnj-kQDQw3Q	2025-09-01 04:56:51.253149+00	t			2025-08-25 04:56:51.253154+00
953096fe-ea0b-4b5c-8a48-bcfa1b70d92f	2025-08-25 04:56:57.199924+00	2025-08-25 04:56:57.199924+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	94f59491-40a0-42f9-81f6-bbdf46899f52	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI2MTcsImlhdCI6MTc1NjA5NzgxN30.IQ9FvioBrVrRBXFGqeJVL4igriNey6h9hyz6Cqx-Ego	2025-09-01 04:56:57.199699+00	t			2025-08-25 04:56:57.1997+00
253a9f17-d640-443f-9bc7-bccdb9f0b7ca	2025-08-25 04:57:07.118017+00	2025-08-25 04:57:07.118017+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	378be1ce-dd95-44ea-af68-35857fb415e1	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI2MjcsImlhdCI6MTc1NjA5NzgyN30.l7GSBM0CotjVmuUUd-9IyJjXB9L3bN16cpZHjj0mJBY	2025-09-01 04:57:07.117661+00	t			2025-08-25 04:57:07.117662+00
eec2dd16-ecbf-4b48-997f-f1149a103f3f	2025-08-25 05:00:05.55907+00	2025-08-25 05:00:05.55907+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	aaa9ff44-5aeb-4c66-9bf2-7020b4ccb4a2	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4MDUsImlhdCI6MTc1NjA5ODAwNX0.LmVEj5yG5vDuL9T1ficfE839B7o76FTnflRxIIx8QaY	2025-09-01 05:00:05.558724+00	t			2025-08-25 05:00:05.558732+00
f5b6d9cd-a0b1-47a7-afb9-8bc33691c811	2025-08-25 05:00:24.163081+00	2025-08-25 05:00:24.163081+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d4fac5fa-572b-4051-bec1-5ae81532e37d	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4MjQsImlhdCI6MTc1NjA5ODAyNH0.Mu8_bUUM9-op259LidZDRIDzvfOWT7wo5Krv6614znU	2025-09-01 05:00:24.162754+00	t			2025-08-25 05:00:24.162755+00
f1dbbc5e-a021-4d5c-81ca-b0054a9f6929	2025-08-25 05:00:38.82325+00	2025-08-25 05:00:38.82325+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	0faf2cf7-09b4-4223-be25-033b45336b8d	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4MzgsImlhdCI6MTc1NjA5ODAzOH0.vaO0PkXCLbmwfKLd9MP0s2cZ7uQHo1V0uBPVG29T8xo	2025-09-01 05:00:38.822887+00	t			2025-08-25 05:00:38.822888+00
5de28a8f-4c21-4fe0-bea2-945392bebb04	2025-08-25 05:00:43.997761+00	2025-08-25 05:00:43.997761+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	62c21a41-6b0b-4eab-ba28-5836e163d091	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4NDMsImlhdCI6MTc1NjA5ODA0M30.SNlNGX79pt52g-cQEN8lf3Ix0nIoJ-kALNdoPFJEXJ0	2025-09-01 05:00:43.997449+00	t			2025-08-25 05:00:43.997453+00
2daad84d-a859-4958-8f00-5681e5f67a4a	2025-08-25 05:01:00.038038+00	2025-08-25 05:01:00.038038+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	7962e08a-c115-42bf-b674-f79333cb43b7	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4NjAsImlhdCI6MTc1NjA5ODA2MH0.-XbnfmuGXQ9GU-tvpqISPKDnKBt3e2BJBGXNLzHWBv4	2025-09-01 05:01:00.037366+00	t			2025-08-25 05:01:00.037373+00
878da01c-cf8c-4dcf-b55d-4142a4b76f8d	2025-08-25 05:01:17.383325+00	2025-08-25 05:01:17.383325+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c3bc03c3-5f88-4846-af31-d5583fc0b1ee	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI4NzcsImlhdCI6MTc1NjA5ODA3N30.P6OTul3-ds7v3kSPCFM2qms9sirvbSRpwY7sGd17_C0	2025-09-01 05:01:17.383057+00	t			2025-08-25 05:01:17.383058+00
d08f7f76-5ee4-4494-97bb-bc4a3a5931ba	2025-08-25 05:01:52.678552+00	2025-08-25 05:01:52.678552+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	3dc2c2d1-408e-470b-a7b8-ba79affd270a	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDI5MTIsImlhdCI6MTc1NjA5ODExMn0.1cUxjDedE2BxPBpQ8hMAj2jZC33ANmOLlu_AlrHXMns	2025-09-01 05:01:52.678136+00	t			2025-08-25 05:01:52.678143+00
046b7c86-6ae3-4a5b-aaa7-939162430a4c	2025-08-25 05:04:33.087645+00	2025-08-25 05:04:33.087645+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440302	94431144-b69b-448c-8118-de32d8a40ea1	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDIiLCJleHAiOjE3NTY3MDMwNzMsImlhdCI6MTc1NjA5ODI3M30.CVNyO6QXhk422xycobRx1bAXsBwtCwlNqzMFyNivUsM	2025-09-01 05:04:33.087272+00	t			2025-08-25 05:04:33.08728+00
2cce5172-1231-4627-aaf0-0eb9fb23e5d3	2025-08-25 05:29:07.925265+00	2025-08-25 05:29:07.925265+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	e79fdd99-7f22-4ad4-88e7-14da051e531a	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDQ1NDcsImlhdCI6MTc1NjA5OTc0N30.O_W0co5AvV7mALcfjIua5py0CDS0L-PK35pQwKnpCuc	2025-09-01 05:29:07.924862+00	t			2025-08-25 05:29:07.924869+00
9c8232d1-81c0-4ce5-af6b-44bf93c979d3	2025-08-25 05:36:24.534743+00	2025-08-25 05:36:24.534743+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c2d2b227-5e07-4ec5-922f-e6f7b3d1d6bc	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDQ5ODQsImlhdCI6MTc1NjEwMDE4NH0.YIT2TYI6Gnx7MVmMgB92giFVDEcMO6IJUHOVgRidPms	2025-09-01 05:36:24.534275+00	t			2025-08-25 05:36:24.534305+00
57adf60a-e915-4f6f-aaf2-ac9ed0df22c6	2025-08-25 05:47:48.87303+00	2025-08-25 05:47:48.87303+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	1f1a575d-f1bb-449a-925f-586b4f5ba1f0	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDU2NjgsImlhdCI6MTc1NjEwMDg2OH0.VYZEy56e4JfNsttou5dBc1ibhloQdzacdwvFqLhHev0	2025-09-01 05:47:48.872641+00	t			2025-08-25 05:47:48.872649+00
17647048-b608-4389-88ac-d38a775cb260	2025-08-25 06:46:07.471269+00	2025-08-25 06:46:07.471269+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	a75f9f05-e95e-4995-9a41-0225b0310735	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDkxNjcsImlhdCI6MTc1NjEwNDM2N30.LF8ZCmuihlCucdz5AxCyl6YrdJJIaL--UzKfF2sVqWk	2025-09-01 06:46:07.470913+00	t			2025-08-25 06:46:07.470919+00
de221440-e785-4815-8467-0ca2d57fcae7	2025-08-25 06:51:57.285051+00	2025-08-25 06:51:57.285051+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	724a6f68-08c0-4353-a02d-7bb78c92a125	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MDk1MTcsImlhdCI6MTc1NjEwNDcxN30.9E4lju2lrcerOc80wYtL3HUq4Br1y1lb7ktoq231cY0	2025-09-01 06:51:57.284629+00	t			2025-08-25 06:51:57.284636+00
5191f588-c933-4b52-9304-6b46d88d69df	2025-08-25 07:48:26.859214+00	2025-08-25 07:48:26.859214+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	867b52a1-e7a1-4821-a1ce-46432d14870f	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MTI5MDYsImlhdCI6MTc1NjEwODEwNn0.dX8QZV1JrkwY2vFLoZCL0uhxUtVEdvX21WS7l-weaBc	2025-09-01 07:48:26.858773+00	t			2025-08-25 07:48:26.858783+00
1c047c61-59b7-4d6f-9925-15592d6d2500	2025-08-25 07:55:13.979017+00	2025-08-25 07:55:13.979017+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	49beb159-34d4-455a-b04d-8d350f9687ae	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MTMzMTMsImlhdCI6MTc1NjEwODUxM30.CfHOGDG-K1gr780C2IJD0b5wxyUaR0RnSe3KyU2eX4A	2025-09-01 07:55:13.97857+00	t			2025-08-25 07:55:13.978577+00
b6d9693b-3af3-4149-bef1-71d16b870196	2025-08-25 14:31:27.664265+00	2025-08-25 14:31:27.664265+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	90d0c21b-d8f4-4509-8808-657d83a50b6e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3MzcwODcsImlhdCI6MTc1NjEzMjI4N30.G0lQR1-lkgyzZTm7dpKgyybJyfP27Trpt3U6mgswUPA	2025-09-01 14:31:27.663682+00	t			2025-08-25 14:31:27.663693+00
bcd4169e-b164-4b03-8323-a6113ed7bdec	2025-08-25 15:45:22.223964+00	2025-08-25 15:45:22.223964+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	956afea5-7971-4f31-a6a9-545f557c6229	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NDE1MjIsImlhdCI6MTc1NjEzNjcyMn0.NreygMLkrsP57-wOqIw_bXmJgzef6pWYuOwetAeZUZ4	2025-09-01 15:45:22.223534+00	t			2025-08-25 15:45:22.223544+00
0f94b38d-f156-40f2-a11f-5d1f8c69877c	2025-08-25 15:50:12.15432+00	2025-08-25 15:50:12.15432+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	9cbcb25f-b953-417c-bc1d-3c5b7973fecd	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NDE4MTIsImlhdCI6MTc1NjEzNzAxMn0.rVjitpCgOmuTOO3aMkZ79Q-0rGlfWwwor8_QF3c50cw	2025-09-01 15:50:12.153802+00	t			2025-08-25 15:50:12.153808+00
1705e135-060b-48b8-97ce-96d18e7289ab	2025-08-25 16:22:55.392254+00	2025-08-25 16:22:55.392254+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	097b4f46-d825-4c74-9561-ad08c9d7653f	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NDM3NzUsImlhdCI6MTc1NjEzODk3NX0.Y22qcTSps0o9bBxoMLB-769NApULfwIhhDXJQ9e37oo	2025-09-01 16:22:55.391921+00	t			2025-08-25 16:22:55.391921+00
1f3154a0-b375-4baa-8fe1-d8b03ef32333	2025-08-25 17:52:24.931602+00	2025-08-25 17:52:24.931602+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	56825967-cafe-4252-b1ad-3b98f909f6c5	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NDkxNDQsImlhdCI6MTc1NjE0NDM0NH0.zKfMh_PEW5tenINmx5MMhJR3Ojk74gFi2IMn3TrP83c	2025-09-01 17:52:24.93127+00	t			2025-08-25 17:52:24.931277+00
3c40b5e8-2669-4135-bfeb-fbe8eb3afbd2	2025-08-25 18:12:46.464773+00	2025-08-25 18:12:46.464773+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	36c7cd56-ebec-4886-8ca9-4946887d183e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTAzNjYsImlhdCI6MTc1NjE0NTU2Nn0.0nzLgMMnGtE7URHvhCjZXQuudD7-Prgho5M79kJjysw	2025-09-01 18:12:46.464443+00	t			2025-08-25 18:12:46.464453+00
b425a21d-7fbb-43cc-bfeb-591114b4f44d	2025-08-25 18:41:22.05426+00	2025-08-25 18:41:22.05426+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	33f202b2-505c-4580-92f3-0b96a0347fca	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTIwODIsImlhdCI6MTc1NjE0NzI4Mn0.PTVaY0Do6NXdzmb6qPNb125KH-4wqn-1Kis-94sJFiY	2025-09-01 18:41:22.053872+00	t			2025-08-25 18:41:22.053881+00
a5b7dbed-9126-4a04-b2f8-2f54a338b778	2025-08-25 19:21:48.399869+00	2025-08-25 19:21:48.399869+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	09cdfbfa-5658-4b96-873a-271d4f2c1064	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTQ1MDgsImlhdCI6MTc1NjE0OTcwOH0.xQ1JUNbnmre39Sejc7TItz1bUWYF3ZHlT7GQ6WnZQ-E	2025-09-01 19:21:48.399548+00	t			2025-08-25 19:21:48.399555+00
a046b17e-773e-4fbb-b4c0-0367c742d4f8	2025-08-25 19:38:19.632528+00	2025-08-25 19:38:19.632528+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c0a1b9c3-a1e8-4a43-819b-30a5e7495c4d	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU0OTksImlhdCI6MTc1NjE1MDY5OX0.Vy3RHRznD7uCKgjRvpVn9x0UqA2AvI90GGxJt_XCQZc	2025-09-01 19:38:19.632187+00	t			2025-08-25 19:38:19.632196+00
ca2ed325-e0d2-44c2-b50e-a86d87796e9f	2025-08-25 19:38:19.635448+00	2025-08-25 19:38:19.635448+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c7f59e9d-bf2b-436c-bcc6-6f8dc9fc56a6	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU0OTksImlhdCI6MTc1NjE1MDY5OX0.Vy3RHRznD7uCKgjRvpVn9x0UqA2AvI90GGxJt_XCQZc	2025-09-01 19:38:19.63527+00	t			2025-08-25 19:38:19.635271+00
673f9df4-99f8-4136-8c94-c04be79cbc7c	2025-08-25 19:38:19.641709+00	2025-08-25 19:38:19.641709+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	396cb65d-d8f8-4b0e-9526-01f33fbafdb6	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU0OTksImlhdCI6MTc1NjE1MDY5OX0.Vy3RHRznD7uCKgjRvpVn9x0UqA2AvI90GGxJt_XCQZc	2025-09-01 19:38:19.641557+00	t			2025-08-25 19:38:19.641557+00
74c278cc-d92f-4a32-8d57-f667150ba397	2025-08-25 19:38:19.642561+00	2025-08-25 19:38:19.642561+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	230ab868-1838-4560-9c5f-abe5b7bcd790	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU0OTksImlhdCI6MTc1NjE1MDY5OX0.Vy3RHRznD7uCKgjRvpVn9x0UqA2AvI90GGxJt_XCQZc	2025-09-01 19:38:19.642453+00	t			2025-08-25 19:38:19.642454+00
5140e760-81b2-4614-97d4-92f7ff00aee3	2025-08-25 19:38:21.817456+00	2025-08-25 19:38:21.817456+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	0a23257e-04ed-4a65-b104-821a191ce8bf	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MDEsImlhdCI6MTc1NjE1MDcwMX0.Tu25L6MFn9KQUNm77WNhr6t_7tUtKGi-N4eY4ooxGGw	2025-09-01 19:38:21.817107+00	t			2025-08-25 19:38:21.817107+00
b2b1e495-b6a1-41ee-88b1-5e4103c6d49c	2025-08-25 19:38:32.974084+00	2025-08-25 19:38:32.974084+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	aad1746b-4abb-4d36-8493-8b36ea5b7bb7	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MTIsImlhdCI6MTc1NjE1MDcxMn0.sBlbOnPhyf-toDpAF3JwtvaVGwNPy3ZgitwacWG5YWM	2025-09-01 19:38:32.973482+00	t			2025-08-25 19:38:32.973488+00
97ca1542-a96c-4520-adc7-32854ed78dfd	2025-08-25 19:38:33.380968+00	2025-08-25 19:38:33.380968+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	3e3fd286-3b80-4305-80e2-dec3195b941b	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MTMsImlhdCI6MTc1NjE1MDcxM30.yxQWoK51JgCrCPiu9RFDRzrOI9vFs3PMb0alPcmfRbg	2025-09-01 19:38:33.380642+00	t			2025-08-25 19:38:33.380643+00
5179f2b0-db97-4f8b-bb0c-07777d0f6dd9	2025-08-25 19:38:33.865827+00	2025-08-25 19:38:33.865827+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	dbbac28f-b956-4df8-9ba9-6f233fc10237	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MTMsImlhdCI6MTc1NjE1MDcxM30.yxQWoK51JgCrCPiu9RFDRzrOI9vFs3PMb0alPcmfRbg	2025-09-01 19:38:33.865456+00	t			2025-08-25 19:38:33.865457+00
4c208e95-c515-4fdf-b241-33752881dfb4	2025-08-25 19:38:46.771686+00	2025-08-25 19:38:46.771686+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	31ed7012-d5f3-4d5a-9b83-1f82670808f0	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MjYsImlhdCI6MTc1NjE1MDcyNn0.j5bgHe_iRPa-7LdaNHSUMYpjanet9V0y8bloPhkLr_g	2025-09-01 19:38:46.771221+00	t			2025-08-25 19:38:46.771231+00
966c6ca6-73cd-47e6-bff5-1d2e289e673c	2025-08-25 19:38:46.772708+00	2025-08-25 19:38:46.772708+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	888b3ace-f65b-4bc8-858d-3d4fc4445515	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MjYsImlhdCI6MTc1NjE1MDcyNn0.j5bgHe_iRPa-7LdaNHSUMYpjanet9V0y8bloPhkLr_g	2025-09-01 19:38:46.772423+00	t			2025-08-25 19:38:46.772423+00
f1062edc-df71-48b6-873f-6937828b808b	2025-08-25 19:38:46.774254+00	2025-08-25 19:38:46.774254+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	75159ded-f2fb-482e-8d65-b43e06974d4c	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MjYsImlhdCI6MTc1NjE1MDcyNn0.j5bgHe_iRPa-7LdaNHSUMYpjanet9V0y8bloPhkLr_g	2025-09-01 19:38:46.774092+00	t			2025-08-25 19:38:46.774093+00
c1b19bde-9d99-4aa7-b48f-8d9d7484f370	2025-08-25 19:38:50.538123+00	2025-08-25 19:38:50.538123+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	0b81d29b-ee3b-4a51-9ada-7c78fd3e880d	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MzAsImlhdCI6MTc1NjE1MDczMH0.eQBcZL8UdDOSCRujoJVls3WNd-iB4H9uvVos4klkNAU	2025-09-01 19:38:50.537783+00	t			2025-08-25 19:38:50.537783+00
6014d76d-d52d-4d9a-bd28-1ee362da86f4	2025-08-25 19:38:51.170071+00	2025-08-25 19:38:51.170071+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	67d23918-42cd-4f32-89ce-e149fbbaee01	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MzEsImlhdCI6MTc1NjE1MDczMX0.pdUFHnEYAQGDWTk_jONzm6KGcdCs_O4Chez29kEDcZs	2025-09-01 19:38:51.169654+00	t			2025-08-25 19:38:51.169657+00
cb7951df-d8e0-4b08-b691-9bc30f486235	2025-08-25 19:38:59.730849+00	2025-08-25 19:38:59.730849+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	bffc9da1-0d7d-4e6e-be04-5a7970e5f56e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1MzksImlhdCI6MTc1NjE1MDczOX0.DwJnGXZE0SU9sit29Ob2sFTGMvZFfbJwIc0M23ohhrU	2025-09-01 19:38:59.730582+00	t			2025-08-25 19:38:59.730582+00
393e6f79-b49a-4c05-956b-822bc443cd81	2025-08-25 19:39:01.551176+00	2025-08-25 19:39:01.551176+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	f91ab49c-11fd-40b6-8559-6be73dcfb195	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NDEsImlhdCI6MTc1NjE1MDc0MX0.Kl8DgNXARpP1Pieh-fCnes6_G8iFqYtBMo5dX9FMg7s	2025-09-01 19:39:01.550861+00	t			2025-08-25 19:39:01.550862+00
94fe1f0b-ed68-42b2-970c-363cfccf453c	2025-08-25 19:39:02.28422+00	2025-08-25 19:39:02.28422+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	7ae5251b-185f-46e3-bd63-6243768ce1d4	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NDIsImlhdCI6MTc1NjE1MDc0Mn0.7Z5WkyeGvWMYwoMS-mUBJqeULVSH-8DzLANRA23UGIM	2025-09-01 19:39:02.283852+00	t			2025-08-25 19:39:02.283855+00
05b448ac-e53a-4f28-93ba-31e78ee515d4	2025-08-25 19:39:03.533967+00	2025-08-25 19:39:03.533967+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	8abc0788-d1f6-4a1e-b2ac-8729b276c9c0	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NDMsImlhdCI6MTc1NjE1MDc0M30.wkT-QF54tnVdSgn1C40xnYN4F3atAMz7HjXZpy0cUCQ	2025-09-01 19:39:03.533675+00	t			2025-08-25 19:39:03.533676+00
3b9006b1-18fa-4683-bb7c-ad64296003de	2025-08-25 19:39:12.412552+00	2025-08-25 19:39:12.412552+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	bcdfc4a0-3a48-4e55-a562-3ac9a2c81555	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NTIsImlhdCI6MTc1NjE1MDc1Mn0.rae1m4b4eK6MGg3PQAFQvALexq5lPKBt7C4AeOo7eas	2025-09-01 19:39:12.412032+00	t			2025-08-25 19:39:12.412038+00
e82cb008-d0dc-49ea-9d38-b698994d873a	2025-08-25 19:39:14.340747+00	2025-08-25 19:39:14.340747+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	0fe40c3d-7b3f-495a-ba8a-aa36cd5116f3	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NTQsImlhdCI6MTc1NjE1MDc1NH0.Mhe8jt45MtwHcW1STJT-SvriHThU01WOH5fya1e7tZs	2025-09-01 19:39:14.340316+00	t			2025-08-25 19:39:14.340317+00
584a29f5-4075-4ba5-a714-77e2b3a0bde4	2025-08-25 19:39:14.923796+00	2025-08-25 19:39:14.923796+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	bd7868ce-21c7-45af-bfd6-5ec44be20ed7	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU1NTQsImlhdCI6MTc1NjE1MDc1NH0.Mhe8jt45MtwHcW1STJT-SvriHThU01WOH5fya1e7tZs	2025-09-01 19:39:14.923429+00	t			2025-08-25 19:39:14.92343+00
e0265bab-c02a-40fb-b412-c9a0903da809	2025-08-25 19:46:22.609073+00	2025-08-25 19:46:22.609073+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	696cff2e-adcd-4b8b-9b91-5c30bb5d502e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTU5ODIsImlhdCI6MTc1NjE1MTE4Mn0.6XFTrwdEOWEFdGe4xQfO9nieqO1i6Hr1RcrunLgeO5Q	2025-09-01 19:46:22.60874+00	t			2025-08-25 19:46:22.608747+00
663a337b-19f1-47d9-80b0-68cb209b2379	2025-08-25 19:54:06.758822+00	2025-08-25 19:54:06.758822+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	cc7692ef-8a4f-4a31-a9c9-d8bdced9e398	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NDYsImlhdCI6MTc1NjE1MTY0Nn0.NAHKqCK4tCqZg4NXVUblvUAsCFvyYk-AFVNwLILCwdU	2025-09-01 19:54:06.758344+00	t			2025-08-25 19:54:06.758351+00
12fab1f4-cac8-40ec-a9c0-3f9d33a801ae	2025-08-25 19:54:06.783263+00	2025-08-25 19:54:06.783263+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d7ff9af4-ea85-49df-83c1-692b827d038a	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NDYsImlhdCI6MTc1NjE1MTY0Nn0.NAHKqCK4tCqZg4NXVUblvUAsCFvyYk-AFVNwLILCwdU	2025-09-01 19:54:06.782033+00	t			2025-08-25 19:54:06.782034+00
09e7a2ce-8662-4d91-b802-cc59f853acdb	2025-08-25 19:54:06.904507+00	2025-08-25 19:54:06.904507+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	7a1eed8c-1f3e-4035-9350-17198a533f4b	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NDYsImlhdCI6MTc1NjE1MTY0Nn0.NAHKqCK4tCqZg4NXVUblvUAsCFvyYk-AFVNwLILCwdU	2025-09-01 19:54:06.903506+00	t			2025-08-25 19:54:06.903527+00
254a3710-87dc-4bf0-8561-faddce2c07dd	2025-08-25 19:54:06.981653+00	2025-08-25 19:54:06.981653+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	0d341423-97c6-42e9-99b7-9161fa7d9016	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NDYsImlhdCI6MTc1NjE1MTY0Nn0.NAHKqCK4tCqZg4NXVUblvUAsCFvyYk-AFVNwLILCwdU	2025-09-01 19:54:06.980854+00	t			2025-08-25 19:54:06.980854+00
c74ad915-09cd-4b07-aa3b-d233023c9943	2025-08-25 19:54:08.530291+00	2025-08-25 19:54:08.530291+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	b8b1cea9-3d42-45d3-a0a5-e626f48f18c4	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NDgsImlhdCI6MTc1NjE1MTY0OH0.84Qvyl3xwR6BUenylyFdsSgH4HLqG4WXKmFTLxj7D1E	2025-09-01 19:54:08.529025+00	t			2025-08-25 19:54:08.529026+00
0db39295-772b-4154-a51c-ee86172b6153	2025-08-25 19:54:11.697064+00	2025-08-25 19:54:11.697064+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	8d798c45-704d-4ca6-b0ca-c05fabea8d78	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NTEsImlhdCI6MTc1NjE1MTY1MX0.xmBqbsZPUntibYYj1VYHv4l1eWQpqgOaQETZDM7Oa90	2025-09-01 19:54:11.696498+00	t			2025-08-25 19:54:11.696506+00
e98bbfe1-71a7-4755-9377-868fc2d119f4	2025-08-25 19:54:12.638762+00	2025-08-25 19:54:12.638762+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	8be1a76e-da30-4cda-be88-be8c0e9c75dd	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NTIsImlhdCI6MTc1NjE1MTY1Mn0.r8Waf45hJg4nt5Njk2OLqfIyCVJ6fzxb28C8ppO0AnM	2025-09-01 19:54:12.637652+00	t			2025-08-25 19:54:12.637652+00
ddab1535-90f2-46d5-b492-937c318251fa	2025-08-25 19:54:13.861981+00	2025-08-25 19:54:13.861981+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	60509e70-8d7a-48b4-a61d-c2414a1e7811	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NTMsImlhdCI6MTc1NjE1MTY1M30.Wilti4tO_XhWOV-GMY5uC7geHKMcTJvvIgRZtk-e8mU	2025-09-01 19:54:13.861379+00	t			2025-08-25 19:54:13.861385+00
578c542c-6e65-4ad8-84ca-b9ee4878e204	2025-08-25 19:54:37.01282+00	2025-08-25 19:54:37.01282+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	09cc1be8-72d7-411f-8fc5-9eaa23ad0b34	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NzcsImlhdCI6MTc1NjE1MTY3N30.gush0lYqhfgZgp666DJTS30xyxWpJ0IEHGtsATtiJFg	2025-09-01 19:54:37.012273+00	t			2025-08-25 19:54:37.012279+00
7a9c7644-5f4c-45f4-9239-16880addf98e	2025-08-25 19:54:37.015565+00	2025-08-25 19:54:37.015565+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	deab2a17-e2dc-47ca-b209-dce23e6b66e4	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NzcsImlhdCI6MTc1NjE1MTY3N30.gush0lYqhfgZgp666DJTS30xyxWpJ0IEHGtsATtiJFg	2025-09-01 19:54:37.015367+00	t			2025-08-25 19:54:37.015368+00
74fe456f-ebb4-4b56-ae55-e744495b5f83	2025-08-25 19:54:37.284406+00	2025-08-25 19:54:37.284406+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	b3c774a4-b161-47dc-868a-340fa866a187	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NzcsImlhdCI6MTc1NjE1MTY3N30.gush0lYqhfgZgp666DJTS30xyxWpJ0IEHGtsATtiJFg	2025-09-01 19:54:37.284059+00	t			2025-08-25 19:54:37.28406+00
8868554d-8bd4-4b8b-9b67-b6b54afa78e8	2025-08-25 19:54:38.651532+00	2025-08-25 19:54:38.651532+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	5dee8d47-57e3-493c-8a56-7bfa9e7ae236	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0NzgsImlhdCI6MTc1NjE1MTY3OH0.YzJmqbiGb9NK3W2NR-d4IjewBA-tHeFGpjL0qc1saeQ	2025-09-01 19:54:38.651091+00	t			2025-08-25 19:54:38.651092+00
b23e32e3-5bc2-442a-9f19-3103bf5e2e06	2025-08-25 19:54:42.751767+00	2025-08-25 19:54:42.751767+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	f561f4a6-a802-4dc6-b875-d986709ea8cc	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0ODIsImlhdCI6MTc1NjE1MTY4Mn0.ylOL8rgPqpUC4UGn4rbGu_l14diPgGJEd_2RTthKqtA	2025-09-01 19:54:42.751219+00	t			2025-08-25 19:54:42.751225+00
49d12b62-fa9d-40ef-97fa-d16acc3171c9	2025-08-25 19:54:44.934668+00	2025-08-25 19:54:44.934668+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	2a4b5bb5-16ea-45ef-8b83-5a6d735440f8	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY0ODQsImlhdCI6MTc1NjE1MTY4NH0.ObnGv1TJLrNgRD8mzOUq3OhJyMk4TLeAAKpT7GOaLxo	2025-09-01 19:54:44.934392+00	t			2025-08-25 19:54:44.934393+00
adcc1fe1-e01e-41e5-b779-2135884ab65a	2025-08-25 19:55:07.288511+00	2025-08-25 19:55:07.288511+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	6a80b66e-75b0-48ec-ae38-d8fc8b217d12	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MDcsImlhdCI6MTc1NjE1MTcwN30.4EiSUK1kB3g8eS4Ic8G8b4aPmWWhMR2vCtnYibP-SjQ	2025-09-01 19:55:07.287637+00	t			2025-08-25 19:55:07.287644+00
21ab5ff1-4b80-47be-a44a-2e22696b536d	2025-08-25 19:55:09.83395+00	2025-08-25 19:55:09.83395+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d929bf75-17ce-4ce0-b942-a6acbc8341f7	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MDksImlhdCI6MTc1NjE1MTcwOX0.1qguVbXWSgOpq1_-ha1Y6NAewQXIodPO2m0qe8GKb2A	2025-09-01 19:55:09.833686+00	t			2025-08-25 19:55:09.833686+00
9e10b161-e727-4cf1-bb01-17b900eb7fee	2025-08-25 20:37:06.394872+00	2025-08-25 20:37:06.394872+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	ffd7df9d-a556-4f85-8720-4b56a35649d5	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTkwMjYsImlhdCI6MTc1NjE1NDIyNn0.7V4DHdlOYLSwTOKUHdSqBUTOqs5eHOStw6fYKhF-aGo	2025-09-01 20:37:06.394386+00	t			2025-08-25 20:37:06.394397+00
758a25aa-e743-4c94-b0c6-62c4a6f0acb4	2025-08-25 19:55:07.372579+00	2025-08-25 19:55:07.372579+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c324674a-b9a0-4213-a9e7-bb441529d884	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MDcsImlhdCI6MTc1NjE1MTcwN30.4EiSUK1kB3g8eS4Ic8G8b4aPmWWhMR2vCtnYibP-SjQ	2025-09-01 19:55:07.372189+00	t			2025-08-25 19:55:07.37219+00
ec23b585-f93d-4563-bb4e-1254907a11d3	2025-08-25 19:55:09.833586+00	2025-08-25 19:55:09.833586+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	57329164-d21c-4fb6-8fc5-06a57130466b	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MDksImlhdCI6MTc1NjE1MTcwOX0.1qguVbXWSgOpq1_-ha1Y6NAewQXIodPO2m0qe8GKb2A	2025-09-01 19:55:09.833313+00	t			2025-08-25 19:55:09.833314+00
4da5a006-cf2e-4594-9b0e-446fa5c7a80c	2025-08-25 19:55:13.21578+00	2025-08-25 19:55:13.21578+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	f5e6f804-aa6b-454d-92b7-c4532fb73a34	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MTMsImlhdCI6MTc1NjE1MTcxM30.AcndZ9OJXAcU-nMkTlzC-4iFcfO7A4Ul1nrKoqyRxJ4	2025-09-01 19:55:13.215284+00	t			2025-08-25 19:55:13.215289+00
36d01fa3-76ac-4e9b-b760-8e18da37c9da	2025-08-25 19:55:14.502107+00	2025-08-25 19:55:14.502107+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	9d8d5818-fd03-4544-b611-119258e82a9e	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY1MTQsImlhdCI6MTc1NjE1MTcxNH0.bawmURVw88bG7QYMlp-TJB0pwk9zyVxtqvKVhwhrZgc	2025-09-01 19:55:14.501723+00	t			2025-08-25 19:55:14.501724+00
181ca232-428d-4092-bccb-0833f8d54e83	2025-08-25 19:59:21.226769+00	2025-08-25 19:59:21.226769+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	2852a1fc-152f-4bb7-ac95-7c84361eded8	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY3NjEsImlhdCI6MTc1NjE1MTk2MX0.j3Rn50EZEp6BcIKUWWC5pKNb-09MCBvhveNc1lJgiE0	2025-09-01 19:59:21.226292+00	t			2025-08-25 19:59:21.226298+00
1ed3deb4-23ee-4a1b-a9f9-d67ce729f947	2025-08-25 20:01:56.096597+00	2025-08-25 20:01:56.096597+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	7e569b02-f362-407e-b2f1-65d4ce15dff9	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTY5MTYsImlhdCI6MTc1NjE1MjExNn0.vv1U8AVelqeexJfpFRs4O6-qjC6a8LSsXGBt3RTdB0I	2025-09-01 20:01:56.095778+00	t			2025-08-25 20:01:56.096019+00
bb994c61-b50f-407f-bcee-192814928eb7	2025-08-25 20:29:22.017258+00	2025-08-25 20:29:22.017258+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	393b4b14-eb54-490a-8bb1-d1ca4ad29bfe	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTg1NjIsImlhdCI6MTc1NjE1Mzc2Mn0.0eqRWuvc7PfZFOPMVTAavmSHsnPW0LwwPGpydy8iPVo	2025-09-01 20:29:22.016763+00	t			2025-08-25 20:29:22.01677+00
a3e3aca0-76a3-4d66-95cd-ad11f0a48288	2025-08-25 20:32:13.687586+00	2025-08-25 20:32:13.687586+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	e41a1b37-65a6-4396-9945-536852cd1680	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTg3MzMsImlhdCI6MTc1NjE1MzkzM30.VbvZAqeUNOTm2o3kwXUV5Juco2kL7KjI3lfIiHqxmbE	2025-09-01 20:32:13.687145+00	t			2025-08-25 20:32:13.687151+00
52460871-0d7b-4f1f-9db7-a568832194a0	2025-08-25 20:34:45.101839+00	2025-08-25 20:34:45.101839+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	9931a382-3f4b-4884-84f6-9fc458890d73	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTg4ODUsImlhdCI6MTc1NjE1NDA4NX0.h6coWObwS_YA3SUOtodABjOzgNFmzhyDriJAoZO2tBE	2025-09-01 20:34:45.101421+00	t			2025-08-25 20:34:45.101434+00
d34f5248-9bfd-44ee-ab79-d23eaa27a037	2025-08-25 20:40:03.513808+00	2025-08-25 20:40:03.513808+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d21bcaf7-f4a5-40ca-b41d-cd4844c56f28	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTkyMDMsImlhdCI6MTc1NjE1NDQwM30.7AclWJO7Ltjm7jtWqFCiqupahAmYQdj2Ao0yMFJx1ck	2025-09-01 20:40:03.512947+00	t			2025-08-25 20:40:03.512955+00
b4e89908-9c12-4c9a-b0eb-41b9d67609b5	2025-08-25 20:41:37.141108+00	2025-08-25 20:41:37.141108+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d467a34d-2006-4949-bcb3-e47c00a99252	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTkyOTcsImlhdCI6MTc1NjE1NDQ5N30.H7ZIfWIoxJ6bV9bkuvFVLeiNVCx_kWPsZoOgDIp2APs	2025-09-01 20:41:37.140801+00	t			2025-08-25 20:41:37.140811+00
3e068d5c-b45e-40e8-9ea1-2de8bd439344	2025-08-25 20:46:37.939423+00	2025-08-25 20:46:37.939423+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	43d6e50d-7963-47ac-bb0e-a8c9ef2a95e4	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NTk1OTcsImlhdCI6MTc1NjE1NDc5N30.SUMTgtshGqJ1JE3gpRh4d7UlItpinAJ40WhfgRoRe2I	2025-09-01 20:46:37.93898+00	t			2025-08-25 20:46:37.938988+00
7b8f9d2b-710d-47da-b29a-8ed1b732f55b	2025-08-25 21:25:48.603664+00	2025-08-25 21:25:48.603664+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	58751159-b406-4845-acc6-4d7b78bea2ff	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjE5NDgsImlhdCI6MTc1NjE1NzE0OH0.R_j-P110INOzA4nF8qNskRzRoTpzNcq_bTqOeSrRefc	2025-09-01 21:25:48.603236+00	t			2025-08-25 21:25:48.603243+00
5282328a-42eb-4218-a210-95125de4dbfa	2025-08-25 21:25:48.636312+00	2025-08-25 21:25:48.636312+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	4fb2b09b-1767-4922-8182-f399a18749fd	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjE5NDgsImlhdCI6MTc1NjE1NzE0OH0.R_j-P110INOzA4nF8qNskRzRoTpzNcq_bTqOeSrRefc	2025-09-01 21:25:48.635907+00	t			2025-08-25 21:25:48.635908+00
781b610a-116d-4ece-991a-6ccae7a6a45c	2025-08-25 21:25:48.670375+00	2025-08-25 21:25:48.670375+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	cfa96095-4822-4120-bb55-8f6d198ddee4	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjE5NDgsImlhdCI6MTc1NjE1NzE0OH0.R_j-P110INOzA4nF8qNskRzRoTpzNcq_bTqOeSrRefc	2025-09-01 21:25:48.670083+00	t			2025-08-25 21:25:48.670084+00
857c3a80-3980-4a61-95ad-048e403f8a47	2025-08-25 21:28:54.842375+00	2025-08-25 21:28:54.842375+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	ee7332ad-ace8-4d24-b53f-759cf50b2092	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjIxMzQsImlhdCI6MTc1NjE1NzMzNH0.0wbwwQ_hQyVZppBVv_s5hCBo5JXdsFn-9ZLKLHsP458	2025-09-01 21:28:54.841921+00	t			2025-08-25 21:28:54.841931+00
3d703950-eb67-44cb-851b-3385edbacea7	2025-08-25 21:31:29.106011+00	2025-08-25 21:31:29.106011+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	d30446d1-4c05-48a9-b9bf-de8bf6ab2dd3	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjIyODksImlhdCI6MTc1NjE1NzQ4OX0.tiht61epErqeldqPKY3-egTP0U7tLS0KmpJ4-IZUGNo	2025-09-01 21:31:29.105661+00	t			2025-08-25 21:31:29.105672+00
c88eee5e-8580-4007-a4fb-b4b180c04105	2025-08-25 21:34:16.26365+00	2025-08-25 21:34:16.26365+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	323d5ea6-fa39-494d-a275-a9126992c452	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI0NTYsImlhdCI6MTc1NjE1NzY1Nn0.jwnFK7_bkMQbOx5apnhvH662XFmqdIn1Ph9A04JFIzw	2025-09-01 21:34:16.263115+00	t			2025-08-25 21:34:16.263123+00
4183d2ac-2b08-4925-9096-07bc8e111c7c	2025-08-25 21:36:50.854013+00	2025-08-25 21:36:50.854013+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	99d3377d-5f0e-4f27-bd6f-1ddc4315082a	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI2MTAsImlhdCI6MTc1NjE1NzgxMH0.9tSB4R9z-ran9A0FxgwgQUGTt188wBZ5dAxtcjEYkSQ	2025-09-01 21:36:50.853596+00	t			2025-08-25 21:36:50.853603+00
aff9c3a0-9094-4fcf-b16a-a2894078a585	2025-08-25 21:39:15.649683+00	2025-08-25 21:39:15.649683+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	caaaa7d0-a077-40c1-a1e2-76c204807291	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI3NTUsImlhdCI6MTc1NjE1Nzk1NX0.whX0Y5kAgNrwHkxgKvVR8O0suiru7X3Wd3eHe9A3XFA	2025-09-01 21:39:15.649228+00	t			2025-08-25 21:39:15.649239+00
7174e8b7-9c32-4df3-a0e7-612e86dadefb	2025-08-25 21:39:29.335339+00	2025-08-25 21:39:29.335339+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	c89e8fbd-3f69-4a89-af49-b0298ad03317	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI3NjksImlhdCI6MTc1NjE1Nzk2OX0.GTd-P-4wnWNTO29R2SW_FYiRd9-9uIw6mihk8Zi_XSU	2025-09-01 21:39:29.334954+00	t			2025-08-25 21:39:29.334957+00
720fd7a3-2d29-4be7-9ba9-8bd32e6a9af8	2025-08-25 21:39:29.336418+00	2025-08-25 21:39:29.336418+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	9bf0b409-6c98-4dd2-bb7c-206515dc37ba	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI3NjksImlhdCI6MTc1NjE1Nzk2OX0.GTd-P-4wnWNTO29R2SW_FYiRd9-9uIw6mihk8Zi_XSU	2025-09-01 21:39:29.336238+00	t			2025-08-25 21:39:29.336238+00
c2dc624b-afbd-482e-b091-44643124b7c0	2025-08-25 21:39:29.440329+00	2025-08-25 21:39:29.440329+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	ecb2feef-cd4a-4ecf-a237-f8d9fe2dd1b5	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjI3NjksImlhdCI6MTc1NjE1Nzk2OX0.GTd-P-4wnWNTO29R2SW_FYiRd9-9uIw6mihk8Zi_XSU	2025-09-01 21:39:29.43999+00	t			2025-08-25 21:39:29.43999+00
29366963-5041-4db6-af41-24e02fd5ae36	2025-08-25 21:43:55.820427+00	2025-08-25 21:43:55.820427+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	8962bbd3-08d3-4cc5-8200-e9e6c0e2b655	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjMwMzUsImlhdCI6MTc1NjE1ODIzNX0.1Qvw0ydcsh7f908nJ_7cUst_h1iejuD0kUf7idqFUgc	2025-09-01 21:43:55.820143+00	t			2025-08-25 21:43:55.820149+00
390254c0-187c-4c06-b60d-44d448bcc379	2025-08-25 21:44:19.488046+00	2025-08-25 21:44:19.488046+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	0	550e8400-e29b-41d4-a716-446655440300	2092d1e1-37fb-420e-8d78-f44061c95430	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY3NjMwNTksImlhdCI6MTc1NjE1ODI1OX0.0mv-YUuE4J_vlsM3OZAkK93-caQItN_eUjclg4GrtlY	2025-09-01 21:44:19.487781+00	t			2025-08-25 21:44:19.487781+00
\.


--
-- Data for Name: owner_audit_logs; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_audit_logs (id, owner_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, session_id, performed_by, performed_at, tenant_id) FROM stdin;
\.


--
-- Data for Name: owner_bank_accounts; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_bank_accounts (id, owner_id, account_name, bank_name, account_number, iban, swift_code, branch_code, account_type, currency, is_primary, status, rib_document_id, verification_status, verified_at, verified_by, metadata, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: owner_communications; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_communications (id, owner_id, communication_type, direction, subject, content, status, related_entity_type, related_entity_id, attachments, sent_at, delivered_at, read_at, created_by, created_at) FROM stdin;
\.


--
-- Data for Name: owner_documents; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_documents (id, owner_id, document_type, document_category, document_name, file_path, file_size, mime_type, file_hash, is_verified, verified_by, verified_at, expiry_date, reminder_date, is_mandatory, metadata, created_at, created_by, updated_at) FROM stdin;
\.


--
-- Data for Name: owner_insurances; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_insurances (id, owner_id, property_id, insurance_type, insurance_company, policy_number, coverage_amount, premium_amount, premium_currency, payment_frequency, effective_date, expiry_date, renewal_date, auto_renew, status, policy_document_id, last_claim_date, total_claims_amount, notes, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: owner_statement_items; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_statement_items (id, statement_id, item_type, category, description, property_id, amount, quantity, unit_price, tax_amount, reference_number, transaction_date, created_at) FROM stdin;
\.


--
-- Data for Name: owner_statements; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owner_statements (id, owner_id, statement_number, statement_type, statement_period_start, statement_period_end, total_rent_collected, total_expenses, total_maintenance, total_taxes, commission_amount, previous_balance, adjustments, net_amount, currency, payment_status, payment_date, payment_method, transfer_reference, bank_account_id, property_ids, statement_document_id, transfer_order_id, prepared_by, prepared_at, reviewed_by, reviewed_at, approved_by, approved_at, notes, metadata, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: owners; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, manager_name, email, phone, profession, nationality, date_of_birth, place_of_birth, address_street, address_city, address_postal_code, address_country, tax_management_preference, default_commission_type, default_commission_value, status, verification_status, metadata, created_at, updated_at, created_by, updated_by, version) FROM stdin;
11111111-2222-3333-4444-555555555555	550e8400-e29b-41d4-a716-446655440001	legal_entity	\N	\N	Senegal Properties Ltd	Amadou Test Manager	amadou.test@example.com	+221771234999	\N	\N	\N	\N	Place de l'Independance, Plateau	Dakar	11000	Senegal	agency_managed	percentage	\N	active	pending	{}	2025-08-25 06:57:33.173991	2025-08-25 06:57:33.177818	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
550e8400-e29b-41d4-a716-446655440302	550e8400-e29b-41d4-a716-446655440001	natural_person	Amadou	Diop	\N	\N	amadou.diop@example.com	+221771234569	\N	\N	\N	\N	Rue 10 x 15, Medina	Dakar	10200	Senegal	agency_managed	percentage	\N	active	verified	{}	2025-08-25 06:58:19.789418	2025-08-25 06:58:19.7932	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
550e8400-e29b-41d4-a716-446655440303	550e8400-e29b-41d4-a716-446655440001	natural_person	Fatou	Sall	\N	\N	fatou.sall@example.com	+221771234570	\N	\N	\N	\N	Avenue Cheikh Anta Diop, Fann	Dakar	10700	Senegal	agency_managed	percentage	\N	active	verified	{}	2025-08-25 06:58:19.789418	2025-08-25 06:58:19.796086	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
550e8400-e29b-41d4-a716-446655440304	550e8400-e29b-41d4-a716-446655440001	natural_person	Ousmane	Ba	\N	\N	ousmane.ba@example.com	+221771234571	\N	\N	\N	\N	Boulevard du Centenaire, Almadies	Dakar	12000	Senegal	agency_managed	percentage	\N	active	verified	{}	2025-08-25 06:58:19.789418	2025-08-25 06:58:19.796494	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
8e84400c-6835-4b31-a22c-99a309778144	550e8400-e29b-41d4-a716-446655440001	natural_person	John	Doe			john.doe@mail.com	+2250707099999			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 16:24:57.688985	2025-08-25 16:24:57.688985	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
ae0378bc-9f07-4258-ab56-4d338df77caa	550e8400-e29b-41d4-a716-446655440001	legal_entity			Agire Group	Rene Kouame	rene.kouame@agire.com	+225123456789			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:16:34.666187	2025-08-25 17:16:34.666187	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
c7478327-88e5-4a3e-abc3-f60180270bd5	550e8400-e29b-41d4-a716-446655440001	natural_person	John	Doe			john.doe@example.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:17:21.602085	2025-08-25 17:17:21.602085	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
82a347b9-fb6c-45ad-8681-9ca22bbdb5f2	550e8400-e29b-41d4-a716-446655440001	natural_person	Jane	Doe			jane.doe@gold.me	+2250707099999			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:20:57.406634	2025-08-25 17:20:57.406634	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
0da241df-2ec7-4f76-8936-7c1eb5de93bd	550e8400-e29b-41d4-a716-446655440001	legal_entity			EthosCloud LLC	John Smith	jsmith@mail.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:27:26.247239	2025-08-25 17:27:26.247239	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
ee5c0e10-4dfa-4585-ae03-1461e6f71882	550e8400-e29b-41d4-a716-446655440001	natural_person	Rita	Marley			rita.marley@jam.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:28:36.782253	2025-08-25 17:28:36.782253	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
f8986d3d-7e0f-475b-bb13-690b8fe6638b	550e8400-e29b-41d4-a716-446655440001	natural_person	Test	User			test.user@example.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:49:01.332788	2025-08-25 17:49:01.332788	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
4dc19b5b-2cb9-4071-b31e-c7ef57ad0b94	550e8400-e29b-41d4-a716-446655440001	natural_person	Aretha	Franklin			afranklin@motown.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:51:30.539006	2025-08-25 17:51:30.539006	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
bc655975-2aaa-46e4-898a-76fa8955afc8	550e8400-e29b-41d4-a716-446655440001	natural_person	Bob	Marley			bmarley@wailers.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:53:04.240027	2025-08-25 17:53:04.240027	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
72a37c34-682e-4373-b283-d82b89f8eeed	550e8400-e29b-41d4-a716-446655440001	legal_entity			Mahi Tech LLC	Paul Jain	pjain@mahi.com	+1234567890			\N						self_managed	percentage	0.00	active	pending	{}	2025-08-25 17:54:40.578121	2025-08-25 17:54:40.578121	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	0
\.


--
-- Data for Name: property_owners; Type: TABLE DATA; Schema: owner; Owner: maggi_user
--

COPY owner.property_owners (id, property_id, owner_id, ownership_percentage, commission_type, commission_value, management_start_date, management_end_date, management_agreement_id, mandate_document_id, status, notes, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: properties; Type: TABLE DATA; Schema: property; Owner: maggi_user
--

COPY property.properties (id, created_at, updated_at, created_by, updated_by, tenant_id, version, title, description, property_type, property_status, address, neighborhood, city, region, country, latitude, longitude, total_area, living_area, land_area, bedrooms, bathrooms, floors, parking_spaces, year_built, condition, furnishing, features, utilities_electricity, utilities_water, utilities_gas, utilities_internet, utilities_cable_tv, utilities_waste_collection, owner_id, manager_id, purchase_price, current_value, title_deed_number, title_deed_date, land_certificate, tax_id, zoning_type, building_permit, compliance_status, legal_restrictions, last_inspection_at) FROM stdin;
550e8400-e29b-41d4-a716-446655440400	2025-06-26 03:03:03.825947+00	2025-08-20 03:03:03.825947+00	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440001	0	Villa Moderne Almadies	Magnifique villa moderne de 5 chambres avec piscine et jardin paysager située dans le quartier résidentiel des Almadies	house	available	\N	\N	Dakar	Dakar	Senegal	14.73920000	-17.48560000	450.00	\N	800.00	5	4	1	3	2020	excellent	fully_furnished	{"has_pool": true, "has_garden": true, "has_security": true}	t	t	f	t	f	t	550e8400-e29b-41d4-a716-446655440302	550e8400-e29b-41d4-a716-446655440305	{"amount": 35000000000, "currency": "XOF"}	{"amount": 38000000000, "currency": "XOF"}	\N	\N	\N	\N	\N	\N	\N	\N	\N
550e8400-e29b-41d4-a716-446655440401	2025-05-27 03:03:03.825947+00	2025-07-26 03:03:03.825947+00	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440001	0	Appartement Standing Plateau	Appartement moderne de 3 pièces au cœur du Plateau avec vue sur la mer	apartment	rented	\N	\N	Dakar	Dakar	Senegal	14.69280000	-17.44670000	120.00	\N	0.00	3	2	1	1	2018	excellent	semi_furnished	{"has_balcony": true, "has_elevator": true}	t	t	f	t	f	t	550e8400-e29b-41d4-a716-446655440303	550e8400-e29b-41d4-a716-446655440305	\N	{"amount": 9500000000, "currency": "XOF"}	\N	\N	\N	\N	\N	\N	\N	\N	\N
550e8400-e29b-41d4-a716-446655440403	2025-07-11 03:03:03.825947+00	2025-08-15 03:03:03.825947+00	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440001	0	Studio Moderne Mermoz	Studio équipé et meublé dans un quartier calme de Mermoz	apartment	available	\N	\N	Dakar	Dakar	Senegal	14.71670000	-17.48330000	45.00	\N	0.00	1	1	1	0	2019	good	fully_furnished	{"has_air_conditioning": true}	t	t	f	t	f	t	550e8400-e29b-41d4-a716-446655440302	550e8400-e29b-41d4-a716-446655440306	\N	{"amount": 3500000000, "currency": "XOF"}	\N	\N	\N	\N	\N	\N	\N	\N	\N
550e8400-e29b-41d4-a716-446655440404	2025-07-26 03:03:03.825947+00	2025-08-10 03:03:03.825947+00	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440001	0	Villa Bord de Mer Saly	Villa de vacances avec accès direct à la plage à Saly Portudal	house	available	\N	\N	Saly	Thiès	Senegal	14.28330000	-17.11670000	320.00	\N	600.00	4	3	1	2	2015	good	semi_furnished	{"has_garden": true, "beach_access": true}	t	t	f	f	f	t	550e8400-e29b-41d4-a716-446655440304	550e8400-e29b-41d4-a716-446655440306	{"amount": 18000000000, "currency": "XOF"}	{"amount": 22000000000, "currency": "XOF"}	\N	\N	\N	\N	\N	\N	\N	\N	\N
550e8400-e29b-41d4-a716-446655440405	2025-08-05 03:03:03.825947+00	2025-08-20 03:03:03.825947+00	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440001	0	Terrain Titre Foncier Sangalkam	Terrain viabilisé de 500m² avec titre foncier dans la nouvelle ville de Sangalkam	land	available	\N	\N	Sangalkam	Rufisque	Senegal	14.70000000	-17.25000000	500.00	\N	500.00	0	0	1	0	0	excellent	unfurnished	{"title_deed": true, "utilities_ready": true}	t	t	f	f	f	t	550e8400-e29b-41d4-a716-446655440304	550e8400-e29b-41d4-a716-446655440305	\N	{"amount": 4500000000, "currency": "XOF"}	\N	\N	\N	\N	\N	\N	\N	\N	\N
\.


--
-- Data for Name: property_documents; Type: TABLE DATA; Schema: property; Owner: maggi_user
--

COPY property.property_documents (id, created_at, updated_at, created_by, updated_by, tenant_id, version, property_id, document_type, title, file_name, file_size, mime_type, file_url, uploaded_by, uploaded_at, expires_at, is_verified, verified_by, verified_at) FROM stdin;
\.


--
-- Data for Name: property_images; Type: TABLE DATA; Schema: property; Owner: maggi_user
--

COPY property.property_images (id, created_at, updated_at, created_by, updated_by, tenant_id, version, property_id, image_type, title, description, file_name, file_size, image_url, thumbnail_url, width, height, is_primary, sort_order, uploaded_by, uploaded_at) FROM stdin;
\.


--
-- Data for Name: commissions; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.commissions (id, created_at, updated_at, created_by, updated_by, tenant_id, version, commission_number, agent_id, agent_name, transaction_id, base_amount, base_currency, commission_rate, commission_amount, commission_currency, status, status_history, calculated_at, due_date, paid_date, payment_id, payment_reference, metadata, notes) FROM stdin;
\.


--
-- Data for Name: invoice_items; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.invoice_items (id, created_at, updated_at, tenant_id, invoice_id, name, description, quantity, unit_price, unit_currency, line_total, line_currency, tax_rate, tax_amount, item_category, item_code, metadata) FROM stdin;
\.


--
-- Data for Name: invoices; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.invoices (id, created_at, updated_at, created_by, updated_by, tenant_id, version, invoice_number, external_id, title, description, currency, subtotal_amount, subtotal_currency, tax_amount, tax_currency, discount_amount, discount_currency, total_amount, total_currency, paid_amount, paid_currency, outstanding_amount, outstanding_currency, client_id, client_name, client_email, client_phone, client_street, client_city, client_state, client_country, client_postal_code, billing_street, billing_city, billing_state, billing_country, billing_postal_code, status, status_history, issue_date, due_date, sent_date, paid_date, cancelled_date, tax_rate, notes, terms_conditions, property_id, service_type, billing_period_start, billing_period_end, metadata) FROM stdin;
\.


--
-- Data for Name: payment_workflows; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.payment_workflows (id, created_at, updated_at, created_by, updated_by, tenant_id, version, workflow_id, payment_id, current_state, previous_state, state_history, workflow_type, steps_completed, total_steps, initiated_at, expires_at, completed_at, retry_count, max_retries, last_error, metadata, context) FROM stdin;
\.


--
-- Data for Name: payments; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.payments (id, created_at, updated_at, created_by, updated_by, tenant_id, version, payment_reference, external_reference, amount, currency, description, payment_method, payer_id, payer_name, payer_email, payer_phone, payee_id, payee_name, status, status_history, invoice_id, property_id, contract_id, initiated_at, processed_at, completed_at, expires_at, provider_id, provider_reference, provider_fee_amount, provider_fee_currency, processing_time, provider_data, compliance_checks, fraud_score, retry_count, max_retries, last_error, failure_reason, metadata, notes) FROM stdin;
\.


--
-- Data for Name: permissions; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.permissions (id, created_at, updated_at, created_by, updated_by, tenant_id, name, description, resource, action, scope) FROM stdin;
550e8400-e29b-41d4-a716-446655440100	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.create	Create new users	users	create	tenant
550e8400-e29b-41d4-a716-446655440101	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.read	View user information	users	read	tenant
550e8400-e29b-41d4-a716-446655440102	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.update	Update user information	users	update	tenant
550e8400-e29b-41d4-a716-446655440103	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.delete	Delete users	users	delete	tenant
550e8400-e29b-41d4-a716-446655440110	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.create	Create new properties	properties	create	tenant
550e8400-e29b-41d4-a716-446655440111	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.read	View property information	properties	read	tenant
550e8400-e29b-41d4-a716-446655440112	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.update	Update property information	properties	update	tenant
550e8400-e29b-41d4-a716-446655440113	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.delete	Delete properties	properties	delete	tenant
550e8400-e29b-41d4-a716-446655440120	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.create	Create property listings	listings	create	tenant
550e8400-e29b-41d4-a716-446655440121	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.read	View property listings	listings	read	tenant
550e8400-e29b-41d4-a716-446655440122	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.update	Update property listings	listings	update	tenant
550e8400-e29b-41d4-a716-446655440123	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.delete	Delete property listings	listings	delete	tenant
550e8400-e29b-41d4-a716-446655440130	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.create	Create financial records	financial	create	tenant
550e8400-e29b-41d4-a716-446655440131	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.read	View financial information	financial	read	tenant
550e8400-e29b-41d4-a716-446655440132	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.update	Update financial records	financial	update	tenant
550e8400-e29b-41d4-a716-446655440133	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.delete	Delete financial records	financial	delete	tenant
550e8400-e29b-41d4-a716-446655440140	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.create	Create new roles	roles	create	tenant
550e8400-e29b-41d4-a716-446655440141	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.read	View role information	roles	read	tenant
550e8400-e29b-41d4-a716-446655440142	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.update	Update role information	roles	update	tenant
550e8400-e29b-41d4-a716-446655440143	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.delete	Delete roles	roles	delete	tenant
550e8400-e29b-41d4-a716-446655440150	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	system.admin	Full system administration access	system	admin	tenant
550e8400-e29b-41d4-a716-446655440151	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	reports.view	View system reports	reports	view	tenant
550e8400-e29b-41d4-a716-446655440160	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.create	Create maintenance requests	maintenance	create	tenant
550e8400-e29b-41d4-a716-446655440161	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.read	View maintenance requests	maintenance	read	tenant
550e8400-e29b-41d4-a716-446655440162	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.update	Update maintenance requests	maintenance	update	tenant
550e8400-e29b-41d4-a716-446655440170	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.upload	Upload documents	documents	upload	tenant
550e8400-e29b-41d4-a716-446655440171	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.read	View documents	documents	read	tenant
550e8400-e29b-41d4-a716-446655440172	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.delete	Delete documents	documents	delete	tenant
\.


--
-- Data for Name: policies; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.policies (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, effect, rules, conditions, is_active) FROM stdin;
\.


--
-- Data for Name: revenues; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.revenues (id, created_at, updated_at, created_by, updated_by, tenant_id, version, revenue_number, amount, currency, category, source, description, transaction_id, property_id, agent_id, revenue_date, recognition_date, is_recurring, recurring_frequency, next_expected_date, is_projected, confidence_score, metadata, notes) FROM stdin;
\.


--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.role_permissions (permission_id, role_id) FROM stdin;
550e8400-e29b-41d4-a716-446655440100	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440101	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440102	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440103	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440110	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440111	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440112	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440113	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440120	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440121	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440122	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440123	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440130	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440131	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440132	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440133	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440140	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440141	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440142	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440143	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440150	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440151	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440160	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440161	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440162	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440170	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440171	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440172	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440110	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440111	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440112	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440120	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440121	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440122	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440130	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440131	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440132	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440151	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440160	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440161	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440162	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440170	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440171	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440111	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440121	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440131	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440151	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440160	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440161	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440171	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440111	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440120	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440121	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440122	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440130	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440131	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440161	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440170	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440171	550e8400-e29b-41d4-a716-446655440203
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, is_system) FROM stdin;
550e8400-e29b-41d4-a716-446655440200	2025-08-25 02:28:39.180523+00	2025-08-25 02:28:39.180523+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	system_admin	Full system access and administration privileges	f
550e8400-e29b-41d4-a716-446655440201	2025-08-25 02:28:39.181302+00	2025-08-25 02:28:39.181302+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	property_manager	Manage properties and listings	f
550e8400-e29b-41d4-a716-446655440202	2025-08-25 02:28:39.181557+00	2025-08-25 02:28:39.181557+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	property_owner	View own properties and related information	f
550e8400-e29b-41d4-a716-446655440203	2025-08-25 02:28:39.181762+00	2025-08-25 02:28:39.181762+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	agent	Create and manage property listings	f
\.


--
-- Data for Name: sessions; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.sessions (id, created_at, updated_at, created_by, updated_by, tenant_id, user_id, session_id, refresh_token, expires_at, is_active, user_agent, ip_address, last_used_at) FROM stdin;
762a9bff-010a-450d-a8f5-195be67e9729	2025-08-25 02:32:50.637797+00	2025-08-25 02:32:50.637797+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	550e8400-e29b-41d4-a716-446655440300	b822c7ee-760c-4094-9466-8bdefaf73c5b	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY2OTM5NzAsImlhdCI6MTc1NjA4OTE3MH0.nU2rUmGg0ahlsVQkdLYkTJSMToZeI08BjS-11qf126A	2025-09-01 02:32:50.636224+00	t			2025-08-25 02:32:50.636237+00
e869925f-4003-4627-9ea6-5b2ead10e78e	2025-08-25 02:33:06.119127+00	2025-08-25 02:33:06.119127+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	550e8400-e29b-41d4-a716-446655440300	05c1daac-e26f-4bef-9f8f-6fa5c240aba1	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY2OTM5ODYsImlhdCI6MTc1NjA4OTE4Nn0.RbnxI4GFMfJngJ9584bHZYl_nLujm_Xomy5YmCsHA18	2025-09-01 02:33:06.118686+00	t			2025-08-25 02:33:06.118687+00
c58021ec-b65f-490c-8a81-5ca414205688	2025-08-25 02:43:18.767815+00	2025-08-25 02:43:18.767815+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	550e8400-e29b-41d4-a716-446655440300	a8b3b61d-f9e1-4c82-8f86-20a413971330	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY2OTQ1OTgsImlhdCI6MTc1NjA4OTc5OH0.pvJEHKXdOdUZCSO5d-5bdxhkK8GkIMJu4Mv6VHKOm8Q	2025-09-01 02:43:18.767489+00	t			2025-08-25 02:43:18.767495+00
8bb9c008-441f-44e2-8e15-2032690ceec7	2025-08-25 03:18:45.524601+00	2025-08-25 03:18:45.524601+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	550e8400-e29b-41d4-a716-446655440300	011cf155-7ad2-44c0-873c-5ee808576da5	eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NTY2OTY3MjUsImlhdCI6MTc1NjA5MTkyNX0.lnOJU9IuB_G31lVnKLnZ6UWvBgq1KPup4VhzPcCL6fU	2025-09-01 03:18:45.524109+00	t			2025-08-25 03:18:45.524116+00
\.


--
-- Data for Name: transactions; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.transactions (id, created_at, updated_at, created_by, updated_by, tenant_id, version, transaction_number, external_id, transaction_type, amount, currency, description, from_party_id, from_party_name, to_party_id, to_party_name, property_id, agent_id, client_id, invoice_id, payment_id, transaction_date, value_date, commission_rate, commission_amount, commission_currency, is_commission_paid, status, status_history, requires_approval, approved_by, approved_at, metadata, notes) FROM stdin;
\.


--
-- Data for Name: user_activities; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.user_activities (id, created_at, updated_at, created_by, updated_by, tenant_id, user_id, action, resource, resource_id, category, severity, description, changes, old_values, new_values, ip_address, user_agent, session_id, request_id, location, device_info, duration, started_at, completed_at, status, error_message, error_code, property_id, lease_id, invoice_id, work_order_id, risk_score, security_flags, tags, metadata, compliance_flags, audit_trail) FROM stdin;
\.


--
-- Data for Name: user_roles; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.user_roles (user_id, role_id) FROM stdin;
550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440301	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440302	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440303	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440304	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440305	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440306	550e8400-e29b-41d4-a716-446655440203
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: maggi_user
--

COPY public.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version, email, password_hash, first_name, last_name, phone, user_type, status, last_login_at, email_verified_at, preferred_language, metadata) FROM stdin;
550e8400-e29b-41d4-a716-446655440301	2025-08-25 02:28:39.194458+00	2025-08-25 02:28:39.194458+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	manager@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Property	Manager	+221771234568	agency_admin	active	2025-08-25 02:28:39.194458+00	2025-08-25 02:28:39.194458+00	en	\N
550e8400-e29b-41d4-a716-446655440302	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	amadou.diop@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Amadou	Diop	+221771234569	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	en	\N
550e8400-e29b-41d4-a716-446655440303	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	fatou.sall@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Fatou	Sall	+221771234570	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	en	\N
550e8400-e29b-41d4-a716-446655440304	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	ousmane.ba@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Ousmane	Ba	+221771234571	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	en	\N
550e8400-e29b-41d4-a716-446655440305	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	ibrahima.ndiaye@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Ibrahima	Ndiaye	+221771234572	agent	active	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	en	\N
550e8400-e29b-41d4-a716-446655440306	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	awa.cisse@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Awa	Cisse	+221771234573	agent	active	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	en	\N
550e8400-e29b-41d4-a716-446655440300	2025-08-25 02:28:39.193156+00	2025-08-25 03:18:45.527767+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	4	admin@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Admin	User	+221771234567	system_admin	active	2025-08-25 03:18:45.527634+00	2025-08-25 02:28:39.193156+00	en	\N
\.


--
-- Data for Name: organizations; Type: TABLE DATA; Schema: tenant; Owner: maggi_user
--

COPY tenant.organizations (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, domain, status, settings, company_info) FROM stdin;
550e8400-e29b-41d4-a716-446655440001	2025-08-25 02:28:39.179233+00	2025-08-25 02:28:39.179233+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	MAAGI Demo Company	demo	active	{"currency": "XOF", "features": {"financial_module": true, "document_management": true, "property_management": true, "maintenance_tracking": true}, "language": "fr", "timezone": "Africa/Dakar", "date_format": "DD/MM/YYYY", "number_format": "fr-ML"}	{"email": {"address": "info@maagi-demo.com"}, "phone": {"number": "771234567", "country_code": "+221"}, "tax_id": "TAX-SN-001", "address": {"city": "Dakar", "state": "", "street": "123 Avenue Leopold Sedar Senghor", "country": "Senegal", "district": "Plateau", "postal_code": ""}, "business_license": "BL-2024-001"}
\.


--
-- Data for Name: tenants; Type: TABLE DATA; Schema: tenant; Owner: maggi_user
--

COPY tenant.tenants (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, domain, agency_type, admin_user_id, status, subscription, onboarding_state, settings, company_info, billing_info, payment_methods, localization, branding, integrations) FROM stdin;
\.


--
-- Data for Name: permissions; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.permissions (id, created_at, updated_at, created_by, updated_by, tenant_id, name, resource, action, description, scope) FROM stdin;
550e8400-e29b-41d4-a716-446655440100	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.create	users	create	Create new users	tenant
550e8400-e29b-41d4-a716-446655440101	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.read	users	read	View user information	tenant
550e8400-e29b-41d4-a716-446655440102	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.update	users	update	Update user information	tenant
550e8400-e29b-41d4-a716-446655440103	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	users.delete	users	delete	Delete users	tenant
550e8400-e29b-41d4-a716-446655440110	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.create	properties	create	Create new properties	tenant
550e8400-e29b-41d4-a716-446655440111	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.read	properties	read	View property information	tenant
550e8400-e29b-41d4-a716-446655440112	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.update	properties	update	Update property information	tenant
550e8400-e29b-41d4-a716-446655440113	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	properties.delete	properties	delete	Delete properties	tenant
550e8400-e29b-41d4-a716-446655440120	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.create	listings	create	Create property listings	tenant
550e8400-e29b-41d4-a716-446655440121	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.read	listings	read	View property listings	tenant
550e8400-e29b-41d4-a716-446655440122	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.update	listings	update	Update property listings	tenant
550e8400-e29b-41d4-a716-446655440123	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	listings.delete	listings	delete	Delete property listings	tenant
550e8400-e29b-41d4-a716-446655440130	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.create	financial	create	Create financial records	tenant
550e8400-e29b-41d4-a716-446655440131	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.read	financial	read	View financial information	tenant
550e8400-e29b-41d4-a716-446655440132	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.update	financial	update	Update financial records	tenant
550e8400-e29b-41d4-a716-446655440133	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	financial.delete	financial	delete	Delete financial records	tenant
550e8400-e29b-41d4-a716-446655440140	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.create	roles	create	Create new roles	tenant
550e8400-e29b-41d4-a716-446655440141	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.read	roles	read	View role information	tenant
550e8400-e29b-41d4-a716-446655440142	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.update	roles	update	Update role information	tenant
550e8400-e29b-41d4-a716-446655440143	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	roles.delete	roles	delete	Delete roles	tenant
550e8400-e29b-41d4-a716-446655440150	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	system.admin	system	admin	Full system administration access	tenant
550e8400-e29b-41d4-a716-446655440151	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	reports.view	reports	view	View system reports	tenant
550e8400-e29b-41d4-a716-446655440160	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.create	maintenance	create	Create maintenance requests	tenant
550e8400-e29b-41d4-a716-446655440161	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.read	maintenance	read	View maintenance requests	tenant
550e8400-e29b-41d4-a716-446655440162	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	maintenance.update	maintenance	update	Update maintenance requests	tenant
550e8400-e29b-41d4-a716-446655440170	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.upload	documents	upload	Upload documents	tenant
550e8400-e29b-41d4-a716-446655440171	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.read	documents	read	View documents	tenant
550e8400-e29b-41d4-a716-446655440172	2025-08-25 02:28:39.153544+00	2025-08-25 02:28:39.153544+00	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	00000000-0000-0000-0000-000000000000	documents.delete	documents	delete	Delete documents	tenant
\.


--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.role_permissions (role_id, permission_id) FROM stdin;
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440100
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440101
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440102
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440103
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440110
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440111
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440112
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440113
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440120
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440121
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440122
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440123
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440130
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440131
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440132
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440133
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440140
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440141
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440142
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440143
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440150
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440151
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440160
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440161
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440162
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440170
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440171
550e8400-e29b-41d4-a716-446655440200	550e8400-e29b-41d4-a716-446655440172
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440110
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440111
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440112
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440120
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440121
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440122
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440130
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440131
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440132
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440151
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440160
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440161
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440162
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440170
550e8400-e29b-41d4-a716-446655440201	550e8400-e29b-41d4-a716-446655440171
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440111
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440121
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440131
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440151
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440160
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440161
550e8400-e29b-41d4-a716-446655440202	550e8400-e29b-41d4-a716-446655440171
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440111
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440120
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440121
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440122
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440130
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440131
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440161
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440170
550e8400-e29b-41d4-a716-446655440203	550e8400-e29b-41d4-a716-446655440171
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, display_name, description, is_system) FROM stdin;
550e8400-e29b-41d4-a716-446655440200	2025-08-25 02:28:39.180523+00	2025-08-25 02:28:39.180523+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	system_admin	\N	Full system access and administration privileges	f
550e8400-e29b-41d4-a716-446655440201	2025-08-25 02:28:39.181302+00	2025-08-25 02:28:39.181302+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	property_manager	\N	Manage properties and listings	f
550e8400-e29b-41d4-a716-446655440202	2025-08-25 02:28:39.181557+00	2025-08-25 02:28:39.181557+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	property_owner	\N	View own properties and related information	f
550e8400-e29b-41d4-a716-446655440203	2025-08-25 02:28:39.181762+00	2025-08-25 02:28:39.181762+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	agent	\N	Create and manage property listings	f
\.


--
-- Data for Name: user_activities; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.user_activities (id, created_at, updated_at, created_by, updated_by, tenant_id, version, user_id, action, resource, resource_id, category, severity, description, changes, old_values, new_values, ip_address, user_agent, session_id, request_id, location, device_info, duration, started_at, completed_at, status, error_message, error_code, property_id, lease_id, invoice_id, work_order_id, risk_score, security_flags, tags, metadata, compliance_flags, audit_trail) FROM stdin;
\.


--
-- Data for Name: user_roles; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.user_roles (user_id, role_id) FROM stdin;
550e8400-e29b-41d4-a716-446655440300	550e8400-e29b-41d4-a716-446655440200
550e8400-e29b-41d4-a716-446655440301	550e8400-e29b-41d4-a716-446655440201
550e8400-e29b-41d4-a716-446655440302	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440303	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440304	550e8400-e29b-41d4-a716-446655440202
550e8400-e29b-41d4-a716-446655440305	550e8400-e29b-41d4-a716-446655440203
550e8400-e29b-41d4-a716-446655440306	550e8400-e29b-41d4-a716-446655440203
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: user_management; Owner: maggi_user
--

COPY user_management.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version, email, password_hash, first_name, last_name, phone, user_type, status, email_verified_at, last_login_at, preferred_language, metadata) FROM stdin;
550e8400-e29b-41d4-a716-446655440301	2025-08-25 02:28:39.194458+00	2025-08-25 02:28:39.194458+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	manager@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Property	Manager	+221771234568	agency_admin	active	2025-08-25 02:28:39.194458+00	2025-08-25 02:28:39.194458+00	en	\N
550e8400-e29b-41d4-a716-446655440303	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	fatou.sall@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Fatou	Sall	+221771234570	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	en	\N
550e8400-e29b-41d4-a716-446655440304	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	ousmane.ba@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Ousmane	Ba	+221771234571	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 02:28:39.194807+00	en	\N
550e8400-e29b-41d4-a716-446655440305	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	ibrahima.ndiaye@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Ibrahima	Ndiaye	+221771234572	agent	active	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	en	\N
550e8400-e29b-41d4-a716-446655440306	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	0	awa.cisse@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Awa	Cisse	+221771234573	agent	active	2025-08-25 02:28:39.195182+00	2025-08-25 02:28:39.195182+00	en	\N
550e8400-e29b-41d4-a716-446655440300	2025-08-25 02:28:39.193156+00	2025-08-25 21:44:19.490254+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	78	admin@maagi-demo.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Admin	User	+221771234567	system_admin	active	2025-08-25 02:28:39.193156+00	2025-08-25 21:44:19.490105+00	en	\N
550e8400-e29b-41d4-a716-446655440302	2025-08-25 02:28:39.194807+00	2025-08-25 05:04:33.091332+00	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	550e8400-e29b-41d4-a716-446655440001	1	amadou.diop@example.com	$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.	Amadou	Diop	+221771234569	owner	active	2025-08-25 02:28:39.194807+00	2025-08-25 05:04:33.091043+00	en	\N
\.


--
-- Name: policies policies_pkey; Type: CONSTRAINT; Schema: auth; Owner: maggi_user
--

ALTER TABLE ONLY auth.policies
    ADD CONSTRAINT policies_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: auth; Owner: maggi_user
--

ALTER TABLE ONLY auth.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_session_id_key; Type: CONSTRAINT; Schema: auth; Owner: maggi_user
--

ALTER TABLE ONLY auth.sessions
    ADD CONSTRAINT sessions_session_id_key UNIQUE (session_id);


--
-- Name: owner_audit_logs owner_audit_logs_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_audit_logs
    ADD CONSTRAINT owner_audit_logs_pkey PRIMARY KEY (id);


--
-- Name: owner_bank_accounts owner_bank_accounts_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_bank_accounts
    ADD CONSTRAINT owner_bank_accounts_pkey PRIMARY KEY (id);


--
-- Name: owner_communications owner_communications_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_communications
    ADD CONSTRAINT owner_communications_pkey PRIMARY KEY (id);


--
-- Name: owner_documents owner_documents_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_documents
    ADD CONSTRAINT owner_documents_pkey PRIMARY KEY (id);


--
-- Name: owner_insurances owner_insurances_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_insurances
    ADD CONSTRAINT owner_insurances_pkey PRIMARY KEY (id);


--
-- Name: owner_statement_items owner_statement_items_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statement_items
    ADD CONSTRAINT owner_statement_items_pkey PRIMARY KEY (id);


--
-- Name: owner_statements owner_statements_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statements
    ADD CONSTRAINT owner_statements_pkey PRIMARY KEY (id);


--
-- Name: owner_statements owner_statements_statement_number_key; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statements
    ADD CONSTRAINT owner_statements_statement_number_key UNIQUE (statement_number);


--
-- Name: owners owners_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owners
    ADD CONSTRAINT owners_pkey PRIMARY KEY (id);


--
-- Name: property_owners property_owners_pkey; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.property_owners
    ADD CONSTRAINT property_owners_pkey PRIMARY KEY (id);


--
-- Name: owner_bank_accounts unique_bank_account_per_owner; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_bank_accounts
    ADD CONSTRAINT unique_bank_account_per_owner UNIQUE (owner_id, account_number);


--
-- Name: owner_insurances unique_insurance_policy; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_insurances
    ADD CONSTRAINT unique_insurance_policy UNIQUE (policy_number);


--
-- Name: owners unique_owner_email_per_tenant; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owners
    ADD CONSTRAINT unique_owner_email_per_tenant UNIQUE (tenant_id, email);


--
-- Name: property_owners unique_property_owner; Type: CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.property_owners
    ADD CONSTRAINT unique_property_owner UNIQUE (property_id, owner_id);


--
-- Name: properties properties_pkey; Type: CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.properties
    ADD CONSTRAINT properties_pkey PRIMARY KEY (id);


--
-- Name: property_documents property_documents_pkey; Type: CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_documents
    ADD CONSTRAINT property_documents_pkey PRIMARY KEY (id);


--
-- Name: property_images property_images_pkey; Type: CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_images
    ADD CONSTRAINT property_images_pkey PRIMARY KEY (id);


--
-- Name: commissions commissions_commission_number_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.commissions
    ADD CONSTRAINT commissions_commission_number_key UNIQUE (commission_number);


--
-- Name: commissions commissions_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.commissions
    ADD CONSTRAINT commissions_pkey PRIMARY KEY (id);


--
-- Name: invoice_items invoice_items_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoice_items
    ADD CONSTRAINT invoice_items_pkey PRIMARY KEY (id);


--
-- Name: invoices invoices_invoice_number_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT invoices_invoice_number_key UNIQUE (invoice_number);


--
-- Name: invoices invoices_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT invoices_pkey PRIMARY KEY (id);


--
-- Name: payment_workflows payment_workflows_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payment_workflows
    ADD CONSTRAINT payment_workflows_pkey PRIMARY KEY (id);


--
-- Name: payment_workflows payment_workflows_workflow_id_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payment_workflows
    ADD CONSTRAINT payment_workflows_workflow_id_key UNIQUE (workflow_id);


--
-- Name: payments payments_payment_reference_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_payment_reference_key UNIQUE (payment_reference);


--
-- Name: payments payments_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_pkey PRIMARY KEY (id);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);


--
-- Name: policies policies_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.policies
    ADD CONSTRAINT policies_pkey PRIMARY KEY (id);


--
-- Name: revenues revenues_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.revenues
    ADD CONSTRAINT revenues_pkey PRIMARY KEY (id);


--
-- Name: revenues revenues_revenue_number_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.revenues
    ADD CONSTRAINT revenues_revenue_number_key UNIQUE (revenue_number);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (permission_id, role_id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_transaction_number_key; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_transaction_number_key UNIQUE (transaction_number);


--
-- Name: user_activities user_activities_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.user_activities
    ADD CONSTRAINT user_activities_pkey PRIMARY KEY (id);


--
-- Name: user_roles user_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (user_id, role_id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: organizations organizations_domain_key; Type: CONSTRAINT; Schema: tenant; Owner: maggi_user
--

ALTER TABLE ONLY tenant.organizations
    ADD CONSTRAINT organizations_domain_key UNIQUE (domain);


--
-- Name: organizations organizations_pkey; Type: CONSTRAINT; Schema: tenant; Owner: maggi_user
--

ALTER TABLE ONLY tenant.organizations
    ADD CONSTRAINT organizations_pkey PRIMARY KEY (id);


--
-- Name: tenants tenants_pkey; Type: CONSTRAINT; Schema: tenant; Owner: maggi_user
--

ALTER TABLE ONLY tenant.tenants
    ADD CONSTRAINT tenants_pkey PRIMARY KEY (id);


--
-- Name: tenants uk_tenant_domain; Type: CONSTRAINT; Schema: tenant; Owner: maggi_user
--

ALTER TABLE ONLY tenant.tenants
    ADD CONSTRAINT uk_tenant_domain UNIQUE (domain);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (role_id, permission_id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: user_activities user_activities_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.user_activities
    ADD CONSTRAINT user_activities_pkey PRIMARY KEY (id);


--
-- Name: user_roles user_roles_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (user_id, role_id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_sessions_session_id; Type: INDEX; Schema: auth; Owner: maggi_user
--

CREATE INDEX idx_sessions_session_id ON auth.sessions USING btree (session_id);


--
-- Name: idx_sessions_user; Type: INDEX; Schema: auth; Owner: maggi_user
--

CREATE INDEX idx_sessions_user ON auth.sessions USING btree (user_id);


--
-- Name: idx_audit_action; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_audit_action ON owner.owner_audit_logs USING btree (action);


--
-- Name: idx_audit_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_audit_owner ON owner.owner_audit_logs USING btree (owner_id);


--
-- Name: idx_audit_performed_at; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_audit_performed_at ON owner.owner_audit_logs USING btree (performed_at DESC);


--
-- Name: idx_audit_tenant; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_audit_tenant ON owner.owner_audit_logs USING btree (tenant_id);


--
-- Name: idx_bank_accounts_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_bank_accounts_owner ON owner.owner_bank_accounts USING btree (owner_id);


--
-- Name: idx_bank_accounts_primary; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_bank_accounts_primary ON owner.owner_bank_accounts USING btree (owner_id, is_primary) WHERE (is_primary = true);


--
-- Name: idx_communications_created; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_communications_created ON owner.owner_communications USING btree (created_at DESC);


--
-- Name: idx_communications_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_communications_owner ON owner.owner_communications USING btree (owner_id);


--
-- Name: idx_communications_type; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_communications_type ON owner.owner_communications USING btree (communication_type);


--
-- Name: idx_insurance_expiry; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_insurance_expiry ON owner.owner_insurances USING btree (expiry_date);


--
-- Name: idx_insurance_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_insurance_owner ON owner.owner_insurances USING btree (owner_id);


--
-- Name: idx_insurance_property; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_insurance_property ON owner.owner_insurances USING btree (property_id);


--
-- Name: idx_insurance_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_insurance_status ON owner.owner_insurances USING btree (status);


--
-- Name: idx_owner_documents_category; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owner_documents_category ON owner.owner_documents USING btree (document_category);


--
-- Name: idx_owner_documents_expiry; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owner_documents_expiry ON owner.owner_documents USING btree (expiry_date);


--
-- Name: idx_owner_documents_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owner_documents_owner ON owner.owner_documents USING btree (owner_id);


--
-- Name: idx_owner_documents_type; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owner_documents_type ON owner.owner_documents USING btree (document_type);


--
-- Name: idx_owners_email; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_email ON owner.owners USING btree (email);


--
-- Name: idx_owners_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_status ON owner.owners USING btree (status);


--
-- Name: idx_owners_tenant; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_tenant ON owner.owners USING btree (tenant_id);


--
-- Name: idx_owners_tenant_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_tenant_status ON owner.owners USING btree (tenant_id, status);


--
-- Name: idx_owners_type; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_type ON owner.owners USING btree (owner_type);


--
-- Name: idx_owners_verification; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_verification ON owner.owners USING btree (verification_status);


--
-- Name: idx_owners_verification_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_owners_verification_status ON owner.owners USING btree (tenant_id, verification_status);


--
-- Name: idx_property_owners_dates; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_property_owners_dates ON owner.property_owners USING btree (management_start_date, management_end_date);


--
-- Name: idx_property_owners_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_property_owners_owner ON owner.property_owners USING btree (owner_id);


--
-- Name: idx_property_owners_property; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_property_owners_property ON owner.property_owners USING btree (property_id);


--
-- Name: idx_property_owners_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_property_owners_status ON owner.property_owners USING btree (status);


--
-- Name: idx_statement_items_property; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statement_items_property ON owner.owner_statement_items USING btree (property_id);


--
-- Name: idx_statement_items_statement; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statement_items_statement ON owner.owner_statement_items USING btree (statement_id);


--
-- Name: idx_statement_items_type; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statement_items_type ON owner.owner_statement_items USING btree (item_type);


--
-- Name: idx_statements_number; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statements_number ON owner.owner_statements USING btree (statement_number);


--
-- Name: idx_statements_owner; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statements_owner ON owner.owner_statements USING btree (owner_id);


--
-- Name: idx_statements_payment_date; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statements_payment_date ON owner.owner_statements USING btree (payment_date);


--
-- Name: idx_statements_period; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statements_period ON owner.owner_statements USING btree (statement_period_start, statement_period_end);


--
-- Name: idx_statements_status; Type: INDEX; Schema: owner; Owner: maggi_user
--

CREATE INDEX idx_statements_status ON owner.owner_statements USING btree (payment_status);


--
-- Name: idx_properties_city; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_city ON property.properties USING btree (city);


--
-- Name: idx_properties_location; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_location ON property.properties USING btree (latitude, longitude);


--
-- Name: idx_properties_owner; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_owner ON property.properties USING btree (owner_id);


--
-- Name: idx_properties_status; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_status ON property.properties USING btree (property_status);


--
-- Name: idx_properties_tenant; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_tenant ON property.properties USING btree (tenant_id);


--
-- Name: idx_properties_type; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_properties_type ON property.properties USING btree (property_type);


--
-- Name: idx_property_documents_property; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_property_documents_property ON property.property_documents USING btree (property_id);


--
-- Name: idx_property_documents_type; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_property_documents_type ON property.property_documents USING btree (document_type);


--
-- Name: idx_property_images_primary; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_property_images_primary ON property.property_images USING btree (property_id, is_primary);


--
-- Name: idx_property_images_property; Type: INDEX; Schema: property; Owner: maggi_user
--

CREATE INDEX idx_property_images_property ON property.property_images USING btree (property_id);


--
-- Name: idx_commissions_agent; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_commissions_agent ON public.commissions USING btree (agent_id, tenant_id);


--
-- Name: idx_commissions_due_date; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_commissions_due_date ON public.commissions USING btree (due_date) WHERE (status = ANY (ARRAY['approved'::financial.commission_status, 'pending'::financial.commission_status]));


--
-- Name: idx_commissions_tenant_status; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_commissions_tenant_status ON public.commissions USING btree (tenant_id, status);


--
-- Name: idx_commissions_transaction; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_commissions_transaction ON public.commissions USING btree (transaction_id);


--
-- Name: idx_invoice_items_invoice; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_invoice_items_invoice ON public.invoice_items USING btree (invoice_id);


--
-- Name: idx_invoices_client; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_invoices_client ON public.invoices USING btree (client_id, tenant_id);


--
-- Name: idx_invoices_due_date; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_invoices_due_date ON public.invoices USING btree (due_date) WHERE (status = ANY (ARRAY['sent'::financial.invoice_status, 'overdue'::financial.invoice_status]));


--
-- Name: idx_invoices_property; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_invoices_property ON public.invoices USING btree (property_id, tenant_id);


--
-- Name: idx_invoices_tenant_status; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_invoices_tenant_status ON public.invoices USING btree (tenant_id, status);


--
-- Name: idx_payments_external_ref; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_external_ref ON public.payments USING btree (external_reference);


--
-- Name: idx_payments_invoice; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_invoice ON public.payments USING btree (invoice_id);


--
-- Name: idx_payments_payee; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_payee ON public.payments USING btree (payee_id, tenant_id);


--
-- Name: idx_payments_payer; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_payer ON public.payments USING btree (payer_id, tenant_id);


--
-- Name: idx_payments_property; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_property ON public.payments USING btree (property_id, tenant_id);


--
-- Name: idx_payments_reference; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_reference ON public.payments USING btree (payment_reference);


--
-- Name: idx_payments_tenant_status; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_payments_tenant_status ON public.payments USING btree (tenant_id, status);


--
-- Name: idx_permissions_name; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_permissions_name ON public.permissions USING btree (name);


--
-- Name: idx_permissions_resource; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_permissions_resource ON public.permissions USING btree (resource);


--
-- Name: idx_permissions_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_permissions_tenant_id ON public.permissions USING btree (tenant_id);


--
-- Name: idx_policies_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_policies_tenant_id ON public.policies USING btree (tenant_id);


--
-- Name: idx_policy_name_tenant; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_policy_name_tenant ON public.policies USING btree (name);


--
-- Name: idx_revenues_agent; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_revenues_agent ON public.revenues USING btree (agent_id, tenant_id);


--
-- Name: idx_revenues_date; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_revenues_date ON public.revenues USING btree (revenue_date);


--
-- Name: idx_revenues_property; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_revenues_property ON public.revenues USING btree (property_id, tenant_id);


--
-- Name: idx_revenues_recognition; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_revenues_recognition ON public.revenues USING btree (recognition_date);


--
-- Name: idx_revenues_tenant_category; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_revenues_tenant_category ON public.revenues USING btree (tenant_id, category);


--
-- Name: idx_role_name_tenant; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_role_name_tenant ON public.roles USING btree (name);


--
-- Name: idx_roles_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_roles_tenant_id ON public.roles USING btree (tenant_id);


--
-- Name: idx_sessions_expires_at; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_sessions_expires_at ON public.sessions USING btree (expires_at);


--
-- Name: idx_sessions_is_active; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_sessions_is_active ON public.sessions USING btree (is_active);


--
-- Name: idx_sessions_refresh_token; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_sessions_refresh_token ON public.sessions USING btree (refresh_token);


--
-- Name: idx_sessions_session_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_sessions_session_id ON public.sessions USING btree (session_id);


--
-- Name: idx_sessions_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_sessions_tenant_id ON public.sessions USING btree (tenant_id);


--
-- Name: idx_sessions_user_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_sessions_user_id ON public.sessions USING btree (user_id);


--
-- Name: idx_transactions_agent; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_transactions_agent ON public.transactions USING btree (agent_id, tenant_id);


--
-- Name: idx_transactions_client; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_transactions_client ON public.transactions USING btree (client_id, tenant_id);


--
-- Name: idx_transactions_date; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_transactions_date ON public.transactions USING btree (transaction_date);


--
-- Name: idx_transactions_property; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_transactions_property ON public.transactions USING btree (property_id, tenant_id);


--
-- Name: idx_transactions_tenant_type; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_transactions_tenant_type ON public.transactions USING btree (tenant_id, transaction_type);


--
-- Name: idx_user_activities_action; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_action ON public.user_activities USING btree (action);


--
-- Name: idx_user_activities_category; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_category ON public.user_activities USING btree (category);


--
-- Name: idx_user_activities_invoice_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_invoice_id ON public.user_activities USING btree (invoice_id);


--
-- Name: idx_user_activities_lease_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_lease_id ON public.user_activities USING btree (lease_id);


--
-- Name: idx_user_activities_property_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_property_id ON public.user_activities USING btree (property_id);


--
-- Name: idx_user_activities_resource; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_resource ON public.user_activities USING btree (resource);


--
-- Name: idx_user_activities_resource_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_resource_id ON public.user_activities USING btree (resource_id);


--
-- Name: idx_user_activities_session_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_session_id ON public.user_activities USING btree (session_id);


--
-- Name: idx_user_activities_severity; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_severity ON public.user_activities USING btree (severity);


--
-- Name: idx_user_activities_status; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_status ON public.user_activities USING btree (status);


--
-- Name: idx_user_activities_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_tenant_id ON public.user_activities USING btree (tenant_id);


--
-- Name: idx_user_activities_user_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_user_id ON public.user_activities USING btree (user_id);


--
-- Name: idx_user_activities_work_order_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_user_activities_work_order_id ON public.user_activities USING btree (work_order_id);


--
-- Name: idx_user_email_tenant; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_user_email_tenant ON public.users USING btree (email);


--
-- Name: idx_users_tenant_id; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_users_tenant_id ON public.users USING btree (tenant_id);


--
-- Name: idx_workflows_payment; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_workflows_payment ON public.payment_workflows USING btree (payment_id);


--
-- Name: idx_workflows_tenant_state; Type: INDEX; Schema: public; Owner: maggi_user
--

CREATE INDEX idx_workflows_tenant_state ON public.payment_workflows USING btree (tenant_id, current_state);


--
-- Name: idx_tenant_tenants_admin_user; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_admin_user ON tenant.tenants USING btree (admin_user_id);


--
-- Name: idx_tenant_tenants_agency_type; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_agency_type ON tenant.tenants USING btree (agency_type);


--
-- Name: idx_tenant_tenants_created_at; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_created_at ON tenant.tenants USING btree (created_at DESC);


--
-- Name: idx_tenant_tenants_domain; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_domain ON tenant.tenants USING btree (domain);


--
-- Name: idx_tenant_tenants_name; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_name ON tenant.tenants USING btree (name);


--
-- Name: idx_tenant_tenants_onboarding_stage; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_onboarding_stage ON tenant.tenants USING btree (((onboarding_state ->> 'stage'::text)));


--
-- Name: idx_tenant_tenants_status; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_status ON tenant.tenants USING btree (status);


--
-- Name: idx_tenant_tenants_subscription_plan; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_subscription_plan ON tenant.tenants USING btree (((subscription ->> 'plan_id'::text)));


--
-- Name: idx_tenant_tenants_subscription_status; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenant_tenants_subscription_status ON tenant.tenants USING btree (((subscription ->> 'status'::text)));


--
-- Name: idx_tenants_domain; Type: INDEX; Schema: tenant; Owner: maggi_user
--

CREATE INDEX idx_tenants_domain ON tenant.organizations USING btree (domain);


--
-- Name: idx_permissions_name; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_permissions_name ON user_management.permissions USING btree (name);


--
-- Name: idx_permissions_resource_action; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_permissions_resource_action ON user_management.permissions USING btree (resource, action);


--
-- Name: idx_permissions_tenant; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_permissions_tenant ON user_management.permissions USING btree (tenant_id);


--
-- Name: idx_role_permissions_permission; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_role_permissions_permission ON user_management.role_permissions USING btree (permission_id);


--
-- Name: idx_role_permissions_role; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_role_permissions_role ON user_management.role_permissions USING btree (role_id);


--
-- Name: idx_roles_tenant; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_roles_tenant ON user_management.roles USING btree (tenant_id);


--
-- Name: idx_roles_tenant_name; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_roles_tenant_name ON user_management.roles USING btree (tenant_id, name);


--
-- Name: idx_user_activities_action; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_action ON user_management.user_activities USING btree (action);


--
-- Name: idx_user_activities_audit_trail_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_audit_trail_gin ON user_management.user_activities USING gin (audit_trail);


--
-- Name: idx_user_activities_category; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_category ON user_management.user_activities USING btree (category);


--
-- Name: idx_user_activities_category_severity; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_category_severity ON user_management.user_activities USING btree (category, severity);


--
-- Name: idx_user_activities_changes_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_changes_gin ON user_management.user_activities USING gin (changes);


--
-- Name: idx_user_activities_completed_at; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_completed_at ON user_management.user_activities USING btree (completed_at);


--
-- Name: idx_user_activities_compliance_flags_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_compliance_flags_gin ON user_management.user_activities USING gin (compliance_flags);


--
-- Name: idx_user_activities_invoice_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_invoice_id ON user_management.user_activities USING btree (invoice_id) WHERE (invoice_id IS NOT NULL);


--
-- Name: idx_user_activities_lease_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_lease_id ON user_management.user_activities USING btree (lease_id) WHERE (lease_id IS NOT NULL);


--
-- Name: idx_user_activities_metadata_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_metadata_gin ON user_management.user_activities USING gin (metadata);


--
-- Name: idx_user_activities_property_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_property_id ON user_management.user_activities USING btree (property_id) WHERE (property_id IS NOT NULL);


--
-- Name: idx_user_activities_resource; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_resource ON user_management.user_activities USING btree (resource);


--
-- Name: idx_user_activities_resource_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_resource_id ON user_management.user_activities USING btree (resource_id);


--
-- Name: idx_user_activities_risk_score; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_risk_score ON user_management.user_activities USING btree (risk_score);


--
-- Name: idx_user_activities_security_flags_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_security_flags_gin ON user_management.user_activities USING gin (security_flags);


--
-- Name: idx_user_activities_session_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_session_id ON user_management.user_activities USING btree (session_id);


--
-- Name: idx_user_activities_severity; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_severity ON user_management.user_activities USING btree (severity);


--
-- Name: idx_user_activities_started_at; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_started_at ON user_management.user_activities USING btree (started_at);


--
-- Name: idx_user_activities_status; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_status ON user_management.user_activities USING btree (status);


--
-- Name: idx_user_activities_tags_gin; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_tags_gin ON user_management.user_activities USING gin (tags);


--
-- Name: idx_user_activities_tenant_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_tenant_id ON user_management.user_activities USING btree (tenant_id);


--
-- Name: idx_user_activities_tenant_started_at; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_tenant_started_at ON user_management.user_activities USING btree (tenant_id, started_at DESC);


--
-- Name: idx_user_activities_user_category; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_user_category ON user_management.user_activities USING btree (user_id, category);


--
-- Name: idx_user_activities_user_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_user_id ON user_management.user_activities USING btree (user_id);


--
-- Name: idx_user_activities_user_started_at; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_user_started_at ON user_management.user_activities USING btree (user_id, started_at DESC);


--
-- Name: idx_user_activities_work_order_id; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_activities_work_order_id ON user_management.user_activities USING btree (work_order_id) WHERE (work_order_id IS NOT NULL);


--
-- Name: idx_user_email_tenant; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE UNIQUE INDEX idx_user_email_tenant ON user_management.users USING btree (email, tenant_id);


--
-- Name: idx_user_roles_user; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_user_roles_user ON user_management.user_roles USING btree (user_id);


--
-- Name: idx_users_email; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_users_email ON user_management.users USING btree (email);


--
-- Name: idx_users_tenant; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_users_tenant ON user_management.users USING btree (tenant_id);


--
-- Name: idx_users_tenant_status; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_users_tenant_status ON user_management.users USING btree (tenant_id, status);


--
-- Name: idx_users_type; Type: INDEX; Schema: user_management; Owner: maggi_user
--

CREATE INDEX idx_users_type ON user_management.users USING btree (user_type);


--
-- Name: owner_bank_accounts update_bank_accounts_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_bank_accounts_updated_at BEFORE UPDATE ON owner.owner_bank_accounts FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: owner_documents update_documents_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_documents_updated_at BEFORE UPDATE ON owner.owner_documents FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: owner_insurances update_insurances_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_insurances_updated_at BEFORE UPDATE ON owner.owner_insurances FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: owners update_owners_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_owners_updated_at BEFORE UPDATE ON owner.owners FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: property_owners update_property_owners_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_property_owners_updated_at BEFORE UPDATE ON owner.property_owners FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: owner_statements update_statements_updated_at; Type: TRIGGER; Schema: owner; Owner: maggi_user
--

CREATE TRIGGER update_statements_updated_at BEFORE UPDATE ON owner.owner_statements FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();


--
-- Name: tenants update_tenant_tenants_updated_at; Type: TRIGGER; Schema: tenant; Owner: maggi_user
--

CREATE TRIGGER update_tenant_tenants_updated_at BEFORE UPDATE ON tenant.tenants FOR EACH ROW EXECUTE FUNCTION tenant.update_updated_at_column();


--
-- Name: sessions sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: auth; Owner: maggi_user
--

ALTER TABLE ONLY auth.sessions
    ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES user_management.users(id) ON DELETE CASCADE;


--
-- Name: owner_audit_logs owner_audit_logs_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_audit_logs
    ADD CONSTRAINT owner_audit_logs_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: owner_bank_accounts owner_bank_accounts_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_bank_accounts
    ADD CONSTRAINT owner_bank_accounts_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: owner_communications owner_communications_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_communications
    ADD CONSTRAINT owner_communications_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: owner_documents owner_documents_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_documents
    ADD CONSTRAINT owner_documents_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: owner_insurances owner_insurances_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_insurances
    ADD CONSTRAINT owner_insurances_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: owner_statement_items owner_statement_items_statement_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statement_items
    ADD CONSTRAINT owner_statement_items_statement_id_fkey FOREIGN KEY (statement_id) REFERENCES owner.owner_statements(id) ON DELETE CASCADE;


--
-- Name: owner_statements owner_statements_bank_account_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statements
    ADD CONSTRAINT owner_statements_bank_account_id_fkey FOREIGN KEY (bank_account_id) REFERENCES owner.owner_bank_accounts(id);


--
-- Name: owner_statements owner_statements_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.owner_statements
    ADD CONSTRAINT owner_statements_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: property_owners property_owners_owner_id_fkey; Type: FK CONSTRAINT; Schema: owner; Owner: maggi_user
--

ALTER TABLE ONLY owner.property_owners
    ADD CONSTRAINT property_owners_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE;


--
-- Name: properties properties_owner_id_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.properties
    ADD CONSTRAINT properties_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES user_management.users(id);


--
-- Name: properties properties_tenant_id_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.properties
    ADD CONSTRAINT properties_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);


--
-- Name: property_documents property_documents_property_id_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_documents
    ADD CONSTRAINT property_documents_property_id_fkey FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE;


--
-- Name: property_documents property_documents_uploaded_by_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_documents
    ADD CONSTRAINT property_documents_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES user_management.users(id);


--
-- Name: property_images property_images_property_id_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_images
    ADD CONSTRAINT property_images_property_id_fkey FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE;


--
-- Name: property_images property_images_uploaded_by_fkey; Type: FK CONSTRAINT; Schema: property; Owner: maggi_user
--

ALTER TABLE ONLY property.property_images
    ADD CONSTRAINT property_images_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES user_management.users(id);


--
-- Name: commissions commissions_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.commissions
    ADD CONSTRAINT commissions_payment_id_fkey FOREIGN KEY (payment_id) REFERENCES public.payments(id);


--
-- Name: commissions commissions_transaction_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.commissions
    ADD CONSTRAINT commissions_transaction_id_fkey FOREIGN KEY (transaction_id) REFERENCES public.transactions(id);


--
-- Name: commissions fk_commissions_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.commissions
    ADD CONSTRAINT fk_commissions_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: invoice_items fk_invoice_items_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoice_items
    ADD CONSTRAINT fk_invoice_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: invoices fk_invoices_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: payments fk_payments_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT fk_payments_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: revenues fk_revenues_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.revenues
    ADD CONSTRAINT fk_revenues_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: role_permissions fk_role_permissions_permission; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: role_permissions fk_role_permissions_role; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES public.roles(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: transactions fk_transactions_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT fk_transactions_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: user_roles fk_user_roles_role; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES public.roles(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: user_roles fk_user_roles_user; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: payment_workflows fk_workflows_tenant; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payment_workflows
    ADD CONSTRAINT fk_workflows_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id);


--
-- Name: invoice_items invoice_items_invoice_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.invoice_items
    ADD CONSTRAINT invoice_items_invoice_id_fkey FOREIGN KEY (invoice_id) REFERENCES public.invoices(id) ON DELETE CASCADE;


--
-- Name: payment_workflows payment_workflows_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payment_workflows
    ADD CONSTRAINT payment_workflows_payment_id_fkey FOREIGN KEY (payment_id) REFERENCES public.payments(id);


--
-- Name: payments payments_invoice_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_invoice_id_fkey FOREIGN KEY (invoice_id) REFERENCES public.invoices(id);


--
-- Name: revenues revenues_transaction_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.revenues
    ADD CONSTRAINT revenues_transaction_id_fkey FOREIGN KEY (transaction_id) REFERENCES public.transactions(id);


--
-- Name: transactions transactions_invoice_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_invoice_id_fkey FOREIGN KEY (invoice_id) REFERENCES public.invoices(id);


--
-- Name: transactions transactions_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: maggi_user
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_payment_id_fkey FOREIGN KEY (payment_id) REFERENCES public.payments(id);


--
-- Name: role_permissions role_permissions_permission_id_fkey; Type: FK CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.role_permissions
    ADD CONSTRAINT role_permissions_permission_id_fkey FOREIGN KEY (permission_id) REFERENCES user_management.permissions(id) ON DELETE CASCADE;


--
-- Name: role_permissions role_permissions_role_id_fkey; Type: FK CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.role_permissions
    ADD CONSTRAINT role_permissions_role_id_fkey FOREIGN KEY (role_id) REFERENCES user_management.roles(id) ON DELETE CASCADE;


--
-- Name: user_roles user_roles_role_id_fkey; Type: FK CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.user_roles
    ADD CONSTRAINT user_roles_role_id_fkey FOREIGN KEY (role_id) REFERENCES user_management.roles(id) ON DELETE CASCADE;


--
-- Name: user_roles user_roles_user_id_fkey; Type: FK CONSTRAINT; Schema: user_management; Owner: maggi_user
--

ALTER TABLE ONLY user_management.user_roles
    ADD CONSTRAINT user_roles_user_id_fkey FOREIGN KEY (user_id) REFERENCES user_management.users(id) ON DELETE CASCADE;


--
-- Name: owner_audit_logs; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owner_audit_logs ENABLE ROW LEVEL SECURITY;

--
-- Name: owner_bank_accounts; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owner_bank_accounts ENABLE ROW LEVEL SECURITY;

--
-- Name: owner_communications; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owner_communications ENABLE ROW LEVEL SECURITY;

--
-- Name: owner_documents; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owner_documents ENABLE ROW LEVEL SECURITY;

--
-- Name: owner_statements; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owner_statements ENABLE ROW LEVEL SECURITY;

--
-- Name: owners; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.owners ENABLE ROW LEVEL SECURITY;

--
-- Name: property_owners; Type: ROW SECURITY; Schema: owner; Owner: maggi_user
--

ALTER TABLE owner.property_owners ENABLE ROW LEVEL SECURITY;

--
-- PostgreSQL database dump complete
--

\unrestrict pommo6e2AM8EVs4m6taIrT7462bbaOnN3OfuQUhus4LRaquTWgcZcwUrC0UYeCY

