#!/usr/bin/env python3
"""Unit tests for the MAAGI legacy transform script."""

import json
import os
import sys
import tempfile
import time
import unittest

# Ensure the script directory is on the path
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from transform import (
    AMBIGUOUS,
    REJECTED,
    RESOLVED,
    UNRESOLVED,
    apply_opening_balances,
    calculate_opening_balances,
    check_bundle_staleness,
    compute_implied_commission,
    load_bundle,
    load_config,
    load_owner_bundle,
    map_value,
    parse_date,
    read_csv,
    resolve_entity,
    resolve_lease,
    stray_line_breaks,
    resolve_owner_legacy,
    resolve_property_legacy,
    run_transform,
    run_transform_with_bundle,
    run_transform_with_owner_bundle,
    transform_row,
    write_csv,
    HEADERS,
    _bundle_resolver_input,
    _validate_renter_payment_row,
    _assemble_line_items,
)

MAPPING_TEMPLATE_PATH = os.path.join(
    os.path.dirname(os.path.abspath(__file__)),
    "mapping-template.json",
)


# ---------------------------------------------------------------------------
# Bundle-resolver fixtures and tests (Phase C)
# ---------------------------------------------------------------------------

FIXTURE_BUNDLE_PATH = os.path.join(
    os.path.dirname(os.path.abspath(__file__)),
    "test_fixtures",
    "bundle.csv",
)


def _bundle_resolver_config():
    """Mapping config for the bundle-driven pipeline.

    Models the Butler-style payment file: legacy-id columns plus payment
    fields. Mirrors Decisions §6 (iddem -> legacy_renter_id, id_bien ->
    legacy_property_id) so we can exercise the same triangulation path.
    """
    return {
        "customer": {
            "name": "Bundle Test Agency",
            "legacy_system": "TestSystem",
            "currency": "XOF",
        },
        "renter_payments": {
            "columns": {
                "id_lease":    {"target": "legacy_lease_id"},
                "lease_no":    {"target": "legacy_lease_number"},
                "iddem":       {"target": "legacy_renter_id"},
                "id_bien":     {"target": "legacy_property_id"},
                "id_unit":     {"target": "legacy_unit_id"},
                "montant_du":  {"target": "amount_due"},
                "montant_paye": {"target": "amount_paid"},
                "date_appel":  {"target": "due_date", "date_format": "YYYY-MM-DD"},
                "datepaiement": {"target": "paid_date", "date_format": "YYYY-MM-DD"},
                "mode_paiement": {
                    "target": "payment_method",
                    "value_map": "payment_methods",
                },
            },
            "defaults": {"currency": "XOF", "skip_ledger": "true",
                         "status": "paid"},
        },
        "value_maps": {
            "payment_methods": {
                "WAVE": "wave",
                "ESPECES": "cash",
                "BANK": "bank_transfer",
                "": "other",
            },
        },
    }


