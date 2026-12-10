#!/usr/bin/env python3
"""Unit tests for reconcile_import.py (input files vs database exports)."""

import contextlib
import csv
import io
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from reconcile_import import (  # noqa: E402
    FILES,
    Database,
    Differences,
    Section,
    RawFiles,
    check_invoices,
    check_raw_billed,
    check_raw_charges_lost,
    check_raw_commission,
    check_raw_missing,
    check_raw_not_in_files,
    check_raw_opening_balances,
    check_raw_paid,
    check_raw_rent_and_charges,
    differences_markdown,
    load_raw_files,
    main,
    raw_invoices,
    raw_owner_balances,
    raw_payments,
    check_owner_disbursements,
    check_owner_opening_balances,
    check_payments,
    check_renter_opening_balances,
    money_flow,
    num,
    render,
    render_markdown,
    run,
    trust_check,
)

DB_HEADERS = {
    "invoices": ["legacy_id", "id", "total", "paid"],
    "payments": ["id", "invoice_id", "amount", "payment_date"],
    "disbursements": ["id", "reference", "ledger_transaction_id", "amount"],
    "expenses": ["reference", "total"],
    "ledger": ["transaction_id", "account_type", "category", "source_type", "entry_type", "bucket", "amount", "occurred_on"],
    "balances": ["owners_net", "owners_in_credit", "owners_owing_count", "renters_owed", "renter_credit"],
    "jobs": ["created_at", "type", "file_name", "ok", "failed", "skipped"],
    "job_errors": ["type", "reason", "count"],
    "invoice_detail": ["legacy_id", "id", "billing_role", "period_start", "legacy_renter_id", "renter_name", "total",
                       "rent_billed", "charges_billed", "charge_lines", "applied", "credit_applied", "allocations",
                       "credit_created", "rent_collected", "commission", "fees_collected"],
    "renter_opening_credits": ["legacy_renter_id", "renter_name", "amount"],
    "owner_opening": ["legacy_owner_id", "owner_name", "amount"],
}


def write_csv(path, header, rows):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=header)
        w.writeheader()
        for r in rows:
            w.writerow({k: r.get(k, "") for k in header})


