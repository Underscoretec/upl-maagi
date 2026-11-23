-- +goose Up
-- Migration: Backfill recurring fees into lease metadata
-- Purpose: Production leases were imported before the recurring_fees CSV column
--          was wired in the import processors. Dev has the correct data because
--          it was re-imported on 2026-04-04 with the updated processors.
--          This migration adds the Maintenance recurring fee to leases based on
--          a property→fee mapping derived from the import CSV data.
-- Join key: property title + neighborhood (unique across all properties with fees).
--           Property UUIDs differ between dev and production, but titles/neighborhoods
--           are stable because they come from the same import CSV.
-- Tenant scope:
--   Production: 2213f96a-cff4-4de3-b2ce-b48ed29e4431 (612 leases)
--               5decb7b8-e571-4e20-86b5-f3f4cd882402 (608 leases)
--   Dev:        1f5ad259-0055-4b05-bf3e-73edb815ea9c  (dev tenant)
-- Safety: Only updates leases whose properties match AND that do NOT already have
--         recurring fees. Dev leases (already populated) are untouched.
-- Date: 2026-04-17

UPDATE rental.leases l
SET metadata = jsonb_set(
    COALESCE(l.metadata, '{}'::jsonb),
    '{fees}',
    jsonb_build_object(
        'one_time_fees', COALESCE(l.metadata->'fees'->'one_time_fees', '[]'::jsonb),
        'recurring_fees', jsonb_build_array(
            jsonb_build_object(
                'id', '',
                'name', 'Maintenance',
                'amount', jsonb_build_object('amount', fee_map.fee_amount, 'currency', 'XOF'),
                'fee_type', 'recurring',
                'frequency', 'monthly',
                'mandatory', true,
                'refundable', false,
                'tax_exempt', false
            )
        )
    )
),
    updated_at = NOW()
FROM property.properties p
JOIN (VALUES
    -- Property title + neighborhood → Maintenance fee amount (XOF)
    -- Source: dev database, verified against original import CSV
    ('Angre_Bessikoi_IMMEUBLE', 'Angré Bessikoi', 10000),
    ('Appartement', '2 Plateaux Résidences les Vallons', 1500000),
    ('Appartement', 'Riviera Golf 1', 17000),
    ('Appartement 4 pièces (Immeuble IMPALA)', '2 Plateaux Vallon', 15000),
    ('Appartement Cocody Riviera Golf', 'RIVIERA GOLF ELIAS', 15000),
    ('IMMEUBLE (A / B)', 'Opération palmeraie Genie 1999', 10000),
    ('Immeuble R+1', 'Attoban', 5000),
    ('Immeuble R+1 / Cocody / Riviera Attoban', 'Riviera Attoban', 500000),
    ('Immeuble R+3 ( A / B /C)', 'ANGRé DJOROBITé', 5000),
    ('Property 489', 'ANGRé DJOROBITé', 5000),
    ('Villa Basse Modeste Cité Italia 2', 'MODESTE CITé ITALIA', 11000),
    ('Villa DUPLEX/ Bingerville Quartier Mitterrand Cité FDPF', 'Mitterand', 10000),
    ('Villa Duplex', 'Attoban', 7500),
    ('Villa Duplex', 'EMPT', 10000),
    ('Villa Duplex', 'Riviera Bonoumin Abri 2000', 1000000),
    ('Villa Duplex Yopougon Assonvon', 'ASSONVON', 2000),
    ('Villa basse', 'Riviera 3', 10000),
    ('Villa basse (SIPIM 4)', 'Riviera Palmeraie', 5000),
    ('Villa basse Magnin', 'Angré Bessikoi', 10000),
    ('Villa duplex', 'Angre Djibi', 20000),
    ('Villa duplex', 'Angré Bessikoi', 20000),
    ('Villa duplex', 'Riviera Bonoumin', 10000),
    ('Villa duplex', 'Synacass-ci 2', 15000)
) AS fee_map(property_title, property_neighborhood, fee_amount)
  ON p.title = fee_map.property_title
  AND p.neighborhood = fee_map.property_neighborhood
WHERE l.property_id = p.id
  AND l.tenant_id IN (
      '2213f96a-cff4-4de3-b2ce-b48ed29e4431'::uuid,
      '5decb7b8-e571-4e20-86b5-f3f4cd882402'::uuid
  )
  AND jsonb_array_length(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) = 0;

-- +goose Down
-- Remove the backfilled recurring fees (set back to empty array)
UPDATE rental.leases l
SET metadata = jsonb_set(
    l.metadata,
    '{fees,recurring_fees}',
    '[]'::jsonb
),
    updated_at = NOW()
FROM property.properties p
JOIN (VALUES
    ('Angre_Bessikoi_IMMEUBLE', 'Angré Bessikoi'),
    ('Appartement', '2 Plateaux Résidences les Vallons'),
    ('Appartement', 'Riviera Golf 1'),
    ('Appartement 4 pièces (Immeuble IMPALA)', '2 Plateaux Vallon'),
    ('Appartement Cocody Riviera Golf', 'RIVIERA GOLF ELIAS'),
    ('IMMEUBLE (A / B)', 'Opération palmeraie Genie 1999'),
    ('Immeuble R+1', 'Attoban'),
    ('Immeuble R+1 / Cocody / Riviera Attoban', 'Riviera Attoban'),
    ('Immeuble R+3 ( A / B /C)', 'ANGRé DJOROBITé'),
    ('Property 489', 'ANGRé DJOROBITé'),
    ('Villa Basse Modeste Cité Italia 2', 'MODESTE CITé ITALIA'),
    ('Villa DUPLEX/ Bingerville Quartier Mitterrand Cité FDPF', 'Mitterand'),
    ('Villa Duplex', 'Attoban'),
    ('Villa Duplex', 'EMPT'),
    ('Villa Duplex', 'Riviera Bonoumin Abri 2000'),
    ('Villa Duplex Yopougon Assonvon', 'ASSONVON'),
    ('Villa basse', 'Riviera 3'),
    ('Villa basse (SIPIM 4)', 'Riviera Palmeraie'),
    ('Villa basse Magnin', 'Angré Bessikoi'),
    ('Villa duplex', 'Angre Djibi'),
    ('Villa duplex', 'Angré Bessikoi'),
    ('Villa duplex', 'Riviera Bonoumin'),
    ('Villa duplex', 'Synacass-ci 2')
) AS fee_map(property_title, property_neighborhood)
  ON p.title = fee_map.property_title
  AND p.neighborhood = fee_map.property_neighborhood
WHERE l.property_id = p.id
  AND l.tenant_id IN (
      '2213f96a-cff4-4de3-b2ce-b48ed29e4431'::uuid,
      '5decb7b8-e571-4e20-86b5-f3f4cd882402'::uuid
  )
  AND jsonb_array_length(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) > 0;
