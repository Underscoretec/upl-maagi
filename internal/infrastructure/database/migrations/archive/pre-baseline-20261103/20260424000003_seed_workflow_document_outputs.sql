-- +goose Up
-- Migration: Seed document_outputs into existing workflow stage definitions
-- Purpose: Declares which document types each workflow stage can produce,
--          whether generation is enabled by default, and whether the document
--          is auto-sent after generation.  This data drives the Template-Workflow
--          Integration UI and the document-generation engine.
--
--          Targeted workflows and stages:
--            prospect_to_renter  → approved, lease_created, payment_received
--            lease_lifecycle     → active, terminated
--            maintenance_request → assigned
--
--          Each DO block merges document_outputs into matched stage objects
--          without touching any other stage or top-level config key.
-- Date: 2026-04-24

-- prospect_to_renter: approved stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "proposal_invoice", "enabled": false, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RAISE NOTICE 'prospect_to_renter not found'; RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'approved' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- prospect_to_renter: lease_created stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "proposal_invoice", "enabled": false, "auto_send": false}, {"document_type": "invoice", "enabled": false, "auto_send": false}, {"document_type": "lease_agreement", "enabled": false, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'lease_created' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- prospect_to_renter: payment_received stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "receipt", "enabled": true, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'payment_received' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- lease_lifecycle: active stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "invoice", "enabled": true, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'lease_lifecycle';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'active' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'lease_lifecycle';
END $$;
-- +goose StatementEnd

-- lease_lifecycle: terminated stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "termination_notice", "enabled": false, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'lease_lifecycle';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'terminated' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'lease_lifecycle';
END $$;
-- +goose StatementEnd

-- maintenance_request: assigned stage
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
    v_outputs JSONB := '[{"document_type": "work_order", "enabled": false, "auto_send": false}]';
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'maintenance_request';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'assigned' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage || jsonb_build_object('document_outputs', v_outputs), false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'maintenance_request';
END $$;
-- +goose StatementEnd


-- +goose Down
-- Remove document_outputs key from each affected stage

-- prospect_to_renter: approved
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'approved' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- prospect_to_renter: lease_created
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'lease_created' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- prospect_to_renter: payment_received
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'prospect_to_renter';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'payment_received' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'prospect_to_renter';
END $$;
-- +goose StatementEnd

-- lease_lifecycle: active
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'lease_lifecycle';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'active' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'lease_lifecycle';
END $$;
-- +goose StatementEnd

-- lease_lifecycle: terminated
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'lease_lifecycle';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'terminated' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'lease_lifecycle';
END $$;
-- +goose StatementEnd

-- maintenance_request: assigned
-- +goose StatementBegin
DO $$
DECLARE
    v_config JSONB;
    v_stages JSONB;
    v_stage  JSONB;
    v_idx    INTEGER;
BEGIN
    SELECT config INTO v_config FROM tenant.workflow_definitions WHERE workflow_type = 'maintenance_request';
    IF v_config IS NULL THEN RETURN; END IF;
    v_stages := v_config->'stages';
    FOR v_idx IN 0 .. jsonb_array_length(v_stages) - 1 LOOP
        v_stage := v_stages -> v_idx;
        IF v_stage->>'id' = 'assigned' THEN
            v_stages := jsonb_set(v_stages, ARRAY[v_idx::TEXT], v_stage - 'document_outputs', false);
            EXIT;
        END IF;
    END LOOP;
    UPDATE tenant.workflow_definitions SET config = jsonb_set(v_config, '{stages}', v_stages, false), updated_at = NOW() WHERE workflow_type = 'maintenance_request';
END $$;
-- +goose StatementEnd