class Fixture(unittest.TestCase):
    """A temp examples dir and database-export dir, filled per test."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.examples = os.path.join(self.tmp.name, "examples")
        self.db_dir = os.path.join(self.tmp.name, "db")
        self.tables = {name: [] for name in DB_HEADERS}

    def tearDown(self):
        self.tmp.cleanup()

    def db(self):
        for name, header in DB_HEADERS.items():
            write_csv(os.path.join(self.db_dir, f"{name}.csv"), header, self.tables[name])
        return Database(self.db_dir)

    def gap_texts(self, section):
        return [g["text"] for g in section.gaps]


class TestNum(unittest.TestCase):
    def test_parses_blank_thousands_and_negative(self):
        self.assertEqual(num(""), 0.0)
        self.assertEqual(num(None), 0.0)
        self.assertEqual(num("1,234.00"), 1234.0)
        self.assertEqual(num("-289000"), -289000.0)


class TestInvoices(Fixture):
    def test_reports_missing_and_different_amounts(self):
        self.tables["invoices"] = [
            {"legacy_id": "A/1", "id": "i1", "total": "100"},
            {"legacy_id": "A/2", "id": "i2", "total": "105"},
        ]
        rows = [
            {"legacy_invoice_id": "A/1", "total_amount": "100"},
            {"legacy_invoice_id": "A/2", "total_amount": "100"},
            {"legacy_invoice_id": "A/3", "total_amount": "50"},
        ]
        s = check_invoices(rows, self.db())
        self.assertEqual(len(s.gaps), 2)
        self.assertIn("1 invoices have a different amount in the database", self.gap_texts(s))
        self.assertIn("1 invoices are not in the database", self.gap_texts(s))
        self.assertEqual(s.gaps[1]["amount"], 50)

    def test_all_matching_has_no_gap(self):
        self.tables["invoices"] = [{"legacy_id": "A/1", "id": "i1", "total": "100"}]
        s = check_invoices([{"legacy_invoice_id": "A/1", "total_amount": "100"}], self.db())
        self.assertEqual(s.gaps, [])


class TestPayments(Fixture):
    def test_sums_payments_per_invoice(self):
        self.tables["invoices"] = [{"legacy_id": "A/1", "id": "i1", "total": "300"}]
        self.tables["payments"] = [{"id": "p1", "invoice_id": "i1", "amount": "200"}]
        rows = [
            {"legacy_invoice_id": "A/1", "amount_paid": "200"},
            {"legacy_invoice_id": "A/1", "amount_paid": "100"},  # second payment lost
            {"legacy_invoice_id": "A/9", "amount_paid": "70"},   # invoice never created
        ]
        s = check_payments("renter_payments", "Renter payments", rows, self.db())
        texts = self.gap_texts(s)
        self.assertIn("1 invoices have a different amount paid", texts)
        self.assertIn("1 invoices have no payment in the database (1 of them have no invoice either)", texts)
        self.assertEqual(s.gaps[0]["amount"], -100)


class TestRenterOpeningBalances(Fixture):
    def test_owed_become_invoices_and_credits_become_cash_held(self):
        self.tables["invoices"] = [{"legacy_id": "SOLDE-20251231-1-2", "id": "i1", "total": "500"}]
        self.tables["ledger"] = [
            {"account_type": "agency", "category": "overpayment_cash_held", "amount": "80", "occurred_on": "2025-12-31"},
            # after the as-of date: an ordinary overpayment, not an opening credit
            {"account_type": "agency", "category": "overpayment_cash_held", "amount": "999", "occurred_on": "2026-02-01"},
        ]
        rows = [
            {"balance": "500", "as_of_date": "2025-12-31"},
            {"balance": "-80", "as_of_date": "2025-12-31"},
            {"balance": "0", "as_of_date": "2025-12-31"},
        ]
        self.assertEqual(check_renter_opening_balances(rows, self.db()).gaps, [])


class TestOwnerDisbursements(Fixture):
    def test_flags_payout_without_disbursement_and_odd_dates(self):
        self.tables["disbursements"] = [
            {"id": "d1", "reference": "4782", "ledger_transaction_id": "t1", "amount": "450000"}]
        self.tables["ledger"] = [
            {"transaction_id": "t1", "account_type": "owner", "category": "owner_period_payout",
             "amount": "-450000", "occurred_on": "2026-08-21"},
            # net 0 in the file, yet a payout of the gross was posted
            {"transaction_id": "t2", "account_type": "owner", "category": "owner_period_payout",
             "amount": "-500000", "occurred_on": "2026-01-07"},
        ]
        rows = [
            {"transaction_reference": "4782", "amount": "500000", "net_amount": "450000",
             "disbursement_date": "2026-08-21", "legacy_owner_id": "105"},
            {"transaction_reference": "4225", "amount": "500000", "net_amount": "0",
             "disbursement_date": "2026-01-07", "legacy_owner_id": "20"},
            {"transaction_reference": "4365", "amount": "1", "net_amount": "0",
             "disbursement_date": "0200-09-03", "legacy_owner_id": "110"},
        ]
        s = check_owner_disbursements(rows, self.db())
        texts = self.gap_texts(s)
        self.assertIn("1 ledger payouts have no disbursement", texts)
        self.assertIn("1 rows have an implausible date", texts)
        self.assertNotIn("paid-out rows have no disbursement", " ".join(texts))


class TestOwnerOpeningBalances(Fixture):
    def test_rows_without_owner_identity_are_reported(self):
        rows = [{"owner_code": "", "owner_email": "", "legacy_owner_id": "", "balance": ""}]
        s = check_owner_opening_balances(rows, self.db())
        self.assertTrue(any("--skip-rows" in t for t in self.gap_texts(s)))


class TestMoneyFlow(Fixture):
    def test_cash_held_is_money_in_minus_payouts(self):
        self.tables["ledger"] = [
            {"account_type": "agency", "category": "trust_cash_in", "bucket": "cash", "amount": "1000", "occurred_on": "2026-01-05"},
            {"account_type": "agency", "category": "overpayment_cash_held", "bucket": "cash", "amount": "200", "occurred_on": "2026-01-06"},
            {"account_type": "agency", "category": "owner_period_payout", "bucket": "cash", "amount": "-700", "occurred_on": "2026-02-01"},
            {"account_type": "agency", "category": "commission_income", "bucket": "commission", "amount": "100", "occurred_on": "2026-01-05"},
        ]
        lines = money_flow(self.db()).lines
        self.assertTrue(any(l.startswith("cash held:") and l.endswith("500") for l in lines))
        self.assertTrue(any(l.startswith("agency earnings") and l.endswith("100") for l in lines))
        self.assertEqual(lines[-1].split(), ["2026-02", "0", "-700"])


class TestRun(Fixture):
    def test_missing_files_are_skipped_and_render_counts_gaps(self):
        write_csv(os.path.join(self.examples, FILES["invoices"]), ["legacy_invoice_id", "total_amount"],
                  [{"legacy_invoice_id": "A/1", "total_amount": "10"}])
        sections = run(self.examples, self.db())
        by_name = {s.name: s for s in sections}
        self.assertIsNone(by_name["invoices"].skipped)
        self.assertTrue(by_name["expenses"].skipped)
        out = io.StringIO()
        self.assertEqual(render(sections, out), 1)  # the one invoice is not in the database
        self.assertIn("GAP 1 invoices are not in the database", out.getvalue())



class TestPaymentRepeatsAndMissingIds(Fixture):
    def test_repeated_receipt_counted_once_and_rows_without_invoice_set_apart(self):
        self.tables["invoices"] = [{"legacy_id": "A/1", "id": "i1", "total": "70"}]
        self.tables["payments"] = [{"id": "p1", "invoice_id": "i1", "amount": "70"}]
        rows = [
            {"legacy_invoice_id": "A/1", "amount_paid": "70", "transaction_reference": "R1"},
            {"legacy_invoice_id": "A/1", "amount_paid": "70", "transaction_reference": "R1"},  # same receipt again
            {"legacy_invoice_id": "", "amount_paid": "500", "transaction_reference": "R2"},
        ]
        s = check_payments("first_payments", "First payments", rows, self.db())
        self.assertTrue(any("repeat a receipt" in l for l in s.lines))
        self.assertEqual(self.gap_texts(s), ["1 rows have no invoice id, so they can't be matched"])


class TestOwnerOpeningLedger(Fixture):
    def test_matches_entries_by_source_type(self):
        self.tables["ledger"] = [
            {"account_type": "owner", "category": "manual_adjustment", "source_type": "owner_opening_balance", "amount": "-258000"},
            {"account_type": "owner", "category": "manual_adjustment", "source_type": "owner_opening_balance", "amount": "288050"},
        ]
        rows = [{"legacy_owner_id": "24", "balance": "-258000"}, {"legacy_owner_id": "92", "balance": "288050"}]
        self.assertEqual(check_owner_opening_balances(rows, self.db()).gaps, [])


class TestTrustCheck(Fixture):
    def setUp(self):
        super().setUp()
        self.tables["ledger"] = [
            {"account_type": "agency", "bucket": "cash", "entry_type": "credit", "amount": "1000"},
            {"account_type": "agency", "bucket": "cash", "entry_type": "payment", "amount": "-600"},
            {"account_type": "agency", "bucket": "commission", "entry_type": "credit", "amount": "100"},
            {"account_type": "agency", "bucket": "deposit_liability", "entry_type": "credit", "amount": "50"},
            {"account_type": "owner", "source_type": "owner_opening_balance", "entry_type": "credit", "amount": "40"},
        ]

    def test_cash_equals_what_it_is_owed_to(self):
        # owners 230 + commission 100 + credit 60 + deposits 50 - opening 40 = 400 = cash
        self.tables["balances"] = [{"owners_net": "230", "owners_in_credit": "230", "owners_owing_count": "0",
                                    "renters_owed": "0", "renter_credit": "60"}]
        self.assertEqual(trust_check(self.db()).gaps, [])

    def test_advances_and_review_count_as_held(self):
        # 100 of cash went out as an owner advance; 30 more moved from cash to review.
        self.tables["ledger"] += [
            {"account_type": "agency", "bucket": "cash", "entry_type": "debit", "amount": "100"},
            {"account_type": "agency", "bucket": "owner_advances", "entry_type": "credit", "amount": "100"},
            {"account_type": "agency", "bucket": "cash", "entry_type": "debit", "amount": "30"},
            {"account_type": "agency", "bucket": "under_review", "entry_type": "credit", "amount": "30"},
        ]
        self.tables["balances"] = [{"owners_net": "230", "owners_in_credit": "230", "owners_owing_count": "0",
                                    "renters_owed": "0", "renter_credit": "60"}]
        self.assertEqual(trust_check(self.db()).gaps, [])

    def test_difference_is_a_gap(self):
        self.tables["balances"] = [{"owners_net": "330", "owners_in_credit": "330", "owners_owing_count": "0",
                                    "renters_owed": "0", "renter_credit": "60"}]
        self.assertEqual(trust_check(self.db()).gaps[0]["amount"], -100)


def bill(appel, renter="7", rent=100.0, charges=0.0, month="2026-01", unit="u7", source="invoices"):
    return {"appel": appel, "renter": renter, "unit": unit, "name": f"Renter {renter}", "month": month,
            "source": source, "rent": rent, "charges": charges, "penalty": 0.0, "total": rent + charges}


def payment(appel, paid, rent_paid=None, charges_paid=0.0, renter="7"):
    return {"appel": appel, "renter": renter, "unit": "u7", "name": f"Renter {renter}", "month": "2026-01",
            "paid": paid, "rent_paid": paid - charges_paid if rent_paid is None else rent_paid,
            "charges_paid": charges_paid, "penalty_paid": 0.0, "rent_billed": 0.0, "charges_billed": 0.0}


def invoice(legacy_id, **fields):
    row = {"legacy_id": legacy_id, "id": f"id-{legacy_id or fields.get('period_start')}", "billing_role": "recurring",
           "period_start": "2026-01-01", "legacy_renter_id": "7", "renter_name": "Renter 7"}
    row.update({k: str(v) for k, v in fields.items()})
    return row


class TestRawColumns(unittest.TestCase):
    """Raw columns come from the mapping, with the other agency's names as a fallback."""

    def test_invoices_scale_rent_and_charges_by_periode(self):
        mapping = {"columns": {"numappel": {"target": "legacy_invoice_id"}, "iddem": {"target": "legacy_renter_id"},
                               "dateappel": [{"target": "due_date"}, {"target": "period_start"}]},
                   "invoice_decomposition": {"periode_source": "periode", "rent_source": "monthly_rent",
                                             "charge_source": "monthly_charge", "penalty_source": "penalty"}}
        header = ["numappel", "iddem", "dateappel", "periode", "monthly_rent", "monthly_charge", "penalty"]
        rows = [{"numappel": "A/1", "iddem": "7", "dateappel": "2026-03-01", "periode": "3",
                 "monthly_rent": "100", "monthly_charge": "10", "penalty": "5"},
                {"numappel": "A/2", "iddem": "7", "dateappel": "2026-04-01", "periode": "",
                 "monthly_rent": "100", "monthly_charge": "0", "penalty": "0"}]
        a1, a2 = raw_invoices(rows, header, mapping)
        self.assertEqual((a1["rent"], a1["charges"], a1["total"], a1["month"]), (300, 30, 335, "2026-03"))
        self.assertEqual(a2["rent"], 100)  # a blank periode is one month

    def test_invoices_fall_back_to_the_other_column_names(self):
        # A Butler-style mapping (monthly_rent) on a KCRA-style file (mntloyer / mntcharge).
        mapping = {"invoice_decomposition": {"rent_source": "monthly_rent", "charge_source": "monthly_charge"}}
        header = ["numappel", "iddem", "dateappel", "periode", "mntloyer", "mntcharge"]
        rows = [{"numappel": "A/1", "iddem": "7", "dateappel": "2026-03-01", "periode": "2", "mntloyer": "50", "mntcharge": "5"}]
        self.assertEqual(raw_invoices(rows, header, mapping)[0]["charges"], 10)

    def test_payments_count_a_repeated_receipt_once(self):
        header = ["numero_appel", "idr", "iddem", "montant_total_loyer_paye", "montantr", "chargelocr", "mntpenalite"]
        rows = [{"numero_appel": "A/1", "idr": "9", "iddem": "7", "montant_total_loyer_paye": "110", "montantr": "100", "chargelocr": "10"},
                {"numero_appel": "A/1", "idr": "9", "iddem": "7", "montant_total_loyer_paye": "110", "montantr": "100", "chargelocr": "10"},
                {"numero_appel": "A/2", "idr": "9", "iddem": "7", "montant_total_loyer_paye": "50", "montantr": "50"}]
        out, repeats = raw_payments(rows, header, {})
        self.assertEqual((len(out), repeats), (2, 1))
        self.assertEqual((out[0]["paid"], out[0]["rent_paid"], out[0]["charges_paid"]), (110, 100, 10))

    def test_owner_solde_is_negated_by_the_mapping_then_credited(self):
        mapping = {"columns": {"idpro": {"target": "legacy_owner_id"}, "solde": {"target": "balance", "scale": -1}}}
        rows = [{"idpro": "69", "solde": "810000"}, {"idpro": "5", "solde": "-20"}]
        out = raw_owner_balances(rows, ["idpro", "solde"], mapping)
        self.assertEqual([r["balance"] for r in out], [810000, -20])  # what the agency owes the owner is a credit


