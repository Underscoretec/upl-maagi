#!/usr/bin/env python3
"""Unit tests for agency_data_report.py (the agency's data-quality report)."""

import os
import shutil
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import agency_data_report as r  # noqa: E402

HIERARCHY = """legacy_renter_id,legacy_unit_id,renter_last_name,renter_first_name,lease_start_date,lease_end_date,lease_status,rental_commission_rate
145,10,TAKORA,Hervé,2025-01-01,2027-12-31,active,10
483,11,KOUAME,Daniel,2026-03-01,2027-02-28,active,
329,12,BIO,René,2020-12-01,2027-11-30,active,8
727,12,KONE,Sanga,2026-02-01,2027-01-31,active,8
,,,,,,,
,,,,,,,
,,,,,,,
,,,,,,,
,,,,,,,
"""

# Two annotation rows above the header, as the legacy exports have.
INVOICES = """#,,,,,,,,
#,,,,,,,,
numappel,dateappel,periode,mnt_total_du,idbat,iddem,nomd,Arrieres_Combines
AE0169.19/0066,2026-01-01,1,190000,10,145,TAKORA Hervé,90000
AE0169.19/0066,2026-02-01,1,190000,10,145,TAKORA Hervé,0
AE0169.19/0067,2026-03-01,1,190000,10,145,TAKORA Hervé,0
AE0169.19/9909,2026-04-01,1,190000,10,145,TAKORA Hervé,0
AE0508.23/0030,2026-03-01,3,1050000,11,483,KOUAME Daniel,0
AE0669.25/0011,2026-04-01,avant,130000,44,EL HACEN Tarigh,,0
AE0169.19/9910,2026-03-01,1,190000,10,145,TAKORA Hervé,0
"""

PAYMENTS = """#,,,,,,,
#,,,,,,,
numero_appel,idr,iddem,nomd,datepaiement,montant_total_loyer_paye,montantr,chargelocr
AE0169.19/0067,99315,145,TAKORA Hervé,2026-03-05,190000,190000,0
AE0169.19/9904,99316,145,TAKORA Hervé,2026-05-05,190000,190000,0
AE0508.23/0030,99315,999,SOMEONE Else,2026-03-07,1050000,1050000,0
"""

RENTER_BALANCES = """#,,,,
#,,,,
numero_appel,montant_reste,iddem,nomd,idbat
AE0169.19/0050,-90000,145,TAKORA Hervé,10
"""

FIRST_PAYMENTS = """#,,,,,,,
#,,,,,,,
#,,,,,,,
idpro,nomp,iddem,nomd,mntcaution,montant_total_calcule,montant_total_encaisse,date_paiement_facture,,
63,ADJO Christelle,694,ABOUA Simon,1100000,1100000,,2026-11-01,,mtn recu par le propretaire
"""

EXPENSES = """#,,,,,,,,,
#,,,,,,,,,
idpro,nomp,idreleve,datereleve,idproprio,idsavedep,libelle,montant,categorie_depense
32,AYEPA,4609,2026-03-10,32,18933,Loyer Fév 26 M. OUEDRAOGO ( Travaux plomberie),280000,Travaux
32,AYEPA,9999,2026-02-03,,,Loyer Fév 26 M. OUEDRAOGO ( Travaux plomberie),280000,Travaux
32,AYEPA,4609,2026-03-10,32,18934,Commission Agire Group,33000,Commission
32,AYEPA,4610,2026-04-10,32,18935,Commission Agire Group,33000,Commission
32,AYEPA,4610,2026-04-10,,18936,Provision ( Montant à virer sur compte NSIA Mme N'ZI),1000000,Provision
"""

RULES = """{"source_categories": [
  {"labels": ["Provision"], "when_description": ["montant [àa] virer sur compte"], "purpose": "payout"}
]}"""


class AgencyDataReportTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.dir = tempfile.mkdtemp()
        for name, content in (("00-hierarchie.csv", HIERARCHY), ("01-factures.csv", INVOICES),
                              ("02-paiements.csv", PAYMENTS), ("A1-soldes-locataires.csv", RENTER_BALANCES),
                              ("02-premiers-paiements.csv", FIRST_PAYMENTS), ("03-depenses.csv", EXPENSES),
                              ("statement-line-rules.json", RULES)):
            with open(os.path.join(cls.dir, name), "w", encoding="utf-8") as f:
                f.write(content)
        cls.sheets = r.load_sheets(cls.dir)
        cls.c = r.Context(cls.sheets, cls.dir, "2026-05")
        cls.issues = {i.title["en"]: i for i in r.build_issues(cls.c, [
            {"type": "invoices", "error": 'Row 21: failed to resolve invoice client: legacy ids did not resolve to a lease '
                                          '(legacy_lease_id="" legacy_renter_id="648" legacy_unit_id="44")'},
            {"type": "owner_opening_balances", "error": "Row 13: owner_code - one of owner_code / owner_email / legacy_owner_id is required"},
            {"type": "legacy_combo", "error": "Row 4: lease creation failed: failed to create lease: unit already has a lease "
                                              "(ID: x, status: active) that overlaps with the requested period 2020-12-01 to 2027-11-30"},
            {"type": "renter_opening_balances", "error": 'Row 1: failed to resolve party: legacy ids did not resolve to a lease '
                                                         '(legacy_lease_id="" legacy_renter_id="329" legacy_unit_id="12")'},
        ])}

    @classmethod
    def tearDownClass(cls):
        shutil.rmtree(cls.dir)

    def issue(self, title):
        self.assertIn(title, self.issues, f"missing finding: {title}; have {list(self.issues)}")
        return self.issues[title]

    def cells(self, issue, lang="en"):
        return [[c[lang] if isinstance(c, dict) else c for c in row] for row in issue.rows]

    def test_reads_spreadsheet_rows_below_annotations(self):
        inv = self.sheets["invoices"]
        self.assertEqual(inv.header_line, 3)
        self.assertEqual(inv.rows[0]["_line"], 4, "data starts on the row after the header")
        self.assertEqual(self.sheets["hierarchy"].blank, 5)
        self.assertEqual(self.sheets["first_payments"].rows[0]["_notes"], "mtn recu par le propretaire")

    def test_duplicate_invoice_numbers(self):
        i = self.issue("Invoice numbers used twice")
        self.assertEqual(i.kind, "fix")
        self.assertEqual(self.cells(i)[0][:3], ["AE0169.19/0066", "TAKORA Hervé (145)", "4, 5"])

    def test_invoice_paid_by_another_renter_and_payment_without_invoice(self):
        paid_by = self.cells(self.issue("Invoices paid by another renter"))
        self.assertEqual(paid_by[0][0], "AE0508.23/0030")
        missing = self.cells(self.issue("Payments for invoices missing from the export"))
        self.assertEqual([m[1] for m in missing], ["AE0169.19/9904"])
        self.assertEqual(missing[0][2], "5")

    def test_shifted_rows(self):
        rows = self.cells(self.issue("Rows with shifted columns"))
        self.assertEqual(rows[0][:2], ["01-factures.csv", "9"])
        self.assertEqual(rows[0][3], "periode = “avant”")
        self.assertEqual(self.cells(self.issue("Rows with shifted columns"), "fr")[0][3], "periode = « avant »")

    def test_overlapping_leases_and_rejected_rows(self):
        overlap = self.cells(self.issue("Overlapping leases on the same unit"))
        self.assertEqual(overlap[0][0], "12")
        rejected = self.issue("Rows the import refused")
        self.assertEqual(len(rejected.rows), 2, "empty rows and the refused lease itself are not listed")
        self.assertEqual(self.cells(rejected)[0][3], "unit 44")
        self.assertIn("no lease in the hierarchy", self.cells(rejected)[0][4])
        self.assertIn("aucun bail", self.cells(rejected, "fr")[0][4])

    def test_balance_of_a_refused_lease_gives_the_real_reason(self):
        rows = self.cells(self.issue("Rows the import refused"))
        balance = next(x for x in rows if x[3] == "unit 12")
        self.assertEqual(balance[4], "this renter's lease (hierarchy, row 4) was refused: it overlaps another lease on "
                                     "the unit (see the overlapping leases)")

    def test_opening_balance_opposite_to_carry_over(self):
        i = self.issue("Opening balances opposite to the first invoice's carry-over")
        self.assertEqual(self.cells(i)[0][6], "opposite signs; likely balance: 0",
                         "a credit beside a carried-over debt: the payment also settled the debt")
        self.assertEqual(self.cells(i, "fr")[0][6], "sens opposés ; solde probable : 0")

    def test_months_without_invoice_and_commission_rate(self):
        months = {row[0]: row[2] for row in self.cells(self.issue("Months without an invoice"))}
        self.assertEqual(months["TAKORA Hervé (145)"], "May 2026")
        self.assertNotIn("KOUAME Daniel (483)", months, "a quarter covers three months")
        rates = self.cells(self.issue("Active leases without a commission rate"))
        self.assertEqual([x[0] for x in rates], ["KOUAME Daniel (483)"])

    def test_two_invoices_for_the_same_month(self):
        rows = self.cells(self.issue("Two invoices for the same month"))
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0][2], "March 2026")
        self.assertEqual(rows[0][4], "AE0169.19/0067")
        self.assertIn("AE0169.19/9910 (row 10", rows[0][3])

    def test_out_of_sequence_and_shared_receipt(self):
        seq = self.cells(self.issue("Invoice numbers out of sequence"))
        self.assertEqual([x[1] for x in seq], ["AE0169.19/9909", "AE0169.19/9910"], "consecutive placeholders too")
        receipts = self.cells(self.issue("One receipt number for several payments"))
        self.assertEqual(receipts[0][0], "99315")

    def test_statement_lines(self):
        dup = self.cells(self.issue("Same expense on several statements"))
        self.assertEqual(len(dup), 1, "monthly commission is not a duplicate")
        self.assertIn("OUEDRAOGO", dup[0][1])
        moved = self.cells(self.issue("Lines classed in another category than the export's"))
        self.assertEqual(moved[0][4], "payout to the owner")
        self.assertNotIn("Expenses whose idproprio contradicts idpro", self.issues, "an empty idproprio is fine")

    def test_expense_owner_id_contradiction(self):
        row = self.sheets["expenses"].rows[0]
        row["idproprio"] = "28"
        try:
            rows = self.cells(r.check_expense_owner_ids(self.c))
            self.assertEqual(rows[0][:3], ["4", "AYEPA (32)", "28"])
        finally:
            row["idproprio"] = "32"

    def test_first_payment_received_by_owner(self):
        rows = self.cells(self.issue("First payments received directly by the owner"))
        self.assertEqual(rows[0][2:4], ["2026-11-01", "2 200 000"])
        self.assertEqual(rows[0][5], "date after the end of the period")

    def test_rows_set_aside_by_the_conversion(self):
        os.makedirs(os.path.join(self.dir, "payments-out"), exist_ok=True)
        with open(os.path.join(self.dir, "payments-out", "rejected-renter-payments.csv"), "w", encoding="utf-8") as f:
            f.write("legacy_invoice_id,_reason,_row_index\nAE0169.19/9904,amount_due is required,2\n,empty row,40\n")
        try:
            rejected = r.check_import_rejections(self.c, [])
            rows = self.cells(rejected)
            self.assertEqual(rows, [["02-paiements.csv", "5", "TAKORA Hervé (145)", "AE0169.19/9904", "the amount due is empty"]])
        finally:
            shutil.rmtree(os.path.join(self.dir, "payments-out"))

    def test_line_break_inside_a_cell(self):
        path = os.path.join(self.dir, "A2-solde-proprietaires.csv")
        with open(path, "wb") as f:
            f.write(b"#,,,,\r\nidpro,nomp,Mode de reversement,Date,solde\r\n32,AYEPA,ESPECES\r,2025-12-29,0\r\n")
        try:
            sheet = r.load_sheets(self.dir)["owner_balances"]
            self.assertEqual(len(sheet.rows), 1)
            self.assertEqual(sheet.rows[0]["solde"], "0")
            c = r.Context({"owner_balances": sheet}, self.dir, "2026-05")
            self.assertEqual(self.cells(r.check_line_breaks_in_cells(c)), [["A2-solde-proprietaires.csv", "3"]])
        finally:
            os.unlink(path)

    def test_refused_row_number(self):
        # Row 3 of the converted file is the raw file's 4th data row: the 2nd was set aside.
        os.makedirs(os.path.join(self.dir, "invoices-out"), exist_ok=True)
        with open(os.path.join(self.dir, "invoices-out", "rejected-invoices.csv"), "w", encoding="utf-8") as f:
            f.write("legacy_invoice_id,_reason,_row_index\nAE0169.19/0066,duplicate,2\n")
        try:
            self.assertEqual(r.job_line(self.c, "invoices", "Row 3: failed"), 3 + 3)
            self.assertEqual(r.job_line(self.c, "hierarchy", "Row 5: lease creation failed"), 5)
        finally:
            shutil.rmtree(os.path.join(self.dir, "invoices-out"))

    def test_payments_far_larger_than_their_invoice(self):
        sheets = dict(self.sheets)
        sheets["payments"].rows.append({"numero_appel": "AE0169.19/0067", "iddem": "145", "montant_total_loyer_paye": "950000",
                                        "montantr": "950000", "chargelocr": "0", "datepaiement": "2026-03-20", "_line": 99})
        try:
            rows = self.cells(r.check_large_payments(r.Context(sheets, self.dir, "2026-05")))
            self.assertEqual(rows[0][3:5], ["190\u202f000", "950\u202f000"])
        finally:
            sheets["payments"].rows.pop()

    def test_import_summary(self):
        db = tempfile.mkdtemp()
        try:
            with open(os.path.join(db, "jobs.csv"), "w", encoding="utf-8") as f:
                f.write("created_at,type,file_name,ok,failed,skipped\n"
                        "2026-12-12,legacy_combo,00-hierarchie.csv,3,1,5\n"
                        "2026-12-12,invoices,invoices.csv,4,0,0\n")
            summary = {row[0]: row[1:] for row in r.import_summary(self.c, db)}
            self.assertEqual(summary["00-hierarchie.csv"], [4, 3, 0, 1], "the 5 empty rows are not counted")
            self.assertEqual(summary["01-factures.csv"], [7, 4, 0, 3])
        finally:
            shutil.rmtree(db)

    def test_renders_both_languages(self):
        issues = list(self.issues.values())
        fr = r.render_html(issues, self.c, "fr", "Agence Test", "12 décembre 2026", ["01-factures.csv (5)"])
        en = r.render_html(issues, self.c, "en", "Test Agency", "12 December 2026", ["01-factures.csv (5)"])
        self.assertIn("À corriger dans l'export", fr)
        self.assertIn("Numéros d'appel en double", fr)
        self.assertIn("To correct in the export", en)
        self.assertNotIn("<script", fr + en)


if __name__ == "__main__":
    unittest.main()
