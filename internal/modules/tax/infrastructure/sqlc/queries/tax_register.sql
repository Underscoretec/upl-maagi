-- tax_register.sql — the tax status register (property tax redesign P0.5a): one row per tax file of a fiscal year,
-- with every figure read from the records the tax file and the Payment Center read. Nothing is stored.

-- name: ListRegisterRows :many
SELECT d.id, d.taxable_asset_id, d.taxpayer_profile_id, d.taxpayer_owner_id, d.currency, d.status, d.origin,
       d.carried_forward_arrears, d.owner_note, d.owner_note_updated_at,
       ta.label AS asset_label, ta.authority_reference AS asset_authority_reference,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       COALESCE(pta.taxpayer_type, '')::text AS taxpayer_type,
       (pta.id IS NULL OR COALESCE(length(pta.account_number_encrypted), 0) = 0)::boolean AS account_number_missing,
       COALESCE(props.items, '[]'::jsonb)::jsonb AS properties,
       COALESCE(nt.article_number, '')::text AS article_number,
       upper(trim(COALESCE(NULLIF(nt.accounting_post, ''), pta.accounting_post, '')))::text AS accounting_post,
       COALESCE(n.assessed, 0)::bigint AS assessed,
       COALESCE(n.notice_count, 0)::bigint AS notice_count,
       COALESCE(n.lines_to_complete, 0)::bigint AS lines_to_complete,
       COALESCE(n.imported_unverified, 0)::bigint AS notices_imported,
       COALESCE(prev.assessed, 0)::bigint AS previous_assessed,
       (prev.notice_count IS NOT NULL AND prev.notice_count > 0)::boolean AS previous_has_notice,
       d.previous_year_total, d.estimated_total,
       COALESCE(i.due_total, 0)::bigint AS obligations_total,
       COALESCE(i.paid_total, 0)::bigint AS paid_total,
       i.next_due_date::timestamptz AS next_due_date,
       COALESCE(i.overdue_amount, 0)::bigint AS overdue_amount,
       COALESCE(i.overdue_count, 0)::bigint AS overdue_count,
       COALESCE(nd.next_due_amount, 0)::bigint AS next_due_amount,
       COALESCE(al.from_reserve, 0)::bigint AS paid_from_reserve,
       COALESCE(al.advance, 0)::bigint AS paid_by_advance,
       COALESCE(al.receipts_missing, 0)::bigint AS center_receipts_missing,
       COALESCE(al.planned, 0)::bigint AS planned_amount,
       COALESCE(op.owner_direct, 0)::bigint AS paid_by_owner,
       COALESCE(op.opening, 0)::bigint AS paid_opening,
       COALESCE(op.receipts_missing, 0)::bigint AS owner_receipts_missing,
       COALESCE(cr.withholding, 0)::bigint AS credits_withholding,
       COALESCE(cr.relief, 0)::bigint AS credits_relief,
       COALESCE(cr.applied, 0)::bigint AS credits_applied,
       COALESCE(cr.held, 0)::bigint AS credits_held,
       st.last_statement_at::timestamptz AS last_statement_at,
       COALESCE(st.files_missing, 0)::bigint AS statement_files_missing,
       COALESCE(df.open_rows, 0)::bigint AS open_difference_rows,
       COALESCE(df.not_booked, false)::boolean AS paid_not_booked,
       EXISTS (SELECT 1 FROM tax.funding_plans fp
               JOIN tax.funding_plan_versions fv ON fv.plan_id = fp.id AND fv.tenant_id = fp.tenant_id
               WHERE fp.tenant_id = d.tenant_id AND fp.owner_id = d.taxpayer_owner_id AND fv.status = 'active')::boolean AS has_active_plan,
       EXISTS (SELECT 1 FROM tax.funding_plans fp
               JOIN tax.funding_plan_versions fv ON fv.plan_id = fp.id AND fv.tenant_id = fp.tenant_id
               WHERE fp.tenant_id = d.tenant_id AND fp.owner_id = d.taxpayer_owner_id AND fv.status = 'proposed')::boolean AS has_proposed_plan
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
LEFT JOIN LATERAL (
    SELECT jsonb_agg(jsonb_build_object('id', p.id, 'title', COALESCE(p.title, ''), 'code', COALESCE(p.property_code, ''))
                     ORDER BY tap.created_at) AS items
    FROM tax.taxable_asset_properties tap
    JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
) props ON true
LEFT JOIN LATERAL (
    SELECT tn.article_number, tn.accounting_post
    FROM tax.tax_notices tn
    WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
    ORDER BY tn.issue_date DESC, tn.created_at DESC LIMIT 1
) nt ON true
LEFT JOIN LATERAL (
    SELECT SUM(COALESCE((tn.amount->>'amount')::bigint, 0)) AS assessed, count(*) AS notice_count,
           count(*) FILTER (WHERE tn.lines_status = 'to_complete') AS lines_to_complete,
           count(*) FILTER (WHERE tn.verification = 'imported_unverified') AS imported_unverified
    FROM tax.tax_notices tn
    WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
) n ON true
LEFT JOIN LATERAL (
    -- The same asset's tax file of the year before: the reference an estimate cannot give (no estimate is stored).
    SELECT SUM(COALESCE((tn.amount->>'amount')::bigint, 0)) AS assessed, count(tn.id) AS notice_count
    FROM tax.annual_dossiers pd
    JOIN tax.fiscal_years pfy ON pfy.id = pd.fiscal_year_id AND pfy.tenant_id = pd.tenant_id
    JOIN tax.tax_notices tn ON tn.dossier_id = pd.id AND tn.tenant_id = pd.tenant_id AND tn.status <> 'cancelled'
    WHERE pd.tenant_id = d.tenant_id AND pd.taxable_asset_id = d.taxable_asset_id
      AND pfy.country_code = fy.country_code AND pfy.fiscal_year = fy.fiscal_year - 1
) prev ON true
LEFT JOIN LATERAL (
    SELECT SUM((ti.amount->>'amount')::bigint) AS due_total,
           SUM(COALESCE((ti.paid_amount->>'amount')::bigint, 0)) AS paid_total,
           MIN(ti.due_date) FILTER (WHERE ti.payment_status NOT IN ('paid', 'cancelled', 'waived')) AS next_due_date,
           SUM(GREATEST((ti.amount->>'amount')::bigint - COALESCE((ti.paid_amount->>'amount')::bigint, 0), 0))
               FILTER (WHERE ti.payment_status = 'overdue'
                          OR (ti.payment_status IN ('pending', 'due', 'partial') AND ti.due_date::date < CURRENT_DATE)) AS overdue_amount,
           count(*) FILTER (WHERE ti.payment_status = 'overdue'
                               OR (ti.payment_status IN ('pending', 'due', 'partial') AND ti.due_date::date < CURRENT_DATE)) AS overdue_count
    FROM tax.tax_installments ti
    WHERE ti.tenant_id = d.tenant_id AND ti.dossier_id = d.id AND ti.payment_status NOT IN ('cancelled', 'waived')
) i ON true
LEFT JOIN LATERAL (
    SELECT SUM(GREATEST((ti.amount->>'amount')::bigint - COALESCE((ti.paid_amount->>'amount')::bigint, 0), 0)) AS next_due_amount
    FROM tax.tax_installments ti
    WHERE ti.tenant_id = d.tenant_id AND ti.dossier_id = d.id AND ti.due_date = i.next_due_date
      AND ti.payment_status NOT IN ('paid', 'cancelled', 'waived')
) nd ON true
LEFT JOIN LATERAL (
    SELECT SUM(a.from_reserve_amount) FILTER (WHERE a.status = 'sent') AS from_reserve,
           SUM(a.advance_amount) FILTER (WHERE a.status = 'sent') AS advance,
           count(DISTINCT a.disbursement_id) FILTER (WHERE a.status = 'sent' AND a.receipt_status = 'missing') AS receipts_missing,
           SUM(a.amount) FILTER (WHERE a.status = 'planned') AS planned
    FROM tax.tax_payment_allocations a
    WHERE a.tenant_id = d.tenant_id AND a.dossier_id = d.id
) al ON true
LEFT JOIN LATERAL (
    SELECT SUM(p.payment_amount_amount) FILTER (WHERE p.source = 'owner_direct') AS owner_direct,
           SUM(p.payment_amount_amount) FILTER (WHERE p.source IN ('migration', 'dgi_statement')) AS opening,
           count(DISTINCT COALESCE(p.payment_group_id, p.id))
               FILTER (WHERE p.source = 'owner_direct' AND COALESCE(p.receipt_status, 'missing') = 'missing') AS receipts_missing
    FROM tax.tax_payments p
    WHERE p.tenant_id = d.tenant_id AND p.dossier_id = d.id
      AND COALESCE(p.status, '') NOT IN ('cancelled', 'in_progress', 'refunded')
) op ON true
LEFT JOIN LATERAL (
    SELECT SUM(cc.amount) FILTER (WHERE cc.source = 'renter_withholding') AS withholding,
           SUM(cc.amount) FILTER (WHERE cc.source = 'dgi_relief') AS relief,
           SUM(cc.amount) FILTER (WHERE NOT cc.held) AS applied,
           SUM(cc.amount) FILTER (WHERE cc.held) AS held
    FROM (
        SELECT c.amount, c.source,
               (cardinality(c.components) > 0
                AND EXISTS (SELECT 1 FROM tax.tax_notices tn
                            WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled')
                AND NOT EXISTS (SELECT 1 FROM tax.tax_notices tn
                                JOIN tax.tax_notice_lines nl ON nl.notice_id = tn.id AND nl.tenant_id = tn.tenant_id
                                WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
                                  AND nl.component_code = ANY(c.components))) AS held
        FROM tax.tax_credits c
        WHERE c.tenant_id = d.tenant_id AND c.owner_id = d.taxpayer_owner_id AND c.fiscal_year = fy.fiscal_year
          AND c.property_id IN (SELECT tap.property_id FROM tax.taxable_asset_properties tap
                                WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id)
    ) cc
) cr ON true
LEFT JOIN LATERAL (
    SELECT MAX(s.statement_at) FILTER (WHERE s.status = 'recorded') AS last_statement_at,
           count(*) FILTER (WHERE s.status = 'recorded' AND s.file_id IS NULL) AS files_missing
    FROM tax.dgi_account_statements s
    WHERE s.tenant_id = d.tenant_id AND s.taxpayer_profile_id = d.taxpayer_profile_id
) st ON true
LEFT JOIN LATERAL (
    SELECT count(*) AS open_rows,
           bool_or(r.differences @> '[{"code": "paid_in_maagi_not_booked"}]'::jsonb) AS not_booked
    FROM tax.dgi_account_statement_rows r
    JOIN tax.dgi_account_statements s ON s.id = r.statement_id AND s.tenant_id = r.tenant_id AND s.status = 'recorded'
    WHERE r.tenant_id = d.tenant_id AND r.dossier_id = d.id
      AND jsonb_array_length(r.differences) > 0 AND r.resolved_at IS NULL
) df ON true
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.fiscal_year_id = sqlc.arg('fiscal_year_id')
  AND (sqlc.narg('owner_id')::uuid IS NULL OR d.taxpayer_owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('search')::text IS NULL
       OR app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                         || ' ' || COALESCE(o.owner_code, '') || ' ' || ta.label || ' ' || ta.authority_reference
                         || ' ' || COALESCE(nt.article_number, '')
                         || ' ' || COALESCE((SELECT string_agg(COALESCE(p.title, '') || ' ' || COALESCE(p.property_code, ''), ' ')
                                             FROM tax.taxable_asset_properties tap
                                             JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
                                             WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id), ''))
          LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%')
ORDER BY owner_name, ta.label, d.id;