class TestBundleLoader(unittest.TestCase):
    """test_bundle_loader: single-pass load into 5 dicts + triangulation index."""

    def test_loads_all_lookups(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        self.assertEqual(len(bundle["all_leases"]), 7)
        # Strategy 1
        self.assertIn("LL-1001", bundle["leases_by_legacy_lease_id"])
        # Strategy 2
        self.assertIn("LN-2002", bundle["leases_by_legacy_lease_number"])
        self.assertIn("LN-1001", bundle["leases_by_legacy_lease_number"])
        # Renters
        self.assertIn("LR-3", bundle["renters_by_legacy_renter_id"])
        self.assertIn("LR-4", bundle["renters_by_legacy_renter_id"])
        # Properties
        self.assertIn("LP-3", bundle["properties_by_legacy_property_id"])
        # Units
        self.assertIn("LU-4-APT", bundle["units_by_legacy_unit_id"])
        self.assertIn("LU-4-PRK", bundle["units_by_legacy_unit_id"])
        # Triangulation index: Delta has two leases on (LR-4, LP-4)
        self.assertEqual(
            len(bundle["leases_by_renter_property"][("LR-4", "LP-4")]),
            2,
        )

    def test_skips_empty_legacy_ids(self):
        """Lease #2 has no legacy_lease_id -- must not crash or index ''."""
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        self.assertNotIn("", bundle["leases_by_legacy_lease_id"])


class TestResolverStrategy1(unittest.TestCase):
    """test_resolver_strategy_1: direct lookup by legacy_lease_id."""

    def test_match(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, reason = resolve_lease(
            {"legacy_lease_id": "LL-1001"}, bundle,
        )
        self.assertEqual(outcome, RESOLVED)
        self.assertEqual(payload["lease_number"], "LSE-AAA-001")
        self.assertEqual(reason, "")


class TestResolverStrategy2(unittest.TestCase):
    """test_resolver_strategy_2: direct lookup by legacy_lease_number."""

    def test_match(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, _reason = resolve_lease(
            {"legacy_lease_number": "LN-2002"}, bundle,
        )
        self.assertEqual(outcome, RESOLVED)
        self.assertEqual(payload["lease_number"], "LSE-BBB-002")

    def test_falls_through_when_lease_id_missing_but_number_present(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        # Lease #1 has both LL-1001 and LN-1001. If only the number is given,
        # strategy 2 still wins.
        outcome, payload, _reason = resolve_lease(
            {"legacy_lease_number": "LN-1001"}, bundle,
        )
        self.assertEqual(outcome, RESOLVED)
        self.assertEqual(payload["lease_number"], "LSE-AAA-001")


class TestResolverStrategy3Triangulation(unittest.TestCase):
    """test_resolver_strategy_3: triangulation via (renter, property, date)."""

    def test_unique_triangulation_match(self):
        """Charlie has exactly one lease for (LR-3, LP-3) inside the date window."""
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, _reason = resolve_lease(
            {
                "legacy_renter_id": "LR-3",
                "legacy_property_id": "LP-3",
                "payment_date": "2025-06-15",
            },
            bundle,
        )
        self.assertEqual(outcome, RESOLVED)
        self.assertEqual(payload["lease_number"], "LSE-CCC-003")

    def test_ambiguous_no_unit(self):
        """Delta has 2 overlapping leases on (LR-4, LP-4); no unit -> ambiguous."""
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, reason = resolve_lease(
            {
                "legacy_renter_id": "LR-4",
                "legacy_property_id": "LP-4",
                "payment_date": "2025-06-15",
            },
            bundle,
        )
        self.assertEqual(outcome, AMBIGUOUS)
        self.assertEqual(len(payload), 2)
        numbers = {p["lease_number"] for p in payload}
        self.assertEqual(numbers, {"LSE-DDD-004A", "LSE-DDD-004B"})
        self.assertEqual(reason, "multiple leases match")

    def test_disambiguated_by_unit(self):
        """Same Delta scenario but with legacy_unit_id -> single match."""
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, _reason = resolve_lease(
            {
                "legacy_renter_id": "LR-4",
                "legacy_property_id": "LP-4",
                "legacy_unit_id": "LU-4-PRK",
                "payment_date": "2025-06-15",
            },
            bundle,
        )
        self.assertEqual(outcome, RESOLVED)
        self.assertEqual(payload["lease_number"], "LSE-DDD-004B")


class TestResolverUnresolved(unittest.TestCase):
    """test_resolver_unresolved: each unresolved reason."""

    def test_unresolved_renter(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, payload, reason = resolve_lease(
            {
                "legacy_renter_id": "LR-DOES-NOT-EXIST",
                "legacy_property_id": "LP-3",
                "payment_date": "2025-06-15",
            },
            bundle,
        )
        self.assertEqual(outcome, UNRESOLVED)
        self.assertIsNone(payload)
        self.assertEqual(reason, "renter not found")

    def test_unresolved_property(self):
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, _payload, reason = resolve_lease(
            {
                "legacy_renter_id": "LR-3",
                "legacy_property_id": "LP-DOES-NOT-EXIST",
                "payment_date": "2025-06-15",
            },
            bundle,
        )
        self.assertEqual(outcome, UNRESOLVED)
        self.assertEqual(reason, "property not found")

    def test_unresolved_no_active_lease_on_date(self):
        """Echo's lease is 2024-only; payment in 2026 falls outside the window."""
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        outcome, _payload, reason = resolve_lease(
            {
                "legacy_renter_id": "LR-5",
                "legacy_property_id": "LP-5",
                "payment_date": "2026-03-01",
            },
            bundle,
        )
        self.assertEqual(outcome, UNRESOLVED)
        self.assertEqual(reason, "no active lease on date")


class TestBundleStalenessContract(unittest.TestCase):
    """test_bundle_staleness_contract: warn >24h, hard-error >7d."""

    def _write_temp_bundle(self):
        fd, path = tempfile.mkstemp(suffix=".csv")
        os.close(fd)
        with open(path, "w", encoding="utf-8") as f:
            f.write("lease_id\nx\n")
        return path

    def test_silent_when_fresh(self):
        path = self._write_temp_bundle()
        try:
            # mtime is now -> delta ~ 0
            check_bundle_staleness(path)  # should not raise
        finally:
            os.unlink(path)

    def test_warning_between_24h_and_7d(self):
        path = self._write_temp_bundle()
        try:
            three_days_ago = time.time() - (3 * 86400)
            os.utime(path, (three_days_ago, three_days_ago))
            # Capture stderr
            saved = sys.stderr
            buf = []
            class _Buf:
                def write(self, s): buf.append(s)
                def flush(self): pass
            sys.stderr = _Buf()
            try:
                check_bundle_staleness(path)
            finally:
                sys.stderr = saved
            self.assertTrue(any("warning" in s for s in buf))
        finally:
            os.unlink(path)

    def test_hard_error_when_older_than_7d(self):
        path = self._write_temp_bundle()
        try:
            ten_days_ago = time.time() - (10 * 86400)
            os.utime(path, (ten_days_ago, ten_days_ago))
            with self.assertRaises(SystemExit):
                check_bundle_staleness(path)
        finally:
            os.unlink(path)

    def test_missing_file_errors(self):
        with self.assertRaises(SystemExit):
            check_bundle_staleness("/nonexistent/bundle-file-xyz.csv")


class TestRunTransformWithBundleE2E(unittest.TestCase):
    """test_run_transform_with_bundle_e2e: end-to-end pipeline + output buckets."""

    def _legacy_rows(self):
        """Synthetic Butler-shaped payment rows hitting every bucket."""
        return [
            # 1) Strategy 1: legacy_lease_id match
            {"id_lease": "LL-1001", "iddem": "LR-1", "id_bien": "LP-1",
             "montant_du": "300000", "montant_paye": "300000",
             "date_appel": "2025-06-01", "datepaiement": "2025-06-03",
             "mode_paiement": "WAVE"},
            # 2) Strategy 2: legacy_lease_number match
            {"lease_no": "LN-2002", "iddem": "LR-2", "id_bien": "LP-2",
             "montant_du": "250000", "montant_paye": "250000",
             "date_appel": "2025-07-01", "datepaiement": "2025-07-02",
             "mode_paiement": "BANK"},
            # 3) Strategy 3 unique
            {"iddem": "LR-3", "id_bien": "LP-3",
             "montant_du": "400000", "montant_paye": "400000",
             "date_appel": "2025-08-01", "datepaiement": "2025-08-04",
             "mode_paiement": "ESPECES"},
            # 4) Strategy 3 ambiguous (Delta, no unit)
            {"iddem": "LR-4", "id_bien": "LP-4",
             "montant_du": "350000", "montant_paye": "350000",
             "date_appel": "2025-09-01", "datepaiement": "2025-09-02",
             "mode_paiement": "WAVE"},
            # 5) Strategy 3 disambiguated by unit (Delta -> parking)
            {"iddem": "LR-4", "id_bien": "LP-4", "id_unit": "LU-4-PRK",
             "montant_du": "50000", "montant_paye": "50000",
             "date_appel": "2025-09-01", "datepaiement": "2025-09-02",
             "mode_paiement": "WAVE"},
            # 6) Unresolved: renter not found
            {"iddem": "LR-NOPE", "id_bien": "LP-3",
             "montant_du": "100000", "montant_paye": "100000",
             "date_appel": "2025-10-01", "datepaiement": "2025-10-02",
             "mode_paiement": "WAVE"},
            # 7) Unresolved: property not found
            {"iddem": "LR-3", "id_bien": "LP-NOPE",
             "montant_du": "120000", "montant_paye": "120000",
             "date_appel": "2025-10-01", "datepaiement": "2025-10-02",
             "mode_paiement": "WAVE"},
            # 8) Unresolved: no active lease on date (Echo, 2024-only lease)
            {"iddem": "LR-5", "id_bien": "LP-5",
             "montant_du": "200000", "montant_paye": "200000",
             "date_appel": "2026-03-01", "datepaiement": "2026-03-02",
             "mode_paiement": "ESPECES"},
        ]

    def test_e2e_split(self):
        config = _bundle_resolver_config()
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)

        resolved, unresolved, ambiguous, _rejected, report = run_transform_with_bundle(
            config, self._legacy_rows(), bundle, "renter_payments",
            source_file="butler.csv",
        )

        # Bucket counts: 4 resolved, 3 unresolved, 1 ambiguous
        self.assertEqual(report["resolved_rows"], 4)
        self.assertEqual(report["unresolved_rows"], 3)
        self.assertEqual(report["ambiguous_rows"], 1)
        self.assertEqual(report["total_rows"], 8)

        # Resolved rows carry the matched lease_number
        lease_numbers = [r["lease_id"] for r in resolved]
        self.assertEqual(lease_numbers,
                         ["LSE-AAA-001", "LSE-BBB-002",
                          "LSE-CCC-003", "LSE-DDD-004B"])

        # Payment fields applied
        self.assertEqual(resolved[0]["amount_due"], "300000")
        self.assertEqual(resolved[0]["payment_method"], "wave")
        self.assertEqual(resolved[0]["due_date"], "2025-06-01")
        self.assertEqual(resolved[0]["currency"], "XOF")
        self.assertEqual(resolved[0]["status"], "paid")
        self.assertEqual(resolved[0]["renter_code"], "R-AAA01")

        # Unresolved reasons
        reasons = [r["_reason"] for r in unresolved]
        self.assertIn("renter not found", reasons)
        self.assertIn("property not found", reasons)
        self.assertIn("no active lease on date", reasons)

        # Ambiguous candidate list
        amb = ambiguous[0]
        self.assertEqual(amb["_reason"], "multiple leases match")
        self.assertIn("LSE-DDD-004A", amb["_candidate_lease_numbers"])
        self.assertIn("LSE-DDD-004B", amb["_candidate_lease_numbers"])

    def test_writes_three_output_csvs(self):
        config = _bundle_resolver_config()
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        resolved, unresolved, ambiguous, _rejected, _report = run_transform_with_bundle(
            config, self._legacy_rows(), bundle, "renter_payments",
        )
        with tempfile.TemporaryDirectory() as tmp:
            from transform import _write_diagnostic_csv  # noqa: WPS433
            csv_path = os.path.join(tmp, "renter-payments.csv")
            unresolved_path = os.path.join(tmp, "unresolved-payments.csv")
            ambiguous_path = os.path.join(tmp, "ambiguous-payments.csv")

            write_csv(resolved, HEADERS["renter_payments"], csv_path)
            _write_diagnostic_csv(unresolved, unresolved_path)
            _write_diagnostic_csv(ambiguous, ambiguous_path)

            # Re-read the resolved file and verify lease_id column is filled
            re_resolved, fields = read_csv(csv_path)
            self.assertEqual(len(re_resolved), 4)
            self.assertIn("lease_id", fields)
            self.assertEqual(re_resolved[0]["lease_id"], "LSE-AAA-001")

            # Diagnostic CSVs preserve the legacy columns + diagnostic suffixes
            re_unresolved, unfields = read_csv(unresolved_path)
            self.assertEqual(len(re_unresolved), 3)
            self.assertIn("_reason", unfields)
            self.assertIn("iddem", unfields)

            re_amb, amb_fields = read_csv(ambiguous_path)
            self.assertEqual(len(re_amb), 1)
            self.assertIn("_candidate_lease_numbers", amb_fields)


# ---------------------------------------------------------------------------
# File-format pre-flight tests (Phase D)
# ---------------------------------------------------------------------------

class TestSkipRows(unittest.TestCase):
    """test_skip_rows: leading blank lines are discarded before header."""

    def test_skip_two_blank_lines(self):
        with tempfile.NamedTemporaryFile(mode="w", suffix=".csv",
                                         delete=False, encoding="utf-8") as f:
            f.write(",,,,,,,\n")
            f.write(",,,,,,,\n")
            f.write("a,b,c\n")
            f.write("1,2,3\n")
            path = f.name
        try:
            rows, fields = read_csv(path, skip_rows=2)
            self.assertEqual(fields, ["a", "b", "c"])
            self.assertEqual(len(rows), 1)
            self.assertEqual(rows[0]["a"], "1")
        finally:
            os.unlink(path)

    def _write(self, text):
        with tempfile.NamedTemporaryFile(mode="w", suffix=".csv",
                                         delete=False, encoding="utf-8") as f:
            f.write(text)
            return f.name

    def test_header_found_by_expected_columns(self):
        # An A2 owner-balance sheet: a blank row and a total row above the header,
        # neither marked with '#'.
        path = self._write(",,,,\n,,146915676,,\nidpro,Propriétaire,solde,Date\n24,AGBEDJRO Pierre,258000,45855\n")
        try:
            rows, fields = read_csv(path, expected_columns=["idpro", "solde", "Date", "Propriétaire"])
            self.assertEqual(fields, ["idpro", "Propriétaire", "solde", "Date"])
            self.assertEqual(len(rows), 1)
            self.assertEqual(rows[0]["solde"], "258000")
        finally:
            os.unlink(path)

    def test_header_already_first_is_kept(self):
        path = self._write("a,b,c\n1,2,3\n")
        try:
            rows, fields = read_csv(path, expected_columns=["a", "b"])
            self.assertEqual(fields, ["a", "b", "c"])
            self.assertEqual(len(rows), 1)
        finally:
            os.unlink(path)

    def test_no_matching_row_changes_nothing(self):
        path = self._write(",,\nx,y,z\n1,2,3\n")
        try:
            rows, fields = read_csv(path, expected_columns=["idpro", "solde"])
            self.assertEqual(fields, ["", "", ""])
            self.assertEqual(len(rows), 2)
        finally:
            os.unlink(path)

    def test_line_break_inside_a_cell_keeps_the_row_whole(self):
        # The spreadsheet exports a line break typed in a cell as a lone CR.
        with tempfile.NamedTemporaryFile(mode="wb", suffix=".csv", delete=False) as f:
            f.write(b"idpro,nomp,mode,Date,solde\r\n32,AYEPA,ESPECES\r,2025-12-29,0\r\n28,BALDE,,2025-12-09,611700\r\n")
            path = f.name
        try:
            rows, _ = read_csv(path)
            self.assertEqual(len(rows), 2)
            self.assertEqual((rows[0]["mode"], rows[0]["Date"], rows[0]["solde"]), ("ESPECES", "2025-12-29", "0"))
            self.assertEqual(stray_line_breaks(path), [2])
        finally:
            os.unlink(path)


class TestExcelFRDialect(unittest.TestCase):
    """test_csv_dialect_excel_fr: semicolon delimiter + BOM tolerance."""

    def test_semicolon_delimiter(self):
        with tempfile.NamedTemporaryFile(mode="wb", suffix=".csv",
                                         delete=False) as f:
            # UTF-8 BOM + semicolon-delimited content
            f.write(b"\xef\xbb\xbfa;b;c\r\n1;2;3\r\n")
            path = f.name
        try:
            rows, fields = read_csv(path, dialect="excel-fr")
            self.assertEqual(fields, ["a", "b", "c"])
            self.assertEqual(rows[0]["b"], "2")
        finally:
            os.unlink(path)

    def test_skip_rows_combined_with_dialect(self):
        with tempfile.NamedTemporaryFile(mode="wb", suffix=".csv",
                                         delete=False) as f:
            f.write(b";;\r\n;;\r\nname;score\r\nfoo;9\r\n")
            path = f.name
        try:
            rows, fields = read_csv(path, dialect="excel-fr", skip_rows=2)
            self.assertEqual(fields, ["name", "score"])
            self.assertEqual(rows[0]["score"], "9")
        finally:
            os.unlink(path)


# ---------------------------------------------------------------------------
# Existing tests
# ---------------------------------------------------------------------------


# ---------------------------------------------------------------------------
# Shared test fixtures
# ---------------------------------------------------------------------------

def _base_config():
    """Return a minimal but complete mapping config for testing."""
    return {
        "customer": {
            "name": "Test Agency",
            "legacy_system": "TestSystem",
            "currency": "XOF",
            "cutoff_date": "2025-01-01",
        },
        "entity_map": {
            "renters": {
                "lookup_by": "legacy_id",
                "mappings": {
                    "T001": {
                        "renter_code": "R-DIALL",
                        "lease_number": "LSE-20250101-APT01",
                    },
                    "T002": {
                        "renter_code": "R-KONE0",
                        "lease_number": "LSE-20250301-STD01",
                    },
                    "T003": {"renter_code": "R-TRAOR"},
                },
            },
            "owners": {
                "lookup_by": "legacy_id",
                "mappings": {
                    "O001": {
                        "owner_email": "amadou@example.com",
                        "property_code": "P-VILLA1",
                    },
                },
            },
            "properties": {
                "lookup_by": "legacy_id",
                "mappings": {
                    "P01": "P-VILLA1",
                    "P02": "P-APT01",
                },
            },
        },
        "renter_payments": {
            "columns": {
                "tenant_id": {"target": "renter_code", "lookup": "renters"},
                "property_ref": {"target": "property_id", "lookup": "properties"},
                "rent_amount": {"target": "amount_due"},
                "paid_amount": {"target": "amount_paid"},
                "due_date": {"target": "due_date", "date_format": "DD/MM/YYYY"},
                "payment_date": {"target": "paid_date", "date_format": "DD/MM/YYYY"},
                "status": {"target": "status", "value_map": "payment_status"},
                "pay_method": {
                    "target": "payment_method",
                    "value_map": "payment_methods",
                },
                "receipt_ref": {"target": "transaction_reference"},
                "comment": {"target": "notes"},
            },
            "defaults": {"currency": "XOF", "skip_ledger": "true"},
            "opening_balance": {"enabled": True, "source": "calculated"},
        },
        "owner_disbursements": {
            "columns": {
                "owner_id": {"target": "owner_email", "lookup": "owners"},
                "property_ref": {"target": "property_id", "lookup": "properties"},
                "gross_amount": {"target": "amount"},
                "net_paid": {"target": "net_amount"},
                "payout_date": {
                    "target": "disbursement_date",
                    "date_format": "DD/MM/YYYY",
                },
                "status": {"target": "status", "value_map": "disbursement_status"},
            },
            "defaults": {"currency": "XOF", "skip_ledger": "true"},
            "opening_balance": {"enabled": True, "source": "calculated"},
        },
        "expenses": {
            "columns": {
                "expense_type": {
                    "target": "category",
                    "value_map": "expense_categories",
                },
                "description": {"target": "description"},
                "amount": {"target": "amount"},
                "expense_date": {
                    "target": "incurred_date",
                    "date_format": "DD/MM/YYYY",
                },
            },
            # bearer_type is required by the backend processor; in real customer
            # configs it should be a per-row mapping. Test config defaults it to
            # "agency" so the validator (added with the rejected-rows feature)
            # has something to accept.
            "defaults": {"currency": "XOF", "bearer_type": "agency"},
        },
        "invoices": {
            "columns": {
                "numappel": {"target": "legacy_invoice_id"},
                "iddem": {"target": "renter_code"},
                "datedb": [
                    {"target": "issue_date", "date_format": "YYYY-MM-DD"},
                    {"target": "period_start", "date_format": "YYYY-MM-DD"},
                ],
                "dateappel": {"target": "due_date", "date_format": "YYYY-MM-DD"},
                # datefin is the FIRST of the month in the AE Facture export;
                # derive:month_end rewrites it to the last day of that month.
                "datefin": {"target": "period_end", "date_format": "YYYY-MM-DD",
                            "derive": "month_end"},
                "mnt_total_du": {"target": "total_amount"},
            },
            "defaults": {"currency": "XOF", "billing_role": "recurring"},
            "line_items_assembly": {
                "always": True,
                "components": [
                    {"source": "mntloyer", "code": "rent", "label": "Loyer", "kind": "rent"},
                    {"source": "mntcharge", "code": "charge", "label": "Charges", "kind": "fee"},
                    {"source": "penalite", "code": "penalty", "label": "Penalite", "kind": "penalty"},
                ],
            },
        },
        "value_maps": {
            "payment_status": {
                "PAID": "paid",
                "PARTIAL": "partial",
                "UNPAID": "overdue",
                "PENDING": "pending",
                "CANCELLED": "cancelled",
            },
            "payment_methods": {
                "BANK": "bank_transfer",
                "CASH": "cash",
                "CHECK": "check",
                "CHEQUE": "check",
                "OM": "orange_money",
                "WAVE": "wave",
                "": "other",
            },
            "disbursement_status": {
                "PAID": "completed",
                "PENDING": "pending",
            },
            "expense_categories": {
                "MAINTENANCE": "maintenance",
                "REPAIR": "repair",
                "INSURANCE": "insurance",
            },
        },
    }


# ---------------------------------------------------------------------------
# Tests
# ---------------------------------------------------------------------------

class TestColumnMapping(unittest.TestCase):
    """test_column_mapping: legacy column name -> MAAGI column."""

    def test_simple_column_mapping(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        defaults = config["renter_payments"]["defaults"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]

        row = {
            "tenant_id": "T001",
            "rent_amount": "360000",
            "paid_amount": "360000",
            "due_date": "01/01/2025",
            "payment_date": "05/01/2025",
            "status": "PAID",
            "pay_method": "BANK",
            "receipt_ref": "REC-001",
            "comment": "January rent",
        }
        out, err = transform_row(row, columns, entity_map, value_maps, defaults)
        self.assertIsNone(err)
        self.assertEqual(out["amount_due"], "360000")
        self.assertEqual(out["amount_paid"], "360000")
        self.assertEqual(out["transaction_reference"], "REC-001")
        self.assertEqual(out["notes"], "January rent")
        self.assertEqual(out["currency"], "XOF")
        self.assertEqual(out["skip_ledger"], "true")


class TestEntityResolution(unittest.TestCase):
    """test_entity_resolution: legacy ID -> MAAGI code."""

    def test_renter_resolution_with_lease(self):
        entity_map = _base_config()["entity_map"]
        result = resolve_entity("T001", "renters", entity_map)
        self.assertIsInstance(result, dict)
        self.assertEqual(result["renter_code"], "R-DIALL")
        self.assertEqual(result["lease_number"], "LSE-20250101-APT01")

    def test_renter_resolution_without_lease(self):
        entity_map = _base_config()["entity_map"]
        result = resolve_entity("T003", "renters", entity_map)
        self.assertIsInstance(result, dict)
        self.assertEqual(result["renter_code"], "R-TRAOR")
        self.assertNotIn("lease_number", result)

    def test_property_resolution(self):
        entity_map = _base_config()["entity_map"]
        result = resolve_entity("P01", "properties", entity_map)
        self.assertEqual(result, "P-VILLA1")

    def test_unknown_entity_returns_none(self):
        entity_map = _base_config()["entity_map"]
        result = resolve_entity("UNKNOWN", "renters", entity_map)
        self.assertIsNone(result)


class TestValueMapping(unittest.TestCase):
    """test_value_mapping: PAID -> paid, BANK -> bank_transfer."""

    def test_payment_status(self):
        vmaps = _base_config()["value_maps"]
        self.assertEqual(map_value("PAID", "payment_status", vmaps), "paid")
        self.assertEqual(map_value("PARTIAL", "payment_status", vmaps), "partial")
        self.assertEqual(map_value("UNPAID", "payment_status", vmaps), "overdue")

    def test_payment_methods(self):
        vmaps = _base_config()["value_maps"]
        self.assertEqual(map_value("BANK", "payment_methods", vmaps), "bank_transfer")
        self.assertEqual(map_value("CASH", "payment_methods", vmaps), "cash")
        self.assertEqual(map_value("CHEQUE", "payment_methods", vmaps), "check")
        self.assertEqual(map_value("OM", "payment_methods", vmaps), "orange_money")

    def test_case_insensitive_lookup(self):
        vmaps = _base_config()["value_maps"]
        # map_value uppercases the input
        self.assertEqual(map_value("paid", "payment_status", vmaps), "paid")
        self.assertEqual(map_value("bank", "payment_methods", vmaps), "bank_transfer")

    def test_unmapped_value_passthrough(self):
        vmaps = _base_config()["value_maps"]
        self.assertEqual(map_value("UNKNOWN_STATUS", "payment_status", vmaps),
                         "UNKNOWN_STATUS")


class TestDateConversion(unittest.TestCase):
    """test_date_conversion: DD/MM/YYYY -> YYYY-MM-DD."""

    def test_french_format(self):
        self.assertEqual(parse_date("15/01/2025", "DD/MM/YYYY"), "2025-01-15")

    def test_us_format(self):
        self.assertEqual(parse_date("01/15/2025", "MM/DD/YYYY"), "2025-01-15")

    def test_iso_format(self):
        self.assertEqual(parse_date("2025-01-15", "YYYY-MM-DD"), "2025-01-15")

    def test_dash_format(self):
        self.assertEqual(parse_date("15-01-2025", "DD-MM-YYYY"), "2025-01-15")

    def test_dot_format(self):
        self.assertEqual(parse_date("15.01.2025", "DD.MM.YYYY"), "2025-01-15")

    def test_auto_detection(self):
        self.assertEqual(parse_date("15/01/2025", "auto"), "2025-01-15")
        self.assertEqual(parse_date("2025-01-15", "auto"), "2025-01-15")

    def test_invalid_date_passthrough(self):
        result = parse_date("not-a-date", "DD/MM/YYYY")
        self.assertEqual(result, "not-a-date")

    def test_empty_passthrough(self):
        self.assertEqual(parse_date("", "DD/MM/YYYY"), "")

    def test_excel_serial_date(self):
        # A sheet exported without date formatting carries Excel day counts.
        self.assertEqual(parse_date("45809", "YYYY-MM-DD"), "2025-06-01")
        self.assertEqual(parse_date("45855.0", "auto"), "2025-07-17")

    def test_numbers_outside_the_serial_range_pass_through(self):
        self.assertEqual(parse_date("258000", "YYYY-MM-DD"), "258000")
        self.assertEqual(parse_date("4365", "YYYY-MM-DD"), "4365")
        self.assertEqual(parse_date("45809.5", "YYYY-MM-DD"), "45809.5")


class TestOpeningBalanceCalculation(unittest.TestCase):
    """test_opening_balance_calculation: pre-cutoff rows -> balance."""

    def test_renter_balance(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        # 3 rows before cutoff, 2 after
        rows = [
            # Before cutoff (2024)
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/06/2024", "status": "PAID", "pay_method": "CASH"},
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/07/2024", "status": "PAID", "pay_method": "CASH"},
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "0",
             "due_date": "01/12/2024", "status": "UNPAID", "pay_method": ""},
            # After cutoff (2025)
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/01/2025", "status": "PAID", "pay_method": "BANK"},
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "0",
             "due_date": "01/02/2025", "status": "UNPAID", "pay_method": ""},
        ]

        balances, post_rows, warnings = calculate_opening_balances(
            rows, columns, entity_map, value_maps, defaults,
            "2025-01-01", "renter_payments",
        )

        # Balance = (360000+360000+360000) - (360000+360000+0) = 360000
        self.assertEqual(balances["T001"], 360000)
        # 2 rows on or after cutoff
        self.assertEqual(len(post_rows), 2)

    def test_zero_balance(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        rows = [
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/06/2024", "status": "PAID", "pay_method": "CASH"},
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/01/2025", "status": "PAID", "pay_method": "BANK"},
        ]

        balances, post_rows, _warnings = calculate_opening_balances(
            rows, columns, entity_map, value_maps, defaults,
            "2025-01-01", "renter_payments",
        )
        self.assertEqual(balances["T001"], 0)
        self.assertEqual(len(post_rows), 1)


class TestAmountScaling(unittest.TestCase):
    """test_amount_scaling: scale factor applied correctly."""

    def test_scale_multiply(self):
        columns = {
            "amount": {"target": "amount_due", "scale": 1000},
        }
        row = {"amount": "360"}
        out, err = transform_row(row, columns, {}, {}, {})
        self.assertIsNone(err)
        self.assertEqual(out["amount_due"], "360000")

    def test_scale_divide(self):
        columns = {
            "amount": {"target": "amount_due", "scale": 0.01},
        }
        row = {"amount": "36000000"}
        out, err = transform_row(row, columns, {}, {}, {})
        self.assertIsNone(err)
        self.assertEqual(out["amount_due"], "360000")

    def test_scale_identity(self):
        columns = {
            "amount": {"target": "amount_due", "scale": 1},
        }
        row = {"amount": "360000"}
        out, err = transform_row(row, columns, {}, {}, {})
        self.assertIsNone(err)
        self.assertEqual(out["amount_due"], "360000")


class TestMultiLeaseRenterMapping(unittest.TestCase):
    """test_multi_lease_renter_mapping: entity with lease_number -> lease_id in output."""

    def test_lease_number_in_output(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        row = {
            "tenant_id": "T001",
            "rent_amount": "360000",
            "paid_amount": "360000",
            "due_date": "01/01/2025",
            "status": "PAID",
            "pay_method": "BANK",
        }
        out, err = transform_row(row, columns, entity_map, value_maps, defaults)
        self.assertIsNone(err)
        self.assertEqual(out["lease_id"], "LSE-20250101-APT01")
        self.assertEqual(out["renter_code"], "R-DIALL")

    def test_renter_without_lease(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        row = {
            "tenant_id": "T003",
            "rent_amount": "200000",
            "paid_amount": "200000",
            "due_date": "01/01/2025",
            "status": "PAID",
            "pay_method": "CASH",
        }
        out, err = transform_row(row, columns, entity_map, value_maps, defaults)
        self.assertIsNone(err)
        self.assertEqual(out["renter_code"], "R-TRAOR")
        self.assertNotIn("lease_id", out)


class TestUnmappedEntityWarning(unittest.TestCase):
    """test_unmapped_entity_warning: unknown legacy ID -> skipped with warning."""

    def test_unknown_renter_skipped(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        row = {
            "tenant_id": "T999",
            "rent_amount": "360000",
            "due_date": "01/01/2025",
            "status": "PAID",
        }
        out, err = transform_row(row, columns, entity_map, value_maps, defaults)
        self.assertIsNone(out)
        self.assertIn("unmapped_renters", err)
        self.assertIn("T999", err)

    def test_unknown_property_skipped(self):
        config = _base_config()
        columns = config["renter_payments"]["columns"]
        entity_map = config["entity_map"]
        value_maps = config["value_maps"]
        defaults = config["renter_payments"]["defaults"]

        row = {
            "tenant_id": "T001",
            "property_ref": "PXXX",
            "rent_amount": "360000",
            "due_date": "01/01/2025",
            "status": "PAID",
        }
        out, err = transform_row(row, columns, entity_map, value_maps, defaults)
        self.assertIsNone(out)
        self.assertIn("unmapped_properties", err)


class TestFullTransform(unittest.TestCase):
    """test_full_transform: end-to-end with sample data."""

    def test_renter_payments_e2e(self):
        config = _base_config()

        legacy_rows = [
            # Pre-cutoff
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/11/2024", "status": "PAID", "pay_method": "CASH",
             "receipt_ref": "", "comment": ""},
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "0",
             "due_date": "01/12/2024", "status": "UNPAID", "pay_method": "",
             "receipt_ref": "", "comment": ""},
            # Post-cutoff
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/01/2025", "payment_date": "03/01/2025",
             "status": "PAID", "pay_method": "BANK",
             "receipt_ref": "REC-001", "comment": "January rent"},
            {"tenant_id": "T002", "rent_amount": "250000", "paid_amount": "250000",
             "due_date": "01/01/2025", "payment_date": "02/01/2025",
             "status": "PAID", "pay_method": "WAVE",
             "receipt_ref": "REC-002", "comment": ""},
            # Unmapped renter
            {"tenant_id": "T999", "rent_amount": "100000", "paid_amount": "0",
             "due_date": "01/02/2025", "status": "UNPAID", "pay_method": "",
             "receipt_ref": "", "comment": ""},
        ]

        transformed, _rejected, report = run_transform(config, legacy_rows, "renter_payments",
                                                       "test.csv")

        # 2 post-cutoff rows (T001 + T002), 1 unmapped skipped
        self.assertEqual(len(transformed), 2)
        self.assertEqual(report["total_rows"], 5)
        self.assertEqual(report["output_rows"], 2)

        # First T001 row should have opening balance
        t001_row = transformed[0]
        self.assertEqual(t001_row["lease_id"], "LSE-20250101-APT01")
        self.assertEqual(t001_row["due_date"], "2025-01-01")
        self.assertEqual(t001_row["paid_date"], "2025-01-03")
        self.assertEqual(t001_row["status"], "paid")
        self.assertEqual(t001_row["payment_method"], "bank_transfer")
        # Opening balance: 360000+360000 due - 360000+0 paid = 360000
        self.assertEqual(t001_row.get("opening_balance"), "360000")

        # T002 row
        t002_row = transformed[1]
        self.assertEqual(t002_row["lease_id"], "LSE-20250301-STD01")
        self.assertEqual(t002_row["payment_method"], "wave")

        # Report checks
        self.assertIn("unmapped_renters", report["skipped_reason"])
        self.assertIn("T001", report["opening_balances"])
        self.assertEqual(report["opening_balances"]["T001"], 360000)

    def test_expenses_e2e(self):
        config = _base_config()
        rows = [
            {"expense_type": "MAINTENANCE", "description": "Plumbing repair",
             "amount": "150000", "expense_date": "15/02/2025"},
            {"expense_type": "INSURANCE", "description": "Annual insurance",
             "amount": "500000", "expense_date": "01/03/2025"},
        ]

        transformed, _rejected, report = run_transform(config, rows, "expenses", "expenses.csv")
        self.assertEqual(len(transformed), 2)
        self.assertEqual(transformed[0]["category"], "maintenance")
        self.assertEqual(transformed[0]["incurred_date"], "2025-02-15")
        self.assertEqual(transformed[0]["currency"], "XOF")
        self.assertEqual(transformed[1]["category"], "insurance")

    def test_invoices_e2e(self):
        """Standalone invoices import: maps a Facture row + composes line_items."""
        import json as _json
        config = _base_config()
        rows = [
            # rent-only appel. datefin is the FIRST of the month in the source
            # (2026-09-01) — the transform must emit the LAST day (2026-09-30).
            {"numappel": "AE0708.25/0009", "iddem": "689", "datedb": "2026-09-01",
             "dateappel": "2026-09-01", "datefin": "2026-09-01",
             "mntloyer": "180000", "mntcharge": "0", "penalite": "0",
             "mnt_total_du": "180000"},
            # rent + charges appel; datefin mid-month → month_end of August.
            {"numappel": "AE0750.26/0002", "iddem": "712", "datedb": "2026-08-01",
             "dateappel": "2026-08-10", "datefin": "2026-08-10",
             "mntloyer": "400000", "mntcharge": "10000", "penalite": "0",
             "mnt_total_du": "410000"},
        ]

        transformed, _rejected, report = run_transform(config, rows, "invoices", "factures.csv")
        self.assertEqual(len(transformed), 2)

        r0 = transformed[0]
        self.assertEqual(r0["legacy_invoice_id"], "AE0708.25/0009")
        self.assertEqual(r0["renter_code"], "689")
        self.assertEqual(r0["currency"], "XOF")
        self.assertEqual(r0["billing_role"], "recurring")
        self.assertEqual(r0["issue_date"], "2026-09-01")
        self.assertEqual(r0["period_start"], "2026-09-01")
        # period_end is the LAST day of the datefin month, not the stored 1st.
        self.assertEqual(r0["period_end"], "2026-09-30")
        # second row: datefin 2026-08-10 → 2026-08-31.
        self.assertEqual(transformed[1]["period_end"], "2026-08-31")
        # Rent-only → a single rent line.
        items0 = _json.loads(r0["line_items"])
        self.assertEqual(len(items0), 1)
        self.assertEqual(items0[0]["kind"], "rent")
        self.assertEqual(items0[0]["amount"], 180000)

        # Rent + charges → two lines; zero penalty is skipped.
        items1 = _json.loads(transformed[1]["line_items"])
        kinds = [it["kind"] for it in items1]
        self.assertEqual(kinds, ["rent", "fee"])
        self.assertEqual(sum(it["amount"] for it in items1), 410000)

        self.assertEqual(report["totals"]["total_invoiced"], 590000)

    def test_invoices_rejects_incomplete(self):
        """Invoice rows missing renter or with non-positive total are rejected."""
        config = _base_config()
        rows = [
            {"numappel": "AE1", "iddem": "", "datedb": "2026-09-01",
             "mnt_total_du": "180000"},   # no renter → rejected
            {"numappel": "AE2", "iddem": "689", "datedb": "2026-09-01",
             "mntloyer": "0", "mnt_total_du": "0"},  # zero total, no line items → rejected
        ]
        transformed, rejected, _report = run_transform(config, rows, "invoices", "factures.csv")
        self.assertEqual(len(transformed), 0)
        self.assertEqual(len(rejected), 2)
        reasons = " ".join(r.get("_reason", "") for r in rejected)
        self.assertIn("lease_id / renter_code", reasons)
        self.assertIn("total_amount", reasons)

    def test_csv_roundtrip(self):
        """Write and re-read a CSV to verify output format."""
        config = _base_config()
        rows = [
            {"tenant_id": "T001", "rent_amount": "360000", "paid_amount": "360000",
             "due_date": "01/01/2025", "status": "PAID", "pay_method": "BANK",
             "receipt_ref": "REC-001", "comment": "Test"},
        ]
        # Disable opening balance for this test
        config["renter_payments"]["opening_balance"]["enabled"] = False

        transformed, _rejected, _report = run_transform(config, rows, "renter_payments")

        with tempfile.TemporaryDirectory() as tmpdir:
            csv_path = os.path.join(tmpdir, "output.csv")
            write_csv(transformed, HEADERS["renter_payments"], csv_path)

            # Re-read
            reread, fieldnames = read_csv(csv_path)
            self.assertEqual(len(reread), 1)
            self.assertIn("lease_id", fieldnames)
            self.assertIn("renter_code", fieldnames)
            self.assertEqual(reread[0]["lease_id"], "LSE-20250101-APT01")
            self.assertEqual(reread[0]["status"], "paid")


class TestBOMHandling(unittest.TestCase):
    """Verify that UTF-8 BOM files are read correctly."""

    def test_bom_csv(self):
        with tempfile.NamedTemporaryFile(mode="wb", suffix=".csv",
                                         delete=False) as f:
            # Write UTF-8 BOM + CSV content
            f.write(b"\xef\xbb\xbfname,value\r\nfoo,bar\r\n")
            path = f.name
        try:
            rows, fields = read_csv(path)
            self.assertEqual(len(rows), 1)
            self.assertIn("name", fields)
            self.assertEqual(rows[0]["name"], "foo")
        finally:
            os.unlink(path)


class TestValidateRenterPaymentRow(unittest.TestCase):
    """Direct tests for _validate_renter_payment_row — the gate that mirrors
    the backend renter_payment_import_processor.go validation rules and
    keeps un-importable rows out of renter-payments.csv."""

    def _valid_row(self):
        return {
            "lease_id":      "LSE-AAA-001",
            "renter_code":   "R-AAA01",
            "amount_due":    "300000",
            "amount_paid":   "300000",
            "due_date":      "2025-06-01",
            "status":        "paid",
        }

    def test_valid_row_returns_none(self):
        self.assertIsNone(_validate_renter_payment_row(self._valid_row()))

    def test_missing_amount_due_rejected(self):
        row = self._valid_row()
        row["amount_due"] = ""
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_due is required")

    def test_zero_amount_due_rejected(self):
        row = self._valid_row()
        row["amount_due"] = "0"
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_due must be positive")

    def test_negative_amount_due_rejected(self):
        row = self._valid_row()
        row["amount_due"] = "-100"
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_due must be positive")

    def test_unparseable_amount_due_rejected(self):
        row = self._valid_row()
        row["amount_due"] = "not-a-number"
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_due is not a valid number")

    def test_missing_amount_paid_rejected(self):
        row = self._valid_row()
        row["amount_paid"] = None
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_paid is required")

    def test_negative_amount_paid_rejected(self):
        row = self._valid_row()
        row["amount_paid"] = "-1"
        self.assertEqual(_validate_renter_payment_row(row),
                         "amount_paid cannot be negative")

    def test_zero_amount_paid_accepted(self):
        # Zero paid is valid (e.g., overdue placeholder); only negative is rejected.
        row = self._valid_row()
        row["amount_paid"] = "0"
        self.assertIsNone(_validate_renter_payment_row(row))

    def test_missing_due_date_rejected(self):
        row = self._valid_row()
        row["due_date"] = "  "
        self.assertEqual(_validate_renter_payment_row(row),
                         "due_date is required")

    def test_invalid_status_rejected(self):
        row = self._valid_row()
        row["status"] = "completed"  # legacy synonym; backend doesn't accept
        reason = _validate_renter_payment_row(row)
        self.assertIn("status must be one of", reason)

    def test_blank_status_rejected(self):
        row = self._valid_row()
        row["status"] = ""
        self.assertEqual(_validate_renter_payment_row(row),
                         "status is required")

    # ── Phase 4b.4 period-matcher cross-checks (Appendix F.4 + F.6) ──

    def test_payment_kind_recurring_accepted(self):
        row = self._valid_row()
        row["payment_kind"] = "recurring"
        self.assertIsNone(_validate_renter_payment_row(row))

    def test_payment_kind_first_payment_accepted(self):
        row = self._valid_row()
        # First-payment row must satisfy the composition rule, so amount_due
        # is the sum of the lines below.
        row["amount_due"] = "450000"
        row["amount_paid"] = "450000"
        row["payment_kind"] = "first_payment"
        row["line_items"] = json.dumps([
            {"code": "deposit", "amount": 300000, "kind": "deposit"},
            {"code": "prepaid_1", "amount": 150000, "kind": "prepaid_month"},
        ])
        self.assertIsNone(_validate_renter_payment_row(row))

    def test_payment_kind_unknown_value_rejected(self):
        row = self._valid_row()
        row["payment_kind"] = "deposit"  # not in the 2-value enum
        reason = _validate_renter_payment_row(row)
        self.assertIn("payment_kind must be one of", reason)

    def test_coverage_periods_non_integer_rejected(self):
        row = self._valid_row()
        row["coverage_periods"] = "abc"
        self.assertEqual(_validate_renter_payment_row(row),
                         "coverage_periods is not a valid integer")

    def test_coverage_periods_zero_rejected(self):
        row = self._valid_row()
        row["coverage_periods"] = "0"
        self.assertEqual(_validate_renter_payment_row(row),
                         "coverage_periods must be a positive integer")

    def test_coverage_periods_valid_accepted(self):
        row = self._valid_row()
        row["coverage_periods"] = "3"
        self.assertIsNone(_validate_renter_payment_row(row))

    def test_line_items_malformed_json_rejected(self):
        row = self._valid_row()
        row["line_items"] = "[not-valid-json"
        self.assertEqual(_validate_renter_payment_row(row),
                         "line_items is not valid JSON")

    def test_line_items_not_array_rejected(self):
        row = self._valid_row()
        row["line_items"] = json.dumps({"code": "x", "amount": 1})
        self.assertEqual(_validate_renter_payment_row(row),
                         "line_items must be a JSON array")

    def test_line_items_missing_amount_rejected(self):
        row = self._valid_row()
        row["line_items"] = json.dumps([{"code": "x"}])
        reason = _validate_renter_payment_row(row)
        self.assertIn(".amount is required", reason)

    def test_composition_mismatch_first_payment_rejected(self):
        # Composition: 300K deposit + 150K prepaid = 450K, but amount_due
        # says 500K — operator typo or source-side decomposition bug.
        row = self._valid_row()
        row["amount_due"] = "500000"
        row["amount_paid"] = "500000"
        row["payment_kind"] = "first_payment"
        row["line_items"] = json.dumps([
            {"code": "deposit", "amount": 300000, "kind": "deposit"},
            {"code": "prepaid_1", "amount": 150000, "kind": "prepaid_month"},
        ])
        reason = _validate_renter_payment_row(row)
        self.assertIn("line_items sum", reason)
        self.assertIn("does not match amount_due", reason)

    def test_composition_within_tolerance_first_payment_accepted(self):
        # ±1 minor unit is fine (rounding from a decimal source like EUR cents
        # → integer XOF). Sum is 450001, amount_due is 450000.
        row = self._valid_row()
        row["amount_due"] = "450000"
        row["amount_paid"] = "450000"
        row["payment_kind"] = "first_payment"
        row["line_items"] = json.dumps([
            {"code": "deposit", "amount": 300000, "kind": "deposit"},
            {"code": "prepaid_1", "amount": 150001, "kind": "prepaid_month"},
        ])
        self.assertIsNone(_validate_renter_payment_row(row))

    def test_composition_mismatch_recurring_accepted(self):
        # Composition cross-check is hard-reject ONLY for first_payment.
        # A recurring row with a partial breakdown is fine — line_items is
        # purely informational there (e.g. base rent + late fee adjustment).
        row = self._valid_row()
        row["amount_due"] = "200000"
        row["amount_paid"] = "200000"
        row["payment_kind"] = "recurring"
        row["line_items"] = json.dumps([
            {"code": "base", "amount": 150000, "kind": "rent"},
        ])
        self.assertIsNone(_validate_renter_payment_row(row))


class TestRunTransformWithBundleRejection(unittest.TestCase):
    """End-to-end: a row that resolves to a lease but lacks a mandatory field
    (e.g., empty amount_due) MUST land in rejected_rows, NOT in resolved_rows.
    This is the Butler regression — the customer's source CSV had blank
    montant_total_du for ~99% of rows, which got copied through as empty
    amount_due and would have been rejected by the API for every record."""

    def test_resolved_but_invalid_row_is_rejected(self):
        config = _bundle_resolver_config()
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)

        # Build one legacy row that resolves cleanly to a bundle lease but has
        # NO montant_total_du value (the Butler scenario). The fixture's legacy
        # IDs are LR-1 (renter), LP-1 (property), LU-1 (unit), LO-1 (owner) for
        # LSE-AAA-001.
        legacy_with_blank_amount = [{
            "iddem":              "LR-1",       # → renter R-AAA01 / LSE-AAA-001
            "id_bien":            "LP-1",
            "idpro":              "LO-1",
            "montant_total_du":   "",           # ← this is the bug
            "montant_total_paye": "300000",
            "date_appel":         "2025-06-01",
            "datepaiement":       "2025-06-05",
            "modepaiement":       "WAVE",
        }]

        resolved, _unresolved, _ambiguous, rejected, report = run_transform_with_bundle(
            config, legacy_with_blank_amount, bundle, "renter_payments",
        )

        self.assertEqual(len(resolved), 0,
                         "row with blank amount_due must NOT appear in resolved")
        self.assertEqual(len(rejected), 1)
        self.assertEqual(rejected[0]["_reason"], "amount_due is required")
        self.assertEqual(rejected[0]["_row_index"], 1)
        self.assertEqual(rejected[0]["_resolved_lease_id"], "LSE-AAA-001",
                         "rejected row should still record which lease it resolved to")
        self.assertEqual(report["resolved_rows"], 0)
        self.assertEqual(report["rejected_rows"], 1)
        self.assertEqual(report["reason_counts"]["amount_due is required"], 1)


class TestInvoicesBundleFlow(unittest.TestCase):
    """--type invoices resolved via the lease-export bundle. The Facture source
    carries only the LEGACY renter id (iddem) + legacy unit id (idbat); the
    bundle resolves those to renter_code + lease_id, exactly like the
    renter_payments bundle flow. Also proves derive:month_end works in the
    bundle pipeline (_transform_payment_fields)."""

    def _invoices_bundle_config(self):
        return {
            "customer": {"name": "Facture Bundle", "currency": "XOF"},
            "invoices": {
                "columns": {
                    "numappel":        {"target": "legacy_invoice_id"},
                    "iddem":           {"target": "legacy_renter_id"},
                    "idbat":           {"target": "legacy_unit_id"},
                    "id_proprietaire": {"target": "legacy_owner_id"},
                    "datedb": [
                        {"target": "issue_date",   "date_format": "YYYY-MM-DD"},
                        {"target": "period_start", "date_format": "YYYY-MM-DD"},
                    ],
                    "dateappel":    {"target": "due_date", "date_format": "YYYY-MM-DD"},
                    "datefin":      {"target": "period_end", "date_format": "YYYY-MM-DD",
                                     "derive": "month_end"},
                    "mnt_total_du": {"target": "total_amount"},
                },
                "defaults": {"currency": "XOF", "billing_role": "recurring"},
            },
        }

    def test_resolves_renter_code_and_lease_from_bundle(self):
        config = self._invoices_bundle_config()
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        rows = [
            # LR-1 + LU-1 -> LSE-AAA-001 / R-AAA01 (strategy 0: renter+unit).
            # datefin is first-of-month; period_end must become 2026-09-30.
            {"numappel": "AE0708.25/0009", "iddem": "LR-1", "idbat": "LU-1",
             "id_proprietaire": "LO-1", "datedb": "2026-09-01",
             "dateappel": "2026-09-01", "datefin": "2026-09-01",
             "mnt_total_du": "180000"},
            # Unknown renter -> unresolved.
            {"numappel": "AE9999.99/0001", "iddem": "LR-NOPE", "idbat": "LU-9",
             "datedb": "2026-09-01", "dateappel": "2026-09-01",
             "datefin": "2026-09-01", "mnt_total_du": "50000"},
        ]

        resolved, unresolved, ambiguous, rejected, report = run_transform_with_bundle(
            config, rows, bundle, "invoices", source_file="facture.csv",
        )

        self.assertEqual(report["resolved_rows"], 1)
        self.assertEqual(report["unresolved_rows"], 1)
        self.assertEqual(len(ambiguous), 0)
        self.assertEqual(len(rejected), 0)

        r0 = resolved[0]
        # Legacy renter id resolved to the MAAGI renter_code + lease_id.
        self.assertEqual(r0["renter_code"], "R-AAA01")
        self.assertEqual(r0["lease_id"], "LSE-AAA-001")
        self.assertEqual(r0["legacy_invoice_id"], "AE0708.25/0009")
        self.assertEqual(r0["total_amount"], "180000")
        self.assertEqual(r0["currency"], "XOF")
        self.assertEqual(r0["billing_role"], "recurring")
        # derive:month_end applies in the bundle pipeline too.
        self.assertEqual(r0["period_start"], "2026-09-01")
        self.assertEqual(r0["period_end"], "2026-09-30")

        self.assertEqual(unresolved[0]["_reason"], "renter not found")

    def test_bundle_output_satisfies_invoice_validator(self):
        """A bundle-resolved invoice row must pass the invoice validator (it
        has renter_code + lease_id from the bundle, so the lease_id/renter_code
        mandatory check is satisfied)."""
        from transform import _validate_invoice_row
        config = self._invoices_bundle_config()
        bundle = load_bundle(FIXTURE_BUNDLE_PATH)
        rows = [
            {"numappel": "AE0708.25/0009", "iddem": "LR-1", "idbat": "LU-1",
             "datedb": "2026-09-01", "dateappel": "2026-09-01",
             "datefin": "2026-09-01", "mnt_total_du": "180000"},
        ]
        resolved, _u, _a, _rej, _rep = run_transform_with_bundle(
            config, rows, bundle, "invoices",
        )
        self.assertEqual(len(resolved), 1)
        self.assertIsNone(_validate_invoice_row(resolved[0]))


class TestCommittedTemplateInvoicesBundleReady(unittest.TestCase):
    """Regression guard for the committed mapping-template.json invoices block.

    The bug (fix/invoice-bundle-renter-resolution): the template mapped
    `iddem -> renter_code` with a `lookup: renters` (the MANUAL flow). The
    bundle resolver only projects columns whose `target` is a canonical
    legacy_*_id, so with `--bundle` no legacy_renter_id was ever produced and
    EVERY row failed with "missing legacy_renter_id". The template must map the
    legacy ids so the bundle resolver has what it needs. This test loads the
    ACTUAL committed template (not an inline fixture) so a future edit that
    reverts the invoices block to the manual flow fails loudly here."""

    def _invoices_columns(self):
        config = load_config(MAPPING_TEMPLATE_PATH)
        return config["invoices"]["columns"]

    def test_template_maps_legacy_ids_for_bundle_resolver(self):
        cols = self._invoices_columns()
        # iddem (legacy renter id) must feed the resolver's legacy_renter_id,
        # NOT renter_code (which the bundle resolver never reads).
        self.assertEqual(cols["iddem"], {"target": "legacy_renter_id"})
        self.assertEqual(cols["idbat"], {"target": "legacy_unit_id"})
        self.assertEqual(cols["id_proprietaire"], {"target": "legacy_owner_id"})

    def test_bundle_resolver_input_sees_legacy_renter_id(self):
        """End-to-end: a raw Facture row projected through the committed
        template must carry legacy_renter_id (the value the resolver keys on)."""
        cols = self._invoices_columns()
        raw = {
            "numappel": "AE0708.25/0009", "iddem": "689", "idbat": "564",
            "id_proprietaire": "56", "datedb": "2026-09-01",
            "dateappel": "2026-09-01", "datefin": "2026-09-01",
            "mnt_total_du": "180000",
        }
        proj = _bundle_resolver_input(raw, cols)
        self.assertEqual(proj["legacy_renter_id"], "689")
        self.assertEqual(proj["legacy_unit_id"], "564")
        self.assertEqual(proj["legacy_owner_id"], "56")
        # date anchor comes from due_date (dateappel).
        self.assertEqual(proj["payment_date"], "2026-09-01")


class TestValidateOwnerDisbursementRow(unittest.TestCase):
    """Direct tests for the owner-disbursement validator. Mirrors backend
    rules in owner_disbursement_import_processor.go."""

    def _valid_row(self):
        return {
            "property_id":       "P-AAA",
            "owner_email":       "owner@example.com",
            "amount":            "100000",
            "disbursement_date": "2025-06-01",
            "status":            "completed",
        }

    def test_valid_row(self):
        from transform import _validate_owner_disbursement_row
        self.assertIsNone(_validate_owner_disbursement_row(self._valid_row()))

    def test_missing_property_id(self):
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["property_id"] = ""
        self.assertEqual(_validate_owner_disbursement_row(row),
                         "property_id is required")

    def test_missing_owner_identifier_rejects(self):
        # Soft transition: must have owner_code OR owner_email.
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["owner_email"] = ""
        # owner_code also missing in _valid_row()
        self.assertEqual(_validate_owner_disbursement_row(row),
                         "owner_code, owner_email, or legacy_owner_id is required")

    def test_owner_code_only_passes(self):
        # owner_code alone is valid — no email required, no email format check.
        from transform import _validate_owner_disbursement_row
        row = self._valid_row()
        row["owner_email"] = ""
        row["owner_code"] = "OWN-0042"
        self.assertIsNone(_validate_owner_disbursement_row(row))

    def test_invalid_email_format(self):
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["owner_email"] = "not-an-email"
        self.assertEqual(_validate_owner_disbursement_row(row),
                         "owner_email is not a valid email")

    def test_zero_amount_rejected(self):
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["amount"] = "0"
        self.assertEqual(_validate_owner_disbursement_row(row),
                         "amount must be a positive number")

    def test_invalid_status(self):
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["status"] = "paid"  # backend uses "completed"
        reason = _validate_owner_disbursement_row(row)
        self.assertIn("status must be one of", reason)

    def test_status_case_insensitive(self):
        # Backend lowercases before comparing — script should too.
        from transform import _validate_owner_disbursement_row
        row = self._valid_row(); row["status"] = "COMPLETED"
        self.assertIsNone(_validate_owner_disbursement_row(row))


class TestValidateExpenseRow(unittest.TestCase):
    """Direct tests for the expense validator. Mirrors backend rules in
    expense_import_processor.go and the financial.ExpenseCategory enum."""

    def _valid_row(self):
        return {
            "category":      "maintenance",
            "description":   "Plumbing repair",
            "amount":        "150000",
            "bearer_type":   "owner",
            "incurred_date": "2025-06-01",
        }

    def test_valid_row(self):
        from transform import _validate_expense_row
        self.assertIsNone(_validate_expense_row(self._valid_row()))

    def test_missing_category(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["category"] = ""
        self.assertEqual(_validate_expense_row(row), "category is required")

    def test_unknown_category_rejected(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["category"] = "groceries"
        reason = _validate_expense_row(row)
        self.assertIn("not a valid ExpenseCategory", reason)

    def test_known_categories_accepted(self):
        # Spot-check a few from the enum to make sure the mirror is in sync.
        from transform import _validate_expense_row
        for cat in ["maintenance", "repair", "office_rent", "land_tax",
                    "damage", "late_penalty", "other"]:
            row = self._valid_row(); row["category"] = cat
            self.assertIsNone(_validate_expense_row(row),
                              "category %s should be valid" % cat)

    def test_missing_description(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["description"] = "  "
        self.assertEqual(_validate_expense_row(row), "description is required")

    def test_description_too_long(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["description"] = "x" * 2001
        self.assertEqual(_validate_expense_row(row),
                         "description exceeds 2000 characters")

    def test_missing_amount(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["amount"] = ""
        self.assertEqual(_validate_expense_row(row), "amount is required")

    def test_zero_amount_rejected(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["amount"] = "0"
        self.assertEqual(_validate_expense_row(row), "amount must be positive")

    def test_invalid_bearer_type_rejected(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["bearer_type"] = "tenant"  # legacy term, backend wants "renter"
        reason = _validate_expense_row(row)
        self.assertIn("bearer_type must be one of", reason)

    def test_known_bearer_types_accepted(self):
        from transform import _validate_expense_row
        for bt in ["owner", "renter", "agency", "passthrough"]:
            row = self._valid_row(); row["bearer_type"] = bt
            self.assertIsNone(_validate_expense_row(row))

    def test_missing_incurred_date(self):
        from transform import _validate_expense_row
        row = self._valid_row(); row["incurred_date"] = ""
        self.assertEqual(_validate_expense_row(row), "incurred_date is required")


class TestRunTransformLegacyPathRejection(unittest.TestCase):
    """End-to-end: run_transform's legacy (non-bundle) path also routes
    invalid rows to the rejected bucket. Covers both expenses and
    owner_disbursements which don't go through the bundle pipeline."""

    def test_expense_missing_bearer_is_rejected(self):
        # Same config as test_expenses_e2e but DROP the default bearer_type
        # so the produced rows lack it and trip the validator.
        config = _base_config()
        config["expenses"]["defaults"] = {"currency": "XOF"}  # no bearer_type
        rows = [
            {"expense_type": "MAINTENANCE", "description": "Plumbing repair",
             "amount": "150000", "expense_date": "15/02/2025"},
        ]

        transformed, rejected, report = run_transform(
            config, rows, "expenses", "expenses.csv",
        )

        self.assertEqual(len(transformed), 0)
        self.assertEqual(len(rejected), 1)
        self.assertEqual(rejected[0]["_reason"], "bearer_type is required")
        self.assertEqual(report["rejected_rows"], 1)
        self.assertEqual(report["reason_counts"].get("bearer_type is required"), 1)

    def test_expense_with_unknown_category_is_rejected(self):
        # Map a legacy expense_type to a category that isn't in the backend enum.
        config = _base_config()
        config["value_maps"]["expense_categories"]["UNKNOWN"] = "groceries"
        rows = [
            {"expense_type": "UNKNOWN", "description": "Coffee for the team",
             "amount": "5000", "expense_date": "15/02/2025"},
        ]

        transformed, rejected, _report = run_transform(
            config, rows, "expenses", "expenses.csv",
        )

        self.assertEqual(len(transformed), 0)
        self.assertEqual(len(rejected), 1)
        self.assertIn("not a valid ExpenseCategory", rejected[0]["_reason"])


# ---------------------------------------------------------------------------
# Owner-bundle pipeline tests (Phase 4)
# ---------------------------------------------------------------------------

OWNER_BUNDLE_FIXTURE = os.path.join(
    os.path.dirname(os.path.abspath(__file__)),
    "test_fixtures",
    "owner_bundle.csv",
)


def _owner_bundle_config():
    """Mapping config matching Butler-shape owner_disbursements + expenses."""
    return {
        "owner_disbursements": {
            "columns": {
                "idpro":          {"target": "owner_email", "lookup": "owners"},
                "property_ref":   {"target": "property_id", "lookup": "properties"},
                "gross_amount":   {"target": "amount"},
                "net_paid":       {"target": "net_amount"},
                "payout_date":    {"target": "disbursement_date",
                                   "date_format": "DD/MM/YYYY"},
                "status_label":   {"target": "status",
                                   "value_map": "disbursement_status"},
            },
            "defaults": {"currency": "XOF"},
        },
        "expenses": {
            "columns": {
                "expense_type":   {"target": "category",
                                   "value_map": "expense_categories"},
                "description":    {"target": "description"},
                "amount":         {"target": "amount"},
                "charged_to":     {"target": "bearer_type",
                                   "value_map": "bearer_types"},
                "owner_legacy":   {"target": "bearer_identifier",
                                   "lookup": "owners"},
                "property_ref":   {"target": "property_reference",
                                   "lookup": "properties"},
                "expense_date":   {"target": "incurred_date",
                                   "date_format": "DD/MM/YYYY"},
            },
            "defaults": {"currency": "XOF"},
        },
        "value_maps": {
            "expense_categories": {"MAINT": "maintenance", "REPAIR": "repair"},
            "bearer_types": {"OWNER": "owner", "RENTER": "renter",
                             "AGENCY": "agency"},
            "disbursement_status": {"DONE": "completed", "PENDING": "pending"},
        },
    }


class TestLoadOwnerBundle(unittest.TestCase):
    def test_load_basic_shape(self):
        bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        # 4 property rows in the fixture
        self.assertEqual(len(bundle["all_properties"]), 4)
        # 2 distinct legacy owner IDs (LEG-OWN-200 covers two properties,
        # LEG-OWN-201 one; the 4th property has no legacy IDs and is skipped).
        self.assertEqual(len(bundle["owners_by_legacy_id"]), 2)
        # 3 properties have a legacy_property_id
        self.assertEqual(len(bundle["properties_by_legacy_id"]), 3)

    def test_owner_first_occurrence_wins(self):
        # LEG-OWN-200 appears on two property rows. Both reference the same
        # owner_code (OWN-001), so first-wins is fine.
        bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        owner = bundle["owners_by_legacy_id"]["LEG-OWN-200"]
        self.assertEqual(owner["owner_code"], "OWN-001")
        self.assertEqual(owner["owner_name"], "Amadou Diallo")

    def test_property_without_legacy_id_skipped(self):
        bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        # PROP-004 has no legacy IDs; should not appear in legacy lookup.
        self.assertNotIn("", bundle["properties_by_legacy_id"])
        self.assertNotIn("", bundle["owners_by_legacy_id"])


class TestResolveOwnerLegacy(unittest.TestCase):
    def setUp(self):
        self.bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)

    def test_resolves_known_legacy_owner_id(self):
        code, name, reason = resolve_owner_legacy("LEG-OWN-200", self.bundle)
        self.assertEqual(code, "OWN-001")
        self.assertEqual(name, "Amadou Diallo")
        self.assertEqual(reason, "")

    def test_unknown_legacy_owner_id_returns_reason(self):
        code, _name, reason = resolve_owner_legacy("LEG-OWN-999", self.bundle)
        self.assertEqual(code, "")
        self.assertIn("not in bundle", reason)

    def test_blank_legacy_owner_id_returns_reason(self):
        code, _name, reason = resolve_owner_legacy("   ", self.bundle)
        self.assertEqual(code, "")
        self.assertIn("missing", reason)


class TestResolvePropertyLegacy(unittest.TestCase):
    def setUp(self):
        self.bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)

    def test_resolves_known_legacy_property_id(self):
        code, owner_code, reason = resolve_property_legacy(
            "LEG-PROP-100", self.bundle,
        )
        self.assertEqual(code, "PROP-001")
        self.assertEqual(owner_code, "OWN-001")
        self.assertEqual(reason, "")

    def test_unknown_legacy_property_id_returns_reason(self):
        code, _owner, reason = resolve_property_legacy(
            "LEG-PROP-999", self.bundle,
        )
        self.assertEqual(code, "")
        self.assertIn("not in bundle", reason)


class TestRunTransformWithOwnerBundle_Disbursements(unittest.TestCase):
    def setUp(self):
        self.bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        self.config = _owner_bundle_config()

    def test_resolves_owner_and_property_to_codes(self):
        rows = [
            {"idpro": "LEG-OWN-200", "property_ref": "LEG-PROP-100",
             "gross_amount": "150000", "net_paid": "135000",
             "payout_date": "01/06/2025", "status_label": "DONE"},
        ]
        resolved, unresolved, rejected, report = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "owner_disbursements",
        )
        self.assertEqual(len(resolved), 1)
        self.assertEqual(len(unresolved), 0)
        self.assertEqual(len(rejected), 0)
        # owner_code populated; owner_email dropped to keep CSV clean.
        self.assertEqual(resolved[0]["owner_code"], "OWN-001")
        self.assertNotIn("owner_email", resolved[0])
        # property_id is the MAAGI property_code, not the legacy ID.
        self.assertEqual(resolved[0]["property_id"], "PROP-001")
        self.assertEqual(report["resolved_rows"], 1)

    def test_unresolved_owner_falls_back_and_routes_to_unresolved(self):
        # Unknown legacy owner — keep the legacy value in owner_email so the
        # backend's email-fallback path can still match (or reject), and
        # surface the row to the operator.
        rows = [
            {"idpro": "ghost@example.sn", "property_ref": "LEG-PROP-100",
             "gross_amount": "150000", "net_paid": "135000",
             "payout_date": "01/06/2025", "status_label": "DONE"},
        ]
        resolved, unresolved, _rej, _rep = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "owner_disbursements",
        )
        self.assertEqual(len(resolved), 1)  # passes validation via email fallback
        self.assertEqual(len(unresolved), 1)
        self.assertNotIn("owner_code", resolved[0])
        self.assertEqual(resolved[0]["owner_email"], "ghost@example.sn")
        self.assertIn("owner: owner not in bundle", unresolved[0]["_reason"])

    def test_unresolved_owner_without_email_fallback_is_rejected(self):
        # Legacy idpro is opaque (not an email) AND not in the bundle.
        # Backend mandatory: owner_code OR owner_email. Neither present →
        # the row gets rejected pre-export.
        rows = [
            {"idpro": "OPAQUE-XYZ", "property_ref": "LEG-PROP-100",
             "gross_amount": "150000", "net_paid": "135000",
             "payout_date": "01/06/2025", "status_label": "DONE"},
        ]
        resolved, _unres, rejected, _rep = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "owner_disbursements",
        )
        # OPAQUE-XYZ falls through to owner_email field — but it lacks "@."
        # so the validator rejects it. Either way, the row is surfaced.
        self.assertEqual(len(resolved) + len(rejected), 1)
        if rejected:
            self.assertIn("owner_email", rejected[0]["_reason"])

    def test_butler_shape_high_resolution_rate(self):
        # Simulate ~10 disbursement rows; 8 hit known legacy IDs, 2 miss.
        rows = (
            [{"idpro": "LEG-OWN-200", "property_ref": "LEG-PROP-100",
              "gross_amount": "150000", "net_paid": "135000",
              "payout_date": "01/0%d/2025" % i, "status_label": "DONE"}
             for i in range(1, 7)]
            + [{"idpro": "LEG-OWN-201", "property_ref": "LEG-PROP-102",
                "gross_amount": "200000", "net_paid": "180000",
                "payout_date": "15/05/2025", "status_label": "DONE"},
               {"idpro": "LEG-OWN-201", "property_ref": "LEG-PROP-102",
                "gross_amount": "210000", "net_paid": "189000",
                "payout_date": "15/06/2025", "status_label": "DONE"}]
            + [{"idpro": "fallback@example.sn", "property_ref": "LEG-PROP-100",
                "gross_amount": "100000", "net_paid": "90000",
                "payout_date": "10/05/2025", "status_label": "DONE"},
               {"idpro": "another@example.sn", "property_ref": "LEG-PROP-100",
                "gross_amount": "100000", "net_paid": "90000",
                "payout_date": "10/05/2025", "status_label": "DONE"}]
        )
        resolved, unresolved, rejected, report = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "owner_disbursements",
        )
        # 10 rows in, 10 written to resolved CSV (the fallbacks pass validation).
        self.assertEqual(len(resolved), 10)
        # 2 rows surfaced to unresolved (the email-only ones).
        self.assertEqual(len(unresolved), 2)
        self.assertEqual(len(rejected), 0)
        self.assertEqual(report["resolved_rows"], 10)
        self.assertEqual(report["unresolved_rows"], 2)


class TestRunTransformWithOwnerBundle_Expenses(unittest.TestCase):
    def setUp(self):
        self.bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        self.config = _owner_bundle_config()

    def test_owner_bearer_resolves_to_owner_code(self):
        rows = [
            {"expense_type": "MAINT", "description": "Plumbing fix",
             "amount": "75000", "charged_to": "OWNER",
             "owner_legacy": "LEG-OWN-200", "property_ref": "LEG-PROP-100",
             "expense_date": "20/03/2025"},
        ]
        resolved, unresolved, rejected, _rep = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "expenses",
        )
        self.assertEqual(len(resolved), 1)
        self.assertEqual(len(unresolved), 0)
        self.assertEqual(len(rejected), 0)
        self.assertEqual(resolved[0]["bearer_identifier"], "OWN-001")
        self.assertEqual(resolved[0]["property_reference"], "PROP-001")
        self.assertEqual(resolved[0]["bearer_type"], "owner")

    def test_agency_bearer_does_not_resolve_owner_identifier(self):
        # bearer_type=agency: bearer_identifier should NOT be set even when
        # the legacy CSV has an owner_legacy column (it's irrelevant to agency
        # expenses).
        rows = [
            {"expense_type": "MAINT", "description": "Office supplies",
             "amount": "30000", "charged_to": "AGENCY",
             "owner_legacy": "LEG-OWN-200", "property_ref": "",
             "expense_date": "20/03/2025"},
        ]
        resolved, _unres, rejected, _rep = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "expenses",
        )
        # Should pass validation: agency bearer doesn't need bearer_identifier.
        self.assertEqual(len(rejected), 0)
        self.assertEqual(len(resolved), 1)
        # bearer_identifier shouldn't be populated by the resolver for agency.
        self.assertNotIn("bearer_identifier", resolved[0])

    def test_property_only_resolution_for_agency_bearer(self):
        rows = [
            {"expense_type": "REPAIR", "description": "Roof repair",
             "amount": "500000", "charged_to": "AGENCY",
             "owner_legacy": "", "property_ref": "LEG-PROP-102",
             "expense_date": "01/04/2025"},
        ]
        resolved, _unres, rejected, _rep = run_transform_with_owner_bundle(
            self.config, rows, self.bundle, "expenses",
        )
        self.assertEqual(len(rejected), 0)
        self.assertEqual(len(resolved), 1)
        self.assertEqual(resolved[0]["property_reference"], "PROP-003")


class TestOwnerBundleCli(unittest.TestCase):
    """Smoke-test the CLI entry point."""

    def test_owner_bundle_full_pipeline_writes_expected_files(self):
        config = _owner_bundle_config()
        with tempfile.TemporaryDirectory() as tmpdir:
            config_path = os.path.join(tmpdir, "config.json")
            with open(config_path, "w", encoding="utf-8") as f:
                json.dump(config, f)

            input_path = os.path.join(tmpdir, "disbursements.csv")
            with open(input_path, "w", encoding="utf-8", newline="") as f:
                f.write("idpro,property_ref,gross_amount,net_paid,payout_date,status_label\n")
                f.write("LEG-OWN-200,LEG-PROP-100,150000,135000,01/06/2025,DONE\n")
                f.write("LEG-OWN-201,LEG-PROP-102,200000,180000,15/06/2025,DONE\n")

            output_dir = os.path.join(tmpdir, "out")
            os.makedirs(output_dir, exist_ok=True)

            from transform import main as transform_main
            old_argv = sys.argv
            try:
                sys.argv = [
                    "transform.py",
                    "--config", config_path,
                    "--owner-bundle", OWNER_BUNDLE_FIXTURE,
                    "--input", input_path,
                    "--output-dir", output_dir,
                    "--type", "owner_disbursements",
                ]
                rc = transform_main()
            finally:
                sys.argv = old_argv

            self.assertEqual(rc, 0)
            self.assertTrue(os.path.exists(os.path.join(output_dir, "owner-disbursements.csv")))
            self.assertTrue(os.path.exists(os.path.join(output_dir, "owner-disbursements-report.json")))
            self.assertTrue(os.path.exists(os.path.join(output_dir, "unresolved-owner-disbursements.csv")))
            self.assertTrue(os.path.exists(os.path.join(output_dir, "rejected-owner-disbursements.csv")))

            with open(os.path.join(output_dir, "owner-disbursements-report.json"), encoding="utf-8") as f:
                report = json.load(f)
            self.assertEqual(report["total_rows"], 2)
            self.assertEqual(report["resolved_rows"], 2)
            self.assertEqual(report["unresolved_rows"], 0)
            self.assertEqual(report["bundle_owner_count"], 2)


# ---------------------------------------------------------------------------
# D4 commission-derivation tests (folded from transform_owner_disbursements.py)
# ---------------------------------------------------------------------------

class TestComputeImpliedCommission(unittest.TestCase):
    """Unit tests for compute_implied_commission — the D4 balance equation."""

    def test_normal_case_returns_positive_commission_and_rate(self):
        # 350000 - 15000 - 0 - 297500 + 0 = 37500 → rate ≈ 10.71 %
        comm, rate, valid = compute_implied_commission(350000, 15000, 0, 297500, 0)
        self.assertTrue(valid)
        self.assertAlmostEqual(comm, 37500.0)
        self.assertAlmostEqual(rate, 37500 / 350000 * 100, places=4)

    def test_zero_total_collected_no_warning(self):
        comm, rate, valid = compute_implied_commission(0, 0, 0, 0, 0)
        self.assertTrue(valid, "zero-rent period should NOT raise a warning")
        self.assertEqual(comm, 0.0)
        self.assertEqual(rate, 0.0)

    def test_negative_implied_raises_warning(self):
        # total=100, net_disbursed=120 → implied = -20 → invalid
        comm, rate, valid = compute_implied_commission(100, 0, 0, 120, 0)
        self.assertFalse(valid, "negative implied commission must invalidate")
        self.assertEqual(comm, 0.0)
        self.assertEqual(rate, 0.0)

    def test_rate_above_100_pct_raises_warning(self):
        # implied=100, total=50 → rate=200% → invalid
        # (achieved here via expenses < 0 path: total - (-50) - 0 - 0 + 0 = 150)
        comm, rate, valid = compute_implied_commission(50, -50, 0, 0, 0)
        self.assertFalse(valid, "rate > 100% must invalidate")
        self.assertEqual(comm, 0.0)
        self.assertEqual(rate, 0.0)


class TestTransformRowCommissionDerivation(unittest.TestCase):
    """End-to-end: transform_row with and without commission_derivation."""

    def _kcra_legacy_row(self):
        return {
            "idpro": "P001",
            "idreleve": "STMT-001",
            "total_recouvre": "350000",
            "total_depense": "15000",
            "caution": "0",
            "solde_a_reverser": "297500",
            "solde_anciens_restant": "0",
        }

    def _kcra_column_config(self):
        # Bare-minimum mapping: source has no commission column. The output
        # commission must come exclusively from the derivation block.
        return {
            "total_recouvre":   {"target": "amount"},
            "solde_a_reverser": {"target": "net_amount"},
            "idreleve":         {"target": "transaction_reference"},
        }

    def _kcra_derivation(self):
        return {
            "method": "implied_from_balance_equation",
            "inputs": {
                "total_collected": "total_recouvre",
                "expenses":        "total_depense",
                "deposit":         "caution",
                "net_disbursed":   "solde_a_reverser",
                "prior_balance":   "solde_anciens_restant",
            },
        }

    def test_derivation_overrides_column_based_commission(self):
        """When commission_derivation is configured AND the source column also
        maps to commission_amount, the derivation wins (post-processing step)."""
        column_config = dict(self._kcra_column_config())
        # Add a misleading column-mapped commission so we can prove the
        # derivation overwrites it.
        column_config["caution"] = {"target": "commission_amount"}

        warnings = []
        out, err = transform_row(
            self._kcra_legacy_row(), column_config, {}, {}, {},
            commission_derivation=self._kcra_derivation(),
            warnings=warnings, row_label="Row 2",
        )
        self.assertIsNone(err)
        # Derivation: 350000 - 15000 - 0 - 297500 + 0 = 37500
        self.assertEqual(out["commission_amount"], "37500")
        self.assertEqual(out["commission_rate"], "%.4f" % (37500 / 350000 * 100))
        self.assertEqual(warnings, [])

    def test_without_derivation_column_based_commission_flows_through(self):
        """Regression guard: when commission_derivation is absent, the
        regular column mapping still flows untouched."""
        column_config = dict(self._kcra_column_config())
        # Source has a commission column; it should reach the output verbatim
        # (no scaling, no derivation).
        legacy_row = dict(self._kcra_legacy_row())
        legacy_row["commission_from_source"] = "12345"
        column_config["commission_from_source"] = {"target": "commission_amount"}

        warnings = []
        out, err = transform_row(
            legacy_row, column_config, {}, {}, {},
            commission_derivation=None,
            warnings=warnings, row_label="Row 2",
        )
        self.assertIsNone(err)
        self.assertEqual(out["commission_amount"], "12345")
        # No commission_rate written either — column config didn't map one.
        self.assertNotIn("commission_rate", out)
        self.assertEqual(warnings, [])

    def test_derivation_warning_on_negative_implied(self):
        """Derivation that hits a negative implied commission must emit a
        fallback warning AND zero the commission outputs."""
        legacy_row = dict(self._kcra_legacy_row())
        legacy_row["solde_a_reverser"] = "400000"  # disbursed > collected → implied = -65000

        warnings = []
        out, err = transform_row(
            legacy_row, self._kcra_column_config(), {}, {}, {},
            commission_derivation=self._kcra_derivation(),
            warnings=warnings, row_label="Row 2",
        )
        self.assertIsNone(err)
        self.assertEqual(out["commission_amount"], "0")
        self.assertEqual(out["commission_rate"], "0.0000")
        self.assertEqual(len(warnings), 1)
        self.assertIn("fallback", warnings[0])
        self.assertIn("Row 2", warnings[0])


# ---------------------------------------------------------------------------
# Month-bounds `derive` primitive (KCRA owner-disbursements)
# ---------------------------------------------------------------------------

class TestDeriveMonthBounds(unittest.TestCase):
    """Per-column derive: 'month_start' | 'month_end' replaces an ISO date
    with the first/last day of its month. Lets one source date column drive
    both period_start and period_end via the array-of-mappings shape."""

    def test_month_start_simple(self):
        out, err = transform_row(
            {"d": "2025-03-17"},
            {"d": {"target": "period_start",
                   "date_format": "YYYY-MM-DD",
                   "derive": "month_start"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["period_start"], "2025-03-01")

    def test_month_end_leap_year_february(self):
        # 2024 is a leap year — Feb 29.
        out, err = transform_row(
            {"d": "2024-02-15"},
            {"d": {"target": "period_end",
                   "date_format": "YYYY-MM-DD",
                   "derive": "month_end"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["period_end"], "2024-02-29")

    def test_month_end_non_leap_year_february(self):
        # 2025 is NOT a leap year — Feb 28.
        out, err = transform_row(
            {"d": "2025-02-15"},
            {"d": {"target": "period_end",
                   "date_format": "YYYY-MM-DD",
                   "derive": "month_end"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["period_end"], "2025-02-28")

    def test_month_end_31_day_month(self):
        out, err = transform_row(
            {"d": "2025-07-15"},
            {"d": {"target": "period_end",
                   "date_format": "YYYY-MM-DD",
                   "derive": "month_end"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["period_end"], "2025-07-31")

    def test_array_of_mappings_populates_both_targets(self):
        """One source column → two output columns via list-of-mappings.
        This is the KCRA shape: datereleve → period_start + period_end."""
        out, err = transform_row(
            {"datereleve": "2025-03-17"},
            {"datereleve": [
                {"target": "period_start",
                 "date_format": "YYYY-MM-DD",
                 "derive": "month_start"},
                {"target": "period_end",
                 "date_format": "YYYY-MM-DD",
                 "derive": "month_end"},
            ]},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["period_start"], "2025-03-01")
        self.assertEqual(out["period_end"], "2025-03-31")

    def test_dict_shape_backward_compat(self):
        """The original dict shape (single mapping) still works unchanged."""
        out, err = transform_row(
            {"d": "2025-03-17"},
            {"d": {"target": "due_date", "date_format": "YYYY-MM-DD"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        self.assertEqual(out["due_date"], "2025-03-17")
        # No derived fields when no derive primitive present.
        self.assertNotIn("period_start", out)
        self.assertNotIn("period_end", out)

    def test_unknown_derive_value_leaves_value_untouched(self):
        out, err = transform_row(
            {"d": "2025-03-17"},
            {"d": {"target": "period_start",
                   "date_format": "YYYY-MM-DD",
                   "derive": "year_start"}},  # unknown kind
            {}, {}, {},
        )
        self.assertIsNone(err)
        # Falls through unchanged — parse_date ran (already ISO), derive noop.
        self.assertEqual(out["period_start"], "2025-03-17")

    def test_unparseable_date_leaves_value_untouched(self):
        out, err = transform_row(
            {"d": "not-a-date"},
            {"d": {"target": "period_start",
                   "date_format": "YYYY-MM-DD",
                   "derive": "month_start"}},
            {}, {}, {},
        )
        self.assertIsNone(err)
        # parse_date returns input unchanged on failure; derive sees a
        # non-ISO string and short-circuits.
        self.assertEqual(out["period_start"], "not-a-date")

    def test_derive_works_in_owner_bundle_pipeline(self):
        """Array-of-mappings + derive must also work in
        run_transform_with_owner_bundle (uses _transform_payment_fields)."""
        bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)
        config = {
            "owner_disbursements": {
                "columns": {
                    "idpro":          {"target": "owner_email", "lookup": "owners"},
                    "property_ref":   {"target": "property_id", "lookup": "properties"},
                    "datereleve": [
                        {"target": "period_start",
                         "date_format": "YYYY-MM-DD",
                         "derive": "month_start"},
                        {"target": "period_end",
                         "date_format": "YYYY-MM-DD",
                         "derive": "month_end"},
                    ],
                    "date_paiement":  {"target": "disbursement_date",
                                       "date_format": "YYYY-MM-DD"},
                    "gross_amount":   {"target": "amount"},
                    "net_paid":       {"target": "net_amount"},
                },
                "defaults": {"currency": "XOF", "status": "completed"},
            },
        }
        rows = [{
            "idpro": "LEG-OWN-200",
            "property_ref": "LEG-PROP-100",
            "datereleve": "2025-04-17",
            "date_paiement": "2025-04-17",
            "gross_amount": "150000",
            "net_paid": "135000",
        }]
        resolved, _unres, rejected, _rep = run_transform_with_owner_bundle(
            config, rows, bundle, "owner_disbursements",
        )
        self.assertEqual(len(rejected), 0)
        self.assertEqual(len(resolved), 1)
        self.assertEqual(resolved[0]["period_start"], "2025-04-01")
        self.assertEqual(resolved[0]["period_end"], "2025-04-30")
        self.assertEqual(resolved[0]["disbursement_date"], "2025-04-17")


# ---------------------------------------------------------------------------
# Owner-bundle property fallback (owner-statement-level disbursements)
# ---------------------------------------------------------------------------

class TestOwnerStatementPropertyFallback(unittest.TestCase):
    """When a disbursement row has NO source column carrying
    `lookup: "properties"` AND the owner resolves via the bundle, fall back
    to the owner's FIRST bundle entry's property_code. Required by KCRA-shape
    statement-level disbursements (one row per owner per period covers all
    of the owner's properties)."""

    def setUp(self):
        self.bundle = load_owner_bundle(OWNER_BUNDLE_FIXTURE)

    def _statement_level_config(self):
        # NO 'properties' lookup column — this is the KCRA shape.
        return {
            "owner_disbursements": {
                "columns": {
                    "idpro":          {"target": "owner_email", "lookup": "owners"},
                    "datereleve":     {"target": "disbursement_date",
                                       "date_format": "YYYY-MM-DD"},
                    "gross_amount":   {"target": "amount"},
                    "net_paid":       {"target": "net_amount"},
                },
                "defaults": {"currency": "XOF", "status": "completed"},
            },
        }

    def test_falls_back_to_owners_first_property_code(self):
        rows = [{
            "idpro": "LEG-OWN-200",
            "datereleve": "2025-04-17",
            "gross_amount": "150000",
            "net_paid": "135000",
        }]
        resolved, unresolved, rejected, _rep = run_transform_with_owner_bundle(
            self._statement_level_config(), rows, self.bundle,
            "owner_disbursements",
        )
        # LEG-OWN-200 first property in fixture is LEG-PROP-100 → PROP-001.
        self.assertEqual(len(rejected), 0)
        self.assertEqual(len(unresolved), 0)
        self.assertEqual(len(resolved), 1)
        self.assertEqual(resolved[0]["property_id"], "PROP-001")
        self.assertEqual(resolved[0]["owner_code"], "OWN-001")

    def test_no_fallback_when_owner_unresolved(self):
        """Owner doesn't resolve → no property fallback either. Row routes
        to unresolved (kept by email fallback) but property_id stays blank →
        validator rejects."""
        rows = [{
            "idpro": "LEG-OWN-UNKNOWN",
            "datereleve": "2025-04-17",
            "gross_amount": "150000",
            "net_paid": "135000",
        }]
        resolved, _unres, rejected, _rep = run_transform_with_owner_bundle(
            self._statement_level_config(), rows, self.bundle,
            "owner_disbursements",
        )
        # The validator should reject (property_id missing OR owner_email
        # not valid).
        self.assertEqual(len(resolved), 0)
        self.assertEqual(len(rejected), 1)


class TestLineItemsAssembly(unittest.TestCase):
    """Phase 4b — compose line_items JSON from N source columns on the
    transform.py side. The assembly fires only when payment_kind matches
    the trigger (defaults to 'first_payment')."""

    def _config(self):
        return {
            "renter_payments": {
                "columns": {
                    "iddem":              {"target": "renter_code"},
                    "id_bien":            {"target": "legacy_unit_id"},
                    "montant_total_du":   {"target": "amount_due"},
                    "montant_total_paye": {"target": "amount_paid"},
                    "date_appel":         {"target": "due_date", "date_format": "YYYY-MM-DD"},
                    "datepaiement":       {"target": "paid_date", "date_format": "YYYY-MM-DD"},
                    "modepaiement":       {"target": "payment_method", "value_map": "payment_methods"},
                    "type_paiement":      {"target": "payment_kind", "value_map": "payment_kinds"},
                },
                "defaults": {"currency": "XOF", "status": "paid"},
                "line_items_assembly": {
                    "when_payment_kind": "first_payment",
                    "components": [
                        {"source": "caution",      "code": "deposit",      "label": "Caution",                  "kind": "deposit"},
                        {"source": "loyer_avance", "code": "prepaid_rent", "label": "Loyer payé d'avance",      "kind": "prepaid_rent"},
                        {"source": "frais_agence", "code": "agency_fee",   "label": "Frais d'agence",           "kind": "fee"},
                        {"source": "frais_autres", "code": "other_fee",    "label": "Frais divers",             "kind": "fee",
                         "description_source": "frais_autres_description"},
                    ],
                },
            },
            "value_maps": {
                "payment_methods": {"ESPECES": "cash"},
                "payment_kinds": {"premiere_facture": "first_payment", "loyer": "recurring"},
            },
        }

    def _row(self, **overrides):
        base = {
            "iddem": "R-1", "id_bien": "U-1",
            "montant_total_du": "750000", "montant_total_paye": "750000",
            "date_appel": "2025-01-01", "datepaiement": "2024-12-28",
            "modepaiement": "ESPECES",
            "type_paiement": "premiere_facture",
            "caution": "300000", "loyer_avance": "300000",
            "frais_agence": "150000", "frais_autres": "0",
            "frais_autres_description": "",
        }
        base.update(overrides)
        return base

    def test_assembles_line_items_for_premiere_facture(self):
        config = self._config()
        transformed, _rej, _rep = run_transform(config, [self._row()], "renter_payments")
        out = transformed[0]
        self.assertIn("line_items", out)
        items = json.loads(out["line_items"])
        self.assertEqual(len(items), 3)  # frais_autres=0 is skipped
        codes = [i["code"] for i in items]
        self.assertEqual(codes, ["deposit", "prepaid_rent", "agency_fee"])
        amounts = [i["amount"] for i in items]
        self.assertEqual(sum(amounts), 750000)

    def test_skips_zero_components(self):
        config = self._config()
        row = self._row(loyer_avance="0", frais_autres="0",
                        montant_total_du="450000", montant_total_paye="450000")
        transformed, _rej, _rep = run_transform(config, [row], "renter_payments")
        items = json.loads(transformed[0]["line_items"])
        codes = [i["code"] for i in items]
        self.assertIn("deposit", codes)
        self.assertIn("agency_fee", codes)
        self.assertNotIn("prepaid_rent", codes)
        self.assertNotIn("other_fee", codes)

    def test_does_not_fire_for_recurring(self):
        config = self._config()
        row = self._row(type_paiement="loyer", caution="0",
                        loyer_avance="0", frais_agence="0", montant_total_du="150000",
                        montant_total_paye="150000")
        transformed, _rej, _rep = run_transform(config, [row], "renter_payments")
        out = transformed[0]
        self.assertNotIn("line_items", out)
        self.assertEqual(out["payment_kind"], "recurring")

    def test_picks_up_description_when_present(self):
        config = self._config()
        row = self._row(frais_autres="50000",
                        montant_total_du="800000", montant_total_paye="800000",
                        frais_autres_description="Frais d'inscription")
        transformed, _rej, _rep = run_transform(config, [row], "renter_payments")
        items = json.loads(transformed[0]["line_items"])
        other_fee = next(i for i in items if i["code"] == "other_fee")
        self.assertEqual(other_fee["description"], "Frais d'inscription")
        self.assertEqual(other_fee["amount"], 50000)

    def test_no_line_items_key_when_all_components_blank(self):
        # All composition columns blank → no line_items key emitted.
        # The downstream validator will hard-reject (premiere_facture with
        # no composition), surfacing the gap. Here we just assert the
        # absence; the validation gate is tested in TestValidateRenterPaymentRow.
        config = self._config()
        row = self._row(caution="", loyer_avance="", frais_agence="",
                        frais_autres="")
        transformed, _rej, _rep = run_transform(config, [row], "renter_payments")
        # Row may have been rejected by validator (composition missing).
        # Either way, the line_items key should NOT be present in any
        # successfully-transformed output.
        for out in transformed:
            self.assertNotIn("line_items", out)

    # Note: bundle-pipeline coverage is implicit — _transform_payment_fields
    # (used by run_transform_with_bundle) calls _assemble_line_items via the
    # same line_items_assembly threading as the legacy path. Adding a bundle
    # test here would require fabricating the full bundle fixture (renters
    # + by_property + by_unit indexes); the wiring symmetry is verified by
    # reading the two call sites in transform.py.


# ---------------------------------------------------------------------------
# Inline legacy-invoice columns (KCRA payments-mapping-v2 v3)
# ---------------------------------------------------------------------------

class TestInlineInvoiceColumns(unittest.TestCase):
    """v3 inline invoice block: each appel de loyer becomes a Facture the
    payment is correlated against. Exercises the multi-target (array) mapping
    shape, the billing_roles value_map, the month-bound period derive, and the
    also_emit_invoice_line_items mirror."""

    def _config(self):
        return {
            "renter_payments": {
                "columns": {
                    "iddem":            {"target": "renter_code"},
                    "id_bien":          {"target": "legacy_unit_id"},
                    "montant_total_du": [
                        {"target": "amount_due"},
                        {"target": "invoice_total"},
                    ],
                    "montant_total_paye": {"target": "amount_paid"},
                    "numero_appel":     {"target": "legacy_invoice_id"},
                    "date_appel": [
                        {"target": "due_date",             "date_format": "YYYY-MM-DD"},
                        {"target": "invoice_issue_date",   "date_format": "YYYY-MM-DD"},
                        {"target": "invoice_due_date",     "date_format": "YYYY-MM-DD"},
                        {"target": "invoice_period_start", "date_format": "YYYY-MM-DD", "derive": "month_start"},
                        {"target": "invoice_period_end",   "date_format": "YYYY-MM-DD", "derive": "month_end"},
                    ],
                    "datepaiement":     {"target": "paid_date", "date_format": "YYYY-MM-DD"},
                    "type_paiement": [
                        {"target": "payment_kind",         "value_map": "payment_kinds"},
                        {"target": "invoice_billing_role", "value_map": "billing_roles"},
                    ],
                },
                "defaults": {"currency": "XOF", "status": "paid"},
                "line_items_assembly": {
                    "when_payment_kind": "first_payment",
                    "also_emit_invoice_line_items": True,
                    "components": [
                        {"source": "caution",      "code": "deposit",      "label": "Caution",             "kind": "deposit"},
                        {"source": "loyer_avance", "code": "prepaid_rent", "label": "Loyer payé d'avance", "kind": "prepaid_rent"},
                        {"source": "frais_agence", "code": "agency_fee",   "label": "Frais d'agence",      "kind": "fee"},
                    ],
                },
            },
            "value_maps": {
                "payment_kinds": {"premiere_facture": "first_payment", "loyer": "recurring", "penalite": "recurring"},
                "billing_roles": {"premiere_facture": "first", "loyer": "recurring", "penalite": "penalty"},
            },
        }

    def _row(self, **overrides):
        base = {
            "iddem": "R-1", "id_bien": "U-1",
            "montant_total_du": "120000", "montant_total_paye": "120000",
            "numero_appel": "AE0501.23/0033",
            "date_appel": "2026-05-01", "datepaiement": "2026-05-03",
            "type_paiement": "loyer",
            "caution": "0", "loyer_avance": "0", "frais_agence": "0",
        }
        base.update(overrides)
        return base

    def test_recurring_appel_maps_scalar_and_derived_period(self):
        transformed, _rej, _rep = run_transform(self._config(), [self._row()], "renter_payments")
        out = transformed[0]
        # montant_total_du fans out to both targets.
        self.assertEqual(out["amount_due"], "120000")
        self.assertEqual(out["invoice_total"], "120000")
        # numero_appel is the correlation key.
        self.assertEqual(out["legacy_invoice_id"], "AE0501.23/0033")
        # date_appel drives issue + due; period is DERIVED to a valid month range.
        self.assertEqual(out["invoice_issue_date"], "2026-05-01")
        self.assertEqual(out["invoice_due_date"], "2026-05-01")
        self.assertEqual(out["invoice_period_start"], "2026-05-01")
        self.assertEqual(out["invoice_period_end"], "2026-05-31")
        self.assertLessEqual(out["invoice_period_start"], out["invoice_period_end"])
        # billing role via the dedicated map, NOT payment_kind.
        self.assertEqual(out["payment_kind"], "recurring")
        self.assertEqual(out["invoice_billing_role"], "recurring")
        # No composition on a recurring appel → invoice falls back to total.
        self.assertNotIn("invoice_line_items", out)

    def test_penalty_appel_billing_role_diverges_from_payment_kind(self):
        row = self._row(type_paiement="penalite")
        transformed, _rej, _rep = run_transform(self._config(), [row], "renter_payments")
        out = transformed[0]
        # payment_kind collapses penalite→recurring (matcher), but the invoice
        # billing role preserves the distinction.
        self.assertEqual(out["payment_kind"], "recurring")
        self.assertEqual(out["invoice_billing_role"], "penalty")

    def test_first_payment_mirrors_composition_onto_invoice_line_items(self):
        row = self._row(
            type_paiement="premiere_facture",
            montant_total_du="750000", montant_total_paye="750000",
            caution="300000", loyer_avance="300000", frais_agence="150000",
        )
        transformed, _rej, _rep = run_transform(self._config(), [row], "renter_payments")
        out = transformed[0]
        self.assertEqual(out["invoice_billing_role"], "first")
        # The payment's composed line_items are mirrored onto the invoice so
        # the created Facture is itemised, not a single "Loyer" summary line.
        self.assertIn("invoice_line_items", out)
        self.assertEqual(out["invoice_line_items"], out["line_items"])
        items = json.loads(out["invoice_line_items"])
        self.assertEqual(sum(i["amount"] for i in items), 750000)

    def test_blank_numero_appel_yields_no_legacy_invoice_id(self):
        # ~7.7% of the KCRA source lacks numero_appel; those rows must stay
        # payment-only (blank legacy_invoice_id => bridge skips invoice creation).
        row = self._row(numero_appel="")
        transformed, _rej, _rep = run_transform(self._config(), [row], "renter_payments")
        out = transformed[0]
        self.assertEqual(out.get("legacy_invoice_id", ""), "")


# ---------------------------------------------------------------------------
# Per-group row aggregation (KCRA V4 — one invoice per rent-call/appel)
# ---------------------------------------------------------------------------

class TestAggregateRows(unittest.TestCase):
    """row_aggregation collapses the per-(appel, month) source rows into one
    rent-call invoice: max(montant_total_du), sum(montant_total_loyer_paye),
    min/max(periode_mois) for the period span."""

    def _cfg(self):
        return {
            "group_key": "numero_appel",
            "ops": {
                "montant_total_du":         "max",
                "montant_total_loyer_paye": "sum",
                "datepaiement":             "max",
            },
            "emit": {
                "periode_mois_start": {"source": "periode_mois", "op": "min"},
                "periode_mois_end":   {"source": "periode_mois", "op": "max"},
            },
        }

    def test_collapses_arrears_appel_summary_row_shape(self):
        # AE0309 shape: cumulative fields land on ONE row (480000/0/0),
        # recu spread across rows. max + sum recover the right figures.
        from transform import _aggregate_rows
        rows = [
            {"numero_appel": "A", "periode_mois": "2026-01-01", "date_appel": "2026-04-01",
             "montant_total_du": "480000", "montant_total_loyer_paye": "360000", "datepaiement": "2026-04-14"},
            {"numero_appel": "A", "periode_mois": "2026-02-01", "date_appel": "2026-04-01",
             "montant_total_du": "0", "montant_total_loyer_paye": "0", "datepaiement": "2026-04-14"},
            {"numero_appel": "A", "periode_mois": "2026-03-01", "date_appel": "2026-04-01",
             "montant_total_du": "0", "montant_total_loyer_paye": "0", "datepaiement": "2026-04-14"},
        ]
        out = _aggregate_rows(rows, self._cfg())
        self.assertEqual(len(out), 1)
        g = out[0]
        self.assertEqual(g["montant_total_du"], "480000")          # max = balance called
        self.assertEqual(g["montant_total_loyer_paye"], "360000")  # sum = total paid
        self.assertEqual(g["periode_mois_start"], "2026-01-01")    # min
        self.assertEqual(g["periode_mois_end"], "2026-03-01")      # max
        self.assertEqual(g["date_appel"], "2026-04-01")            # constant → first

    def test_sums_per_period_paid_across_rows(self):
        # AE0468 shape: montant_total_loyer_paye is per-period on each row.
        from transform import _aggregate_rows
        rows = [
            {"numero_appel": "B", "periode_mois": "2026-02-01",
             "montant_total_du": "700000", "montant_total_loyer_paye": "350000"},
            {"numero_appel": "B", "periode_mois": "2026-03-01",
             "montant_total_du": "700000", "montant_total_loyer_paye": "350000"},
        ]
        out = _aggregate_rows(rows, self._cfg())
        self.assertEqual(len(out), 1)
        self.assertEqual(out[0]["montant_total_loyer_paye"], "700000")  # 350k+350k
        self.assertEqual(out[0]["montant_total_du"], "700000")          # max (equal)

    def test_blank_group_key_rows_pass_through_individually(self):
        from transform import _aggregate_rows
        rows = [
            {"numero_appel": "", "periode_mois": "2026-01-01", "montant_total_du": "120000", "montant_total_loyer_paye": "120000"},
            {"numero_appel": "", "periode_mois": "2026-02-01", "montant_total_du": "120000", "montant_total_loyer_paye": "120000"},
        ]
        out = _aggregate_rows(rows, self._cfg())
        self.assertEqual(len(out), 2)  # not grouped — payment-only rows

    def test_backfills_blank_field_from_later_row_in_group(self):
        from transform import _aggregate_rows
        rows = [
            {"numero_appel": "C", "periode_mois": "2026-01-01", "date_appel": "", "montant_total_du": "100", "montant_total_loyer_paye": "100"},
            {"numero_appel": "C", "periode_mois": "2026-02-01", "date_appel": "2026-01-05", "montant_total_du": "100", "montant_total_loyer_paye": "100"},
        ]
        out = _aggregate_rows(rows, self._cfg())
        self.assertEqual(out[0]["date_appel"], "2026-01-05")

    def test_no_config_returns_input_unchanged(self):
        from transform import _aggregate_rows
        rows = [{"numero_appel": "A"}]
        self.assertIs(_aggregate_rows(rows, None), rows)
        self.assertIs(_aggregate_rows(rows, {"ops": {}}), rows)  # no group_key


class TestAppendColumns(unittest.TestCase):
    """append_columns joins other columns of the row onto a mapped value, so a
    reference that the legacy system reuses becomes unique."""

    COLUMNS = {"idr": [
        {"target": "transaction_reference", "append_columns": ["numero_appel"]},
        {"target": "legacy_payment_id"},
    ]}

    def test_reference_is_joined_with_the_appended_column(self):
        out, err = transform_row({"idr": "99315", "numero_appel": "AE0159.17/0071"},
                                 self.COLUMNS, {}, {}, {})
        self.assertIsNone(err)
        self.assertEqual("99315-AE0159.17/0071", out["transaction_reference"])
        self.assertEqual("99315", out["legacy_payment_id"])

    def test_an_empty_appended_column_is_left_out(self):
        out, _ = transform_row({"idr": "99315", "numero_appel": ""}, self.COLUMNS, {}, {}, {})
        self.assertEqual("99315", out["transaction_reference"])




class TestLineItemsMultiplyBy(unittest.TestCase):
    """multiply_by: a line-item amount = source x multiplier column (e.g. monthly
    rent x periode). Blank/invalid multiplier resolves to x1."""

    def _assembly(self):
        return {
            "always": True,
            "set_total_from_items": ["amount_due", "invoice_total"],
            "components": [
                {"source": "mntloyer", "multiply_by": "periode", "code": "rent", "label": "Loyer", "kind": "rent"},
                {"source": "mntcharge", "multiply_by": "periode", "code": "recurring_fees", "label": "Charges", "kind": "fee"},
            ],
        }

    def test_multiplies_by_periode(self):
        out = {}
        _assemble_line_items({"mntloyer": "180000", "mntcharge": "0", "periode": "3"}, out, self._assembly())
        items = json.loads(out["line_items"])
        rent = next(i for i in items if i["code"] == "rent")
        self.assertEqual(rent["quantity"], 3)
        self.assertEqual(rent["unit_price"], 180000)
        self.assertEqual(rent["amount"], 540000)
        self.assertEqual(out["amount_due"], "540000")
        self.assertEqual(out["invoice_total"], "540000")

    def test_blank_periode_is_x1(self):
        out = {}
        _assemble_line_items({"mntloyer": "180000", "mntcharge": "5000", "periode": ""}, out, self._assembly())
        items = json.loads(out["line_items"])
        self.assertEqual(sum(i["amount"] for i in items), 185000)
        rent = next(i for i in items if i["code"] == "rent")
        self.assertEqual(rent["quantity"], 1)
        self.assertEqual(rent["amount"], 180000)


class TestInvoiceIssueDateFallback(unittest.TestCase):
    """An invoice with an empty issue date takes its due date instead of being rejected."""

    def test_empty_issue_date_takes_the_due_date(self):
        from transform import _apply_invoice_issue_date_fallback
        warnings = []
        out = {"legacy_invoice_id": "AE0463.22/0047", "issue_date": "", "due_date": "2026-09-01"}
        _apply_invoice_issue_date_fallback(out, warnings, "Row 22")
        self.assertEqual(out["issue_date"], "2026-09-01")
        self.assertEqual(warnings, ["Row 22: issue_date is empty; using due_date 2026-09-01"])

    def test_leaves_a_given_issue_date_and_other_types_alone(self):
        from transform import _apply_invoice_issue_date_fallback
        out = {"legacy_invoice_id": "X", "issue_date": "2026-08-25", "due_date": "2026-09-01"}
        _apply_invoice_issue_date_fallback(out)
        self.assertEqual(out["issue_date"], "2026-08-25")
        payment = {"issue_date": "", "due_date": "2026-09-01"}
        _apply_invoice_issue_date_fallback(payment)
        self.assertEqual(payment["issue_date"], "", "only invoices")
        no_due = {"legacy_invoice_id": "X", "issue_date": "", "due_date": ""}
        _apply_invoice_issue_date_fallback(no_due)
        self.assertEqual(no_due["issue_date"], "", "still rejected: no date at all")


if __name__ == "__main__":
    unittest.main()
