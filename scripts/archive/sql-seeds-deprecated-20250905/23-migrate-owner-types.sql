-- Migration script to update owner_type values from natural_person/legal_entity to individual/corporate
-- This script should be run if the database already has owner records with the old values

-- First, temporarily drop the CHECK constraint
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;

-- Update existing owner_type values
UPDATE owner.owners 
SET owner_type = 'individual' 
WHERE owner_type = 'natural_person';

UPDATE owner.owners 
SET owner_type = 'corporate' 
WHERE owner_type = 'legal_entity';

-- Add the new CHECK constraint with the updated values
ALTER TABLE owner.owners 
ADD CONSTRAINT owners_owner_type_check 
CHECK (owner_type IN ('individual', 'corporate'));

-- Verify the changes
SELECT owner_type, COUNT(*) 
FROM owner.owners 
GROUP BY owner_type;