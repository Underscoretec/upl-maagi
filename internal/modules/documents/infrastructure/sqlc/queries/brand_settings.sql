-- Documents module — documents.brand_settings.
-- FORCE RLS + tenant_isolation policy scope every row to the caller's tenant.
-- The GORM model keyed on tenant_id and mapped only a subset of columns; id,
-- created_at, logo_position and show_page_numbers were never written by GORM, so
-- they are left to their DB defaults here too.

-- name: FindBrandSettingsByTenantID :one
SELECT * FROM documents.brand_settings
WHERE tenant_id = $1;

-- name: CreateBrandSettings :exec
INSERT INTO documents.brand_settings (
    tenant_id, company_name, company_tagline, company_email, company_phone,
    company_website, company_address, tax_id, logo_url, logo_width, logo_height,
    stamp_url, stamp_width, stamp_height, primary_color, secondary_color,
    accent_color, text_color, background_color, primary_font, secondary_font,
    font_size, page_size, page_orientation, margin_top, margin_bottom,
    margin_left, margin_right, watermark_enabled, watermark_text,
    watermark_opacity, footer_text, footer_font_size, updated_at, updated_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, $11,
    $12, $13, $14, $15, $16,
    $17, $18, $19, $20, $21,
    $22, $23, $24, $25, $26,
    $27, $28, $29, $30,
    $31, $32, $33, $34, $35
);

-- name: UpdateBrandSettings :execrows
-- Mirrors BrandSettingsRepository.Update (WHERE tenant_id; full-column SET of the
-- GORM-mapped columns — the aggregate is loaded-then-modified before save).
UPDATE documents.brand_settings
SET
    company_name = $2,
    company_tagline = $3,
    company_email = $4,
    company_phone = $5,
    company_website = $6,
    company_address = $7,
    tax_id = $8,
    logo_url = $9,
    logo_width = $10,
    logo_height = $11,
    stamp_url = $12,
    stamp_width = $13,
    stamp_height = $14,
    primary_color = $15,
    secondary_color = $16,
    accent_color = $17,
    text_color = $18,
    background_color = $19,
    primary_font = $20,
    secondary_font = $21,
    font_size = $22,
    page_size = $23,
    page_orientation = $24,
    margin_top = $25,
    margin_bottom = $26,
    margin_left = $27,
    margin_right = $28,
    watermark_enabled = $29,
    watermark_text = $30,
    watermark_opacity = $31,
    footer_text = $32,
    footer_font_size = $33,
    updated_at = $34,
    updated_by = $35
WHERE tenant_id = $1;

-- name: DeleteBrandSettings :execrows
DELETE FROM documents.brand_settings
WHERE tenant_id = $1;