class TestRawChecks(Fixture):
    def check(self, fn, raw, *args):
        diffs = Differences()
        return fn(raw, self.db(), diffs, *args), diffs

    def test_billed_rent_charges_and_total(self):
        self.tables["invoice_detail"] = [
            invoice("A/1", total=110, rent_billed=100, charges_billed=10),
            invoice("A/2", total=100, rent_billed=100, charges_billed=0),
        ]
        raw = RawFiles(bills=[bill("A/1", rent=100, charges=10), bill("A/2", rent=100, charges=10)])
        s, diffs = self.check(check_raw_billed, raw)
        self.assertEqual(self.gap_texts(s), [
            "1 appels have different charges billed (charges × periode vs the fee lines)",
            "1 appels have a different invoice total"])
        self.assertEqual(s.gaps[0]["amount"], -10)
        self.assertTrue(s.gaps[0]["examples"][0].startswith("renter 7 Renter 7: 1 ×"))
        self.assertEqual({r["item"] for r in diffs.rows}, {"charges", "total"})

    def test_appels_only_in_the_payments_file_are_billed_from_it(self):
        raw = RawFiles(payments=[dict(payment("P/1", 100), rent_billed=100.0, charges_billed=20.0)])
        self.assertEqual(raw.all_bills["P/1"]["source"], "payments")
        self.assertEqual(raw.all_bills["P/1"]["total"], 120)

    def test_paid_is_applied_plus_credit_created(self):
        self.tables["invoice_detail"] = [
            invoice("A/1", applied=100, credit_created=50),   # 150 paid, 50 of it overpaid
            invoice("A/2", applied=80, credit_created=0),     # 20 lost
        ]
        raw = RawFiles(bills=[bill("A/1"), bill("A/2")], payments=[payment("A/1", 150), payment("A/2", 100)])
        s, diffs = self.check(check_raw_paid, raw)
        self.assertEqual(self.gap_texts(s), ["1 appels: paid in the file differs from applied + credit created"])
        self.assertEqual(s.gaps[0]["amount"], -20)
        self.assertEqual(diffs.rows[0]["appel"], "A/2")

    def test_rent_and_charges_shares(self):
        self.tables["invoice_detail"] = [
            invoice("A/1", rent_collected=100, fees_collected=10),
            invoice("A/2", rent_collected=90, fees_collected=0),
            invoice("A/1-OB", billing_role="opening_balance"),
        ]
        raw = RawFiles(bills=[bill("A/1"), bill("A/2")],
                       payments=[payment("A/1", 110, charges_paid=10), payment("A/2", 110, charges_paid=10)])
        s, _ = self.check(check_raw_rent_and_charges, raw)
        self.assertEqual(self.gap_texts(s), [
            "1 appels: rent paid differs from the rent share in the ledger",
            "1 appels: charges and penalties paid differ from the fee revenue in the ledger"])
        self.assertEqual([g["amount"] for g in s.gaps], [-10, -10])

    def test_commission_is_the_hierarchy_rate_of_the_rent_share(self):
        self.tables["invoice_detail"] = [
            invoice("A/1", rent_collected=1000, commission=100, allocations=1),
            invoice("A/2", rent_collected=1000, commission=0, allocations=1),
            invoice("B/1", rent_collected=1000, commission=0, allocations=1),
        ]
        raw = RawFiles(bills=[bill("A/1"), bill("A/2"), bill("B/1", renter="8", unit="u8")], rates={("7", "u7"): 10.0})
        s, diffs = self.check(check_raw_commission, raw)
        self.assertEqual(self.gap_texts(s), ["1 appels have a commission that differs from the rate"])
        self.assertEqual(s.gaps[0]["amount"], -100)
        self.assertTrue(any("no rate in the hierarchy" in l and "B/1" in l for l in s.lines))

    def test_opening_balances_per_renter_and_owner(self):
        self.tables["invoice_detail"] = [
            invoice("SOLDE-20251231-7-u7", billing_role="opening_balance", total=500),
            invoice("A/1-OB", billing_role="opening_balance", total=300, legacy_renter_id="9", renter_name="Renter 9"),
        ]
        self.tables["renter_opening_credits"] = [{"legacy_renter_id": "8", "renter_name": "Renter 8", "amount": "80"}]
        self.tables["owner_opening"] = [{"legacy_owner_id": "69", "owner_name": "Owner 69", "amount": "810000"},
                                        {"legacy_owner_id": "24", "owner_name": "Owner 24", "amount": "-258000"}]
        raw = RawFiles(renter_balances=[{"renter": "7", "name": "R7", "balance": 500.0},
                                        {"renter": "8", "name": "R8", "balance": -80.0},
                                        {"renter": "8", "name": "R8", "balance": 0.0}],
                       owner_balances=[{"owner": "69", "name": "O69", "balance": 810000.0},
                                       {"owner": "24", "name": "O24", "balance": 258000.0}])
        s, diffs = self.check(check_raw_opening_balances, raw)
        self.assertEqual(self.gap_texts(s), ["1 renters: owed balances differ from the opening-balance invoices",
                                             "1 owners have a different opening balance"])
        self.assertEqual(s.gaps[0]["amount"], 300)       # renter 9's -OB invoice is in no file
        self.assertEqual(s.gaps[1]["amount"], -516000)   # owner 24 posted with the opposite sign

    def test_invoices_not_in_the_files(self):
        self.tables["invoice_detail"] = [
            invoice("A/1"),                                               # from the files
            invoice("PREMFACT-7"),                                        # from a transformed file
            invoice("", period_start="2026-02-01", total=100),            # gap-filled
            invoice("", period_start="2026-12-01", total=100),            # after the files
            invoice("Z/9", total=40),                                     # unknown legacy id
            invoice("SOLDE-20251231-7-u7", billing_role="opening_balance"),
        ]
        raw = RawFiles(bills=[bill("A/1", month="2026-01"), bill("A/2", month="2026-03")], transformed_ids={"PREMFACT-7"})
        s, diffs = self.check(check_raw_not_in_files, raw)
        self.assertEqual(self.gap_texts(s), ["1 invoices carry a legacy id that is in none of the files",
                                             "1 invoices created by MAAGI for a period after 2026-03"])
        self.assertTrue(any(l.startswith("gap-filled by MAAGI up to 2026-03: 1 invoices") for l in s.lines))
        after = [r for r in diffs.rows if r["period"] == "2026-12"][0]
        self.assertIn("after the invoices file's last month 2026-03", after["note"])

    def test_reconcile_to_accepts_gap_fills_up_to_that_month(self):
        self.tables["invoice_detail"] = [invoice("", period_start="2026-05-01", total=100)]
        raw = RawFiles(bills=[bill("A/1", month="2026-03")])
        s, diffs = self.check(check_raw_not_in_files, raw, "2026-06")
        self.assertEqual(s.gaps, [])
        self.assertIn("after the invoices file's last month", diffs.rows[0]["note"])  # still flagged

    def test_appels_missing_from_the_database(self):
        self.tables["invoice_detail"] = [invoice("A/1")]
        s, _ = self.check(check_raw_missing, RawFiles(bills=[bill("A/1"), bill("A/2", rent=70)]))
        self.assertEqual(self.gap_texts(s), ["1 appels are not in the database"])
        self.assertEqual(s.gaps[0]["amount"], -70)

    def test_charges_with_no_fee_line(self):
        self.tables["invoice_detail"] = [invoice("A/1", charge_lines=0), invoice("A/2", charge_lines=1)]
        raw = RawFiles(bills=[bill("A/1", charges=10), bill("A/2", charges=10), bill("A/3", charges=0)])
        s, _ = self.check(check_raw_charges_lost, raw)
        self.assertEqual(self.gap_texts(s), ["1 invoices have charges in the files but no fee line"])


