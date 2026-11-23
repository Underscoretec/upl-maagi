-- +goose Up
-- +goose StatementBegin

-- Add version column for optimistic locking
ALTER TABLE financial.invoice_html_templates 
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

COMMENT ON COLUMN financial.invoice_html_templates.version IS 'Version number for optimistic locking';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE financial.invoice_html_templates 
DROP COLUMN IF EXISTS version;

-- +goose StatementEnd
