#!/usr/bin/env python3
"""Unit tests for preflight_check.py (checking legacy export files before an import)."""

import csv
import json
import os
import sys
import tempfile
import unittest
from datetime import date

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import preflight_check as p  # noqa: E402

TODAY = date(2026, 11, 25)
PAYMENTS_MAPPING = {"renter_payments": {"columns": {
    "ref": [{"target": "transaction_reference"}],
    "inv": {"target": "legacy_invoice_id"},
    "renter": {"target": "legacy_renter_id"},
    "paid": {"target": "amount_paid"},
    "on": {"target": "paid_date", "date_format": "YYYY-MM-DD"},
}}}
HEADER = ["ref", "inv", "renter", "paid", "on", "note"]


def pay(ref, inv="A1", renter="10", paid="1000", on="2026-03-05", note=""):
    return [ref, inv, renter, paid, on, note]


class PreflightTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()

    def write(self, name, header, rows, comments=0):
        path = os.path.join(self.dir, name)
        with open(path, "w", newline="", encoding="utf-8") as f:
            w = csv.writer(f)
            for _ in range(comments):
                w.writerow(["#"])
            w.writerow(header)
            w.writerows(rows)
        return path

    def mapping(self, data):
        path = os.path.join(self.dir, "mapping.json")
        with open(path, "w", encoding="utf-8") as f:
            json.dump(data, f)
        return path

    def check(self, rows, known=None, mapping=PAYMENTS_MAPPING, header=HEADER):
        findings = p.Findings()
        path = self.write("payments.csv", header, rows, comments=2)
        p.check_file("renter_payments", path, self.mapping(mapping), known or {}, findings, today=TODAY)
        return {f["check"]: f for f in findings.items}

    def test_clean_file_has_no_findings(self):
        rows = [pay(str(i), on=f"2026-{m:02d}-05") for i, m in enumerate([1, 2, 3, 4] * 3)]
        self.assertEqual({}, self.check(rows, known={"legacy_renter_id": {"10"}}))

    def test_empty_values_bad_dates_and_amounts_are_errors(self):
        got = self.check([
            pay("1", paid=""), pay("2", on="2026-13-40"), pay("3", on="0200-09-03"),
            pay("4", on="2026-12-01"), pay("5", paid="abc"),
        ])
        for check in ["empty amount_paid", "paid_date: date does not parse", "paid_date: impossible year",
                      "paid_date: after today", "amount_paid: not a number"]:
            self.assertEqual("ERROR", got[check]["severity"], check)
            self.assertEqual(1, got[check]["count"], check)

    def test_a_reference_on_different_rows_is_an_error_an_exact_repeat_a_warning(self):
        got = self.check([
            pay("7", inv="A1"), pay("7", inv="A2"),                    # one payment, two invoices
            pay("8", note="x"), pay("8", note="y"),                    # only an unmapped column differs
        ])
        self.assertEqual(["7"], got["same transaction_reference on different rows"]["examples"].split("; "))
        self.assertEqual("WARN", got["rows repeated (same values in every mapped column)"]["severity"])
        self.assertEqual("8", got["rows repeated (same values in every mapped column)"]["examples"])

    def test_ids_not_in_the_hierarchy_are_errors(self):
        got = self.check([pay("1", renter="10"), pay("2", renter="99"), pay("3", renter="99")],
                         known={"legacy_renter_id": {"10"}})
        f = got["legacy_renter_id not in the hierarchy file"]
        self.assertEqual((1, "99 (2 rows)"), (f["count"], f["examples"]))

    def test_missing_column_is_an_error_but_one_of_two_alternatives_is_enough(self):
        mapping = json.loads(json.dumps(PAYMENTS_MAPPING))
        mapping["renter_payments"]["columns"]["owner_a"] = {"target": "legacy_owner_id"}
        mapping["renter_payments"]["columns"]["owner_b"] = {"target": "legacy_owner_id"}
        mapping["renter_payments"]["columns"]["method"] = {"target": "payment_method"}
        got = self.check([pay("1") + ["5"]], mapping=mapping, header=HEADER + ["owner_b"])
        self.assertEqual("method", got["mapped columns missing from the file"]["examples"])

    def test_a_thin_month_inside_the_period_and_rows_outside_it_are_warnings(self):
        rows = []
        for m, n in [(1, 10), (2, 10), (3, 1), (4, 10), (5, 10)]:
            rows += [pay(f"{m}-{i}", on=f"2026-{m:02d}-05") for i in range(n)]
        rows.append(pay("old", on="2025-06-30"))
        got = self.check(rows)
        self.assertEqual("2026-03: 1 rows", got["months with far fewer rows than the others"]["examples"])
        self.assertEqual("2025-06: 1 rows", got["rows dated outside the main period (2026-01 to 2026-05)"]["examples"])

    def test_a_reference_made_unique_by_an_appended_column_is_not_a_duplicate(self):
        mapping = json.loads(json.dumps(PAYMENTS_MAPPING))
        mapping["renter_payments"]["columns"]["ref"][0]["append_columns"] = ["inv"]
        rows = [pay("99315", inv="A69", paid="130000"), pay("99315", inv="A71", paid="140000")]
        self.assertNotIn("same transaction_reference on different rows", self.check(rows, mapping=mapping))
        self.assertIn("same transaction_reference on different rows", self.check(rows))

    def test_an_appel_number_on_two_invoice_rows_is_an_error(self):
        mapping = {"invoices": {"columns": {
            "numappel": {"target": "legacy_invoice_id"},
            "dateappel": {"target": "due_date", "date_format": "YYYY-MM-DD"},
            "iddem": {"target": "legacy_renter_id"},
        }}}
        path = self.write("invoices.csv", ["numappel", "dateappel", "iddem"],
                          [["AE1/9908", "2026-09-01", "661"], ["AE1/9908", "2026-01-01", "326"], ["AE1/0001", "2026-01-01", "3"]])
        findings = p.Findings()
        p.check_file("invoices", path, self.mapping(mapping), {}, findings, today=TODAY)
        got = {f["check"]: f for f in findings.items}
        self.assertEqual("AE1/9908", got["same legacy_invoice_id on different rows"]["examples"])

    def test_opening_balances_may_be_negative_and_zero_rows_are_not_matched(self):
        mapping = {"renter_opening_balances": {"columns": {
            "iddem": {"target": "legacy_renter_id"},
            "montant_reste": {"target": "balance"},
        }}}
        path = self.write("balances.csv", ["iddem", "montant_reste"],
                          [["10", "-585000"], ["11", "40000"], ["99", "0"], ["98", "24000"]])
        findings = p.Findings()
        p.check_file("renter_opening_balances", path, self.mapping(mapping),
                     {"legacy_renter_id": {"10", "11", "99"}}, findings, today=TODAY)
        got = {f["check"]: f for f in findings.items}
        self.assertNotIn("balance: negative", got)
        self.assertEqual("98 (1 rows)", got["legacy_renter_id not in the hierarchy file"]["examples"])

    def test_hierarchy_flags_same_name_owners_and_zero_commission_leases(self):
        cols = ["legacy_owner_id", "owner_first_name", "owner_last_name", "legacy_renter_id",
                "legacy_unit_id", "lease_status", "rental_commission_rate"]
        path = self.write("combo.csv", cols, [
            ["1", "Awa", "Koné", "10", "100", "active", "10"],
            ["2", "Awa", "Koné", "11", "101", "active", "0"],
            ["3", "Yao", "Kouassi", "12", "102", "terminated", "0"],
        ])
        rows, known = p.load_hierarchy(path)
        findings = p.Findings()
        p.check_hierarchy(rows, findings, "combo.csv")
        got = {f["check"]: f for f in findings.items}
        self.assertEqual("awa koné (1, 2)", got["owners with the same name under different ids"]["examples"])
        self.assertEqual("renter 11 unit 101", got["active leases with no commission rate (0 or blank)"]["examples"])
        self.assertEqual({"10", "11", "12"}, known["legacy_renter_id"])

    def test_exit_code_follows_errors_unless_warn_only(self):
        path = self.write("payments.csv", HEADER, [pay("1", paid="")])
        mapping = self.mapping(PAYMENTS_MAPPING)
        args = ["--file", "renter_payments", path, mapping, "--report", os.path.join(self.dir, "r.csv")]
        with open(os.devnull, "w") as devnull:
            stdout, sys.stdout = sys.stdout, devnull
            try:
                self.assertEqual(1, p.main(args))
                self.assertEqual(0, p.main(args + ["--warn-only"]))
            finally:
                sys.stdout = stdout
        with open(os.path.join(self.dir, "r.csv"), encoding="utf-8") as f:
            self.assertEqual("empty amount_paid", next(csv.DictReader(f))["check"])


if __name__ == "__main__":
    unittest.main()
