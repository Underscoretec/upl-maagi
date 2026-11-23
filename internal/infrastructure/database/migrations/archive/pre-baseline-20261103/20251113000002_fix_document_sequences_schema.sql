-- +goose Up
-- +goose StatementBegin

-- Add missing columns to document_sequences table
ALTER TABLE documents_management.document_sequences 
ADD COLUMN IF NOT EXISTS year INT NOT NULL DEFAULT EXTRACT(YEAR FROM CURRENT_DATE),
ADD COLUMN IF NOT EXISTS last_sequence INT NOT NULL DEFAULT 0;

-- Drop the old unique constraint
ALTER TABLE documents_management.document_sequences 
DROP CONSTRAINT IF EXISTS document_sequences_tenant_id_document_type_prefix_key;

-- Add new unique constraint with year
ALTER TABLE documents_management.document_sequences 
ADD CONSTRAINT document_sequences_tenant_year_type_unique 
UNIQUE (tenant_id, document_type, year);

-- Rename current_number to last_sequence if it exists
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'documents_management' 
        AND table_name = 'document_sequences' 
        AND column_name = 'current_number'
    ) THEN
        ALTER TABLE documents_management.document_sequences 
        RENAME COLUMN current_number TO last_sequence_old;
    END IF;
END $$;

-- Create index on year
CREATE INDEX IF NOT EXISTS idx_document_sequences_year 
ON documents_management.document_sequences(year);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the year-based unique constraint
ALTER TABLE documents_management.document_sequences 
DROP CONSTRAINT IF EXISTS document_sequences_tenant_year_type_unique;

-- Restore old unique constraint
ALTER TABLE documents_management.document_sequences 
ADD CONSTRAINT document_sequences_tenant_id_document_type_prefix_key 
UNIQUE (tenant_id, document_type, prefix);

-- Remove added columns
ALTER TABLE documents_management.document_sequences 
DROP COLUMN IF EXISTS year,
DROP COLUMN IF EXISTS last_sequence;

-- Drop the year index
DROP INDEX IF EXISTS documents_management.idx_document_sequences_year;

-- +goose StatementEnd
