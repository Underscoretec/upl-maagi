-- Migration: Seed owner property mappings
-- Purpose: Link existing properties to owner amadou.diop@example.com for testing
-- Date: 2025-10-23
--
-- This migration creates property_owners records to link properties to their owners.
-- This is essential for the owner portal to display properties correctly.

-- +goose Up
-- Insert property ownership records for amadou.diop@example.com (Amadou Diop)
-- Owner ID: 550e8400-e29b-41d4-a716-446655440302
-- Tenant ID: 550e8400-e29b-41d4-a716-446655440001 (MAAGI Demo Company)

INSERT INTO owner.property_owners (
  id,
  tenant_id,
  owner_id,
  property_id,
  ownership_percentage,
  ownership_type,
  is_primary,
  is_active,
  start_date,
  created_at,
  updated_at,
  created_by
) VALUES
-- Villa Moderne à Almadies
(
  '550e8400-e29b-41d4-a716-446655440500'::uuid,
  '550e8400-e29b-41d4-a716-446655440001'::uuid,
  '550e8400-e29b-41d4-a716-446655440302'::uuid,
  '550e8400-e29b-41d4-a716-446655440400'::uuid,
  100.00,
  'full',
  true,
  true,
  '2024-01-15',
  NOW(),
  NOW(),
  '550e8400-e29b-41d4-a716-446655440301'::uuid
),
-- Appartement de Standing à Plateau
(
  '550e8400-e29b-41d4-a716-446655440501'::uuid,
  '550e8400-e29b-41d4-a716-446655440001'::uuid,
  '550e8400-e29b-41d4-a716-446655440302'::uuid,
  '550e8400-e29b-41d4-a716-446655440401'::uuid,
  100.00,
  'full',
  true,
  true,
  '2024-02-10',
  NOW(),
  NOW(),
  '550e8400-e29b-41d4-a716-446655440301'::uuid
),
-- Maison Familiale à Sicap Liberté
(
  '550e8400-e29b-41d4-a716-446655440502'::uuid,
  '550e8400-e29b-41d4-a716-446655440001'::uuid,
  '550e8400-e29b-41d4-a716-446655440302'::uuid,
  '550e8400-e29b-41d4-a716-446655440402'::uuid,
  100.00,
  'full',
  true,
  true,
  '2024-03-05',
  NOW(),
  NOW(),
  '550e8400-e29b-41d4-a716-446655440301'::uuid
)
ON CONFLICT (id) DO NOTHING;

-- +goose Down
-- Remove the property ownership records created by this migration
DELETE FROM owner.property_owners
WHERE id IN (
  '550e8400-e29b-41d4-a716-446655440500'::uuid,
  '550e8400-e29b-41d4-a716-446655440501'::uuid,
  '550e8400-e29b-41d4-a716-446655440502'::uuid
);