class TestRawFilesEndToEnd(Fixture):
    def test_reads_annotated_raw_files_and_strict_fails_on_a_difference(self):
        os.makedirs(self.examples, exist_ok=True)
        with open(os.path.join(self.examples, "01-factures.csv"), "w", encoding="utf-8") as f:
            f.write("# exported 2026-11\nnumappel,iddem,idbat,dateappel,periode,monthly_rent,monthly_charge,penalty,nomd\n"
                    "A/1,7,u7,2026-01-01,1,100,10,0,Renter Seven\n")
        with open(os.path.join(self.examples, "invoices-mapping.json"), "w", encoding="utf-8") as f:
            json.dump({"invoices": {"columns": {"numappel": {"target": "legacy_invoice_id"}},
                                    "invoice_decomposition": {"rent_source": "monthly_rent",
                                                              "charge_source": "monthly_charge"}}}, f)
        self.tables["invoice_detail"] = [invoice("A/1", total=100, rent_billed=100, charges_billed=0, charge_lines=0)]
        raw = load_raw_files(self.examples)
        self.assertEqual(raw.all_bills["A/1"]["charges"], 10)
        self.db()
        csv_path = os.path.join(self.tmp.name, "out", "raw-differences.csv")
        with contextlib.redirect_stdout(io.StringIO()) as out:
            code = main(["--examples-dir", self.examples, "--db-dir", self.db_dir, "--strict", "--raw-diff-csv", csv_path])
        self.assertEqual(code, 1)
        self.assertIn("GAP 1 invoices have charges in the files but no fee line", out.getvalue())
        with open(csv_path, encoding="utf-8") as f:
            rows = list(csv.DictReader(f))
        self.assertEqual({(r["check"], r["item"]) for r in rows},
                         {("billed", "charges"), ("billed", "total"), ("charges_lost", "charges")})
        self.assertEqual(rows[0]["renter_name"], "Renter Seven")


class MarkdownReportTest(unittest.TestCase):
    def test_differences_are_grouped_by_renter_largest_first(self):
        diffs = Differences()
        diffs.add("rent_paid", "661", "OGOU", "AE1/0014", "2026-08", "rent", 450000, 150000, "credit 300,000")
        diffs.add("billed", "3", "MENOGBA", "AE2/0064", "2026-01", "total", 100000, 90000)
        diffs.add("billed", "661", "OGOU", "AE1/0015", "2026-09", "total", 130000, 0, "a|b")
        md = differences_markdown(diffs.rows)
        self.assertLess(md.index("OGOU (661)"), md.index("MENOGBA (3)"))
        self.assertIn("2 difference(s)", md)
        self.assertIn("a\\|b", md)

    def test_report_lists_sections_gaps_and_counts(self):
        s = Section("billed", "Raw files: amounts billed")
        s.line("162 appels in the files")
        s.gap("2 appels differ", -45000, ["renter 572 AMICHIA"])
        md = render_markdown([s], Differences(), "Import check: butler")
        self.assertTrue(md.startswith("# Import check: butler"))
        self.assertIn("## Raw files: amounts billed", md)
        self.assertIn("- **Gap:** 2 appels differ", md)
        self.assertIn("No differences between the database and the raw files.", md)


if __name__ == "__main__":
    unittest.main()
