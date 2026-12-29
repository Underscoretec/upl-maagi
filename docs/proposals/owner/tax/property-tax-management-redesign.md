# Property Tax Management Redesign

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.68 | 2026-12-28 | Tax screens rebuilt from the approved mockups: overview (two tiles, coming up, work list), tax files (coverage over the eligible properties, missing files, status tabs, grouping) and register (five tiles, three views, detail drawer); the next increments listed under "Tax screens" |
| 0.67 | 2026-12-28 | P1.3 screens moved onto the design system (product owner review: it was not used) with clickable summary tiles; the list filters on several statuses and on the deadline state and returns the late counts. The official DGI declaration form was provided for P1.3b. Tax register critique recorded (next). |
| 0.66 | 2026-12-28 | P1.3a implemented on `feat/tax-p13-declarations`: declarations on the tax files (own table), campaigns per category, the workflow to the acknowledgement with optional owner approval, deadlines from the rule set, the form snapshot and the fee charged on filing; screens. Next: the printed form (P1.3b, needs the official form), reminders (P1.3c), owner statement and portal (P1.3d). The tax register needs polishing: its information is spread out (product owner, 2026-12-28). |
| 0.65 | 2026-12-28 | Overview and owner tax status rebuilt on the tax files (they read the old declarations); Declarations stays until P1.3; D1 answered (owner approval optional, chosen by the agent per declaration); paper filing for now, e-filing on the roadmap; P1.3 next, companies first. |
| 0.64 | 2026-12-28 | P0.4e complete: the opening position import replaces the old `tax_records` import (keyed by taxable asset, legacy ids, agency currency, account numbers without spaces); the example sheet cross-checked against the hierarchy export. |
| 0.63 | 2026-12-27 | Opening position import proposed ("Opening position import"): the template that replaces the old `tax_records` import, one row per owner, property and year on the tax files; what agencies' sheets lack (codes, article number, notice details, payment dates); product owner answers on notes, estimate and empty rows. |
| 0.62 | 2026-12-27 | P0.4e: the old instalment → expense path retired (sweep and its function, expense-drafting handler, reverse handler), since production is to be re-imported (product owner); left: the `tax_records` import. |
| 0.61 | 2026-12-26 | P0.4e steps 1 to 3 implemented (status block): audit of property tax paid through owner expenses (held-back reserves left out, advance-funded marked); the agency confirms what each paid, a tax file of the statement's year or the year before, or an earlier year covered by the account statement, since the expense carries only its statement's date (product owner); nothing linked automatically, the import included. Switching off the old path waits for a production audit. |
| 0.60 | 2026-12-26 | P0.2e implemented (status block): the notice records the instalment terms printed on it (default from the taxpayer's category), the instalments follow, correction reschedules while none is paid. P0.4e next. |
| 0.59 | 2026-12-26 | P0.4c implemented (status block): shortfall advance offered in Pay tax, one owner advance per owner requested with the draft, send held until approved, paid on send, withdrawn on cancel; agency-funded only (decision). P0.2e next. |
| 0.58 | 2026-12-26 | P0.4g implemented (status block): live arrears, catch-up schedule on the tax file, register, report and Pay tax, arrears payment plans, spread plans fund arrears; report schedule fixes. P0.4c next. |
| 0.57 | 2026-12-26 | Status and delivery order updated after PR #1373: P0.5 shipped; next batch P0.4g with two report-schedule fixes, then P0.4c, P0.2e, P0.4e. |
| 0.56 | 2026-12-26 | P0.5e implemented (status block): the expanded tax service with prices, services signed, work recorded and charged on the owner statement, the agency report and time on tax tasks. P0.5 complete. |
| 0.55 | 2026-12-26 | P0.5c implemented (status block): the owner's tax report (live, printed, emailed, on its schedule) and the document pack. P0.5e next. |
| 0.54 | 2026-12-26 | P0.5b2 follow-ups done: the owner is asked by message to approve a proposed authorization, and opens held documents from the portal. P0.5c next. |
| 0.53 | 2026-12-26 | P0.5b2 implemented (status block); the owner's authorizations are listed with their documents in the portal (no separate list endpoint). Not done yet: telling the owner an authorization waits for approval, opening held documents from the portal. |
| 0.52 | 2026-12-26 | P0.5b2 designed with the product owner's answers ("P0.5b2 design"): the agency collects documents on the owner's behalf under the owner's tax authorization (a contract clause, or the owner's approval in the portal; one per taxpayer with the kinds ticked), a printable visit sheet per accounting post instead of forms, and requests to the owner as the exception (portal upload, reminder after 7 days). Collecting is a P0.5e service at zero. |
| 0.51 | 2026-12-26 | P0.5b1 implemented (status block): a taxpayer's documents with their states, tax office requests (one task per accounting post), the statement-to-request task from 1 February, tax certificates from the country pack. Requests to the owner through the portal are P0.5b2. |
| 0.50 | 2026-12-26 | P0.5d implemented (status block): statements carry Part 2 (payments) and Parts 3 and 4 (withheld tax), a downloaded statement is read from its PDF into the draft, Part 2 payments become dated payments with their receipt numbers at recording, rows that do not add up are flagged. P0.5d2 (product owner): the WH-d rule stays; a withholding proof listed in Part 3 of a recorded statement is flagged, and each agency decides. |
| 0.49 | 2026-12-25 | P0.5a implemented (status block): the register, tax tasks in the tasks module (opened and closed by tax, recomputed after each tax write and nightly), resolving a statement difference, the note for the owner on the tax file. The architecture reference is at v1.1. |
| 0.48 | 2026-12-24 | P0.5 answers: RG1 to RG6, RG10, RG11 as proposed; the owner's tax report goes to every owner under management, quarterly, twice a year for SCIs and companies, not charged (RG7); the certificate is the DGI tax compliance certificate, valid to 31 December of its year and blocked by unpaid tax (RG8); expanded service prices start at zero, set by the agency (RG9). P0.5a next. |
| 0.47 | 2026-12-24 | P0.5 design revised from two owner requests and an expanded DGI account statement: tax documents per taxpayer (held, missing, requested from the owner or the tax office, not available), certificates, reasons for each delay, the owner's tax report and document pack, the statement's payment and withholding parts read automatically from downloaded statements, and a paid expanded tax service on the engagement. Split into P0.5a to P0.5e; questions RG1 to RG11. |
| 0.46 | 2026-12-23 | P0.5 designed for review ("P0.5 design"): the tax status register (one row per tax file for the year, paid split by source, owed, reserve, flags, totals per accounting post, export) and tax tasks in the existing tasks module (statement file missing, statement difference, receipt to collect, statement to request, taxpayer account missing), opened and closed by tax, kept in step after each action and by a nightly job; resolving a difference needs the statement's file; questions RG1 to RG6. |
| 0.45 | 2026-12-22 | The architecture reference for the whole property tax area is written: `docs/architecture/property-tax-architecture.md` (model, flows, events, the country pack's boundary, the decision log). Read it to learn how tax works; this proposal stays the design history. |
| 0.44 | 2026-12-22 | P0.4d screens implemented (status block): Tax → Receipts (list, receipts from several files, live updates while the DGI is read, receipt page with the payment picker), receipt links and actions on the tax file and the Payment Center drawer, owner portal tax files, the DGI lookup toggle; `GET /tax/receipts/candidates`. |
| 0.43 | 2026-12-22 | P0.4d DGI lookup and owner side implemented (status blocks): QR code read on upload (the corner enlarged for real scans), the official PDF fetched in the background and read, rows matched by article number, receipts verified by the DGI; platform switch per country and agency setting. Owner statement Property tax section, owner portal tax files and verified receipts, owner messages when the agency pays and when a receipt is verified. Screens remain. |
| 0.42 | 2026-12-22 | P0.4d receipts core implemented (status block): `tax.tax_receipts` and `tax.tax_receipt_lines`, `receipt_id` on the payments, the allocation's duplicated receipt columns dropped, `POST/GET/PATCH/DELETE /tax/receipts` (attach file, verify, unverify), the receipt on the tax file and the disbursement, a payment by the owner typed with a receipt number gets its receipt, events `tax.receipt.recorded` and `tax.receipt.verified`. The DGI lookup, the owner statement section, the owner portal, the owner messages and the screens remain. |
| 0.41 | 2026-12-22 | P0.4d answers: R1 to R7 as proposed. R8 added and agreed: receipts read from the DGI through their QR code (the official PDF has a text layer with every field and row), optional, in the background, verified automatically when everything matches, with manual entry as the fallback. |
| 0.40 | 2026-12-22 | P0.4d designed for review ("P0.4d design"): the DGI receipt as its own record linked to the payments it proves (several notices and owners on one receipt), recording, verifying with its file, the owner statement's Property tax section with the reserve summary, tax files in the owner portal, and the owner messages when the agency pays and when the receipt is verified; API, events, screens, data, tests; questions R1 to R7. An architecture document for the whole tax area is requested (see Delivery order). |
| 0.39 | 2026-12-22 | P0.4f: the statement file is a soft requirement. Recording does not need it; a statement without its file returns `file_missing`, shows "File missing" on the list and the statement page, filters on it, and takes its file later (`action: attach_file`, event `tax.account_statement.file_attached`). The register (P0.5) counts it as a missing document with a task, and a statement's differences can only be closed once its file is attached. An agency setting to require the file stays out until an agency asks; reading the file automatically is P1.0. |
| 0.38 | 2026-12-22 | P0.4f backend implemented (status block): `tax.dgi_account_statements` and rows, `POST/GET/PATCH /tax/account-statements`, recording by row (matching, past-year files, penalties and relief, opening payment as the difference, withholding awaiting proof, payment in progress, differences), `PATCH /tax/dossiers/{id}` (`record_owner_payment`, `record_paid_to_date`, `cancel_payment`), the accounting post on the notice, F2 replacement, event `tax.account_statement.recorded`. API 1.81.0. Screens are the next step. |
| 0.37 | 2026-12-22 | P0.4f: answers F1 to F7 (all as proposed; F4 changed: a mobile payment in progress becomes a payment "In progress" on the tax file, counted once confirmed); all payment sources set side by side, with the agency's payments and renter withholding placed in the statement matching; question F8 (does a renter's withholding show on the owner's account statement). |
| 0.36 | 2026-12-22 | P0.4f designed for review ("P0.4f design"): the DGI account statement recorded by hand (statement and rows, matching by article number then year and cadastral reference, past-year tax files created for unmatched rows, penalties and relief as their own entries, the DGI's paid amount against MAAGI's as an opening payment or a difference, remaining compared), payments the owner made directly, paid-to-date without a statement, the accounting post moved from the taxpayer profile to the notice, API, screens, events, data and tests; questions F1 to F7. |
| 0.35 | 2026-12-22 | Product owner answers N1 to N3, 1d and 1e. N1: an SCI is a company for the DGI (the four SCI kinds; the 12% and 15% are the renter withholding rates); two instalments stay the default for an SCI, checked against its notice, so P0.2e records the terms printed on the notice and the agency corrects them per notice. N2: no mobile money payment yet; one would come with a receipt like the counter's. N3: the catch-up spreads evenly over the coming due dates, and a separate payment plan agreed for the arrears is supported (P0.4g, deferral agreements brought forward from W13). 1d and 1e: arrears enter MAAGI from the DGI account statement (fiche de compte), one per taxpayer and year, and then count in the plan and the catch-up; the year-end release keeps back the unpaid tax (as built). The account statement's layout is documented ("The DGI account statement"), and recording one by hand joins P0.4f, where it also gives the migration opening position. |
| 0.34 | 2026-12-22 | Product owner answers PC1 to PC7 recorded ("P0.4 decisions"): an advance at payment time is allowed, on the terms of other advances; partial payment of an instalment is accepted; the DGI receipt is the minimum proof; one payment per accounting post, since the agency pays at each post in person; instalments ordered by due date, arrears included, because arrears can be deferred by agreement; the owner is told when the tax is paid. The plan is per engagement (the agency may manage the taxes of some of an owner's properties and not others), as built. Pay tax now orders by due date. Missed instalments rebalance the coming ones, arrears included (P0.4g, "Catch-up when a payment is missed"). Seven more notices of 2026 reviewed ("Findings from the 2026 notices"): every line uses the four mapped codes; the accounting post is printed with its number, name and address; one notice per co-ownership lot; two companies (SCI) taxed on individual terms (individual rates, four instalments) while another company notice of 2024 carries company terms, so the instalment terms must come from the notice (new increment P0.2e). The 2026 payments missing from the reference sheet come from expenses not yet imported for that agency. |
| 0.33 | 2026-12-22 | P0.4b implemented (status block): `tax.tax_payment_allocations`; `tax_allocations` on `POST /disbursements` (instalments and owner accounts locked at draft creation, over-allocation and reserve checks, one payment per accounting post); posting on send (one reserve leg per allocation, instalments paid or partial, plan records, `tax.payment.recorded`, `from_reserve_amount` on the payment); release on cancel or fail; funding fields and the payable list on `GET /tax/obligations`; Pay tax dialog, allocations in the disbursement drawer and a Payments section on the tax file. API 1.79.0. Product owner answers of 2026-12-22: a `spread_estimate` plan uses the recorded notice once there is one (confirmed); calendar months and a calendar fiscal year (confirmed); past instalments paid through owner expenses copied as payment rows in production (accepted); a payment to the DGI is always made on the owners' behalf, so a new tax authority payment must name the instalments it pays (the P0.4a agency-borne leg stays only for drafts created before this change); DGI accounting posts are not published, they are learnt from notices. Defaults used while PC1, PC2, PC5 and PC6 wait for answers are listed in the status block. |
| 0.32 | 2026-12-21 | DGI nature codes mapped from four sample notices (2022, 2024, 2026): 000, 001 and 005 ("patrimoine foncier": unbuilt land, built without income, built with income) count as IPF, 014 ("revenu foncier bâti") as IRF; catalog entry `ci.notice.dgi_codes.v2` supersedes v1 (merge migration `20261221234524`). The 2024 company notices confirm two equal instalments (15 March, 15 June) for companies. |
| 0.31 | 2026-12-21 | P0.4a implemented (status block): `owner_tax_reserve_payment` and `PayFromReserve` (one owner leg out of the reserve, sourced on the caller's allocation, idempotent, capped by the reserve, no plan version); `tax_payment` projected (agency cash out, plus the agency's own cost for the part not drawn from owners' reserves, so a payment without allocations charges no owner); funding source `tax_reserve`; one stable payee per accounting post (`accounting_post` on `POST /disbursements`, `payee_id` per post on `GET /tax/authority`); instalment paid amounts recomputed from payments (the expense.paid reverse path made idempotent); plan records of kind `payment`. API 1.78.0. |
| 0.30 | 2026-12-21 | P0.2d implemented (status block): notice lines as printed (nature code and label, base, rate in basis points, amount, component from the pack), the article number, notices recorded by their total and completed later (the lines must equal the recorded total; a different total is a correction), the pack's nature code mapping as catalog entry `notice.dgi_codes` (code 000 kept unmapped), and renter withholding credits held while no line of the notice carries the components they reduce. |
| 0.29 | 2026-12-21 | Managing the year's tax status (new subsection after the P0.4 design): the agency's spreadsheet of the year's tax status is replaced by records (every figure derived, every payment an event with a source and a receipt), a per-property tax status register, observations as tasks, payments an owner made directly to the DGI, and a migration opening position for 2026. A notice is entered as printed, one line per DGI nature code, or by its total alone during migration (new increment P0.2d). Delivery order revised: P0.2d, P0.4a, P0.4b with P0.4f, then P0.5 and P1.0. Correction to 0.28: the ledger gap concerns only Payment Center payments to the tax authority; tax paid as an owner expense is posted (as a vendor payment). |
| 0.28 | 2026-12-21 | P0.4 designed (§10, "P0.4 design"): one Payment Center disbursement per DGI accounting post with per-owner allocations to instalments, each drawing on that owner's tax reserve (new ledger category `owner_tax_reserve_payment`); a shortfall follows the plan's shortfall rule, with an owner advance through the existing approval; DGI receipt per tax file; the old `tax.installment.due` → expense path retired in five steps. Code gaps found (tax payments post no ledger legs, `tax_withheld` funding label, random tax authority payee, double-counted instalment payments). Questions PC1–PC7; increments P0.4a to P0.4e. |
| 0.27 | 2026-12-21 | P0.3 part B implemented (status block): the deduction run on allocated rent (monthly frequency, four amount methods, caps, reserve ceiling, priority commission then tax set-aside then advance recovery), shortfall recorded per version period with carry-forward, the daily activation job, year close and termination releases, the localized statement line. §4.3 and §4.4 unchanged in intent; open points listed in the status block. |
| 0.26 | 2026-12-20 | Product owner decision: an SCI letting its own property (SCI de location immobilière) is withheld at the individual rate (12%); companies, individual enterprises and the other SCI kinds at 15%. The SCI kind is a taxpayer subcategory of the company category, and the withholding rule maps a subcategory to a rate category (§6.2 part 1). |
| 0.25 | 2026-12-20 | Correction from the product owner: the agency's commission is on the full rent (100%), not on the money received; the withheld part counts as rent settled for the owner, and the commission on it is taken from the cash received (§6.2 part 4). §6.4 notes from a second DGI account statement: many fiscal years on one statement (arrears back to past years), rotated and multi-page scans, and mobile payments "in progress" that count only once confirmed. |
| 0.24 | 2026-12-20 | Coverage check against the product owner's list (§3.3): new generic `other` tax component; property classification gains occupancy (rented, owner-occupied, vacant, mixed) and the land regime (taxable, exempt, special); rates and bases per classification, with five base kinds following the 2026 fiscal annex; the four amounts (estimated, assessed, outstanding, disputed) per tax file and line, the assessment alone driving payments. New increment P0.2c. |
| 0.23 | 2026-12-20 | WH1–WH6 answered (§6.2): every non-individual renter may withhold; one receipt and one certificate per instalment period; no reminders, a single official request then status updates only; for individual renters the agency pays the DGI under the tax engagement; the credit reduces the notice lines the withholding stands for (pack `credits_components`). New §6.4: DGI documents (tax notice, payment receipt, DGI account statement, withholding proofs) uploaded one by one or in batches and read automatically with the shared OCR service, reviewed, then applied; the preferred path for the 2026 history. New increment P1.0 (DOC-a to DOC-d). |
| 0.22 | 2026-12-19 | Withholding corrected against a public Côte d'Ivoire calculator (verified 2026-11-08, CGI art. 168 et seq., form D-111/RL): the rate depends on the **owner** (12% individual, 15% company), so the notice line, commission base and credit are computed per owner share. Withholders are company renters (any tax regime), embassies and international organisations, not a lease type: eligibility follows the renter, the lease-type filter becomes optional in the pack, and lease type is derived from the unit's type instead of a new import column. New questions WH5 (agency as intermediary) and WH6 (which owner tax the credit reduces). |
| 0.21 | 2026-12-19 | Renter withholding at source designed (§6.2): pack entry `withholding.rent_at_source`, lease opt-in with dates (form and imports), `rent_withholding` line on the rent notice, commission on the net, proof requests due by the owner's instalment dates, official request letter, verified proof becomes a credit on the owner's tax file. P1.1 rewritten in four increments; WH1–WH4 to confirm. |
| 0.20 | 2026-12-19 | Workshop questions W1–W16 answered by the product owner (§9.2). Renter withholding is reversed: a company renter on a commercial lease withholds 12% of the rent and pays the DGI itself, and the agency collects proof (receipt and certificate) by the owner's instalment dates; commission is on the money received. To design next (§6.2, P1.1 promoted). New: the DGI account statement and arrears deferral plans (W13), the notice's tax payment centre (W4). |
| 0.19 | 2026-12-19 | P0.2b done (API 1.59.0): per-country delivery through `cmd/tax-country-rules` (resolve, write the rule sets back into the reference pack, generate the merge migration from the reused statements); the stored-equals-resolver guard runs over every country, in unit and integration tests; taxes and supplementary triggers are named per language from the pack; the screens' last Côte d'Ivoire labels (tax names, sector deadlines) are gone. |
| 0.18 | 2026-12-19 | P0.2b: currency and country from the agency's country (API 1.58.0): tax files in the country's currency from its pack, accounts in the agency's country (no CI default in the services, the domain or the tax record import), report and statement totals in the agency's currency; the hardcoded Côte d'Ivoire city list is gone from the account form, the account list filter and the import mapper (a city code saved as the jurisdiction hid the account, like the old record form's tax centre). Deferred to P2.4: the old module's persistence still defaults an empty currency to XOF (repository helpers and column defaults). |
| 0.17 | 2026-12-19 | P0.2b: tax authority done (API 1.57.0): pack key `tax.authority` (name, short name, identifier label and example, tax centres and accounting posts, source), served by `GET /tax/authority`; `dgi_fiscal_reference` and `dgi_reference` renamed to `authority_*` (columns and API); neutral notice title and estimate note code; the old record form lists the pack's tax centres, files the chosen centre on the declaration and no longer sends a tax centre as the jurisdiction. The Abidjan tax centre list is a starting list to verify. |
| 0.16 | 2026-12-19 | P0.2b in progress (branch `feat/tax-country-pack`): notice lines done (API 1.55.0); taxpayer categories done (API 1.56.0): catalog entry `taxpayer.categories` with legal identities, a default per legal identity, subcategories, declaration and instalment categories, a rate category per asset holding and a default holding; the database checks are dropped and `dge_dme_sector` is `taxpayer_subcategory`; the estimate loops over the year's taxes. §3.2 part 2 records the shape. |
| 0.15 | 2026-12-19 | Country abstraction (§3.2, increment P0.2b, before P0.3 step 3): taxes are the rule set's components and a notice is a set of lines (`tax.tax_notice_lines`); taxpayer categories and their mappings come from the pack; authority name, identifier label and tax centres from the pack; currency from the country; per-country delivery and guard test. Decided: notice lines rather than a JSON map. |
| 0.14 | 2026-12-19 | P0.3 part A implemented (branch `feat/tax-funding-plans`, API 1.54.0): funding plans with versions and owner portal sign-off, and the owner tax reserve in the ledger (read side and posting primitive). Not yet: deductions hooked into rent allocation and payouts (step 3), funding requests, approval by SMS or WhatsApp link, owner notification on proposal, a daily job activating approved versions that start later. |
| 0.13 | 2026-12-19 | P0.2 backend implemented (branch `feat/tax-dossiers`): fiscal years, yearly tax files, DGI notices recorded as assessments and their instalments, opening a year from the active tax engagements (missing taxpayer profiles and parcels created), arrears carried forward, overdue read from the due date. Deferred with their increment: the new events (P1.2, their first consumer), a notice covering several assets (W5), linking previously imported records (§8 steps 3 to 5, with the import re-pointed) and the screens (next on this branch). Instalments of a tax file no longer draft an owner expense: the product owner decided (2026-12-19) that nothing is charged to an owner automatically when nothing was received or taken; they show on the tax file and are paid when the agency pays them. |
| 0.12 | 2026-12-19 | Product owner decisions on declarations: the agency prepares and files every declaration on the owner's behalf; every property gets a yearly fiscal review, and an individual owner's unchanged property needs no filing (W2 answered). The increment order of §10 is confirmed: P0.2 next, declarations in P1.3. Today's Declarations screen is a yearly tax record with instalment payments, not the P1.3 workflow. Open: whether the owner sees a declaration before it is filed (D1). P0.1 screens: taxpayer profile card, agency fee setting, declaration fees report (paged, searchable, inactive owners hidden by default, deleted owners left out) and tax rates. |
| 0.11 | 2026-12-17 | Classification and rates drive estimates only; the DGI notice is final, and a missing or inconsistent estimate input never blocks saving (§3.0). The suggested or confirmed classification concept is removed: the classification is pre-filled from the owner's legal identity and the agency can change it. Joint tenancy (indivision) is a legal entity like a company. The DGE/DME sector is optional (the general company deadline applies without it) and the property asset holding is never required at save. |
| 0.10 | 2026-12-14 | Country rules become a versioned fiscal rules catalog: individually versioned, fiscal-year-effective entries (rates, fee scale, calendar, withholding, supplementary triggers), where a change is a new entry that supersedes the old one. Yearly rule sets are resolved snapshots of the catalog and record which entry each rule came from. Worked example: TVHA moved from 2% on the rental value (2025) to 0.2% on the market value (2026 fiscal annex). Every amount MAAGI computes is an estimate with its basis; the DGI notice is final (§1, §3.1). The migration merges the pack with reusable, idempotent statements (catalog entries are appended and never modified, rule sets upserted per fiscal year, context merged), and §3.1 says how to ship a rule change. |
| 0.9 | 2026-12-14 | Legal identity is separated from fiscal classification. The owner's legal identity (natural person or legal entity) only suggests a taxpayer classification, recorded as `derived_from_owner` until confirmed; the classification on the fiscal profile decides the rate. New property fiscal classification (`personal` or `enterprise` asset) resolves, with the classification, to a rate category. Individual enterprise rates decided: 4% IRF and 11% IPF, same as companies (§3, §9). |
| 0.8 | 2026-12-14 | P0.1 implemented and extended. The agency can charge the declaration fee at the scale, at a discount or not at all (the decree scale is a cap), with an optional per-owner override, and the agency sees what it forgoes per fiscal year (§5.4). Rates are stored per category and taxpayer type in basis points (§3.1). Every fiscal profile version after the first records why and who. The calendar is a yearly template with a concrete-date snapshot per fiscal year, confirmed by the DGI communiqué of 27 October 2023: statutory dates are separate from the agency's internal targets, and a supplementary declaration has no rolling statutory deadline (§3.1, §5.5, §6.1). Taxpayer classification: `individual_enterprise` and the DGE/DME sector; the taxpayer type comes from the owner record (§3). Declaration model: one declaration per parcel covering IRF, IPF and TVHA, kinds and workflow statuses revised, "nil-change" replaced by an annual review outcome (§3, §10 P1.3). |
| 0.7 | 2026-12-13 | Ownership transfer during the year (CGI articles 154, 157, 164, 177, 179 bis): the 1 January owner owes the whole year; the dossier keeps current owner, 1 January taxpayer, registered taxpayer and funding party separate and does not change taxpayer on a sale; mutation status tracked (§5.6). |
| 0.6 | 2026-12-13 | Product owner decisions: year-end surplus is released to the owner; if the owner refuses a plan the agency negotiates, then either continues with an approved plan or ends the tax engagement; a change during the year affects next year's tax, not the current year's (worked example rewritten, §5.3). |
| 0.5 | 2026-12-13 | Owners without portal access approve through a link sent by SMS or WhatsApp. Supplementary declaration triggers from CGI article 177 and the general declaration calendar added; each declaration task has an internal deadline (default 30 days, agency setting) and a separate statutory deadline (§5.5). |
| 0.4 | 2026-12-13 | Product owner decisions: the declaration fee is calculated per slice (tiered); there is no tolerance, so any change to the set-aside amount needs the owner's re-approval, and the agency is notified to request it. |
| 0.3 | 2026-12-13 | Fee scale checked against the official text of decree 2024-1115, article 9: brackets and rates confirmed; fees are excluding VAT plus VAT, paid by the owner, on the annual rental value used as the property-tax base. The decree does not say whether a rate applies to the whole value or per slice; both methods are supported, with the Côte d'Ivoire setting to be confirmed (§5.4). |
| 0.2 | 2026-12-13 | Product owner answers: portal approval is the sign-off (no signed document); tax set-aside comes before advance recovery; no separate bank account for the reserve; property and lease changes require a supplementary declaration; the fee scale applies the whole bracket, with a worked example (§5.4). All tax figures MAAGI computes are projections; the tax authority's notice is the final amount. |
| 0.1 | 2026-12-13 | First draft. Maps the product owner's reference proposal (Côte d'Ivoire, December 2026) onto the codebase, and adds two requirements: an owner-approved tax deduction plan, and the tax impact of lease and property events. |

> **Status: in progress (updated 2026-12-28).** Shipped: P0.0, P0.1, P0.2 (with its screens), P0.2b (country abstraction, §3.2), P0.2d (notices as printed), P0.3 parts A and B, P0.4a, P0.4b, P0.4d, P0.4f, all of P0.5 (a to e, PR #1367, #1368, #1373) and P1.1 (renter withholding, WH-a to WH-d). P0.4g (catch-up schedule, arrears payment plans) with two report-schedule fixes, P0.4c (advance at payment time), P0.2e (instalment terms from the notice) and P0.4e steps 1 to 3 (property tax paid through owner expenses linked to the tax files) are implemented on `feat/tax-p04-catchup`; the old instalment → expense path is retired (production to be re-imported) and the opening position import replaces the old `tax_records` import; P0.4e is complete; the tax overview and the owner tax status now read the tax files. P1.3a (declarations on the tax files: campaigns, workflow, form snapshot, fee charged on filing) is implemented on `feat/tax-p13-declarations`. Next: the printed form (P1.3b), reminders (P1.3c), the owner statement and portal (P1.3d), and polishing the tax register. Not started: P0.2c (classification and valuation), P1.0 beyond the receipt QR code and the statement text layer, P1.2, P2. Rates, deadlines and legal readings come from preliminary research, not verified law. A local tax specialist must validate them before any rule is marked verified.
>
> **Supersedes:** `OWNER_TAX_CENTER_PRODUCT_DECISION.md` (owner Tax Center, 2025-01-31), `docs/design/tax-module-design.md` (generic multi-country design), `docs/implementation/property-tax-vs-tax-module.md` (stale comparison) and `docs/implementation/frontend/implementation/property-tax.md`. Those stay as history.

---

## 1. Summary

**Today.** The tax module is an impôt foncier tracker. Its data comes mostly from the `tax_records` import, which creates a declaration, four quarterly installments and monthly payments per owner and year (`internal/modules/import/infrastructure/processors/tax_record_import_processing.go:356-421`). An owner has one registration per country (`PropertyTaxAccount`, `internal/modules/tax/domain/property_tax_account.go:31`). A daily River job marks installments due and the financial module turns each due installment into an owner property-tax expense. There is no fiscal year, no official assessment as a distinct record, no funding, no withholding balance and no link to leases. Several screens are stubs.

**Target.** The **annual tax dossier** is the central concept: one record per owner, taxable asset and fiscal year. It answers six questions: who is responsible (engagement), what was declared, what the authority assessed, what is owed now, what money is set aside to pay it, and what proof of payment exists. Around it:

- a versioned country fiscal rules catalog (rates, calendars, fee scales) in the L1 country pack, each entry effective-dated by fiscal year and marked verified or not, resolved into yearly rule sets (§3.1). **Every amount MAAGI computes from it is an estimate; the tax authority's (DGI) notice is final;**
- an **owner-approved deduction plan** that lets the agency set money aside from collected rent into a per-owner tax reserve (requirement a, §4);
- an **impact engine** that re-estimates the year's tax when a lease or property changes, flags a likely supplementary declaration and proposes a plan change (requirement b, §5);
- payment through the existing Payment Center, never a separate payment path.

**Regulatory caveat.** The reference proposal cites the CGI (articles 168-179), DGI doctrine and decree 2024-1115. Its figures (12% / 15% withholding, the fee scale, the installment calendar) are unverified. In MAAGI every rule set carries a verification status, and an unverified rule set cannot drive deductions, fees or reminders. Estimates never replace official assessments.

## 2. What we keep, reshape and retire

| Piece | Decision | Reason | Code |
|---|---|---|---|
| `PropertyTaxAccount` (owner registration: NCC encrypted, tax center, accounting post, country) | **Keep, reshape** into `TaxpayerProfile` | Right grain (owner × country), already encrypted and imported | `tax/domain/property_tax_account.go:31-55` |
| `TaxAccountManagementPeriod` (who managed the account when) | **Keep** as engagement history until engagements cover it, then derive from engagements | History must not be lost | `tax/domain/tax_account_management_period.go` |
| `TaxDeclaration` | **Reshape**: attach to a dossier; add kind (initial, annual, supplementary), review outcome, evidence, approval | Fields fit; missing dossier link | `tax/domain/tax_entities.go:147-178` |
| `TaxInstallment` (Q1-Q4) | **Reshape** into `TaxObligation` lines generated from an assessment and the country calendar | Today always 4 × 25%, created from the import total (`consolidated_tax_installments.go:13`), not from an assessment | `tax_entities.go:89-119` |
| `TaxPayment` | **Reshape** into `TaxPaymentAllocation` linked to a Payment Center disbursement | A payment must be a real outflow with a receipt, allocated to obligations | `tax_entities.go:12` |
| `TaxNotice` | **Reshape** into `TaxAssessment` (official notice) | Notices are the assessment source | `tax_entities.go:208` |
| `TaxLegalProceeding` | **Keep, rename in UI** to dispute / enforcement; extend into `TaxDispute` | Backend is real; FE modal is a stub | `tax_entities.go:263` |
| Old model `TaxAccount` / `PropertyTaxAssessment` / `TaxExemption` (`tax.tax_accounts`, `tax.property_assessments`) | **Retire** | Per-property account with no NCC; not usable for CI; nothing in the import writes it | `tax/domain/consolidated_tax_account.go:12,68,696` |
| Daily `MarkInstallmentsDue` River job | **Fix now, then replace** by the obligation calendar job | **Bug:** installments FK `tax.property_tax_accounts` (`baseline_schema.sql:25875`) but the job loads the account from `tax.tax_accounts` (`consolidated_tax_installments.go:163` → `consolidated_tax_store.go:204` → `tax.get_tax_account_by_id`, `sqlc/queries/tax_account.sql:89-93`). The lookup fails, `acct` is nil (`:193`), so `tax.installment.due` carries no tenant, owner or property | `tax/infrastructure/jobs/installment_due_worker.go` |
| `CreatePropertyTaxAssessment` endpoint | **Retire** | Reads the old `tax.tax_accounts` (`consolidated_tax_accounts.go:138`) | `tax_routes.go:141` |
| `tax.installment.due` → owner property-tax expense | **Reshape** | Expense creation should come from a funded, approved payment, not from a due date. Today it creates an expense with no owner when the event is empty (see bug) | `financial/infrastructure/events/tax_installment_due_expense_handler.go:86-149` |
| Tax engagement + yearly fixed fee | **Keep** as the tax engagement; extend scope fields | Engagements already model agency × property × service | `engagement/domain/engagement_type.go:15`, `engagement_tax_fee.go:19` |
| Owner statement tax withholding (`TaxRate`, default 0) | **Reshape**: the statement shows lines produced by the deduction plan and statutory withholding; no rate on the statement | A flat rate on net amount is not a tax rule | `owner/domain/financial.go:490-493`, `owner_statement_service.go:127` |
| Owner `tax_management` preference (owner / agency / exempt) | **Keep** as a default only; the engagement decides | Coarse but useful for import | `owner/domain/entities.go:205-207` |
| Disbursement payee `tax_authority`, funding source `tax_withheld` | **Keep**, add funding source `tax_reserve` | Payment Center is the payment path | `financial/domain/disbursement.go:19`, `disbursement_funding.go:15` |
| Country tax config from L1 (`config.country_profiles.tax`, skips `_needs_review`) | **Reshape**: version by fiscal year with effective dates and per-rule verification | Today one undated blob; CI values are placeholders | `tax/infrastructure/repositories/country_tax_config_l1_reader.go`, `tax/domain/country_config.go:13` |
| `tax_records` import | **Keep** as the history source; re-point to dossiers (§8) | Real agency data | `import/.../tax_record_import_processor.go` |
| FE `/property-tax/*` (13 routes, `router/index.ts:1544-1664`) | **Reshape** into seven tabs (§7) | Several views are fakes | `features/property-tax/` |
| FE stubs: notices (mock data, `CreateTaxNoticeView.vue:340,417`, `TaxNoticeDetailView.vue:381,527`), legal proceeding modal (`NewLegalProceedingModal.vue:253-273`) | **Retire** | Show invented data | — |
| FE `propertyTaxApi.ts`: 22 calls to `/property-taxes/*` | **Retire** | Endpoints do not exist (e.g. `propertyTaxApi.ts:459,527,547,651,664`) | — |
| Permission | **Add** `tax:manage` (writes) and `tax:plan_propose`; keep `tax:view` | Writes are gated on `tax:view` only (`tax_routes.go:96`; `BACKLOG.md:81`) | `configs/reference/permissions.json:1276` |

## 3. Target model mapped onto the codebase

All tables live in the `tax` schema with `tenant_id`, `FORCE ROW LEVEL SECURITY` and `app.current_tenant()` policies. Repositories are sqlc/pgx. Money is minor units with currency.

| Entity | New or evolved | Content | Notes |
|---|---|---|---|
| **TaxpayerProfile** | Evolve `tax.property_tax_accounts` | NCC (encrypted), taxpayer type, regime, tax center, accounting post, certificates, documents, optional declaration fee override | One per owner × country. Required when a tax engagement is activated, not when an owner is created. **Classification:** `individual`, `individual_enterprise`, `legal_entity`, `large_enterprise` (DGE), `medium_enterprise` (DME); a DGE or DME taxpayer can also have a sector (`industrial`, `commercial`, `services`) that picks its deadline (optional: the general company deadline applies without it). The classification is the taxpayer's own, never the agency's. It is pre-filled from the owner record (individual → individual; company, trust, partnership, joint tenancy → legal entity) and the agency can change it; it only feeds estimates |
| **PropertyFiscalProfile** | New `tax.property_fiscal_profiles` | DGI fiscal reference, land title, cadastral refs, land/built area, completion date, built/undeveloped, use (residential, commercial, mixed), exemptions | Effective-dated rows: a change of use creates a new row, not an update |
| **TaxableAsset** | New `tax.taxable_assets` | What the authority taxes: a parcel, a building or a unit. Links to one or more MAAGI properties/units | A notice can cover several MAAGI units, or one unit can be part of a larger asset |
| **TaxMandate** | **Reuse** `engagement.engagements` with `engagement_type = tax` | Add scope flags (declarations, assessment checks, payments, disputes, withholding, reporting), funding authority, fee rule ref, termination handling | No new table. `TaxAccountManagementPeriod` is derived from engagement dates after migration. Rental-only scenarios use the rental engagement plus statutory withholding |
| **FiscalYear** | New `tax.fiscal_years` | Country, year, rule-set version, status (`open`, `closing`, `closed`) | One per tenant × country × year |
| **AnnualTaxDossier** | New `tax.annual_dossiers` | 1 January taxpayer + taxable asset + fiscal year; current owner, registered taxpayer and funding party (§5.6); mutation status; engagement ref; status; estimated / assessed / paid / credited / outstanding / disputed totals (computed); carried-forward arrears; impact notes | Unique (tenant, 1 January taxpayer, asset, year). The taxpayer never changes during the year. The tax dossier screen reads this |
| **TaxDeclaration** | Evolve `tax.tax_declarations` | Add `dossier_id`. **One declaration per parcel covers IRF, IPF and TVHA where applicable, never three filings.** Kinds: `initial` (new acquisition), `annual` (companies and legal entities), `supplementary` (property modification, rental value change, usage change, sale or change of taxpayer). Unchanged individual property has a fiscal review with outcome `annual_review_only` ("No filing required"), not a filing. Status: `fiscal_review_scheduled` → `declaration_required` or `no_filing_required` (the review outcome is recorded) → `in_preparation` → `awaiting_approval` → `ready_for_submission` → `submitted` → `acknowledged`. Each declaration keeps effective date, discovery date, target fiscal year, statutory deadline, internal target, submission date and acknowledgement, plus trigger, approval and evidence files | Keep `amendment_of`. The next fiscal year's dossier is created before the current year closes |
| **TaxAssessment** | Evolve `tax.tax_notices` into assessments | Official amount per tax category (IRF, IPF, TVHA, penalties), notice number, date, document, covered assets | Only an assessment creates obligations. Estimates live on the dossier, never here |
| **TaxObligation** | Evolve `tax.tax_installments` | Due line: amount, due date from the country calendar, category, status (`pending`, `due`, `paid`, `overdue`, `partial`, `cancelled`), source assessment | Individuals: 4 × 25%; legal entities: 2 × 50% (unverified) |
| **TaxWithholding** | New `tax.withholdings` | Per collected rent: base, rule ref, expected, retained, remitted, officially credited | Tracks "retained but not remitted" separately. Retaining is not paying |
| **TaxCredit** | New `tax.credits` | Recognised credit (withholding credited by DGI, overpayment, relief) with evidence and verification | Reduces outstanding only once verified |
| **TaxFundingPlan** | New `tax.funding_plans` (+ `funding_plan_versions`) | The owner-approved deduction plan (§4) | Requirement a |
| **TaxFundingRequest** | New `tax.funding_requests` | Request to an owner for money not covered by the reserve | Notified to the owner portal |
| **TaxPaymentAllocation** | New `tax.tax_payment_allocations` (P0.4); `tax.tax_payments` migrated into it | Links a Payment Center disbursement (`payee_type = tax_authority`) or a verified direct owner payment to obligations | Direct owner payments reduce liability, never agency cash |
| **TaxDispute** | Evolve `tax.tax_legal_proceedings` | Contest, relief request, enforcement; disputed amount; outcome | Disputed amount shown apart from outstanding |
| **TaxReconciliation** | New `tax.reconciliations` | Year-end check: obligations vs allocations vs credits vs reserve; open items carried forward | Closes the dossier |
| **TaxImpactAssessment** | New `tax.impact_assessments` | Output of the impact engine (§5) | Requirement b |

### 3.0 Legal identity, fiscal profile and property classification

**Principle.** Classification and rates drive **estimates only**; the DGI notice is final. A missing or inconsistent estimate input therefore never blocks saving: the data is saved as entered and the estimate says what is missing or inconsistent (it answers with an error code and never guesses). The one guard kept at save is the legal identity: a legal entity cannot be classified as an individual or an individual enterprise.

The rate does not follow from who the owner is in law. Three things are kept apart:

1. **Legal identity** (the owner record, unchanged): a natural person or a legal entity (company, trust, partnership, and joint tenancy, which the owner model treats like a company with a required representative).
2. **Fiscal profile** (the TaxpayerProfile): NCC, tax regime and the **taxpayer classification** (`individual`, `individual_enterprise`, `legal_entity`, `large_enterprise`, `medium_enterprise`, with the DGE/DME sector). The classification is what an estimate uses. It is pre-filled when the profile is created from the legal identity (natural person → individual; company, trust, partnership, joint tenancy → legal entity; empty only for an owner with no type) and the agency can change it (for example individual → individual enterprise, or legal entity → large or medium enterprise). There is no confirmation step on top of data we already have. A natural person can be classified as an individual enterprise (it has no separate legal personality); a legal entity, joint tenancy included, cannot be an individual or an individual enterprise. The DGE/DME sector is optional: it picks the declaration deadline, and without it the general company deadline (15 January) applies.
3. **Property fiscal classification** (`asset_holding` on each fiscal profile version, versioned with its change reason): `personal` or `enterprise` asset. It defaults from the classification (enterprise for legal entities and DGE/DME, personal for individuals). An individual enterprise has no default: an entrepreneur may hold some properties personally and others as enterprise assets, so each property chooses; until it does, the holding stays unset and the estimate asks for it.

The versioned rules engine resolves the pair (classification, asset holding) to a rate category. The instalment split and the declaration calendar follow the taxpayer classification alone.

```mermaid
flowchart LR
  O["Owner"] --> L["Legal identity - natural person or legal entity"]
  O --> F["Fiscal profile - NCC, regime, taxpayer classification, DGE/DME sector"]
  L -. suggests .-> F
  F --> P["Property fiscal classification - personal or enterprise asset"]
  F --> R["Versioned fiscal rules engine"]
  P --> R
  R --> C["Rate category and calendar"]
```

| Taxpayer classification | Asset holding | Rate category | IRF | IPF | Combined |
|---|---|---|---:|---:|---:|
| Individual | personal | individual | 3% | 9% | 12% |
| Individual | enterprise | Estimate error: reclassify the taxpayer first | | | |
| Individual enterprise | enterprise | individual enterprise | 4% | 11% | 15% |
| Individual enterprise | personal | individual | 3% | 9% | 12% |
| Individual enterprise | not set | Estimate error: the holding is required | | | |
| Legal entity, DGE, DME | enterprise (or not set) | company | 4% | 11% | 15% |
| Legal entity, DGE, DME | personal | Estimate error: a company holds no personal assets | | | |

The rows marked as estimate errors are all saved normally; only the estimate refuses to compute them and says why. Rates are the 2026 Côte d'Ivoire defaults for income-producing property, base the fiscal rental value, unverified. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality.

### 3.1 Country rules (the fiscal rules catalog)

**Estimates, not assessments.** Everything MAAGI computes from these rules (tax estimates, fee previews, plan amounts) is an estimate. Each carries `projection: true`, the catalog entries it rests on (`basis`) and a note that the tax authority's (DGI) assessment is the authoritative amount.

**Catalog.** Tax rules change often and independently (the rate of one tax, the base of another, the calendar), so the country pack keeps a **catalog** (`tax.rules_catalog`) of individual rule entries instead of one blob per year. Each entry has a `rule_key` (`rate.irf`, `rate.ipf`, `rate.tvha`, `fee_scale.declaration`, `calendar.declaration`, `calendar.instalments`, `withholding.remittance`, `supplementary.triggers`), `applies_to` (taxpayer classifications, the condition it assumes such as income-producing property under the ordinary regime, or `where_applicable`), a `value` (for a rate: basis points and the taxable base), `effective_from_fiscal_year` and a nullable `effective_to_fiscal_year`, a `version`, `supersedes` (the entry it replaced), a `source` or legal reference, a `verification_status` with who and when, and `recorded_at`. **Entries are never edited: a change is a new entry with a higher version that supersedes the old one.** The catalog is platform-managed through the pack and migrations; there is no write API, and `GET /tax/rules-catalog` reads it with its version history.

**Resolver and snapshots.** A pure domain function `ResolveRuleSet(catalog, country, fiscal year)` picks, for each rule key (and for rates each taxpayer classification), the entry in force that year with the highest version. The yearly **rule sets are the resolver's output**, stored as snapshots in the pack so reads need no computation. Each resolved rule records the catalog entry id and version it came from, the rule set lists all of them (`basis`), and its `verification_status` is `verified` only if every resolved entry is. A test asserts the stored snapshots equal the resolver output, and the same catalog resolves any later year, so a year in which nothing changed needs no new entry.

**Worked example: TVHA.** Before the 2026 fiscal annex TVHA was 2% (200 bps) on the **rental value**; from 2026 it is 0.2% (20 bps) on the **market value**, for individuals, individual enterprises and legal entities alike.

| Entry | Version | Effective | Rate | Base | Supersedes |
|---|---:|---|---:|---|---|
| `ci.rate.tvha.v1` | 1 | fiscal year 2025 only | 2% | annual rental value | |
| `ci.rate.tvha.v2` | 2 | fiscal year 2026 onward | 0.2% | market value | `ci.rate.tvha.v1` |

The FY2025 rule set resolves to version 1 and the FY2026 and FY2027 rule sets to version 2. An estimate uses the base its rule specifies: a 2025 TVHA estimate needs no market value, a 2026 one without a market value fails with an error code rather than computing zero. IRF and IPF are one entry per classification group from 2025 (the 2025 values are carried back and unconfirmed for 2025), and the fee scale (decree 2024-1115 of 19 December 2024) is effective from 2025. All Côte d'Ivoire entries are unverified.

**How to ship a rule change** (for example the TVHA change):

1. Add a **new catalog entry** with a higher `version`, `supersedes` pointing at the entry it replaces, its `effective_from_fiscal_year`, a `source` (for example the annex) and `verification_status = unverified`. The old entry is left exactly as it is: where both are in force the resolver takes the highest version, so the new entry wins from its first fiscal year (the TVHA entry v1 only carries an end year because it was seeded that way). Entries are immutable.
2. **Regenerate the snapshots** of the affected fiscal years with the Go resolver (`ResolveRuleSet`) and keep the output, so the stored rule sets are exactly what the code resolves.
3. Write a **migration that reuses the three merge statements** of migration `20261214001632` verbatim, changing only the JSON literal: `rules_catalog` appends the entries whose `id` is not there yet (existing entries are never modified or removed), `rule_sets` upserts the supplied fiscal years by `id` (other years untouched, missing years added), `rules_context` appends legal references by `ref` and replaces only the keys it supplies. The statements are idempotent, so running one twice changes nothing.
4. The guards: `TestStoredRuleSetsEqualResolverOutput_Integration` fails when a stored snapshot differs from the resolver output, and `TestRulesCatalogMergeSQL_AppendsAndUpserts_Integration` runs the migration's own merge statements to check the append, upsert and idempotency contract. The migration itself is exercised down and up by `TestTaxFiscalProfilesMigration_DownThenUp`.

Rules move into the L1 country pack (`config.country_profiles`, `tax` sub-tree) as a catalog resolved into a list of **rule sets**, each with `fiscal_year`, `effective_from`, `effective_to`, `source` (text reference to the legal article), `verification_status` (`unverified`, `verified`), `verified_by`, `verified_at`. A rule set contains:

- tax categories and bases (IRF and IPF on the annual rental value, TVHA on the market value where applicable, penalties);
- rates per category and taxpayer type, in basis points, each with its base and the condition it assumes (income-producing property under the ordinary regime). IRF + IPF is derived, never stored (Côte d'Ivoire defaults, unverified: individuals 3% + 9% = 12%, companies 4% + 11% = 15%, TVHA 0.2% where applicable). DGE and DME use the company rate unless the pack says otherwise; an individual enterprise has its own listed rates (4% and 11%). An estimate is a projection;
- the calendar: declaration windows, instalment dates and splits per taxpayer type, supplementary declaration rule and withholding remittance day. The calendar repeats every year, so the country pack keeps a **template** (month-day plus a year offset relative to the fiscal year) and every yearly rule set holds a **snapshot with concrete ISO dates** generated from it (next year's rule set is produced the same way). The agency's own working targets and reminders are a separate **internal calendar** with the same snapshot, tuned by agency settings (`tax.declaration.reminder_days`, `tax.supplementary_declaration.internal_days`, `tax.declaration.internal_target_overrides`); an internal target never makes anything legally overdue;
- the agency fee scale (a cap: the agency may charge the scale, a percentage less or nothing): brackets, rates, VAT treatment and calculation method (`per_slice` for Côte d'Ivoire, decided; `whole_bracket` kept for other countries, §5.4);
- withholding rules (which collections qualify, exemptions).

L2 (agency) may only choose options the country pack allows (for example its fee pricing within the legal scale). It cannot change rates.

**Activation rule.** The `_needs_review` flag the reader already honours (`country_tax_config_l1_reader.go`) is replaced by per-rule-set `verification_status`. An unverified rule set:

- can produce estimates on screen, labelled "Unverified rates";
- cannot activate automatic deductions computed from rates, fee invoicing or statutory withholding;
- cannot be selected as a fiscal year's rule set without a platform admin override recorded in the audit log.

Agencies can always work manually: enter assessed amounts, set fixed-amount deduction plans and record payments.

### 3.2 Country abstraction (the country pack drives the tax model)

MAAGI starts with Côte d'Ivoire, but the tax model must take a second country without code changes: everything that is the law of a country lives in its country pack (`config.country_profiles`, `config.tax`), and the code only knows generic shapes. An audit on 2026-12-19 found the rules machinery already generic (catalog and rule-set loading per ISO country, fee-scale maths, calendar templates, instalment splits of any length, fiscal years and tax files keyed by country, tenant country with no fallback). Five things were still Côte d'Ivoire in code or schema; this section replaces them (increment P0.2b).

**1. Taxes are pack data, and a notice is a set of lines.** The taxes of a year are the rate categories of its rule set (`rate.irf`, `rate.ipf`, `rate.tvha` for Côte d'Ivoire), each with its base and its "where applicable" condition, plus a generic `penalties` line every country has. The pack gives each tax a label in each language. Nothing in code names IRF, IPF or TVHA.

- A DGI notice is stored as lines: new table `tax.tax_notice_lines` (`notice_id`, `component_code`, `amount` in minor units; one line per component; forced row-level security). The notice keeps its number, dates, currency, source and verification; its total is the sum of its lines. The fixed `irf_amount`, `ipf_amount`, `tvha_amount` and `penalties_amount` columns are moved into lines by the migration and dropped (no production data yet: P0.2 reached staging only).
- `POST /tax/notices` takes `lines: [{component, amount}]`; a component the year's rule set does not have is refused (`tax.assessment.unknown_component`). Responses carry `lines` with each component's label and the total.
- The notice form and the tax file screen build their fields from the year's components. The estimate (`EstimateTax`) loops over the components of the rule set instead of adding IRF and IPF by name; "TVHA only where applicable" becomes the component's `applies_when`.
- Decided: lines rather than a JSON map, so amounts per tax can be queried, summed and reported (product owner, 2026-12-19).

**2. Taxpayer categories are pack data.** The pack lists the country's taxpayer categories, each with:

| Field | Côte d'Ivoire example |
|---|---|
| `code`, labels | `individual`, `individual_enterprise`, `legal_entity`, `large_enterprise`, `medium_enterprise` |
| `legal_identities` (which owner types may have it) | natural person: any; legal entity (company, trust, partnership, joint tenancy): `legal_entity`, `large_enterprise`, `medium_enterprise` |
| `subcategories` (optional) | DGE/DME sector: `industrial`, `commercial`, `services` |
| `declaration_category` (per subcategory when it applies) | `individual`; `legal_entity`; `dge_dme_<sector>`, or `legal_entity` without a sector |
| `instalment_category` | `individual`; `individual_enterprise`; `legal_entity` |
| `rate_category` (which rates it pays) | `individual`, or the company rates |
| `default_asset_holding` | `personal` for an individual, `enterprise` otherwise |
| `from_owner_type` | individual → `individual`; company, trust, partnership, joint tenancy → `legal_entity` |

The categories are a versioned catalog entry (`taxpayer.categories`), resolved per fiscal year like the rates. As built: each category has `code`, `labels` per language, `legal_identities` (`natural_person`, `legal_entity`; empty means any), `default_for` (the legal identity whose new profiles get it; at most one per identity), optional `subcategories` (`code`, `labels`, `declaration_category`), `declaration_category`, `instalment_category`, `rate_categories` (one rate category per asset holding, `personal` and `enterprise`; a holding missing from the map cannot be used) and `default_asset_holding`. The owner type maps to a legal identity in code, because owner types belong to the owner model, not to a country. A rule set is invalid if a category points at a declaration window, an instalment split or a rate category the year does not have. A country whose pack has no categories accepts no taxpayer type and pre-fills none. The calendar's `dge_dme_without_sector` field is gone: a category without its subcategory follows the category's own window. The Go switches (`DeclarationCategoryFor`, `InstalmentCategoryFor`, `rateTaxpayerType`, `ResolveRateCategory`, `TaxpayerTypeFromOwnerType`) become lookups in the resolved categories, and the database checks on `taxpayer_type` and `dge_dme_sector` are dropped: values are checked against the pack when saved. `dge_dme_sector` becomes `taxpayer_subcategory` (column and API field). The screens take the categories and their labels from the rule set.

**3. The tax authority comes from the pack.** `tax.authority`: name (per language), short name (DGI), the label of the taxpayer identifier (NCC), and the tax centres and accounting posts the agency picks from. Code and API stay neutral: `dgi_fiscal_reference` and `dgi_reference` become `authority_fiscal_reference` and `authority_reference`; the stored notice title and the estimate note code no longer say DGI. The hardcoded tax-centre list on the old record form goes; that form also stops sending a tax centre as the jurisdiction (a bug: it sent `CI-ABJ-PLT`, so the profiles it created were never found). As built: the authority is one object replaced as a whole (not versioned catalog entries), loaded at startup like the rule sets. Tax centres and accounting posts have a lower-case `code`, a `name` and an optional `city`; the form stores the centre's name on the declaration. Côte d'Ivoire ships six Abidjan centres as an unverified starting list; the authority's `source` says so.

**4. Currency comes from the country.** Tax files, notices and estimates take the currency of the tenant's country (`config.country_profiles.currency`), not the fee scale's bracket currency. The `CI` and `XOF` fallbacks in the tax services, the tax record import and the tax screens are removed; a missing country answers `tax.country_unknown`. As built: the country currencies are loaded at startup from `config.country_profiles.currency`; a country without one answers `tax.country_currency_unknown` when a year is opened. Accounts created without a jurisdiction (forms, the tax record import) take the agency's country through a tenant-country lookup. The old module's persistence defaults are left to P2.4, which drops that module.

**5. Delivering a country.** A country's rules ship as a merge migration that reuses the three idempotent statements of `20261214001632` (append catalog entries, upsert rule sets per year, merge context) for that country code, because the seeder only inserts missing countries. The guard test that resolves the catalog and compares it with the stored rule sets loops over every country in the pack, not only Côte d'Ivoire. The catalog's rule keys and rate bases stay a closed list in code (a new base needs code that computes it), and supplementary-trigger labels become per-language labels instead of French text. As built:

- The reference pack is the source of a country's rules. Edit its `tax.rules_catalog` (a change is a new entry that supersedes the old one), `tax.rules_context` (legal references, internal targets, `tax_labels`) or `tax.authority`, then run `go run ./cmd/tax-country-rules -country XX -write-pack -migration "<purpose>"`. It resolves the yearly rule sets (`-years` adds a year), writes them back into the pack, and writes a migration that appends the missing catalog entries, merges the context, upserts the rule sets and sets the authority for that country only, from the statements of the first delivery. Its Down removes the entries it added and restores the previous rule sets. `-check` reports drift without writing.
- Guards: a unit test resolves every country of the pack that has a catalog and compares it with the stored rule sets; the integration test does the same on the seeded database; the merge test replays every rules migration of Côte d'Ivoire and checks the result equals the reference pack.
- The first generated migration, `20261219181041_tax_rules_ci_labels_per_language`, names Côte d'Ivoire's taxes and supplementary triggers per language (catalog entry `ci.supplementary.triggers.v2` supersedes v1).

**Out of scope here.** The old module's fixed four quarterly instalments (due 15 March, June, September and December) in its services, reports and screens are left as they are: that module is retired with P1.3 and P2.4, and the tax files already take their instalments from the pack.

### 3.3 Tax categories, property classification, valuation and the four amounts (product owner reminder, 2026-12-20)

Property tax is never one generic charge. This section checks the model against the product owner's list and says what is added.

**1. Tax categories.**

| Category | Code | Today | Added |
|---|---|---|---|
| Impôt sur le revenu foncier | IRF | Pack component `irf` | Nothing |
| Impôt sur le patrimoine foncier | IPF | Pack component `ipf` | Rates per classification (part 3) |
| Taxe de voirie, d'hygiène et d'assainissement | TVHA | Pack component `tvha`, "where applicable" | The condition becomes a classification rule instead of a yes/no from the caller |
| Penalties and late charges | PENALTY | Generic component `penalties` on every notice | Nothing |
| Other applicable fiscal charges | OTHER | **Missing** | Generic component `other`, on every notice like `penalties`, with the DGI's own label kept on the line. Unmapped DGI nature codes (§6.4) land here |

The codes in the table are what people see; the stored component codes stay lowercase pack data (`irf`, `ipf`, `tvha`, `penalties`, `other`).

**2. Property classification.** Separate from the operational property type, on the property fiscal profile (versioned, §3.0):

| Development | Fiscal situation | Today | Added |
|---|---|---|---|
| Built | Rented | `development_status` built; no occupancy | `occupancy` `rented` |
| Built | Owner-occupied | No | `occupancy` `owner_occupied` (main or secondary residence, the declaration's part F) |
| Built | Vacant | No | `occupancy` `vacant`, with the months vacant and evidence (CGI art. 158: six consecutive months; I1) |
| Built | Mixed usage | `use` mixed (residential and commercial) only | `occupancy` `mixed`: a split by unit, so the rented part is taxed on its rent and the rest on its own rule |
| Undeveloped | Taxable land | `development_status` undeveloped | `land_regime` `taxable` |
| Undeveloped | Exempt or special regime | Free-text `exemption_notes` | `land_regime` `exempt` or `special`, with the pack's regime code, legal basis, start and end dates and evidence. Exemptions on built property use the same record (pulled forward from P2.2) |

Occupancy is proposed from the leases (a unit with an active lease is rented; units without one are vacant unless the agency says owner-occupied), and the agency confirms it, as the taxpayer classification is confirmed. A change of occupancy is a new profile version and feeds the impact engine (§5.1).

**3. Valuation methods.** The 2026 fiscal annex makes the base depend on the classification. A catalog rate entry gains `applies_to.classifications` (development, occupancy, land regime, and the existing taxpayer categories and asset holding), and the base kinds become:

| Base | Used for (Côte d'Ivoire, to verify against the 2026 annex) | Input |
|---|---|---|
| `annual_rent` | Rented built property: the rent actually charged, annualised when the lease covered part of the year (declaration part H) | Leases |
| `annual_rental_value` | Built property taxed on a rental value set by the DGI or declared | Fiscal profile, or the last notice |
| `market_value` | Owner-occupied or vacant built property (part F), TVHA from 2026 | Fiscal profile: value, date and source |
| `market_value_per_sqm` | Undeveloped land (part G): area × value per square metre | Fiscal profile: area and value per m² |
| `market_value_coefficient` | Enterprise property (part E): market value × a coefficient per asset kind (for example 15% or 10% for offices, shops and staff housing, 5.6% for factory land and buildings) | Fiscal profile: value per asset kind |

The estimate picks, for each component, the entry whose classification matches, and fails with an error code when an input is missing, never with a zero. A mixed property is estimated unit by unit and added up. The current engine only knows the income-producing rule (rental value or market value by taxpayer category), so this is a change to `EstimateTax` and the catalog, not just data. The rates stay unverified until checked against the 2026 annex.

**4. The four amounts.** Shown for each tax file and each component line:

| Amount | Definition | Drives payments |
|---|---|---|
| Estimated | MAAGI's projection from the pack (budgeting, the deduction plan before a notice exists) | No |
| Assessed | The official amount on the DGI notice (assessment lines) | **Yes**: only an assessment creates obligations |
| Outstanding | Assessed + penalties − recognised payments − verified credits (withholding, relief, overpayment) | Yes |
| Disputed | The part of an assessment under administrative review (TaxDispute) | Shown apart; it stays in outstanding unless the agency records a payment deferral granted by the DGI |

When a notice arrives, the obligations follow the assessed amount and the estimate stays for comparison (estimate against notice, per line). The deduction plan switches from the estimate to the assessment.

## 4. Owner-approved deduction plan (requirement a)

The agency wants the owner to sign off on how it sets money aside for the owner's property taxes. Without an active, approved plan the agency cannot deduct anything for tax from the owner's funds.

### 4.1 Plan content

A `TaxFundingPlan` belongs to one owner and one tax engagement. Each change is a new **version**; versions are never edited once proposed.

| Field | Options |
|---|---|
| Frequency | `monthly` (each payout), `quarterly`, `per_installment` (before each obligation due date), `annual` (one lump sum), `none` (owner pays the authority directly; the agency only tracks) |
| Amount method | `fixed` (amount per period), `percent_of_rent` (of rent collected for the covered properties), `spread_estimate` (estimated annual tax spread over the remaining periods), `spread_assessment` (official assessment spread; replaces the estimate once recorded) |
| Covered properties | All properties under the engagement, or a list |
| Start / end | Effective dates; open-ended allowed |
| Cap | Maximum per period and/or per fiscal year; reserve target ceiling |
| Shortfall rule | `request_funds` (send a funding request), `carry_forward` (deduct the gap from next periods, within cap), `advance` (agency advance through the existing advance approval), `owner_pays` |
| Surplus | At year close, any reserve left after the year's obligations are paid is released to the owner's available funds (decided; no carry-forward) |
| Priority | Fixed order: commission, then tax set-aside, then advance recovery (decided: the set-aside comes before advances, as the tax is deducted as an owner expense today) |

### 4.2 Sign-off flow

Statuses: `draft` → `proposed` → `approved` → `active` → `superseded` | `terminated`; also `rejected` and `withdrawn`.

1. The agency drafts the plan (permission `tax:plan_propose`). The screen shows the estimate it is based on and the rule-set verification status.
2. The agency proposes it. The owner gets a notification and an approval card in the owner portal Tax Center.
3. The owner approves or rejects in the portal (identity of the portal user, timestamp, IP and the exact plan version are recorded). Portal approval is the sign-off; no signed document is needed (decided). An owner without portal access gets the approval request by SMS or WhatsApp on the phone number on file (decided). The message carries a single-use link to an approval page showing the plan version; the owner confirms with a one-time code sent to the same number. The record keeps the channel, phone number, timestamp and plan version. If the link expires the agency can resend it.
4. On approval the version becomes `active` from its `effective_from`; the previous version becomes `superseded` on the same date.

This follows the existing owner sign-off pattern of management agreements (`owner/domain/agreement.go:346` `SubmitForSignature`, `:300` `SignByOwner`, `:366` `Activate`; events `owner.agreement.*` bound in `configs/events/event_streams.json`). The plan is not folded into the management agreement because it changes yearly; the agreement may reference "tax set-aside per approved plan".

Any change to frequency, method, covered properties, cap, shortfall rule **or amount** needs a new version and a new owner sign-off (decided: no tolerance). The agency is notified to send the new version to the owner for approval. Until it is approved the current version keeps running.

### 4.3 How deductions run

- **When.** At each owner payout run and on each allocated rent payment, depending on frequency. The owner share is credited when a renter payment is allocated (`financial/application/services/invoice_ledger_poster.go:266`); the deduction runs after commission and before advance recovery.
- **Where the money goes.** A ledger transaction moves the amount from the owner's account to the owner's **tax reserve** (no separate bank account, decided: the money stays in the agency client account and is ring-fenced in the ledger): a new `owner_bucket = tax_reserve` dimension on owner ledger legs, following the agency bucket pattern (`financial/domain/agency_bucket.go`). New category `owner_tax_reserve` (in) and `owner_tax_reserve_release` (out). No stored balance: the reserve is read from the ledger.
- **Funds read model.** `GET /accounts/owners/funds` gains `tax_reserved`; `available = balance + deferred − in_progress − tax_reserved` (current formula: `docs/architecture/payment-center-architecture.md` §3). Reserved money cannot fund an owner payout or a vendor payment.
- **Paying the tax.** A Payment Center disbursement with `payee_type = tax_authority` and a new funding source `tax_reserve` may only draw on the reserves of the owners it pays for, allocated per owner and per obligation. This closes the gap noted in `payment-center-architecture.md:333` (no running tax balance).
- **Statements and payout notices.** Each deduction is a statement line with purpose `reserve_held` (exists: `financial/domain/statement_line_attributes.go:24`) and label "Set aside for property tax (plan v3)". The owner statement shows reserve opening, set aside, paid to the authority, closing. The owner statement `TaxRate` calculation (`owner/domain/financial.go:490`) is removed.

### 4.4 Shortfall, change, termination

- **Shortfall** (collections below the planned amount, or an assessment above the reserve before a due date): apply the plan's shortfall rule. `request_funds` creates a `TaxFundingRequest`; `advance` goes through the existing advance approval (agency owner, per `owner_advance_terms.go:110` `NewFundsCheck`). The dossier shows the gap.
- **Plan change** proposed by the impact engine (§5) or the agency: new version, new sign-off.
- **Owner refuses a plan** (decided): the agency negotiates and can revise and resend the version. The outcome is either an approved plan, and tax management continues, or the agency ends the tax engagement (engagement closed, termination below). While negotiating, the last approved version keeps running; with no approved version, no deductions run and the dossier shows "Plan awaiting owner".
- **Year close** (decided): surplus reserve is released to the owner's available funds, with a statement line "Tax reserve released".
- **Termination** (engagement ends, owner withdraws approval, property sold): deductions stop on the termination date. Reserve still held is either applied to obligations already due under the engagement, or released to the owner's available funds, as the plan's termination clause says. Open obligations are listed in a handover statement.
- **Audit.** Every version, approval, deduction, release and override is an audit event with actor, before/after and document.

## 5. Impact of contract and other events (requirement b)

### 5.1 Event catalogue

| Event | Source in code today | Taxes affected | MAAGI recomputes | User-facing outcome |
|---|---|---|---|---|
| Rent increase / decrease (amendment) | `rental.lease.amended` with `previous_rent`/`new_rent` (`rental/domain/events_lease.go:525-552`, emitted at `lease_amendment_service.go:247`) | IRF (rental value), withholding, agency fee bracket | Next year's annual rental value and estimate, fee bracket; withholding expected on rent collected from the change | Impact note on the dossier; plan change proposed if the amount changes |
| Lease renewal with new rent | `rental.lease.renewed` (`events_lease.go:229`) | Same | Same | Same |
| New lease / activation | `rental.lease.activated` (`events_lease.go:94`) | IRF, withholding; IPF/vacancy treatment | Occupancy months, rental value | Note; supplementary declaration required (vacant → rented) |
| Lease end / vacancy | `rental.lease.terminated` (`:185`), `rental.tenant.move_out` (`:320`), `property.unit.vacated` (`property/domain/unit_events.go:118`) | IRF falls; vacancy rules may apply | Remaining rental value; vacancy months | Note; lower set-aside proposed for next year; vacancy evidence reminder |
| Move-in | `rental.tenant.move_in` (`:274`), `property.unit.occupied` (`unit_events.go:82`) | Occupancy-based rules | Occupancy months | Note |
| Owner-occupation / free occupancy | No event; property or unit status change (`property/domain/property.go:576,631`) | IRF stops; IPF on owner-occupied rules | Occupancy class change | Note; supplementary declaration flag |
| Change of use (residential → commercial) | New `PropertyFiscalProfile` version (new) | Rates per use | Re-estimate under new class | Note; supplementary declaration flag |
| Property sold / ownership transfer | `TransferOwnership` (`property/application/services/property_service_with_events.go:138`) | None this year (1 January owner owes the year); buyer liable too until the mutation completes | Current owner; funding party per sale deed; buyer's next-year estimate | Supplementary declaration and "Fiscal mutation pending" tasks; dossier keeps its taxpayer; buyer dossier from next year (§5.6) |
| Primary or secondary owner change | Co-ownership change on the property (source event to confirm in code) | Taxpayer from next year | Next year's taxpayer and shares | Supplementary declaration required; this year's dossier unchanged; next year's plan proposed (§5.6) |
| Engagement start / end | `engagement.activated` / `engagement.closed` (`engagement/domain/events.go:65,127`); a handler already exists (`tax/infrastructure/events/engagement_closed_handler.go`) | All (scope) | Dossier responsibility; fee proration (`engagement_tax_fee.go:19`) | Dossier opened or handed over; plan started or terminated |
| Renovation / construction completed | New fiscal profile version (completion date, built area) | IPF, IRF base | Re-estimate | Supplementary declaration flag |
| Official assessment recorded | New `tax.assessment.recorded` | All | Obligations; estimate vs assessed delta | Plan switch to `spread_assessment` proposed if the plan used an estimate |
| Country rate / calendar change | New rule-set version in the country pack (`tax.rule_set.published`, new) | All under that country and year | Re-estimate every open dossier | Bulk impact list; plan proposals |

**Event plumbing gaps found.** Property module events use PascalCase types (`"PropertyStatusChanged"`, `"PropertyOwnershipTransferred"`, `property/domain/events.go:75,176`) while the stream binds `property.status.changed` and `property.ownership.transferred` (`configs/events/event_streams.json`). Verify whether they are delivered before relying on them; fix by aligning the type names.

### 5.2 How the engine works

1. A NATS consumer in the tax module listens to the events above and enqueues one River job `tax_impact_recompute` per affected dossier (unique key dossier + fiscal year, so bursts collapse). No Temporal.
2. The job rebuilds the dossier's **estimate** from facts, not from deltas: for each month of the fiscal year, the rent in force, occupancy, use class and owner; then applies the fiscal year's rule set.
3. It stores a `TaxImpactAssessment`: trigger event, before/after estimate per category, delta, effect on next year, rule-set version and verification status, flags (`supplementary_declaration_required`, `plan_change_needed`, `fee_bracket_changed`). A required declaration creates a task on the dossier.
4. If the funding plan's next amounts change at all, it drafts a new plan version and notifies the agency (`proposed` only after a person confirms it). The agency reviews it; the owner signs it off (§4.2).
5. It notifies the agency worklist; the owner sees the impact only once the agency sends the proposal.

**Estimation basis.** A change during the year affects next year's tax (decided); the current year's estimate stays unless an official assessment says otherwise. Rental-value taxes (IRF) follow the rent in force at the start of the year; withholding follows rent actually collected. Patrimony and vacancy taxes (IPF) follow the property value, use and occupancy. TVHA and other charges follow the country pack. Rates and bases come only from the country pack. Every estimate shows the rule-set version and "Estimate, not an official assessment". When a rule set is unverified the impact note still shows, but no plan amount is derived from a rate; only `fixed` plans run.

### 5.3 Worked example (illustrative)

Hypothetical tax rate taken from the reference proposal: 12% of the annual rental value. **Not** a verified CI rate. Declaration fee per decree 2024-1115, article 9, per slice (§5.4).

Owner has a `spread_estimate` plan, monthly, approved at 30,000 FCFA/month. Rent rises from 250,000 to 300,000 FCFA/month from 1 July. A change during the year affects **next year's** tax (decided); this year's tax is unchanged.

| Item | This year | Next year | Difference |
|---|---:|---:|---:|
| Annual rental value (tax base) | 12 × 250,000 = 3,000,000 | 12 × 300,000 = 3,600,000 | +600,000 |
| Estimated tax at hypothetical 12% | 360,000 | 432,000 | +72,000 |
| Monthly set-aside | 30,000 (unchanged) | 432,000 / 12 = 36,000 | +6,000 / month |
| Declaration fee, per slice (excl. VAT) | 3,000,000 × 0.5% = 15,000 | 15,000 + 600,000 × 0.4% = 17,400 | +2,400 |

Outcome:

- This year's plan keeps running at 30,000/month; nothing to re-approve for this year.
- The rent change requires a supplementary declaration (article 177, change in rental value), so MAAGI opens a declaration task now, with the internal 30-day target and the statutory deadline (§5.5).
- MAAGI drafts plan v2 at 36,000/month from 1 January and notifies the agency, which sends it to the owner for approval (portal, SMS or WhatsApp). Next year's dossier shows the 432,000 estimate.
- Statutory withholding, where it applies, follows the rent actually collected from July and is tracked separately (§6.2).
- All amounts are projections; the tax authority's notice sets the final tax.

### 5.4 Declaration fee scale (decree 2024-1115, article 9)

Source: decree n° 2024-1115 of 19 December 2024 setting the fees of real-estate agencies and brokers (construction.gouv.ci, certified copy). Article 9, checked against the official text:

- tax declaration fees for property taxes are **declining** (*dégressifs*);
- they are stated **excluding VAT, plus VAT**;
- they are **paid by the owner**;
- they are calculated on the **annual rental value, as the base used for property taxes**;
- the brackets and rates below are fixed by the decree. Article 2 says the rate is capped and negotiable, so an agency may charge less, never more.

Related articles the design relies on: article 6 keeps property taxes the owner's responsibility; article 5 caps the management fee at 8% of the monthly rent (excluding VAT); article 16 gave existing engagements six months to comply.

**Calculation method: per slice (decided).** The decree lists the brackets but does not say how they combine. The product owner confirmed the scale is tiered: each bracket's rate applies only to the part of the rental value inside that bracket. The rule set stores the method (`per_slice` for Côte d'Ivoire; `whole_bracket` stays available for other countries). Whole bracket is shown below for comparison only. This fee is what the agency charges the owner; it is separate from the tax itself, which comes from the tax authority's notice.

| Bracket (annual rental value, FCFA) | Rate |
|---|---:|
| Up to 3,000,000 | 0.5% |
| 3,000,001 – 6,000,000 | 0.4% |
| 6,000,001 – 12,000,000 | 0.3% |
| 12,000,001 – 24,000,000 | 0.2% |
| Above 24,000,000 | 0.1% |

| Annual rental value | Bracket rate | Whole bracket (not used) | Per slice (Côte d'Ivoire) |
|---:|---:|---:|---:|
| 2,400,000 | 0.5% | 12,000 | 12,000 |
| 3,000,000 | 0.5% | 15,000 | 15,000 |
| 3,300,000 | 0.4% | 13,200 | 16,200 |
| 6,000,000 | 0.4% | 24,000 | 27,000 |
| 7,200,000 | 0.3% | 21,600 | 30,600 |
| 12,000,000 | 0.3% | 36,000 | 45,000 |
| 13,000,000 | 0.2% | 26,000 | 47,000 |
| 30,000,000 | 0.1% | 30,000 | 75,000 |

Per slice: the first 3,000,000 at 0.5%, the next 3,000,000 at 0.4%, and so on (7,200,000 → 15,000 + 12,000 + 3,600 = 30,600). The fee always rises with the rental value. Whole bracket drops at each bracket edge (3,000,000 → 15,000; 3,300,000 → 13,200), so a rent increase can lower the fee. The impact engine records `fee_bracket_changed` and shows the fee before and after.

**The scale is a cap.** The agency can charge the scale, the scale less a percentage, or nothing (one agency charges owners nothing today). The agency setting is `tax.declaration_fee.policy` (`scale` default, `discount`, `waived`) with `tax.declaration_fee.discount_percent`; an owner can have their own override on the taxpayer profile, and the country pack says which policies an agency may choose. A policy can only lower the fee. The fee preview shows the scale fee, the charged fee and the forgone fee (excluding VAT, VAT and total) and which policy applied (owner override, agency setting or default). The agency's forgone fees report lists, per fiscal year, per owner and per property: the annual rental value used, the scale fee, the charged fee and the forgone fee, with totals. The annual rental value of a property is the monthly rent of its leases in force that year (active, renewed, expired or terminated) times the calendar months of the year each lease touches.

**Projections only.** Every tax amount MAAGI computes (estimates, impact deltas, plan amounts) is a projection, labelled as such. The tax authority's notice is the final amount: once recorded, it replaces the estimate (§3.1, `tax.assessment.recorded` in §5.1).

### 5.5 Supplementary declarations (CGI article 177)

Article 177 requires a supplementary declaration when any of the following happens. Each trigger maps onto the event catalogue (§5.1):

| Trigger | French term | Events in §5.1 |
|---|---|---|
| Modification of the property | Modification d'immeuble | Renovation or construction completed; property status change |
| Change in rental value | Modification de la valeur locative | Rent increase or decrease; renewal with new rent; new lease (vacant → rented); lease end |
| Change in property usage | Modification de l'affectation de l'immeuble | Change of use; owner-occupation or free occupancy |
| Sale or transfer of property | Cession de l'immeuble | Property sold, ownership transfer |
| Change in the taxpayer responsible | Changement du redevable de l'impôt | Primary or secondary owner change; ownership transfer |

The rule set stores the trigger list (`supplementary_triggers`) with its legal source, so the impact engine sets `supplementary_declaration_required` from the rules, not from code.

**Calendar (confirmed by the DGI communiqué of 27 October 2023; stored in the rule set as a template plus a snapshot per fiscal year).** Fiscal year N:

| Taxpayer classification | Declaration | Annual filing |
|---|---|---|
| Individual owners | 1 October – 15 November of N−1 | Only when something changed: unchanged property needs an annual review, not a filing |
| Companies, legal entities, individual enterprises | 15 January of N | Yes |
| DGE/DME, industrial (including petroleum and mining) | 10 January of N | Yes |
| DGE/DME, commercial | 15 January of N | Yes |
| DGE/DME, services | 20 January of N | Yes |

The classification is the taxpayer's, not the agency's. Instalments for fiscal year N: individuals 4 × 25% on 15 March, 15 June, 15 September and 15 December; individual enterprises and legal entities 2 × 50% on 15 March and 15 June. Withholding is remitted by the 15th of the following month. Exceptional campaign extensions announced by the tax authority are recorded on the rule set (`official_extensions`, empty today). Status: operational specification, not a legal opinion; validation outstanding for exceptional extensions, amendments, post-campaign changes and special regimes.

**There is no rolling statutory deadline for a supplementary declaration.** Article 177 sets no number of days; changes during the year were included in the ordinary autumn campaign. The rule set keeps `supplementary.statutory_days = null` and an unconfirmed `statutory_rule = next_ordinary_campaign`. A supplementary declaration task therefore has:

- `internal_due_date`: the agency's review target, event date + 30 days by default (agency setting `tax.supplementary_declaration.internal_days`). It is an internal target only;
- `statutory_due_date`: empty unless the agency enters one. It is not computed from days, and the unconfirmed rule is not used yet.

Status wording follows the two dates separately. Past `internal_due_date` the task shows "Past internal target" (warning). Only a recorded `statutory_due_date` in the past shows "Legally overdue" (critical). A task with no statutory date is never labelled legally overdue, and nothing is ever derived from an internal target.

**Open questions (legal validation).** What applies to a change after 15 November (post-campaign changes)? Urgent transfers: is a declaration due before the next campaign? Corporate amendments after 15 January? From which date is a reassessment effective for the tax (effective reassessment dates)?

### 5.6 Ownership transfer during the year

**Legal basis** (product owner research; to be validated with the other rules):

| CGI article | Rule |
|---|---|
| 154 | IRF is owed for the whole year by the owner or possessor on 1 January |
| 157 | Extends article 154 to IPF on built property |
| 164 | IPF on undeveloped land is owed for the whole year by the qualifying holder on 1 January |
| 177 | A transfer triggers a supplementary declaration (§5.5) |
| 179 bis | As amended by the 2022 fiscal annex: the buyer (*cessionnaire*) and the notary are liable for the tax while the fiscal ownership transfer (*mutation*) is incomplete, and must send the transaction details to the DGI |

So the 1 January owner owes the whole year, and the buyer cannot assume that unpaid tax stays the seller's problem until the mutation is complete.

**Four parties on the dossier.** The dossier records them separately and never infers one from another:

| Field | French | Example after a July sale | Set by |
|---|---|---|---|
| `current_owner` | Propriétaire actuel | Buyer | Property ownership (follows the transfer) |
| `taxpayer_jan1` | Redevable au 1er janvier | Seller | Fixed when the dossier opens; never changes during the year |
| `registered_taxpayer` | Redevable inscrit au rôle | Seller, until the mutation is complete | Agency, from the DGI notice or mutation evidence |
| `funding_party` | Partie chargée du règlement | As agreed in the sale deed | Agency, from the deed (with the document attached); defaults to `taxpayer_jan1` |

**Rules:**

- The dossier's taxpayer does **not** change when ownership changes. The year stays with `taxpayer_jan1`; the buyer's own dossier starts on the next 1 January.
- The dossier also stores `mutation_status` (`not_started`, `filed`, `completed`), the completion date and evidence, and the notary.
- A transfer opens a supplementary declaration task (article 177) and a "Fiscal mutation pending" task until `mutation_status = completed`.
- While the mutation is incomplete, the dossier shows that the buyer and notary are also liable (article 179 bis), and unpaid amounts stay visible on both the seller's and the buyer's side.
- If the sale deed allocates the year's tax differently (for example pro rata from the sale date), the allocation is recorded as a contractual split between the parties with the deed attached. It changes who funds the payment, not who the tax authority treats as liable.
- Plans: the seller's plan keeps funding the year it owes unless `funding_party` is the buyer. If the agency's engagement with the seller ends at the sale, termination applies (§4.4) and the remaining obligation is listed in the handover statement. A buyer who gives the agency a tax engagement gets a plan from the next year.

## 6. Workflows

### 6.1 Annual cycle (reference §7)

| Step | Mechanism |
|---|---|
| 1. Open fiscal year; create dossiers for active tax engagements; carry forward arrears | River job `tax_fiscal_year_open` (manual trigger or periodic on the country's year start); emits `tax.fiscal_year.opened` |
| 2. Review fiscal data | Worklist; profile changes emit `tax.fiscal_profile.changed` → impact job |
| 3. Declarations: prepare, approve, file, archive | Domain state machine on `TaxDeclaration`; existing `tax.declaration.created/submitted/filed` |
| 4. Record assessments; compare with estimate and last year | Manual entry or PDF upload; emits `tax.assessment.recorded` (new); existing `tax.notice.received` retired |
| 5. Obligations from assessment and calendar; credits and arrears | Synchronous on assessment recording; existing `tax.installment.created` |
| 6. Fund: reserve and requests | Deduction runs inside payout/allocation transactions; River job `tax_funding_check` before each due date emits `tax.funding.shortfall_detected` (new) |
| 7. Pay through Payment Center | Disbursement `tax_authority`, funding `tax_reserve`; existing `tax.payment.recorded` on send |
| 8. Reconcile receipts and credits | Manual verification; emits `tax.receipt.verified` (new) |
| 9. Owner report and close | River job `tax_fiscal_year_close`; emits `tax.fiscal_year.closed` (new); statement generated |

**Timeline for fiscal year N (internal targets are defaults; the agency can change them).**

| When | Individual owners | Companies and legal entities |
|---|---|---|
| N−1, from 1 September | Fiscal review (target 1 September) | |
| N−1, October | Preparation (1 October); statutory window 1 October – 15 November; approval by 31 October; filing target 5 November | |
| N−1, December | | Review (1 December), preparation (15 December) |
| N, January | | Approval 10 days and filing 5 days before the 15 January deadline (DGE/DME: their own January deadline) |
| N, 15 March and 15 June | Instalments 1 and 2 | Instalments 1 and 2 (the only two) |
| N, 15 September and 15 December | Instalments 3 and 4 | |

The next fiscal year's dossier is created before the current year closes, so the N+1 review can start in September of N. Reminders go out at the agency's lead times (default 30, 15, 7 and 1 days before a deadline or target).

Daily River job `tax_obligation_calendar` replaces `MarkInstallmentsDue`: marks obligations due or overdue, raises reminders (`tax.installment.due`, `tax.installment.overdue` kept). It reads tenant, owner and asset from the dossier, which fixes the empty-event bug by construction. One River client per process: jobs register through the shared JobHost, like `installment_due_worker.go`.

### 6.2 Renter withholding at source (decided 2026-12-19, W6 and W7)

A renter that the law obliges to withhold (in Côte d'Ivoire: companies under any tax regime, embassies and international organisations; CGI art. 168 et seq., declared on form D-111/RL) keeps an instalment of the owner's tax on rental income ("acompte d'impôt sur revenu locatif") from the rent. The rate depends on the owner: 12% of the gross rent when the owner is an individual or an SCI letting its own property (SCI de location immobilière), 15% when the owner is a company, an individual enterprise or another kind of SCI. The renter pays it to the DGI itself. The agency never holds or remits that money: it shows the deduction on the rent notice, collects the renter's proof that the DGI was paid, chases missing proof, and turns verified proof into a credit against the owner's property tax. This replaces the earlier agency-withholds model (evaluator, remittance job), which is dropped.

**1. Country pack.** A catalog entry `withholding.rent_at_source`, versioned like the rates: `rate_bps_by_rate_category` keyed by the rate categories the taxpayer categories pay (`individual` 1200, `individual_enterprise` and `legal_entity` 1500; an owner whose rate category has no rate cannot be withheld on), `rate_category_by_subcategory` for a taxpayer subcategory that pays another rate than its category (Côte d'Ivoire: `sci_location`, an SCI letting its own property, pays `individual`), `base` `rent` (the rent alone, never charges, fees or penalties), `renter_types` (`company`, `association`, `government`: every renter that is not an individual; embassies and international organisations are entered as `government` renters, WH1), an optional `lease_types` filter (empty in Côte d'Ivoire: the obligation follows the renter, not the use of the premises), `labels` per language for the rent notice line, and `proofs`, the documents the renter must give (`payment_receipt`: the DGI payment receipt for the D-111/RL declaration; `withholding_certificate`: attestation de retenue à la source), each with labels, `declaration_form` (`D-111/RL`), shown on the request letter, and `credits_components`, the notice lines a verified withholding reduces (Côte d'Ivoire: `rate.irf` and `rate.ipf`, the taxes on income-producing property, whose combined rates are the withholding rates, 3% + 9% = 12% and 4% + 11% = 15%; never `rate.tvha` or penalties). A country without the entry offers no withholding. The existing `withholding.remittance` day (15th of the following month) stays as information for the renter.

**2. Lease opt-in.** `rental.leases` gets `withholding_from date` and `withholding_to date` (null `withholding_from`: no withholding). The agency sets it when creating or editing the lease, and the lease imports (lease, onboarding, legacy combo) take a `withholds_tax` column (yes/no, with an optional start date). It is refused unless the renter type is in the pack entry, and the lease type too when the pack sets that filter (`rental.lease.withholding_not_allowed`). The switch is offered, not assumed: an eligible renter does not always withhold in practice, and the agency confirms it. No `lease_type` import column is added: when an import does not give the lease type, it is derived from the unit's type (or the property's when the unit has none): `commercial`, `office`, `retail` and `warehouse` give `commercial`, everything else `residential`.

**3. Rent notice and payment.** For a period inside the opt-in dates, the rent invoice gets a line of the new kind `rent_withholding`: minus the sum, over the property's owners, of round-half-up(rent × ownership share × the owner's rate), on the rent line only, labelled from the pack with the rate ("Acompte IRL retenu à la source (15 %)"). A property whose owners have different rates gets one line per rate. The owner's category is read when the invoice is generated, so a later change of owner type applies from the next invoice. The invoice total, and so the amount due, is the net; a payment of the net settles it with the existing allocation. The rent notice shows the line as a deduction under the rent (a new bucket in the notice assembler, not mixed into charges). A renter who pays the gross anyway leaves a credit carried forward, as for any overpayment.

**4. Commission and owner.** Commission is on the full rent, withholding included (corrected 2026-12-20; it was on the money received). The `rent_withholding` line is rent settled for the owner without cash: it does not reduce the commissionable base (`CommissionableBase` and `SplitPayment` count the rent line at its gross amount), and the commission on the withheld part is taken from the cash received. Each owner is credited the net received for their share, less the commission on their gross share. Example: rent 500,000, company owner, commission 10%: the renter pays 425,000 and the DGI 75,000; commission 50,000; the owner is credited 375,000 and gets a tax credit of 75,000 once the proof is verified. The owner statement shows the gross rent, the withholding and the net, with the withholding's proof status.

**5. Proof tracking.** Each invoiced withholding is a row of `tax.withholdings` (lease, renter, property, owner, invoice, period, base, rate, amount). Rows are grouped into a **proof request** (`tax.withholding_proofs`) per lease and per owner tax instalment period: the months withheld since the previous instalment date are due by the owner's next instalment date, with one DGI receipt and one certificate for the period (WH2). That date comes from the owner's tax file for the property's taxable asset (2 dates for a company, 4 for an individual); without a tax file it comes from the year's calendar for the owner's taxpayer category. Documents are uploaded files attached to the proof request (`storage.files`, entity `tax_withholding_proof`), each tagged with the proof code it answers. The documents are read automatically (§6.4) and their amount is compared with the period's withholdings. Statuses: `expected` → `partial` (one document) → `received` (both) → `verified` (the agency checked amounts and DGI references) → `credited`; or `requested` when the date passed without both documents.

**6. Official request.** A daily River job (`tax_withholding_proof_check`) finds proof requests past their date without both documents, generates the official request letter (document type `notice`, template `tax_withholding_proof_request`, French and English, listing the months, amounts and missing documents) and sends it to the renter by email, then WhatsApp or SMS with a link (the payout notice pattern). It is sent once per proof request and records when and how. There are no reminders (WH3): after the request, the agency records what arrives and updates the status. The agency can also send the letter by hand, for example before the date.

**7. Credit to the owner.** A verified proof request creates a `tax.credits` row for each owner of the property, for their share of the withholding, against the `credits_components` lines of the owner's notice, (source `renter_withholding`, amount, months, evidence) on the owner's tax file of the year the rent belongs to. The credit reduces what remains to pay on that tax file, next instalments first; the tax files screen shows credits next to payments. Unverified withholdings never reduce anything.

**Individual renters (WH5).** An individual renter pays the full rent. Where a tax engagement is in place, the agency pays the owner's tax to the DGI from the owner's funds, on the schedule agreed with the owner (§4). The deduction plan of a property with both kinds of renter counts the expected withholding credits, so the agency does not fund the same tax twice.

**Screens.** Lease form and detail: the withholding switch and dates, offered only when allowed. Tax menu, new tab "Withholding": proof requests by due date and status, documents to upload or verify, official requests sent. Owner portal: the withholding and credit lines.

**Answered (2026-12-20).**

| ID | Question | Answer |
|---|---|---|
| WH1 | Which renters withhold? | Every renter that is not an individual: companies under any tax regime, associations, public bodies, embassies and international organisations. |
| WH2 | One certificate per month, per instalment period or per year? | Per instalment period: one DGI receipt and one certificate. |
| WH3 | Reminders after the official request? | None. One official request, then the agency updates the status as documents arrive. |
| WH4 | Is the credit applied automatically once verified? | Not answered; working assumption kept: yes, to the tax file of the year the rent belongs to. |
| WH5 | Does the agency withhold as an intermediary? | No. For individual renters the agency pays the DGI under the tax engagement, as agreed with the owner; company-type renters withhold and pay the DGI themselves. |
| WH6 | Which tax does the credit reduce? | The tax on rental income. Several taxes appear on a notice; the pack lists the lines the withholding stands for (`credits_components`). |

### 6.3 Events and streams

New event types must be added to the `tax-events` stream subjects (`configs/events/event_streams.json:483`) and the registrar: `tax.fiscal_year.opened`, `tax.fiscal_year.closed`, `tax.fiscal_profile.changed`, `tax.assessment.recorded`, `tax.funding.shortfall_detected`, `tax.funds.reserved`, `tax.receipt.verified`, `tax.impact.assessed`, `tax.funding_plan.proposed`, `tax.funding_plan.approved`, `tax.funding_plan.rejected`, `tax.funding_plan.terminated`, `tax.rule_set.published`. Reused: `tax.declaration.*`, `tax.installment.*`, `tax.payment.recorded`, `tax.legal_proceeding.*`, plus the rental, property, engagement and owner events in §5.1. Temporal is not used: it runs in production only, and these flows are state machines plus River jobs.

### 6.4 DGI documents read automatically (decided 2026-12-20)

The agency receives the DGI's documents on paper, as scans or as phone photos. It uploads them, one at a time on a tax file or many at once, and MAAGI reads them, proposes what to record, and applies it once a person confirms. This is the preferred way to load the 2026 history; the spreadsheet import (§8 step 8) stays for agencies that keep their records in a spreadsheet. The same pipeline reads the renters' withholding proofs (§6.2 part 5).

**1. Documents and what is read from them.** Reviewed from Côte d'Ivoire samples (a 2026 tax notice, a 2025 payment receipt, a 2026 DGI account statement). The examples show formats only.

| Document | Read | Used for |
|---|---|---|
| Tax notice (avis d'impôt foncier) | Notice serial number; article number (13 digits, starts with the tax year); issue month; tax year; regional directorate and assessment office; accounting post code and name (the tax payment centre, W4); owner name, taxpayer number (NCC), address, email; property commune, quartier, îlot, lot, section, parcelle, co-ownership, file number; one row per line: DGI nature code, nature, base, rate, amount; total | The assessment and its lines, the obligations (instalments by taxpayer category), the taxable asset's cadastral reference, the payment centre |
| Payment receipt (quittance de paiement, SIGICI) | Receipt number; date; accounting period; accounting post code and name; payer name and NCC; activity; payment mode (cash, bank, mobile money) with its references; amount; operation date; one row per notice paid: tax code (`IFON`), period, notice article number, amount | A payment allocated to each notice it lists; one payment may cover several notices and several owners (W11) |
| DGI account statement (fiche de compte) | Date; NCC; name; tax; one row per notice: article number, cadastral reference, accounting post, tax year, amount issued, amount under recovery, penalties, relief, abatements, transfers, amount paid, payment in progress, remaining | Reconciliation of each notice with what MAAGI holds: arrears, penalties, payments MAAGI does not know about (W13) |
| Withholding receipt and certificate (renter) | Receipt number; date; payer (renter) and NCC; amount; period; beneficiary (owner) where printed | Proof requests of §6.2, amount compared with the period's withholdings |

The article number is the key that links the three DGI documents: the receipt lists it per line and the account statement per row. The NCC links a document to the owner's fiscal profile, the cadastral reference to the taxable asset.

**What the samples change in the model.**

- **DGI nature codes.** A notice line carries the DGI's nature code and label (the sample: unbuilt land without income, 1% of the base), which is not one of the pack's components today. The pack gains a `dgi_codes` mapping from nature codes to components, and the components it is missing. A line whose code the pack does not map is kept with the DGI's label and flagged for the agency.
- **Accounting posts.** The notice and the receipt both print the accounting post code (three digits). The pack's accounting posts are matched by that code. An unknown post is kept as printed and reported, never invented into the pack.
- **Cadastral reference.** The notice prints section and parcelle separately; the account statement prints them as one reference. Both are normalised to one form on the taxable asset.
- **Instalments.** The notice states the individual calendar (four fractions, 15 March, June, September and December, CGI art. 179), which matches the pack calendar.

**2. Pipeline.** It reuses the shared OCR service (`internal/shared/infrastructure/ocr`): the PaddleOCR sidecar, asynchronous jobs, the result cache by file, and the extractor registry already used for cheques and receipts. Changes:

- New document types `tax_notice`, `tax_receipt`, `tax_account_statement`, `withholding_receipt`, `withholding_certificate`, each with a pure extractor function (raw lines in, typed result with a confidence per field out), unit-tested on text fixtures. The fixtures are synthetic; real documents are never committed.
- The sidecar returns each line's position as well as its text and confidence, so the extractors can rebuild tables (notice lines, receipt lines, account statement rows) from rows and columns.
- Scans come rotated (a phone or CamScanner capture of a landscape page) and over several pages: the sidecar straightens each page before reading, and a document's pages are read as one.
- A classifier picks the document type from the title text ("AVIS D'IMPÔT FONCIER", "QUITTANCE DE PAIEMENT", "FICHE DE COMPTE", the withholding titles). The agency can change it.
- Country-specific patterns (article number, NCC, titles, tax codes) come from the pack (`tax.documents`), not from code, so another country adds its formats as data plus, where the layout differs, an extractor.

**3. Batch intake.** The agency drops many files (PDF or photos). Each becomes an intake row (`tax.document_intakes`: file, detected type, status, extracted fields with confidences, proposed matches, result). Statuses: `processing` → `ready` (all required fields read and every match found) or `needs_review` → `applied`, or `rejected`; `duplicate` when the same notice (article number), receipt (receipt number) or statement (NCC and date) is already applied. The review screen shows the document beside the fields, highlights the fields read with low confidence and the matches it could not make, and lets the agency correct them. "Apply" records the result; "Apply all ready" applies every ready row of a batch. Nothing financial is recorded without a person applying it.

**4. What applying does.**

- **Notice:** creates or updates the assessment of the dossier for that owner, asset and year, with its lines, and the obligations; records the payment centre and keeps the file on the dossier as the evidence.
- **Receipt:** creates the payment and allocates it to each notice by article number, with the receipt as evidence. Rows whose notice is not in MAAGI stay unallocated and are reported.
- **Account statement:** one statement covers every fiscal year of the taxpayer (a sample lists twelve, 2015 to 2026, with arrears on the last four). A row for a year without a tax file proposes one (origin `import`) so arrears are carried; payments shown "in progress" (mobile money not yet confirmed by the operator) are not counted as paid. It stores a dated snapshot per notice and shows the differences with MAAGI (amount issued, paid, remaining, penalties, recovery action). It never overwrites recorded data; each difference is a task for the agency, and a missing payment can be recorded from it.
- **Withholding proofs:** attach to the proof request of that lease and period and move its status.

**5. Owner documents (W15).** Applied documents are on the dossier and, when the agency shares them, in the owner portal.

**6. The declaration form is an output.** The DGI declaration (Déclaration foncière, CGI art. 177, one per parcel) is produced from MAAGI data in P1.3, not read: owner identity (part A), addresses (B, C), the property (D), and for income-producing property the rows of part H from the leases, with the annual rent annualised when the lease covered part of the year (the form's note 5).

## 7. Screens

### 7.1 Agency: seven tabs under the existing Tax entry

A global fiscal-year selector on every tab. Existing routes `/property-tax/*` (`router/index.ts:1544-1664`) are replaced by tab routes; old paths redirect.

| Tab | Content | Replaces |
|---|---|---|
| Overview | KPIs (assessed, paid or credited, reserve, shortfall) and action queue (upcoming obligations, insufficient funds, missing assessments, declarations to review, unreconciled payments, impact notes, plans awaiting owner) | `PropertyTaxDashboardView.vue` |
| Tax dossiers | One row per dossier; detail shows profile, estimate vs assessment, obligations, reserve, impact history, documents | `OwnerTaxSummaryView.vue`, accounts list |
| Declarations | Prepare, approve, file, evidence; supplementary flags | `TaxDeclarationsView.vue`, `AmendingDeclarationsView.vue` |
| Assessments | Notices, adjustments, disputes | Notice stubs, `LegalProceedingsView.vue` |
| Withholding | Monthly expected, retained, remitted, credited | new |
| Funding & payments | Plans (status, versions, sign-off), reserves, funding requests, link to Payment Center | `TaxPaymentsView.vue` |
| Reports | Owner annual tax statements, archives | `TaxReportsView.vue` |

Payment execution stays in the Payment Center. The owner detail page keeps a Tax section linking to dossiers and the plan.

### 7.2 Owner portal Tax Center

`/owner/tax-center` (`router/index.ts:2522`, `OwnerTaxCenterView.vue`): dossiers per year (assessed, paid or credited, reserve, balance), plan approval card (view the proposal and the impact note that triggered it, approve or reject), plan history, funding requests, annual statement and documents. Realtime updates via the existing SSE/WS channel.

### 7.3 Permissions

| Slug | Grants | Roles (proposal) |
|---|---|---|
| `tax:view` (exists) | Read all tax screens | As today (`financial-access-matrix.md`) |
| `tax:manage` (new) | Create/update profiles, dossiers, declarations, assessments, disputes | Agency owner, admin, finance manager |
| `tax:plan_propose` (new) | Draft and propose funding plans | Same as `tax:manage` plus agency manager |
| Owner portal | Approve or reject own plans; read own dossiers | Property owner, own data only |
| `disbursements:*` (exists) | Pay the tax authority | Unchanged |

## 8. Migration from today's data

1. Fix the installment job lookup first (§2) so no more empty events are produced; audit existing expenses with no owner created from `tax.installment.due`.
2. `property_tax_accounts` become `TaxpayerProfile` in place (same ids).
3. For each imported declaration (owner, property, year): create the taxable asset (one per property by default), the fiscal year and the dossier; set `dossier_id` on the declaration.
4. Imported quarterly installments become obligations with source `import` (no assessment record); a placeholder assessment is created with the imported total and flagged `imported, not verified`.
5. Imported monthly payments become `TaxPaymentAllocation` rows with source `import` and no disbursement link. They reduce outstanding but are flagged until a receipt is verified.
6. Management periods become engagement history where an engagement exists; otherwise they stay as is.
7. Old `tax.tax_accounts`, `tax.property_assessments`, `tax.tax_exemptions` are frozen read-only, exported for audit, then dropped in a later release once counts are confirmed (check row counts per tenant first).
8. The `tax_records` import is re-pointed to write dossiers directly. Re-import is the preferred correction path over backfill scripts.

No history is deleted: every migrated row keeps its original id and an `origin` column.

## 9. Open questions

Each open question has an ID so it can be answered by reference (for example "W3: from the DGI portal"). Decided questions are listed after them.

### 9.1 Still open

**From the reference workshop.** Answered by the product owner on 2026-12-19; the answers and what they change are in §9.2.

**From the impact engine (requirement b).**

| ID | Question |
|---|---|
| I1 | What evidence makes a vacancy count, and from which month? |
| I2 | Should impact notes be shown to owners automatically, or only with a plan proposal? |

**From the declaration workflow.**

| ID | Question |
|---|---|
| D1 | The agency files on the owner's behalf. Does the owner see (or approve) a declaration before it is filed, or is "awaiting approval" an agency-only check? |

**From the declaration calendar.**

| ID | Question |
|---|---|
| C1 | How are changes after 15 November, urgent ownership transfers, corporate amendments and effective reassessment dates handled (§5.5)? |
| C2 | Should a supplementary declaration carry a statutory date taken from the next ordinary campaign (stored as `next_ordinary_campaign`, unconfirmed)? |

**Assumptions made in P0.1 (confirm or correct).**

| ID | Assumption |
|---|---|
| A1 | Large and medium enterprises (DGE/DME) pay in 2 × 50%, like companies. |
| A2 | Agency internal targets exist only for individuals and companies; DGE/DME and individual enterprises use the company targets. |
| A3 | The 2025 IRF and IPF rates are the 2026 values carried back. |

**Legal validation.** A CI tax specialist must confirm every rate, base, calendar and fee rule before a rule set is marked verified. MAAGI records who verified it and when.

### 9.2 Decided

| Topic | Decision | Section |
|---|---|---|
| W1 Tax engagement scope | All of it: declarations, assessment checks, payments, disputes, withholding and reporting. | §3, §6 |
| W3 Obtaining notices | The agency gets the notice from the DGI on the owner's behalf, or from the owner. | §6.1 |
| W4 Identification | The NCC and the cadastral reference; the notice also shows the tax payment centre, which the notice record must capture (follow-up). | §3.2, P0.2 |
| W5 Notice scope | One notice per taxable asset (as modelled: one tax file per asset). | §3 |
| W6 Withholding | A company renter withholds part of the rent alone (not charges or fees) and pays it to the DGI itself; corrected in v0.22: 12% for an individual owner, 15% for a company owner, and embassies and international organisations withhold too. The rates and conditions are country pack data. The agency does not withhold. Replaces the agency-side model of §6.2. | §6.2, P1.1 |
| W7 Withholding credits | The renter gives the agency proof: the DGI payment receipt and the withholding certificate. Missing proof by the owner's tax instalment date (2 dates for a company owner, 4 for an individual) triggers an official request to the renter. A withheld amount becomes a credit against the owner's tax once its certificate is in. | §6.2, P1.1 |
| W8 Funding requests | Once a year with the owner's sign-off; the instalment schedule depends on the owner. | §4 |
| W9 Reserve from rent | Case by case, as the owner decides (the plan's frequency). | §4.1 |
| W10 Agency advances | Yes: the agency may pay the tax on the owner's behalf (owner advance framework). | P0.4 |
| W11 Grouped payments | One payment to the DGI can cover several owners; it is allocated to their tax files. | P0.4 |
| W12 Receipts | Per taxable asset. | P0.4 |
| W13 Arrears | The DGI account statement ("fiche de compte") lists the yearly payments and the arrears. An owner may agree an arrears deferral plan with the DGI: due within 6 months, renewable once; the platform records the plan and recalculates the instalments. | P1.x |
| W14 Disputes | Handled by the agency. | P1.x |
| W15 Owner documents | Tax notices, declarations, payment receipts, tax status certificates (attestation de situation fiscale) and similar. | §7.2 |
| W16 Engagement end | Open obligations transfer only with the owner's agreement. | §5.6 |
| Withholding and commission | The agency's commission is on the full rent (100%), withholding included (corrected 2026-12-20; first answer was the money received). | P1.1 |
| Fiscal year | 2026 is the current fiscal year: its historical data is loaded, and 2027 is being prepared. | §8 |
| Owner sign-off | Portal approval is enough; owners without portal access approve through an SMS or WhatsApp link. | §4.2 |
| Tolerance | None. Any amount change needs owner re-approval; the agency is notified to request it. | §4 |
| Order of deductions | The tax set-aside comes before advance recovery. | §4.3 |
| Year-end surplus | Released to the owner. | §4.4 |
| Owner refusal | The agency negotiates, then continues with an approved plan or ends the tax engagement. | §4.4 |
| Separate bank account | No. | §4 |
| Supplementary declaration events | Property changes (status, primary or secondary ownership) and lease changes, per CGI article 177. Internal target 30 days by default (agency setting); statutory deadline kept separately. | §5.5 |
| Mid-year rent change | Affects next year's tax only. | §5.3 |
| Ownership transfer | The 1 January owner owes the whole year; the buyer and notary are also liable until the mutation completes. | §5.6 |
| Fee scale | Decree 2024-1115 article 9, calculated per slice; the scale is a cap, the agency may discount or waive. | §5.4 |
| Calendar | Confirmed by the DGI communiqué of 27 October 2023: individuals declare 1 October – 15 November of N−1; companies on 15 January; DGE/DME on 10, 15 or 20 January by sector; instalments 4 × 25% for individuals, 2 × 50% for individual enterprises and companies; no rolling statutory deadline for a supplementary declaration. | §5.5, §6.1 |
| Individual enterprise rates | 4% IRF and 11% IPF, like companies. | §3.0 |
| TVHA | 2% on rental value in 2025; 0.2% on market value from 2026 (2026 fiscal annex), for all classifications. | §3.1 |
| Who files | The agency prepares and files every declaration on the owner's behalf. | §6.1, §10 P1.3 |
| Yearly review (W2) | Every property gets a fiscal review each year. An individual owner's property with no change needs no filing: the review outcome is "No filing required". Companies and legal entities file every year. | §5.5, §10 P1.3 |
| Increment order | Confirmed as in §10: P0.2 (fiscal year, dossiers, assessments, obligations) next; the declaration workflow stays in P1.3, which builds on the dossiers. | §10 |
| Country abstraction | Every country rule lives in the country pack; the code knows only generic shapes (§3.2). Done as P0.2b, before P0.3 step 3. | §3.2, §10 |
| Notice amounts | Stored as one line per tax (`tax.tax_notice_lines`), not as a JSON map, so they can be queried and reported. | §3.2 |
| Classification | Pre-filled from the owner type (joint tenancy counts as a company); the agency changes it where needed. It only feeds estimates and never blocks saving; the DGI notice is final. | §3.0 |
| Spread of an estimate (2026-12-22) | A `spread_estimate` plan uses the recorded notice once there is one (confirmed). | §4.1, P0.3 |
| Calendar of deductions (2026-12-22) | Calendar months and a calendar fiscal year (confirmed). | §4.3, P0.3 |
| Past expense payments (2026-12-22) | Past instalments paid through owner expenses are copied as payment rows in production (accepted). | P0.4a |
| DGI payments on the owners' behalf (2026-12-22) | A payment to the DGI is always made on the owners' behalf: a new Payment Center payment to the tax authority must name the instalments it pays. | P0.4b |
| DGI accounting posts (2026-12-22) | Not published by the DGI; they are learnt from notices (the pack's list grows from them). | §3.2, P0.4 |

## 10. Increments

| # | Increment | Content | Size |
|---|---|---|---|
| P0.0 | Fix and freeze | Fix the installment job lookup (`consolidated_tax_installments.go:163`); add `tax:manage` and split writes; remove FE mock screens and `/property-taxes/*` calls | Small |
| P0.1 | Fiscal profiles + rule sets | TaxpayerProfile reshape, PropertyFiscalProfile, TaxableAsset; versioned rule sets with verification status in the country pack | Medium |
| P0.2 | Dossiers, assessments, obligations | FiscalYear, AnnualTaxDossier, assessments, obligation calendar job; migration §8 steps 2-5; Tax dossiers and Assessments tabs | Medium |
| P0.2b | **Country pack abstraction** | §3.2: taxes as rule-set components with notice lines (`tax.tax_notice_lines`, fixed columns dropped); taxpayer categories, subcategories and their mappings as a versioned pack entry; authority name, identifier label and tax centres from the pack, neutral `authority_*` fields; currency from the country; per-country merge migration and a guard test over every country; old record form's jurisdiction bug | Medium |
| P0.2c | **Classification, valuation, four amounts** | §3.3: `other` component; occupancy and land regime on the fiscal profile (proposed from leases, confirmed by the agency), structured exemptions; catalog entries per classification and the five base kinds; `EstimateTax` per classification and per unit for mixed property; estimated, assessed, outstanding and disputed per tax file and line. Rates verified against the 2026 fiscal annex | Large |
| P0.3 | **Deduction plan + tax reserve** | Funding plan versions and owner sign-off (portal, or SMS/WhatsApp link with one-time code); owner `tax_reserve` ledger bucket; `tax_reserved` in the funds read model; statement lines; funding requests | Large |
| P0.2d | **Notices as printed** | A notice entered as the DGI prints it: one line per DGI nature code (code, nature, base, rate, amount) and the article number; the pack maps known codes to its components, an unmapped code is kept with the DGI's label and flagged; a notice recorded by its total alone (migration), flagged until its lines are entered. See "Managing the year's tax status" | Small |
| P0.4 | Payment Center integration | `tax_reserve` funding source, allocation to obligations, receipts; retire `tax.installment.due` → expense. Designed below (P0.4a to P0.4f) | Medium |
| P0.5 | **Tax status register** | Per-property register for a fiscal year with totals per accounting post and export; observations as tasks with an owner and a status. A DGI account statement recorded without its file counts as a missing document and opens a task (closed by `tax.account_statement.file_attached`); a statement's differences are closed only once its file is attached. See "Managing the year's tax status" | Medium |
| P1.0 | DGI documents read automatically (§6.4) | DOC-a: OCR sidecar returns line positions; document classifier; tax notice extractor; upload on the tax file with review and apply. DOC-b: payment receipt and DGI account statement extractors, matching by article number, reconciliation. DOC-c: batch intake queue and review screen, 2026 history through it. DOC-d: withholding receipt and certificate extraction for WH-c | Large |
| P1.1 | Renter withholding at source (§6.2), promoted to now | WH-a: pack entry, lease opt-in (form, PATCH, the three imports; lease type derived from the unit type). WH-b: `rent_withholding` invoice line, rent notice deduction, commission on the full rent taken from the cash received. WH-c: `tax.withholdings` and proof requests with due dates from the owner's instalments, document upload and verification, Withholding tab. WH-d: daily check, one official request letter and its sending, `tax.credits` applied to the owner's tax file | Large |
| P1.2 | **Impact engine v1** | Consumers for rent amendment, renewal, activation, termination, move-in/out, engagement start/end, assessment recorded; River recompute job; impact notes; plan change proposals | Medium |
| P1.3 | Declarations, fees, owner reports | Declaration workflow: one declaration per parcel (IRF, IPF and TVHA together), kinds `initial`, `annual`, `supplementary`, review outcome `annual_review_only`, statuses fiscal_review_scheduled → declaration_required or no_filing_required → in_preparation → awaiting_approval → ready_for_submission → submitted → acknowledged, with effective date, discovery date, target fiscal year, statutory deadline, internal target, submission and acknowledgement; internal targets and reminders from the rule set's internal calendar; fee scale on engagements and the forgone fees report in the agency's workflow; owner annual statement; owner portal Tax Center v2 | Medium |
| P2.1 | Impact engine v2 | Change of use, owner-occupation, ownership transfer (four parties, mutation tracking), renovation, rate-change bulk recompute; property event type alignment | Medium |
| P2.2 | Disputes and exemptions | TaxDispute, relief, exemptions on fiscal profiles | Medium |
| P2.3 | DGI integration | Provider interface; manual stays fully functional | External dependency |
| P2.4 | Retire old model | Drop `tax.tax_accounts`, `tax.property_assessments`, `tax.tax_exemptions` after export; with them go the old module's XOF defaults for an empty currency (repository helpers `money`, `pgCurrency`, `moneyJSON` and the column defaults), deferred from P0.2b | Small |

### P0.4 design: paying the tax from the reserve (designed 2026-12-21)

The agency pays the DGI for its owners through the Payment Center. The money comes from each owner's tax reserve (P0.3), and the payment is allocated to the instalments of each tax file. W10 (the agency may advance a shortfall), W11 (one payment covers several owners) and W12 (receipts per taxable asset) are decided (§9.2). Nothing is charged to an owner before the agency pays (0.13): the instalment stays on the tax file until a payment is allocated to it.

**What exists today.**

- A Payment Center disbursement can already have `payee_type = tax_authority` (`financial/domain/disbursement.go:19`). Its steps are draft → awaiting signature → sent → paid (`request_signature`, `mark_deposited`, `confirm`), through `PATCH /disbursements/{id}`. A vendor payment names the bills it pays (`bill_ids`), locks them at creation and pays them when it is sent (`disbursement_bills.go`). P0.4 follows the same pattern with instalments.
- Owner payout batches split each row into a part from the owner's funds and an agency advance. The advance is an ordinary advance request approved by the agency owner (`financial:advance_approve`, policy threshold), and the disbursement cannot be sent while its advance waits (`disbursement_service.go:791`). P0.4 reuses this for a shortfall.
- The reserve primitive posts set-asides and releases only (`OwnerTaxReserveService`), each tied to a plan version. There is no way to take money out of the reserve to pay someone.
- Gaps found, fixed in P0.4a: a sent `tax_authority` disbursement writes a transaction with category `tax_payment`, which the ledger projector does not know (`ledger_projector_derive.go:57`): no ledger legs are posted, so the agency's cash never goes down. This concerns only Payment Center payments to the tax authority, which no tenant has used on dev (checked 2026-12-21); tax paid as an owner expense is posted as a vendor payment and reaches the ledger. Its funding source reads `tax_withheld` (`disbursement_funding.go:43`), a leftover of the dropped agency-withholds model. The payment form gives the tax authority a new random id on every payment (`RecordDisbursementModal.vue:615`), so payments to the DGI cannot be grouped by payee. The old reverse path adds the expense amount to the instalment on each `expense.paid` delivery (`consolidated_tax_installments.go:92`), so a redelivered event pays it twice, although the handler says it is idempotent.

**Flow.**

```mermaid
flowchart LR
  A["Instalments due (tax files)"] --> B["Pay tax dialog: pick instalments, split per owner"]
  B --> C["Draft disbursement to the DGI post, with allocations"]
  C --> D{"Reserve covers the owner share?"}
  D -- yes --> E["From reserve"]
  D -- no --> F["Advance request, agency owner approves"]
  E --> G["Awaiting signature"]
  F --> G
  G --> H["Sent: reserve legs posted, instalments paid"]
  H --> I["DGI receipt recorded per tax file"]
  I --> J["Owner statement line and portal document"]
```

1. **Due list.** `GET /tax/obligations` (exists) gains per row the owner's reserve, what is already planned from it, and a proposed split (`from_reserve`, `shortfall`). The list filters by due date, accounting post and owner.
2. **Pay tax.** In the Payment Center, "Pay tax" opens a dialog over that list. The agency ticks instalments (default: due within 30 days, oldest first). The dialog groups them by accounting post, because the DGI pays out receipts per post (W4); one post gives one disbursement.
3. **Draft.** `POST /disbursements` (exists) with `payee_type = tax_authority`, the post as payee, and `tax_allocations: [{obligation_id, from_reserve, advance}]`. `tax_allocations` is refused for any other payee, as `bill_ids` is for non-vendors. The amount must equal the sum of the allocations. In one transaction the server locks the instalments and each owner's account, checks that no allocation exceeds what the instalment still owes (after other open drafts) and that `from_reserve` does not exceed the owner's reserve less other open drafts, then saves the disbursement and its allocations. The payee id is derived from the tenant and the post code of the pack (`tax.authority` accounting posts), so all payments to one post share a payee.
4. **Approval.** Unchanged: `disbursements:prepare` drafts, `financial:update` moves the steps. An allocation with an advance creates an advance request (step "Shortfall" below); the disbursement waits for it, as a batch row does.
5. **Sent.** `mark_deposited` (with the bank or mobile money reference) posts the money and marks each instalment paid or partial, in the same transaction. The instalment counts as paid when the money leaves, like a vendor bill; the receipt is tracked apart (step 7).
6. **Cancelled or failed** before sending: the allocations are released and the instalments are free again. A sent payment cannot be cancelled (existing rule); a reversal is deferred.
7. **Receipt per taxable asset (W12).** Each allocation carries the DGI receipt: number, date, the file. `confirm` on the disbursement still asks for a document or reference (exists); the per-file receipt is recorded with `PATCH /tax/payment-allocations/{id}`, action `record_receipt` (one file may be linked to several allocations when the DGI lists several notices on one receipt), then `verify_receipt`. A tax file shows "Paid, receipt missing" until then. P1.0 DOC-b later fills the receipt from the scan, matching rows by notice article number.
8. **Owner side.** The owner statement gets one line per allocation, "Property tax paid to the DGI: instalment 2/4 2026, {asset}", purpose `paid_on_owner_behalf`, and the reserve summary (opening, set aside, paid, released, closing). The verified receipt is shared to the owner portal Tax Center (W15).

**Grouped payment (W11).** One disbursement, one outgoing transfer, many allocations. Each allocation names one instalment of one tax file, so one owner, and draws only on that owner's reserve. Two owners never fund each other: the per-owner check runs under the owner account lock, and the ledger posts one leg per allocation.

**Shortfall: the reserve holds less than the owner's share.** Options:

- (a) Pay the reserve part only; the instalment stays partial and the rest waits for funds or the owner.
- (b) Pay the reserve part plus an owner advance for the rest (W10), recovered from later rent by the existing advance recovery (after the tax set-aside, decided order).
- (c) Wait until the reserve is enough.

**Recommended:** follow the plan's `shortfall_rule`, which the owner signed. `advance`: the dialog proposes (b) and creates the advance request with the allocation (`advance_reason = tax_payment`, linked to the allocation); it is approved like any advance and posts nothing until the payment is sent. `carry_forward`, `request_funds`, `owner_pays`: the dialog proposes (a), and the agency may still add an advance, which then needs approval as today. Never (c) by default: DGI late penalties cost the owner more than an advance, and the instalment date is fixed. With no plan, (a) is proposed. The advance uses the agency's default advance terms; it is funded by the agency (trust funding stays off unless the agency allows it).

**Ledger postings.** One ledger transaction per sent disbursement, id derived from the disbursement (`IDFromName("tax_payment:" + disbursement id)`), so a replay posts nothing.

| Leg | Account | Bucket | Amount | Category | Source |
|---|---|---|---|---|---|
| one per allocation, reserve part | owner | `tax_reserve` | − from reserve | `owner_tax_reserve_payment` (new) | `owner_tax_reserve_payment`, allocation id |
| one | agency client cash | none | − sum of the reserve parts | `tax_payment` | `agency_tax_payment`, disbursement id |

The advance part posts as advances post today, per the agency's advance funding: from the agency's own money (the default) nothing moves in the client account until rent recovers it; with trust funding allowed it is an `owner_advance_disbursement` posting. The owner leg lowers the reserve and the owner balance together; available funds do not move, because the money was already out of them. `OwnerTaxReserveService` gains `PayFromReserve` (no plan version required, an allocation instead), refused with `tax_reserve_insufficient` as a release is. The projector learns `tax_payment` for a tax authority payment without allocations (the agency's own tax, agency cash leg only), which closes the gap above. The funds read model counts open drafts' `from_reserve` as committed, like `in_progress` for payouts. The plan's records get a new kind `payment` in `tax.funding_plan_set_asides`, so what a plan holds is set-asides less releases less payments, and a year-close release no longer counts money already paid. The spread methods subtract credits and amounts paid by advance or by the owner from what is left to set aside.

**Idempotency and integrity.** Allocations are unique per disbursement and instalment. The instalment's `paid_amount` is recomputed from its sent allocations (plus legacy payments) instead of incremented, which also fixes the double-count of the old reverse path. Instalments and owner accounts are locked in a fixed order (instalment id, then owner account id) to avoid deadlocks between two people drafting at once.

**Tenant isolation.** The new table has `tenant_id`, row-level security with `app.current_tenant()` and `FORCE ROW LEVEL SECURITY`. The financial module reaches the tax module only through a port it owns (`TaxPaymentAllocator`), implemented in bootstrap over the tax service, like `TaxSetAsideCalculator`; both run in the same tenant transaction. No cross-tenant read is needed, so no new SECURITY DEFINER function.

**API.** No new verbs, snake_case, existing endpoints first.

| Endpoint | Change |
|---|---|
| `GET /tax/obligations` | Adds `reserve_available`, `reserve_committed`, `proposed_from_reserve`, `shortfall`, `accounting_post`, `allocated_amount`; filter `accounting_post` |
| `POST /disbursements` | Adds `tax_allocations` for `payee_type = tax_authority`; funding source `tax_reserve` |
| `GET /disbursements/{id}` | Adds `tax_allocations` (owner, tax file, instalment, from reserve, advance, receipt status) |
| `PATCH /disbursements/{id}` | Unchanged actions; `mark_deposited` posts the allocations, `cancel` and `fail` release them |
| `GET /tax/dossiers/{id}` | Adds `payments` (allocations with receipt) |
| `PATCH /tax/payment-allocations/{id}` (new) | `action: record_receipt` (`receipt_number`, `receipt_date`, `document_id`) or `verify_receipt` |

Errors are codes (`tax.payment.obligation_overallocated`, `tax.payment.reserve_insufficient`, `tax.payment.currency_mismatch`, `tax.payment.mixed_posts`); the screens word them. The OpenAPI spec is updated with each increment.

**Events.** `tax.payment.recorded` (bound to `tax-events` today) is raised per tax file when a payment is sent; the tax file and the owner portal refresh through the existing SSE channel. `tax.receipt.verified` (§6.3) is new and must be added to the `tax-events` stream subjects and the registrar. `disbursement.paid` is unchanged.

**Data model.**

- New `tax.tax_payment_allocations`: tenant, disbursement, tax file, instalment, owner, taxable asset, plan (when a plan covers the asset), amount, `from_reserve`, `advance_amount`, advance id, currency, status (`planned`, `sent`, `released`), ledger transaction, receipt number, date, document, receipt status (`missing`, `received`, `verified`) with who and when, source (`payment_center`, `import`, `document`). §3 planned to evolve `tax.tax_payments` instead; that table is tied to the old record model (one property per payment, `property_id` required, and the record payment path stores the owner id there when it has no property, `consolidated_tax_payments.go:41`), so it is migrated into the new table with source `import` (§8 step 5) and later dropped with the old model (P2.4).
- `tax.funding_plan_set_asides.kind` gains `payment`.
- Financial: funding source `tax_reserve`, ledger category `owner_tax_reserve_payment`, disbursement `source_type = tax_payment`; no new column on `financial.disbursement`.

**Screens.** Payment Center: "Pay tax" action and dialog (instalments by post, per-owner reserve, split, shortfall and advance), allocations in the disbursement drawer, the tax reserve column on Funds (exists). Tax file: Payments section with each allocation, its receipt and the receipt actions; instalment badges paid, partial, receipt missing. Tax Overview action queue: instalments due within 30 days, receipts missing. Owner statement and owner portal: the paid lines, the reserve summary, the receipts.

**Retiring `tax.installment.due` → expense.** Instalments without a tax file still go through the daily sweep, which drafts an owner property-tax expense (`TaxInstallmentDueExpenseHandler`), and `expense.paid` marks them paid (`ExpensePaidTaxHandler`). Plan:

1. Audit per tenant, read only: instalments without a tax file by status, and expenses with source `tax` by status (draft, awaiting approval, approved unpaid, paid), including those with no owner (§8 step 1).
2. Give those instalments a tax file: link the imported declarations, instalments and payments (§8 steps 3 to 5) and re-point the `tax_records` import to tax files. Re-import is the preferred correction path.
3. Unregister the expense handler and make the sweep function return nothing (a new version of `tax.list_pending_installments_due_within`, migration_role-runnable, SECURITY DEFINER inventory updated). This must ship before the obligation calendar job (§6.1) raises `tax.installment.due` for tax-file instalments, or those would draft owner expenses.
4. Open legacy tax expenses are listed for the agency: drafts and those awaiting approval are rejected by the agency and the instalment is paid through P0.4; approved ones (already charged to the owner) are paid the old way.
5. Keep `ExpensePaidTaxHandler` until no open tax expense remains in any tenant, then remove it. The event type `tax.installment.due` stays, for reminders.

**Deferred.** Reading DGI receipts automatically (P1.0 DOC-b). Funding requests to the owner (`request_funds`) and owner notification of a shortfall. Reversal or refund of a sent payment, and overpayment credits. Penalty and arrears deferral plans (W13). DGI payment by API (P2.3). Deductions at frequencies other than monthly.

**P0.4 decisions (product owner, 2026-12-22).**

| ID | Question | Answer |
|---|---|---|
| PC1 | When the plan's shortfall rule is not `advance`, should the agency still be offered an advance at payment time? | Yes. The agency may advance the shortfall when it pays (P0.4c), whatever the plan's shortfall rule. |
| PC2 | Does the DGI accept a partial payment of an instalment? | Yes. An allocation may pay part of an instalment. |
| PC3 | Tax advances: same terms as other advances, or their own? | Same terms as other advances (the owner advance framework). |
| PC4 | Is the DGI receipt enough proof, or should MAAGI issue its own confirmation? | The DGI receipt is the minimum, and the official proof. A payment without it shows "receipt missing" (P0.4d). MAAGI issues no confirmation of its own for now. |
| PC5 | Can one payment cover several accounting posts? | No. Payments are not digital yet: the agency goes to each post in person, so it is one payment per post (as built). |
| PC6 | Allocation order? | By due date, arrears included, because an arrear can be deferred by agreement with the tax office. Arrears stay ticked by default and the agency can untick them. A recorded deferral (W13) is a later step. |
| PC7 | Should the owner be told when their tax is paid? | Yes, with the receipt when it is in (P0.4d). |

**Scope of a plan (product owner, 2026-12-22).** A plan belongs to an engagement: the agency may manage the taxes of some of an owner's properties and not of others, so only the properties of an engagement with tax management are covered. This is the model built in P0.3 (one plan per owner and engagement; decision (1) of the P0.3 part B status block is confirmed).

**Increments.**

| # | Content | Size |
|---|---|---|
| P0.4a | Ledger groundwork and fixes: `owner_tax_reserve_payment` and `PayFromReserve`; `tax_payment` projected for tax authority payments; funding source `tax_reserve` (no more `tax_withheld`); a stable payee per accounting post; instalment `paid_amount` recomputed, not incremented; plan records kind `payment` | Small |
| P0.4b | Allocations: `tax.tax_payment_allocations`, `tax_allocations` on `POST /disbursements` with the locks and checks, posting on send, release on cancel or fail; `GET /tax/obligations` funding fields; Pay tax dialog; allocations in the drawer and on the tax file | Medium |
| P0.4c | Shortfall: advance per allocation through the existing advance request and approval (allowed whatever the plan's shortfall rule, same terms as other advances: PC1, PC3), send blocked while it waits; spread methods subtract advances and credits | Small |
| P0.4d | Receipts and owner side: `record_receipt` and `verify_receipt` (the DGI receipt is the required proof: PC4), `tax.receipt.verified` bound to its stream, owner statement lines and reserve summary, receipts in the owner portal, and a message to the owner when the tax is paid, with the receipt once it is in (PC7) | Small |
| P0.4e | Retire the old path: audit, tax files for legacy instalments, `tax_records` import re-pointed, handler unregistered and sweep emptied, legacy expenses listed, reverse handler removed when none is open | Small |
| P0.4g | Catch-up schedule: after a missed instalment, what is owed (arrears included, those under an agreed payment plan excluded) is spread evenly over the coming due dates, computed on read; arrears payment plans agreed with the tax office (dates, amounts, reference, document); shown on the tax file, pre-filled in Pay tax, and followed by the spread set-aside methods | Medium |
| P0.4f | The DGI account statement recorded by hand, per taxpayer and date (rows by article number: year, post, amount issued, prosecution, relief, paid, remaining), which creates past years' arrears and gives the migration opening position, differences listed for the agency. Payments outside the Payment Center: a payment the owner made directly to the DGI, recorded on the tax file with its receipt (no cash moves), and the migration opening position (paid to date at a date, source `migration`, existing tax expenses of the year linked) | Small |

### P0.4f design: payments outside the Payment Center and the DGI account statement (for review, 2026-12-22)

P0.4f brings into MAAGI what was paid, owed or assessed outside the Payment Center, so every tax file shows the DGI's position: payments the owner made directly, past years' arrears, penalties and relief, and the paid-to-date of the migration. No cash moves in MAAGI for any of it, so nothing here posts to the ledger.

**Every way a tax file gets paid.** P0.4f adds the last three rows; all of them write to the same tax file, so the remaining amount, the catch-up (P0.4g), the register (P0.5) and the statement matching below read one source.

| Who pays the DGI | How it reaches the tax file | Cash in MAAGI | Proof | Increment |
|---|---|---|---|---|
| The agency, on the owner's behalf, from the tax reserve | Payment Center, Pay tax: allocations to instalments, posted on send | Agency cash out, owner reserve down | DGI receipt per tax file | P0.4b (shipped), receipts P0.4d |
| The agency, advancing a shortfall | Same payment, part as an advance recovered from rent | Agency cash out, owner advance | DGI receipt | P0.4c |
| The agency, already paid at the post but never entered | Payment Center, Pay tax, created and marked deposited with the date of the post's receipt, so the ledger shows it | As above | DGI receipt | P0.4b (no new code; how-to in the guide) |
| The agency, in the past, as an owner expense (before P0.4b) | Copied as payments by the P0.4a migration | Already posted as the expense | The expense's document | P0.4a (done) |
| A company renter that withholds the owner's tax from the rent and pays it to the DGI | Withholding proof verified, then a tax credit against the components it stands for | None (the renter pays) | The renter's DGI receipt and certificate | WH-c and WH-d (shipped) |
| The owner, directly | "Record a payment by the owner" on the tax file | None | DGI receipt (counts at once, "receipt missing" until then, F6) | P0.4f |
| Unknown, before MAAGI (migration) | "Paid to date" on the tax file | None | To confirm with a statement | P0.4f |
| As the DGI books it | The account statement: the difference to MAAGI as an opening payment, or a difference to follow up | None | The statement | P0.4f |

The account statement is the check on all the others: MAAGI's side of the comparison (step 4) is everything above for that file, agency payments, renter withholding credits, owner payments and earlier opening payments included.

| Entry | Who | Writes | Proof |
|---|---|---|---|
| DGI account statement | Agency, per taxpayer, about once a year | Past-year tax files and their arrears, penalties, relief, opening payments, differences | The statement file |
| Payment by the owner | Agency, on a tax file | A payment, source `owner_direct`, applied to instalments | The DGI receipt (PC4); without it the payment shows "receipt missing" |
| Paid to date | Agency, on a tax file, during migration when no statement is at hand | A payment, source `migration`, dated | None; marked "to confirm with a statement" |

#### 1. The DGI account statement

**Record.** New tables (forced row-level security on `app.current_tenant()`, grants to `app_user` and `app_readonly`):

- `tax.dgi_account_statements`: id, tenant, taxpayer profile (`tax.property_tax_accounts`), owner, the taxpayer account number as printed (NCC), the statement's date and time, the tax ("Impôt Foncier"), the file (files module), status `draft` or `recorded`, the total row as printed, created and recorded by and when.
- `tax.dgi_account_statement_rows`: statement, position (the "Ordre" column), article number (the notice number), cadastral reference, accounting post number and name, fiscal year, amount issued, amount under enforcement, penalties, relief (dégrèvement), allowances (abattements), transfers, paid, payment in progress, remaining to pay; then what recording did: the tax file, `match` (`article`, `year_and_asset`, `created`, `unmatched`), the opening payment written, and the differences found.

**Entry.** The agency opens the taxpayer (found by the account number through the existing lookup, or from the owner page), uploads the statement and types its rows in a grid that follows the statement's columns. The total row is typed too: recording is refused while the rows do not add up to it, which catches a typing slip. A draft can be saved and finished later. Reading the statement automatically is P1.0 (DOC-b); it will fill the same draft.

**Recording, per row**, in one transaction:

1. Match the row to a tax file: by article number (the notice's `article_number`), else by fiscal year and the cadastral reference of the taxpayer's taxable assets. A match on a different taxpayer is refused (the statement belongs to one account).
2. No tax file: a past-year tax file is created for that year and asset, origin `dgi_statement`, with a notice recorded by its total (the amount issued, `lines_status = to_complete`, the article number), and its instalments from the pack's calendar of that year (all past due). F1 asks whether to create these automatically.
3. Penalties and relief: a penalty becomes its own obligation on the tax file (source `dgi_statement`, due at the statement date); relief and allowances become a tax credit (`tax.tax_credits`, source `dgi_relief`) that lowers what remains. Transfers are recorded on the row only (F3).
4. Paid: the DGI's paid amount is compared with what MAAGI holds for that file: Payment Center allocations sent (the agency's payments), payments by the owner, renter withholding credits, earlier opening payments. When the DGI shows more, the difference is first matched to renter withholding still awaiting its proof for that year (expected from the rent invoices, WH-c): that part is shown as "withholding booked by the DGI, proof pending" and the proof, once verified, takes its place; the rest becomes an opening payment (source `dgi_statement`, dated at the statement, receipt = the statement), applied to instalments by due date. When MAAGI shows more, nothing is written and the row is a difference "paid in MAAGI, not booked by the DGI" for the agency to follow up (most often an agency receipt to bring to the post, or a withholding the renter has not remitted).
5. Remaining: after steps 2 to 4, MAAGI's remaining for the file is compared with the DGI's "reste à payer"; a gap is a difference on the row.
6. Payment in progress (mobile payments awaiting the operator's confirmation): a payment with status "In progress" on the tax file (source `dgi_statement`), shown with the payments but not counted as paid; a later statement or a receipt confirms it (it then counts) or drops it (F4).

**Idempotent and cumulative.** Recording is done once per statement; a later statement of the same taxpayer is recorded on top: step 4 only writes what the new statement adds beyond what MAAGI already holds, so nothing is counted twice. A receipt, an owner payment or a verified withholding proof recorded later for a file that has a `dgi_statement` opening payment first replaces that amount rather than adding to it (F2).

**After recording.** Arrears (past-year remaining) count in the catch-up (P0.4g) and the plan's spread; the year-end release keeps them back (1e). The accounting posts on the rows are added to the agency's list of posts (number and name), as for notices. The event `tax.account_statement.recorded` (bound to `tax-events`) carries the statement, the taxpayer and the rows' outcomes. Differences become tasks in P0.5; until then they are listed on the statement and on each tax file.

#### 2. A payment the owner made directly

On the tax file, "Record a payment by the owner": the date, the amount, the accounting post, the receipt number and file (optional at entry, PC4), and the instalments it pays, pre-filled by due date (PC6), past years included. It writes a `tax.tax_payments` row (source `owner_direct`, paid by the owner, no ledger leg), recomputes the instalments' paid amounts and raises `tax.payment.recorded`. The owner's tax reserve is not touched (F5). It can be cancelled while it has no receipt verified.

#### 3. Paid to date without a statement

During migration, on a tax file: "Paid to date" with an amount and a date. It writes a payment (source `migration`) for the amount above what MAAGI already holds for the file (the tax expenses copied as payments in P0.4a count), applied by due date, marked "to confirm with a statement". When a statement is later recorded for that taxpayer, its paid amount supersedes it (step 4 compares against everything, this payment included). A paid-to-date below what MAAGI holds is refused with the amount MAAGI holds.

#### 4. The accounting post belongs to the notice

The 2026 notices show one taxpayer assessed at two posts (908 and 912). Today the post is a field of the taxpayer profile (`property_tax_accounts.accounting_post`), so Pay tax groups such a taxpayer's instalments under one post. P0.4f moves it: the notice carries its post (entered from the notice, or from the statement row), the tax file reads it from its notice, and the profile's post becomes the default for a new notice. `GET /tax/obligations` and Pay tax group by the notice's post. Existing data: each notice takes its profile's post (migration).

#### 5. API

Following the API conventions (no verbs in URLs, PATCH with an action, snake_case, error codes):

| Route | Purpose |
|---|---|
| `POST /tax/account-statements` | Create a draft: taxpayer, date, file, rows, total |
| `GET /tax/account-statements` | List (filters: owner, taxpayer, status) |
| `GET /tax/account-statements/{id}` | The statement, its rows and their outcomes |
| `PATCH /tax/account-statements/{id}` | Edit a draft; `action: record` records it (`tax.statement.total_mismatch`, `tax.statement.other_taxpayer`, `tax.statement.already_recorded`) |
| `PATCH /tax/dossiers/{id}` | `action: record_owner_payment` (date, amount, post, receipt, allocations); `action: record_paid_to_date` (amount, date); `action: cancel_payment` |
| `PATCH /tax/notices/{id}` | Gains `accounting_post` |

Permissions: reading `tax:view`; writing `tax:manage`.

#### 6. Screens

- **Tax → Account statements** (new tab): the list per taxpayer with the date, the totals and the differences; "New statement" opens the grid; a recorded statement shows each row's outcome (matched, created, unmatched) and its differences.
- **Tax file**: the Payments section shows every payment with its source (Payment Center, owner, statement, migration) and receipt status, and gains "Record a payment by the owner" and "Paid to date"; arrears, penalties and relief appear in the obligations with their source.
- **Owner page**: the latest statement date per taxpayer, and "Statement to request" when it is older than the fiscal year (the expected rhythm is one a year).

#### 7. Tests

Unit: row matching (article, year and asset, other taxpayer refused), past-year file creation, penalty and relief entries, the opening payment as the difference only, re-recording a later statement, total mismatch; owner payment allocation by due date and cancellation; paid-to-date above what is held. Integration: recording a statement end to end under row-level security, and the instalments' paid amounts after it. Live: a statement on the "E2E Tax" owner (dev), with one matched row, one created past year and one difference.

#### 8. Questions for the product owner

Answered 2026-12-22:

| ID | Question | Answer |
|---|---|---|
| F1 | A statement row with no tax file: create the past-year file automatically? | Yes, origin `dgi_statement`, listed as "created" |
| F2 | DGI shows more paid: opening payment dated at the statement, replaced later by a receipt? | Yes |
| F3 | Penalties as an obligation, relief as a credit; transfers? | Yes; transfers recorded on the row only until their use is known |
| F4 | A mobile payment in progress? | A payment "In progress" on the tax file, counted once confirmed |
| F5 | Owner paid directly: release the reserve set aside now or at year end? | At year end |
| F6 | Owner payment counts at once or after the receipt? | At once, "receipt missing" until the receipt is in |
| F7 | Can a taxpayer have more than one account number? | No: one number per taxpayer; an SCI is its own taxpayer |

| F8 | Does a company renter's withholding, paid to the DGI, show on the owner's account statement? | Taken as yes (2026-12-22, to confirm): step 4 matches the DGI's extra paid amount to withholding awaiting its proof first |

### P0.4d design: DGI receipts and the owner side (for review, 2026-12-22)

**What exists.**
- `tax.tax_payment_allocations` (Payment Center payments) already has receipt columns, but nothing writes them:
  - `receipt_status`: missing, received or verified;
  - `receipt_number`, `receipt_date`, `receipt_document_id`;
  - `receipt_verified_by` and `receipt_verified_at`.
- A payment by the owner (`tax.tax_payments`, source `owner_direct`) keeps the receipt number typed with it, with `receipt_status` received or missing. The file is not kept.
- A statement payment's proof is the statement itself (`receipt_status statement`).
- Nothing reads `owner_tax_reserve_payment` into the owner statement.
- The owner portal shows no tax file or payment, and the owner gets no message about tax.

**1. One receipt, several payments.** A DGI receipt (quittance) records one payment at one accounting post. It prints:
- the number, date, payer and NCC, payment mode and amount;
- one row per notice paid: article number, period and amount.

One receipt may cover several notices and several owners (W11). The receipt is therefore its own record, linked to the payments it proves, instead of being typed again on each allocation.
- **`tax.tax_receipts`:** the number as printed, date, accounting post, payer name as printed, payment mode and reference, amount, currency, file (files module), status `received` or `verified`, verified by and when, notes. The file is required to verify, not to record (R3).
  - A number is unique per tenant and accounting post, so the same receipt entered twice is refused (`tax.receipt.duplicate`).
- **`tax.tax_receipt_lines`:** one row per payment the receipt proves (an allocation, or a payment outside the Payment Center), with the amount and the article number as printed. A payment can be proven by one receipt only (R2).
- **The payment's `receipt_status`** (on both tables) stays the field every screen reads:
  - `received` when a receipt covers the payment;
  - `verified` when that receipt is verified;
  - back to `missing` when the receipt is removed.
- The allocation table's own receipt columns duplicate the receipt record. They give way to a `receipt_id` (R1).

**2. Recording a receipt.** It can be recorded from a tax file, from the Payment Center disbursement, or from the payment's row.
- The agent enters the number, date, post, amount, payment mode and file, then picks the payments the receipt covers.
- The list proposes the payments at that post that have no receipt and were paid within 30 days of the receipt date, with this tax file's payments first. Typing an article number ticks the payment of that notice.
- The lines need not add up to the receipt's amount. A receipt can also pay something MAAGI does not know, such as a penalty, so a gap is allowed. It is shown on the receipt and kept for follow-up (R4).
- A payment by the owner typed with a receipt number creates its receipt at once; the file can follow.

**3. Verifying.** `verify` checks the receipt against its file, so a receipt without its file cannot be verified (`tax.receipt.file_required`). Once verified:
- the payments it covers show "Receipt verified";
- a payment by the owner can no longer be cancelled (this rule exists already);
- `tax.receipt.verified` is raised.

A manager can reopen a verified receipt (`unverify`), which takes its payments back to received. A receipt can be removed until it is verified.

**4. Opening payments (F2).** A receipt does not change amounts. A Payment Center payment and a payment by the owner already count when recorded, and a payment by the owner recorded after a statement already replaces the opening payment (shipped). Nothing more is needed here.

**5. Owner statement.** Tax paid from the reserve is not a cost to the owner in the period: the money was set aside earlier and already left the balance to remit. It goes in a "Property tax" section of the statement, not among the expenses (R5). The section has:
- **The tax reserve:** opening balance, set aside in the period, paid to the DGI, released, closing balance. These come from the `tax_reserve` bucket legs of the period.
- **One line per payment of the period:** "Property tax paid to the DGI: instalment 2/4 2026, {property}", the amount, and the receipt status, with the receipt number once received.
- **Payments by the owner**, marked "paid by you", so the owner sees the whole year.

The balance to remit does not change. The aggregator reads `owner_tax_reserve_payment` legs for this section only.

**6. Owner portal.** The Tax Center gains "Tax files". For each property and year it shows:
- the assessed amount;
- what is paid, by source: the agency from the reserve, the owner, or the renter's withholding;
- what remains and the next due date;
- the payments, each with its receipt status.

A verified receipt can be opened (R6). Endpoints: `GET /owners/me/tax/files` and `GET /owners/me/tax/receipts/{id}/file`, which read only the owner's own tax files.

**7. Message to the owner (PC7).**
- **When the agency pays** (the Payment Center disbursement is sent, `tax.payment.recorded`): each owner it pays for gets one message listing the properties, instalments and amounts paid from the reserve, and what remains for the year.
- **When the receipt is verified:** a second message carries it, attached to the email, or as a link by SMS or WhatsApp (R7).
- **How it is sent:** the payout notice pattern. Document types `tax_payment_notice` and `tax_receipt_notice`, each with email, SMS and WhatsApp variants (platform templates, agency override), and every send logged. The events trigger them through the inbox, so each is sent once.
- A payment by the owner sends nothing.

**8. Receipts read from the DGI (Côte d'Ivoire, optional).** A Côte d'Ivoire receipt carries a QR code with a link to the DGI's e-impots site. Checked on 2026-12-22, without login or captcha:
- the link opens a confirmation page: the document's status ("Validé"), the payer's NCC and name, the accounting post's code and name, the date and time, and the document type;
- the same link followed by `/direct/1` downloads the DGI's official PDF;
- that PDF has a text layer, which gives every field exactly: number, date, post, NCC, payer, payment mode and reference, amount, operation date, and one row per notice (tax, year, article number, amount).

What MAAGI does with it:
- **Country pack.** A `receipt_lookup` capability holds what is specific to the country: the link's host and path, the official document's address, and the parser of the receipt's layout. Côte d'Ivoire has one; other countries have none and keep manual entry.
- **Optional.** On by default where the pack has it, behind two switches:
  - a platform switch per country, so operations can turn it off if the site misbehaves;
  - an agency setting, "Read receipts from the DGI", which takes the country's default.
- **Never in the agent's way.**
  - The QR code is read from the uploaded photo or PDF on the server, locally and quickly. The number in the link pre-fills the receipt's number, or must equal the number typed.
  - With a DGI link and the lookup on, the receipt is saved with status `reading`, and a background job fetches it: 20-second timeout, three retries with backoff over about an hour, and a global rate limit.
  - The agent can leave, or type the receipt meanwhile. The page updates live when the lookup ends.
- **Result.**
  - The official PDF becomes the receipt's file; the photo is kept as a second file.
  - The fields and rows are filled, and each row is matched to its payment by article number. The NCC is checked against the taxpayer profile and the post against the payments.
  - When everything matches, the receipt is `verified`, shown as "Verified with the DGI", and raises `tax.receipt.verified`. Otherwise it is `received`, with what did not match listed for the agent.
  - If the site still fails after the retries, the receipt is `to_complete` and the agent types it (the photo is kept).
- **Guards.**
  - The job fetches only `https://` links on the pack's host and path, never follows a redirect off that host, accepts only a PDF of at most 5 MB, and rejects a layout the parser does not recognise rather than guessing.
  - Nothing other than the link is sent to the DGI.
  - Production must be allowed to reach the host.
- **Several at once.** The agent can drop several receipt files; each becomes a receipt read the same way.
- **Notices and statements.** Notices will carry a QR code soon; the same capability takes them when they do. Account statements have none.

Receipt statuses become `reading`, `to_complete`, `received` and `verified`. A payment's `receipt_status` changes only when its receipt is received or verified.

**API.**

| Endpoint | Change |
|---|---|
| `POST /tax/receipts` | Record a receipt with its lines (`payments`: `[{allocation_id or payment_id, amount}]`), or from its file alone (`file_id`): read from the DGI when the QR code allows, `to_complete` otherwise |
| `GET /tax/receipts`, `GET /tax/receipts/{id}` | The list (filters: accounting post, status, file missing, taxpayer, date) and one receipt with its lines |
| `PATCH /tax/receipts/{id}` | Edit while received (fields and lines); `action: attach_file`, `verify`, `unverify` |
| `DELETE /tax/receipts/{id}` | Remove a receipt that is not verified; its payments go back to receipt missing |
| `GET /tax/dossiers/{id}`, `GET /disbursements/{id}` | Payments carry `receipt_id` and `receipt_number` |
| `GET /owners/me/tax/files`, `GET /owners/me/tax/receipts/{id}/file` | Owner portal |

Error codes:
- `tax.receipt.not_found`
- `tax.receipt.duplicate`
- `tax.receipt.payment_already_proven`
- `tax.receipt.payment_not_found`
- `tax.receipt.other_post`: a payment at another accounting post
- `tax.receipt.verified`: a verified receipt cannot be changed
- `tax.receipt.file_required`

**Events.** `tax.receipt.recorded` and `tax.receipt.verified`, on stream `tax-events`. Each carries the receipt, its post, and the payments, tax files and owners it covers. The owner messages listen to `tax.payment.recorded` and `tax.receipt.verified`.

**Screens.**
- **Tax file, Payments section:**
  - "Record a receipt" on a payment without one (the dialog opens with that payment ticked);
  - the receipt number, linking to the receipt;
  - "Verify" on a received receipt.
- **Payment Center drawer of a tax payment:** the receipt status of each allocation, and "Record a receipt" for the whole disbursement. All its allocations are proposed, since one payment at the post usually gets one receipt.
- **Tax → Receipts** (new tab): the list with filters, and the receipt page (lines, file, Verify).
- **Owner statement PDF:** the Property tax section.
- **Owner portal:** Tax files.

**Data.**
- `tax.tax_receipts` and `tax.tax_receipt_lines`, with forced row-level security on `app.current_tenant()` and grants to `app_user` and `app_readonly`.
- `receipt_id` on `tax.tax_payment_allocations` and `tax.tax_payments`.
- In the migration, existing payments by the owner that have a receipt number get a receipt row (status received, no file).
- A log of the tax messages sent, like `financial.payout_notices`.

**Tests.**
- **Unit:** lines adding up, duplicate number, a payment proven twice, verify without a file, unverify, removal.
- **Integration:** one receipt over two owners' allocations of one disbursement, under row-level security; the reserve figures of the statement section.
- **Live:** on the "E2E Tax" owner, record a receipt for the owner payment and verify it; the owner portal then shows it.

**Not in P0.4d.**
- Reading receipts without a QR code, from the scan (P1.0 DOC-b).
- A list of receipts to collect, with reminders (P0.5 register).
- WhatsApp with the receipt as a media message: the WhatsApp port has no media support.

**Questions.**

| # | Question | Proposal |
|---|---|---|
| R1 | Should a receipt be its own record, linked to several payments, rather than receipt fields on each allocation (as P0.4 step 7 had it)? | Yes. One receipt covers several notices and owners (W11); typing it once avoids copies that disagree, and P1.0 reads one receipt into one record |
| R2 | Can one payment be split across two receipts? | No: one receipt per payment. A payment split at the post is entered as two payments |
| R3 | Is the receipt's file required? | To verify, yes; to record, no (as for statements) |
| R4 | Must the lines add up to the receipt's amount? | No. A gap is shown on the receipt and kept for follow-up |
| R5 | On the owner statement, should tax go in a separate "Property tax" section with the reserve summary, rather than in lines among the expenses? | Yes. The balance to remit is unchanged |
| R6 | In the owner portal, should a receipt show once received, or only once verified? | Only once verified |
| R7 | Owner messages: one when the agency pays and one with the verified receipt, or a single message once the receipt is verified? | Two: the owner knows at once, and the receipt follows |
| R8 | Read receipts from the DGI through their QR code? | Yes, optional (platform switch per country, agency setting), in the background with a fallback to typing; a matching receipt is verified automatically ("Verified with the DGI") |

**Answers (2026-12-22).** R1 to R7 as proposed. R8: yes, optional, given the dependency on the e-impots site, the network and the latency. Notices will carry a QR code soon; account statements have none.

### P0.5 design: the tax status register, tax documents and the owner's tax report (for review, 2026-12-23, revised 2026-12-24)

**What owners ask for (2026-12-24).** The product owner shared two owner requests sent to agency staff. No personal data from them is copied here.

1. An owner who lets the agency pay the tax monthly asks, for the year: the annual amount per building, the amounts paid each month per building, what remains with the reasons for any delay, and the tax certificates to obtain at year end.
2. An owner with four houses and a plot of land asks for the account statements of every property since 2017, every notice, and the 2026 proofs of payment.

The agency often does not hold these documents: notices go to the owner, old receipts were the owner's, statements must be requested at the tax office. Collecting them is work the agency does today by hand, and time it does not charge for.

**Findings from an expanded account statement (2026-12-24).** One statement downloaded from the DGI was reviewed; no personal data from it is copied here.

1. **It has a text layer.** It is generated as a PDF by the DGI, not scanned, so it can be read automatically like the DGI receipt (P0.4d). The paper statements seen so far were scans.
2. **Four parts.** Part 1 is the rows per notice already handled in P0.4f; this layout has no enforcement and penalty columns. Part 2 lists each payment per notice: payment reference, mode (cheque in the sample), order date, settlement date, receipt number, amount, amount in progress. Part 3 lists regularisations of tax withheld at source (IPR) applied to notices, with the payer's taxpayer number and name, the receipt and the amounts. Part 4 lists withheld tax not yet applied to a notice.
3. **Part 2 gives dated payments with their receipt numbers.** One receipt covers several notices, as on the receipt itself (W11). This is the proof the migration needs: past payments can be recorded as payments with a receipt, not only as an opening amount.
4. **Part 2 can be shorter than Part 1.** Older payments (before 2021 in the sample) appear in the "paid" column of Part 1 with no detail in Part 2. The detail exists only for payments the DGI recorded electronically.
5. **A row's own figures do not always agree.** On some rows, issued less paid is not the remainder printed, and one notice shows more paid than issued with nothing remaining. The column totals agree. MAAGI keeps each row as printed and shows the gap as a difference; it does not refuse the statement.
6. **Several notices per year.** One year has ten notices on the same cadastral reference (supplementary assessments). Article numbers have 13 or 14 digits.
7. **Parts 3 and 4 are the DGI's view of renter withholding.** They name the renter that withheld and the receipt of the payment, so they confirm a withholding credit (WH-d) without waiting for the renter's proof, and show withheld tax the DGI has not yet applied.

**What exists.**
- Every figure the agency's sheet types by hand is recorded on the tax file: the estimate, the notice total, the instalments with their paid amounts, payments by source, credits, receipts (`receipt_status` on each payment), statements (`file_missing`, and per row the match and the `differences`).
- The tax engagement charges a fixed yearly tax management fee, prorated to the days it covers (`Engagement.TaxFeeFor`). The declaration fee has its own policy (country scale as a cap, agency or owner discount).
- The tasks module (`/tasks`, My Work) holds work items with an assignee, a due date, a status and a link to a record. Nothing in tax opens a task.
- The owner statement has a Property tax section and the owner portal shows tax files and verified receipts (P0.4d). Neither shows the months, the reasons for a delay, notices or statements.

**1. The register (agency).** Tax → Register, next to the Overview. One row per tax file of the selected fiscal year, rather than per property: a tax file is what the DGI assesses, and one property can carry several notices. The row lists its properties.

| Group | Columns |
|---|---|
| Who | Owner (code and name), taxpayer account (masked, last four digits), properties, accounting post (number and name, from the notice), article number |
| Assessed | Estimated, assessed, gap |
| Paid | Total paid, split by source: from the reserve, agency advance, by the owner, opening position, renter withholding, DGI relief |
| Owed | Remaining for the year, arrears from past years (apart), next due date and amount, overdue amount |
| Reserve | The owner's reserve available, the plan's shortfall |
| Documents | Notice, statement of the year, receipts (have / missing), certificate |
| Flags | Overdue (with its reason, point 4), shortfall, lines to complete, differences to review, taxpayer account missing, open tasks |

- Filters on accounting post, owner, flags and missing documents; a search on owner, property and article number. Totals per accounting post and for the year, the owner's reserve counted once per owner.
- Computed on every read from the queries the tax file and the Payment Center use, so the three agree. `GET /tax/register?fiscal_year=`, not paged (a few hundred rows per agency and year).
- Export to a spreadsheet with the owner code, the property code and the article number, to compare with the agency's own sheet.

**2. Tax documents.** One place per taxpayer that answers "what do we have, and what is missing": Tax → Taxpayer → Documents.

| Document | Expected | Held when |
|---|---|---|
| Notice | One per tax file and year (several in a year when the DGI issues supplementary ones) | The notice is recorded with its file |
| Account statement | One per taxpayer and year, covering the years the agency manages; on request, from a year the owner chooses | A statement dated in that year is recorded with its file |
| Receipt | One per payment | The payment has a receipt with its file |
| Tax certificate | Per taxpayer and year, the kinds the country pack lists, when the owner asks for them or the expanded service includes them | The certificate is recorded with its file |

- Each expected document is **held**, **missing**, **requested** (from the owner or from the tax office, with the date) or **not available** (the agent says why: the tax office cannot issue it, the owner no longer has it). Nothing expected is silently absent.
- **Requesting a document from the owner.** The agent picks the missing documents and sends one request. The owner gets a message (email, WhatsApp when a provider exists) with a link to the owner portal, where they upload each document against its line. The agency is told when one arrives; the agent checks and records it (a notice is entered as printed, a statement row by row or read automatically, point 5).
- **Requesting at the tax office.** The request is a task (point 3) on the agent who goes there; it lists what to ask for at which accounting post, grouped so one visit covers every taxpayer at that post.
- **Tax certificates.** A new record: kind (from the pack), taxpayer, the year it attests, date of issue, issuing office, valid until, file. The pack lists the kinds for its country, with what each needs, so the request task carries the checklist. Côte d'Ivoire has one kind (RG8): the **tax compliance certificate** (attestation de régularité de situation fiscale), issued by the DGI on request at the taxpayer's tax office (online through e-impots for companies). It attests the taxpayer's situation for the year before the request, takes about three days, and is valid until 31 December of the year it is issued. The request needs an application, the Treasury's release certificate (mainlevée) and the receipt of the search fee (droit de recherche). An unpaid tax debt generally blocks it, so the taxpayer page shows "certificate blocked" with the arrears to settle (or the agreed arrears payment plan) before the agent asks. The search fee paid by the agency is an owner expense, like other tax costs.

**3. Tax tasks.** In the existing tasks module, under a new category `tax`. They show in My Work, on the tax file, the taxpayer and the register. Tax opens and closes the tasks it owns; the agent assigns, starts and snoozes them as for any task.

| Kind | Opened when | Closed when |
|---|---|---|
| Statement file missing | A statement is recorded without its file | The file is attached |
| Statement difference | A recorded statement row has a difference | The difference is resolved (needs the statement's file) |
| Receipt to collect | A payment counts and has no receipt: one per Payment Center payment (one disbursement per post), one per owner payment | Every payment it covers has a receipt |
| Documents to collect at the tax office | The agent marks documents "to request at the tax office", or a statement of the year is missing (point 2) | Every document on it is held or not available |
| Documents requested from the owner | The agent sends a request to the owner | Every document on it is held or not available; a reminder goes to the owner after 7 days |
| Taxpayer account missing | A taxpayer with a tax file in the year has no taxpayer account number | The number is entered |

- One open task per kind and record: the task carries the source (`tax`) and a key, unique among open tasks.
- A task with a source is closed by its source only; completing or cancelling it from the task screens is refused (`task.managed_by_source`) and the screen links to the record.
- After each tax action that can change a task, tax recomputes the tasks of the records involved and opens or closes them through a port on the tasks module. A nightly job per agency does the same for the whole year. Reading the records, rather than handling each event, also covers the actions that raise no event (an owner payment, a receipt removed).
- "Add a task" on a tax file or taxpayer creates an ordinary task (category `tax`, no source).
- **Time spent.** A tax task can carry the time the agent spent on it (optional). It feeds the expanded service report (point 7) and helps an agency set its prices.

**4. Why a payment is late.** The owner asks why, so every overdue amount and every shortfall carries a reason, derived from the records, in this order:

| Reason | Derived from |
|---|---|
| No notice yet | No notice on the tax file at the due date |
| Not enough in the reserve | The reserve was short at the due date (and why: rent not collected, vacancy, the plan's cap) |
| Owner paid directly, receipt awaited | An owner payment without its receipt |
| Waiting for the owner's approval | The plan or its new amount is not approved |
| Arrears deferred | The agency left the arrears out of the payment (PC6) |
| Paid, not yet booked by the DGI | A statement difference `paid_in_maagi_not_booked` |

The agent can add a note for the owner on the tax file of the year, shown with the reasons. The register, the tax file and the owner's report (point 5) show the same reason.

**5. The owner's tax report.** One document per owner and year that answers request 1, generated from the records on demand or on a schedule, and shown live in the owner portal.

- **Per tax file (building):** the annual amount (the notice total, or the estimate marked as such before the notice); the money set aside each month from rent (the plan's set-asides); the payments to the DGI with their dates and receipt numbers; credits; what remains, with the reason for each delay (point 4) and the agent's note; arrears from past years from the account statement.
- **For the year:** totals, the reserve, the next due dates, the documents held and those still being collected, the certificates obtained.
- A PDF from an agency template of type `tax_statement` (the type created in PR #1365), sent by email from the owner page or with the owner statement, and in the owner portal.
- **Sent on a schedule to every owner with a tax file for the year** (RG7): quarterly for individuals, twice a year (end of June and end of December) for companies, SCIs included, whose tax falls in two instalments. The report is part of the management service and is not charged. It can also be sent on demand at any time.
- **The document pack (request 2).** From the owner page or by the owner in the portal: pick the years and the kinds (statements, notices, receipts, certificates) and get one download of the files held, with a cover list of what is missing and why. Documents still missing can be requested from there (point 2).
- The owner portal gets a Tax documents page: the documents held per year and property, and the requests open on the owner's side.

**6. The account statement, expanded.** P0.4f records Part 1 by hand. P0.5 adds:
- **Part 2, the payments.** Each line is matched to a payment by receipt number and article number. A line with no payment in MAAGI records a past payment (source `dgi_statement`, dated at the settlement date) with its receipt number, in place of an opening amount without detail; a receipt record is created or completed from the line, without a file (the statement is the proof, `receipt_status statement`). A line that disagrees with a recorded payment is a difference.
- **Parts 3 and 4, withheld tax.** Part 3 lines confirm withholding credits by renter and notice (a credit awaiting its proof becomes verified by the statement); Part 4 is shown on the taxpayer as withheld tax not yet applied, a question for the tax office.
- **Rows that do not add up** are kept as printed with a `row_inconsistent` difference (finding 5).
- **Reading a downloaded statement automatically.** A statement PDF with a text layer is read on upload, all four parts, like the DGI receipt; the agent reviews the rows and records. Scanned statements stay typed by hand until P1.0. This brings the text-layer case of P1.0 DOC-b forward, because collecting statements since 2017 for every taxpayer is the bulk of the collection work.

**7. The expanded tax service, for a fee (proposal).** Today a tax engagement charges one yearly fee for paying the tax. What the owners above ask for is more work: collecting years of documents, reconciling arrears, explaining delays, obtaining certificates. The proposal makes it a service the agency can sell, with its prices, on the tax engagement.

| Service | What the agency does | How it is charged (agency sets the amount) |
|---|---|---|
| Tax payment (exists) | Sets money aside, pays the instalments, collects receipts, reports in the owner statement | Yearly fee per engagement (exists) |
| Tax report | The owner's tax report (point 5), on its schedule and on demand, with reasons and notes | Not charged: part of management (RG7) |
| History reconstruction | Collects and records statements, notices and receipts for past years, reconciles arrears, resolves differences with the tax office | One-off fee per taxpayer, plus a fee per year of history before the engagement |
| Collecting documents | Obtains notices, statements, receipts and certificates from the tax office (online or at the local section) under the owner's tax authorization (P0.5b2) | Fee per visit or per document (zero for now) |
| Tax certificates | Requests and collects the certificates the owner asks for at year end | Fee per certificate |
| Document pack | Assembles and sends the documents of chosen years | Included when the documents are held; collecting missing ones falls under reconstruction |
| Representation | Goes to the tax office for a difference, a relief or an arrears payment plan | Fee per visit or per case |

- **On the engagement.** The tax engagement gets an "Expanded tax service" option with the services chosen and their prices. The owner signs it with the engagement (or an amendment); nothing is charged that the owner did not sign. Every price starts at zero (RG9): the agency sets its own in Settings when it decides to charge, and an owner's engagement can change them. A service at zero is still recorded as work done, so the agency report shows its cost in time.
- **Charging.** A one-off or per-item fee becomes an owner charge when the work is done (the reconstruction once its statements are recorded, a certificate once recorded, a visit once its task closes), deducted on the next owner statement like other fees, with the item it pays for. A yearly service fee follows the existing yearly fee, prorated.
- **Seen by the owner.** The owner's tax report lists the services of the year and their fees; the owner portal shows what the agency collected for them.
- **Agency view.** A report of the expanded service per owner: work done, time spent on tax tasks (point 3), fees charged. It tells the agency whether its prices cover the work.
- **Country pack.** Nothing country-specific in the prices: they are the agency's. The pack lists the certificate kinds and, where a law caps a fee (as for declarations), the cap.

**Increments.**

| Increment | Content |
|---|---|
| P0.5a | Register, reasons for delays, tax tasks (statement file, differences, receipts, taxpayer account), resolving a difference |
| P0.5b | Tax documents per taxpayer, requests to the owner (portal upload) and at the tax office, certificates |
| P0.5c | The owner's tax report (PDF, email, portal) and the document pack |
| P0.5d | Expanded statement: Parts 2 to 4, row differences, reading a downloaded statement automatically |
| P0.5e | Expanded tax service on the engagement: services, prices, charges on the owner statement, agency report, time on tasks |

**Resolving a difference** (P0.5a). On the statement page each row with a difference shows "Resolve": an outcome ("The DGI corrected its account", "The receipt was given to the tax office", "MAAGI was corrected", "Other") and an optional note. It needs the statement's file and closes the task; nothing on the tax file changes. `PATCH /tax/account-statements/{id}`, `action: resolve_difference`, `row_id`, `outcome`, `note`; event `tax.account_statement.difference_resolved` (`tax-events`).

**Data.**
- `tasks.tasks`: `source`, `source_key` (unique among open tasks), `time_spent_minutes`; category `tax`.
- `tax.dgi_account_statement_rows`: the resolution columns. `tax.dgi_account_statement_payments` (Part 2) and `tax.dgi_account_statement_withholdings` (Parts 3 and 4).
- `tax.tax_document_requests` and their lines (document kind, record, status, requested from, dates, reason when not available); `tax.tax_certificates`.
- Engagement: the expanded service options and prices (P0.5e).
- No register or report table: both are read from the records.

**Tests.**
- **Unit:** each task kind opened and closed from the records; the owned task refused on complete; the reasons for a delay in order; the register totals with the reserve counted once; Part 2 lines matched by receipt and article number; a row that does not add up kept with its difference.
- **Integration:** the register and the owner's report on a year with allocations, owner payments, an opening position and credits, matching the tax file, under row-level security; the task sync across the two modules; a document request answered from the owner portal.
- **Live:** on the "E2E Tax" owner, record a statement without its file (a task appears in My Work), attach it (it closes), resolve a difference, request a notice from the owner and upload it from the portal, generate the owner's tax report.

**Not in P0.5.**
- The catch-up due next (P0.4g adds it to the register and the report).
- Requests sent to the tax office electronically: the agent goes in person.
- Scanned statements and notices read automatically (P1.0).

**Questions.**

| # | Question | Proposal |
|---|---|---|
| RG1 | One register row per tax file, rather than per property? | Yes. A property can carry several notices; the row lists its properties |
| RG2 | When is a receipt task due? | 14 days after the payment |
| RG3 | Who gets the tasks tax opens? | Nobody: they wait in the agency's unassigned queue. A default assignee setting can come later |
| RG4 | Resolving a difference: an outcome plus a note, or a note alone? | An outcome plus an optional note |
| RG5 | Export format | .xlsx, which opens the same way in French and English Excel |
| RG6 | Which years of documents does the agency collect by default? | The years of the engagement, plus arrears the statement shows. Earlier years only when the owner asks, under history reconstruction |
| RG7 | The owner's tax report: on demand only, or also on a schedule? | On demand, and quarterly for owners with the expanded service; always live in the portal |
| RG8 | Which certificates does the owner mean in Côte d'Ivoire (for example a certificate of tax compliance or of property tax paid), and who issues them? | To be confirmed by the product owner; the pack lists them |
| RG9 | Expanded service: priced per service as above, or one yearly package? | Per service, with an optional yearly package that includes the report and the certificates; the agency chooses what it offers |
| RG10 | Is the expanded service sold to every owner, or only to owners with a tax engagement? | Only with a tax engagement: it builds on the reserve and the payments |
| RG11 | Order of the increments | P0.5a, P0.5d (the statement read automatically saves the most collection time), P0.5b, P0.5c, P0.5e |

**Answers (2026-12-24).** RG1 to RG6, RG10 and RG11 as proposed. RG7: the tax report goes on a schedule to every owner under management, quarterly, and twice a year for SCIs and companies; it is not charged. RG8: the certificate is the tax compliance certificate (attestation de régularité de situation fiscale), issued by the DGI on request (Côte d'Ivoire public service page, procedure 423); details in point 2. RG9: every expanded service price starts at zero and the agency configures its own.

### P0.5b2 design: the agency collects on the owner's behalf (decided 2026-12-26)

For most owners the agency collects the documents itself; uploads by the owner are the exception. The product owner's answers (2026-12-26): the authorization is a clause of the contract and the owner's approval is enough (no notarised power of attorney, no certified signature); the documents are online or given on demand at the local DGI section, so no form is filled in, the contract granting the agency access; one authorization per taxpayer with the document kinds ticked; collecting is a billable service of P0.5e (price zero for now).

**1. The owner's tax authorization.** A record per taxpayer: the document kinds the agency may obtain from the tax authority on the owner's behalf (notices and their copies, account statements, receipts, certificates), from a date, until revoked or an end date, and how the owner approved it:
- **The contract.** The agency records that the owner's signed engagement contract grants it (the engagement, the date signed, the contract's file when kept). The contract templates carry the clause; agencies add it to their own templates.
- **The owner portal.** For an owner whose contract predates the clause, the agency proposes the authorization and the owner approves it in the portal (date, user and address kept), like a funding plan.
Asking the tax office for documents needs a valid authorization covering their kinds (`tax.document.authorization_required`); the documents page says so and offers to record or propose it. The agency can revoke it; the owner can revoke a portal approval from the portal.

**2. The visit sheet.** The tax office task of an accounting post opens a printable sheet: per taxpayer, the name, the taxpayer account number (NCC), the properties and cadastral references, the years and the documents to obtain, and the authorization (kinds, approved on, how). One visit, or one session online, covers the post. Nothing is filled in for the tax office.

**3. Requests to the owner** (the exception). The agent selects documents the owner holds and sends one request: the owner gets one message (email; WhatsApp once a provider exists) linking to the owner portal, where each requested document is listed with an upload, or "I do not have it" with a reason. An upload shows "received, to check" on the documents page and in My Work; the agent records the document as usual (it becomes held) or sends it back with a reason. One reminder goes after 7 days while documents are outstanding. The owner portal page also lists the documents the agency holds for the owner.

**Data.** `tax_authorizations` (taxpayer, kinds, valid from and to, status proposed, approved or revoked, source contract or owner portal, engagement, approved at, by and from where, file); the document items and requests of P0.5b1 (received, the owner's file, the reminder date).

**API.** `GET/POST /tax/authorizations`, `PATCH /tax/authorizations/{id}` (`revoke`); owner portal `PATCH /owners/me/tax/authorizations/{id}` (`approve`, `revoke`; the authorizations are listed with the owner's documents); `PATCH /tax/accounts/{id}/documents` gains `request_from_owner` and `send_back`; `GET /tax/office-visits?accounting_post=` for the sheet; owner portal `GET /owners/me/tax/documents`, `PATCH /owners/me/tax/documents` (`upload` with `file_id`, `not_held` with `reason`).

**Tasks.** `documents_from_owner:<taxpayer>` while documents asked of the owner are neither held nor answered; `documents_to_check:<taxpayer>` when the owner sent files to check.

### Managing the year's tax status (decided 2026-12-21)

The product owner shared the agency's spreadsheet of the 2026 tax status (one row per property: owner, taxpayer account, property, parcel, accounting post, prior arrears, 2025 tax, the 2026 amount announced and the 2026 actual amount, the gap, the amount paid, what remains, and free-text observations). It is a reference for what an agency needs to see, not a format to copy: every figure in it is typed by hand. In MAAGI nothing on that sheet is typed; each figure is derived from records made when something happens.

**1. One tax file per property and year** (exists, P0.2). It holds the four amounts (estimated from the rules, assessed from the notice, outstanding, disputed), the instalments with their due dates, past years' arrears as their own obligations, and the links: owner, taxpayer account (NCC), cadastral reference, accounting post and the notice's article number. The article number is the key the DGI prints on the notice, the receipt and the account statement.

**2. A notice is entered as printed** (P0.2d). A Côte d'Ivoire notice is not split by IRF, IPF and TVHA: it lists lines in the DGI's own coding (code, nature, base, rate, amount) and a total. The 2026 sample has one line, code 000 "Patrimoine foncier non bâti sans revenu", 1% of a 29 700 000 base. Changes:

- The notice form takes the lines as printed and the article number; the total is the sum of the lines. The fixed IRF, IPF, TVHA and penalties inputs go.
- The pack gains `dgi_codes`, mapping DGI nature codes to its components. A line whose code is not mapped is kept with the DGI's code and label, flagged for the agency, and never forced into a component. The mapping is built from real notices (four codes mapped so far; see the P0.2d status block).
- Instalments and payments run on the total. The split by component serves the comparison with the estimate, reports, and the components a renter withholding credit reduces (`credits_components`); a credit against a notice without a mapped line is held for the agency.
- During migration a notice can be recorded by its total alone. It is flagged "lines to complete" until the paper notice is entered or uploaded (P1.0).

**3. Every payment is an event with a source and a proof.** The amount paid and what remains are derived from payments; a payment without a receipt shows "receipt missing".

| Source | How it is recorded | Increment |
|---|---|---|
| Agency, from the owner's tax reserve | Payment Center, Pay tax | P0.4b |
| Agency advance when the reserve is short | Payment Center, with an advance recovered from rent | P0.4c |
| Owner paid the DGI directly | Recorded on the tax file with the owner's receipt; no cash moves in MAAGI | P0.4f |
| Renter withholding | Credit from the verified withholding proof | Shipped (WH-d) |
| Migration opening position | "Paid to date at a date" per tax file, source `migration`, no cash; existing tax expenses of the year linked to it so nothing is counted twice | P0.4f |

**4. The year follows fixed steps.** Open the year from the engagements (exists); record the notice, and flag a large gap from the estimate (an approved plan whose amount changes needs the owner's approval again, 0.4); set money aside from rent under the signed plan (P0.3); pay the instalments due from the Payment Center, grouped by accounting post (P0.4); attach the receipt per tax file (P0.4d); reconcile with the DGI account statement, each difference a task and never an overwrite (P1.0 DOC-b); close the year, releasing a surplus and carrying unpaid amounts as arrears (P0.3).

**5. Tax status register** (P0.5). Next to the Overview, one row per property for the selected fiscal year: owner, taxpayer account, accounting post; estimated, assessed and the gap; paid, with the split by source; remaining and the next due date; reserve available and shortfall; status flags. Filters on accounting post, overdue, shortfall and missing documents; totals per accounting post; export to a spreadsheet. It reads the tax files, so the totals match the Payment Center and the owner statements.

**6. Observations become tasks** (P0.5). The spreadsheet's free text maps to typed tasks on a taxpayer or a tax file, each with an assignee and a status: "retrieve the account statement" is a statement request, "statement to check" a reconciliation to review, an unknown taxpayer account a missing-data flag that blocks payment. A free note stays possible for anything else.

**7. Guards.** Properties and owners are linked by code, never by name. A payment needs the taxpayer account and an accounting post from the pack's list. Nothing is marked paid without a receipt or a recorded source.

**8. 2026 migration.** In order of preference: upload the 2026 notices, receipts and account statements (P1.0), which gives dated payments with proof; otherwise a notice by its total and an opening position per tax file (P0.2d, P0.4f). Afterwards the register's totals are compared with the agency's sheet; a difference is a row to look at. The sheet should carry the owner code, the property code and the article number to match reliably; the reference sheet (124 properties, 84 owners) matched 62 owners uniquely by name, 8 ambiguously and 14 not at all.

**Delivery order.** P0.2d (notices as printed, total-only notices); P0.4a (ledger groundwork and fixes); P0.4b with P0.4f (Payment Center allocations, owner-direct payments and the opening position); P0.5 (register and tasks); P1.0 (documents read automatically, starting with the notice). P0.4c to P0.4e follow P0.4b.

### P1.3 design: declarations on the tax files (decided 2026-12-28)

The agency prepares and files every property declaration (Déclaration foncière, CGI article 177) on its owners' behalf. A declaration belongs to a tax file: one per parcel (taxable asset) and fiscal year, covering IRF, IPF and TVHA together.

**Its own table, not the old one.** `tax.tax_declarations` holds the old yearly tax records the Declarations screen shows today (amounts with instalments, XOF defaults, no tax file). Declarations live in a new `tax.property_declarations`, tied to the tax file. The old table and screen stay reachable until P2.4 exports and drops them; the Declarations menu entry opens the new list, with a link to the old records.

**Kinds.** `annual` (the yearly cycle), `initial` (a new acquisition) and `supplementary` (a change under article 177: property modification, rental value, usage, sale or transfer, change of taxpayer; the triggers come from the rule set). One annual and one initial per tax file at most (cancelled ones aside); supplementary ones as needed.

**Workflow.**

| Status | Next | How |
|---|---|---|
| `fiscal_review_scheduled` | `declaration_required` or `no_filing_required` | The agent records the review. "No filing required" (`annual_review_only`) is refused when the taxpayer's category files every year (companies, legal entities, individual enterprises: `annual_required` in the calendar) |
| `declaration_required` | `in_preparation` | Prepare: the form is filled from MAAGI data and the fee is calculated |
| `in_preparation` | `awaiting_approval` or `ready_for_submission` | Mark ready: to the owner for approval when the declaration requires it, otherwise ready |
| `awaiting_approval` | `ready_for_submission` or back to `in_preparation` | The agent records the owner's approval (date, note, file) or the owner's corrections |
| `ready_for_submission` | `submitted` | Filed at the tax office on paper: date and the stamped reference. The declaration fee is charged to the owner |
| `submitted` | `acknowledged` | The tax office's acknowledgement: date, reference, the stamped copy |

Any status before `submitted` can be cancelled (with a reason). Initial and supplementary declarations start at `declaration_required`; annual ones at the review.

**Owner approval is optional (D1).** In general the owner does not approve. The agent decides when creating a declaration (a flag, off by default; for a campaign, the flag applies to every declaration it creates) and can change it until the declaration is marked ready.

**Deadlines.** From the fiscal year's rule set, for the taxpayer's declaration category (the profile's type and subcategory): the statutory deadline is the end of the category's declaration window; the internal targets (review, preparation, approval, filing) come from the internal calendar with the agency's overrides. A supplementary declaration has no computed statutory deadline (§5.5): its internal target is the discovery date plus the agency's supplementary days, and the agent may enter a statutory date. Past an internal target shows "Past internal target"; only a statutory date in the past shows "Legally overdue".

**Starting a campaign.** "Start the declarations" for a fiscal year and a declaration category creates an annual declaration for every tax file of that year whose taxpayer is in the category and has none yet. Companies first: fiscal year 2027, due 15 January 2027.

**The form (paper filing).** Preparing a declaration stores what the form prints, as a snapshot the agent can refresh while preparing: the taxpayer (name with title, type, legal form, taxpayer account number, phone, email, address), the parcel (label, cadastral reference, the properties with their address, municipality, district, lot, block, parcel, title deed, land registry reference) and, for income-producing property, one row per lease in force during the reference year (renter, unit, lease type, start and end, monthly rent and the rent annualised, the form's note 5). The agent can leave a lease row out (with a reason). The printed form is produced from the snapshot as a PDF (P1.3b); its layout follows the official form once the agency provides a copy.

**The fee.** Calculated at preparation from the annual rental value (the sum of the included rows' annualised rents) with the declaration fee policy (P0.1: scale, discount or waived, owner override). The declaration stores the scale fee, the charged fee excluding VAT, the VAT and the total, and the policy applied. On submission the total is charged to the owner as an agency fee transaction, once per declaration (like the yearly tax management fee); a waived or nil fee charges nothing.

**Later.** Reminders at the agency's lead times (P1.3c); the owner annual statement and the owner portal Tax Center v2 (P1.3d); supplementary declarations raised from events by the impact engine (P1.2); e-filing (roadmap).

### Tax screens (mockups approved 2026-12-28)

The product owner approved mockups for six screens after two design reviews (critique of the register, the agency's design documents v2 and v3). Principles: each screen has one job (overview: today's work; tax files: notices and coverage; register: all the money; declarations: filings), the design system throughout, row actions as icons or icon and text, an actions column always has a header, currency in the column headers, unknown amounts shown as "—", amounts and statuses never in the same cell, at most five summary tiles, filters in a drawer.

**Done (step S1).** Overview, tax files and register rebuilt (architecture §13.15), with coverage counted over the eligible properties and the missing files created from a preview.

**Next.**

| Step | Content |
|---|---|
| S2 | Live updates: the overview, tax files, register and declarations refresh over the existing SSE channel when a notice, payment or declaration changes; a "Live" badge, "Reconnecting" when the connection drops |
| S3 | Declarations list: tabs per taxpayer type (companies every year, individuals after a change) with counts, sorted by legal deadline, paging, bulk preparation for a company's parcels |
| S4 | Individuals declare on acquisition or change only: the campaign for individuals becomes a yearly change check (no change: nothing filed), a declaration is created on a change, an acquisition or a change MAAGI spots (lease, new property, sale); companies keep one declaration per parcel every year. A declaration returned by the tax office is corrected in a linked revision |
| S5 | Work assignment: an assignee on work items, "Take it", the tabs Assigned to me and Recently resolved |
| S6 | Instalments screen with the payment preview beside it; notice verification beside the scanned notice (with P1.0) |

### Opening position import (proposed 2026-12-27, P0.4e last step)

The old `tax_records` import writes the old model (taxpayer accounts, declarations, quarterly instalments and monthly payments without a tax file); nothing reads it any more. Production is to be re-imported (product owner, 2026-12-27), so it is replaced by an import of the **opening position on the tax files**. The agency's current spreadsheet is only an example: the template follows the tax file model, and an agency's sheet is transformed into it once. The long-term route is reading the notices, receipts and account statements themselves (P1.0); this import is for migrating what agencies hold in sheets.

**One row per taxable asset and fiscal year**: an owner, a property and, when the property is taxed on several notices (one per lot or co-ownership lot), the `article_number` or `cadastral_reference` that tells them apart. Columns:

| Group | Column | Required | Lands on |
|---|---|---|---|
| Who and what | `owner_code` or `legacy_owner_id` | yes | the owner (taxpayer) |
| | `property_code` or `legacy_property_id` | unless the owner has a single property | the property; its taxable asset is found or created |
| | `fiscal_year` | yes | the year; must be open |
| Taxpayer | `taxpayer_account` | recommended | the taxpayer profile's DGI account number |
| | `taxpayer_type` | no (default: the owner's party category) | individual, individual enterprise or company (decides the default instalment terms) |
| | `accounting_post` | recommended | the post the notice is paid at |
| Asset | `cadastral_reference` | no | the asset's reference at the tax office (parcel, lot) |
| Notice | `article_number` | recommended | the DGI's key on the notice, receipts and account statement (13 digits, starts with the year) |
| | `notice_number`, `notice_date` | no | the notice as printed |
| | `notice_total` | no | a notice recorded by its total (lines to complete), with its instalments |
| | `instalment_terms` | no (default: from the taxpayer type) | the terms printed on the notice |
| Comparison | `estimated_total` | no | the amount communicated to the owner before the notice (the estimate); the register shows the gap to the notice |
| | `previous_year_total` | no | last year's tax, for the register's comparison when last year has no tax file |
| Balances | `arrears` | no | what the taxpayer owed for earlier years at the start of the year (carried in) |
| | `penalties` | no | penalties of the year, as a penalty line |
| | `paid_to_date`, `paid_to_date_on` | no | what was paid towards the arrears and the year, as of that date (source migration, to confirm with the account statement) |
| | `balance` | no (check) | refused when it is not arrears + notice + penalties − paid to date |
| Agency | `internal_notes` | no | the agency's internal note on the tax file (not shown to the owner) |

**Rules.** A row creates what is missing (taxpayer profile, taxable asset, tax file of the open year) and records what it carries; a row without amounts creates the entry alone (product owner). Paid to date pays the arrears first, then the year's instalments by due date; more than is owed is refused. Each row is checked and applied on its own, with the reason when refused (unknown owner or property, year not open, balance not matching). Importing the same file again changes nothing.

**Cross-check with the agency's hierarchy export (2026-12-27).** The example sheet (125 rows) was matched against the hierarchy file (legacy owner and property ids): owner by taxpayer account where the hierarchy holds it, else by name (a company named on the sheet next to a person is that company), property by the owner's single property, the lot number in the parcel, then the neighbourhood and title. 63 rows match with confidence, 16 by neighbourhood or title only (to check), 10 are several lots of one property (several rows on one property, as above), 20 have the owner but several possible properties, 16 have no owner found. The hierarchy rarely holds the taxpayer account (it is the opening position that brings it in), and holds a different number for 7 owners (to check). Some taxed land is not in the hierarchy at all. The transformation therefore produces the template plus a review list; the agency resolves the review before importing.

**What the example sheet lacks**, and the agencies should collect where they can: the owner and property codes (it carries names); the **article number**, the key that matches receipts and account statements; the notice number and date; the instalment terms printed on the notice; the date the paid amount is known at; the payments' own dates and receipt numbers (only a total paid is given, so it is recorded as paid to date until the account statement or the receipts confirm it); and whether a company is taxed on company or individual terms.

**Declarations and the old screens (product owner, 2026-12-28).** The overview and the owner summary still read the old model (declarations), so they show nothing of the tax files: they are rebuilt on the tax files first. The Declarations menu entry stays until P1.3 replaces it: it is today's yearly tax record, not the declaration workflow, and preparing declarations for the owners is critical. P1.3 follows, company declarations first (due 15 January). Decisions for P1.3: D1, the owner does not approve a declaration in general, but the agent can require the owner's approval when creating it (a flag per declaration); declarations are filed on paper for now (the form produced as a PDF), e-filing (e-impots) is on the roadmap.

**Questions answered (product owner, 2026-12-27).** The sheet's notes are internal to the agency. The amount communicated is the estimate, kept with last year's tax. A row without amounts still creates the full entry.

### Findings from the 2026 notices (2026-12-22)

Seven 2026 notices and one 2024 company notice were reviewed (scanned paper, no text layer). No personal data from them is copied here.

1. **Codes.** Every line uses the four mapped codes (000, 001, 005, 014). A let property has 005 at 9% and 014 at 3% on the same base; built property without income has 001 at 0.5% of a much larger base; unbuilt land has 000 at 1%. Lines are printed in either order. Nothing to change in the mapping; the rates are only observed values (the notice is entered as printed), and a CI tax specialist should confirm the 001 rate, since a 2024 company notice shows 4%.
2. **Accounting post.** Printed as a number, a name and an address (for example "908 Recette de l'Impôt Foncier de II Plateaux-I"). The agency's list of posts can therefore be learnt from recorded notices (number and name), as proposed; the address helps the agent who goes there.
3. **One notice per co-ownership lot.** Two lots of the same building and owner get separate notices (one let, one vacant), with separate article numbers and the lot under "Copropriété". A property under engagement can carry several notices in a year; each is its own taxable asset.
4. **One taxpayer, several posts.** The same taxpayer account is assessed at two different posts for two properties, so the same owner appears in two payments. This fits one payment per post (PC5).
5. **Instalment terms are printed on the notice.** The footer states them: "personnes physiques", four equal instalments by 15 March, 15 June, 15 September and 15 December; "entreprises individuelles et personnes morales", two by 15 March and 15 June. Two 2026 notices of companies (SCI) carry the individual footer and 9% and 3% lines; the 2024 notice of another SCI carries the company footer and 4%. The product owner confirms that an SCI is a company for the DGI (the four SCI kinds; the 12% and 15% are the renter withholding rates, already in the pack) and that two instalments stay the default for an SCI, to be checked against its notice. Increment P0.2e: the notice records its instalment terms as printed, defaulted from the taxpayer category (two for a company, SCI included), and the agency corrects them on the notice when the DGI printed other terms; the tax file's instalments follow the notice. The rates are entered as printed, so no rate changes in the pack; a CI tax specialist should still look at the 9% and 3% lines on company notices against the pack's company rates (11% and 4%).
6. **Mobile money.** Every notice prints the USSD codes of Orange, MTN and Moov for paying the DGI, and the account statement has a column for mobile payments in progress. The agency does not pay that way yet (N2); a mobile money payment would come with a receipt like the counter's, so the same receipt rules apply when it does.
7. **Other printed identifiers.** The form number ("N°A"), the issue month ("Mois"), the taxpayer account, and the cadastral reference (section, parcel, block, lot, co-ownership lot). The article number stays the key; the form number is worth keeping for P1.0 (it tells two scans of the same notice apart).

| ID | Question | Answer (2026-12-22) |
|---|---|---|
| N1 | SCIs on individual terms: set the terms per notice, or record the DGI classification once on the profile? | An SCI is a company; two instalments by default, checked against its notice. The terms are set per notice (P0.2e). |
| N2 | Does the agency pay the DGI by mobile money, and with what proof? | Not yet; such a payment would come with a receipt like the counter's. |
| N3 | Catch-up: spread evenly over the coming due dates, or all on the next one? | Spread evenly. A separate payment plan agreed for the arrears must also be supported (P0.4g). |
| 1d | Should next year's plan grow to cover arrears? | Arrears come from the DGI account statement of each year; once recorded they count in the plan and in the catch-up. |
| 1e | Should the year-end release keep back the year's unpaid tax? | Yes: the release keeps back the unpaid obligations (as built in P0.3 part B), arrears from the account statement included. |

**Catch-up when a payment is missed (product owner, 2026-12-22).** When an instalment is missed, the instalments still to come rebalance automatically, arrears included, so the agency sees how much to pay at each coming due date to catch up. Design (P0.4g):

- The DGI's instalments do not change: they stay on the tax file with their own dates, and a missed one stays overdue at the DGI (penalties run from its date). The catch-up is MAAGI's schedule on top of them.
- Catch-up schedule per tax file, computed on every read (never typed or stored): what is still owed (overdue instalments, past years' arrears not deferred, and the instalments not yet due), less open drafts and credits, spread over the coming due dates of the year. Each coming due date shows the DGI amount and the catch-up amount. After the last due date of the year, everything owed is due at once.
- A payment plan agreed with the tax office for the arrears (W13, brought into P0.4g by the product owner's answer to N3) takes those arrears out of the spread and puts them on its agreed dates and amounts; the agency records it on the taxpayer with the tax office's reference and attaches the agreement. A missed date of that plan is overdue in the same way.
- The same target drives the set-aside from rent: a `spread_assessment` or `spread_estimate` plan already spreads what is left of the year over the months left. It also takes the arrears the catch-up includes, within the plan's caps; a gap the caps leave shows as the shortfall.
- Screens: the tax file's instalments show "To catch up" next to each coming date; Pay tax pre-fills the catch-up amount for the next due date; the register (P0.5) shows the catch-up due next.
- Spread evenly over the coming due dates (N3, decided).

### The DGI account statement (fiche de compte)

The DGI issues, on request, an account statement per taxpayer account (NCC) and tax ("IMPOT: Impôt Foncier"), dated and timed, listing every notice ever issued to that account, one row per notice. The sample (November 2026) covers twelve years. Columns:

| Group | Column | Meaning in MAAGI |
|---|---|---|
| Emissions | Ordre | Row number |
| | N° de l'avis | The notice's article number (same 13 digits as "Article N°" on the notice: year, service, a digit, sequence), the key to the tax file |
| | Réf. cadastrale | Cadastral reference of the asset |
| | PC, Libellé PC | Accounting post number and name (the same post list as on notices) |
| | Exercice | Fiscal year |
| | Montant de l'émission | Assessed amount (the notice total) |
| Actes de poursuites | Montant poursuivi, Pénalités | Amount under enforcement and penalties |
| Dégrèvements | Dégrèvement, Abattements, Transferts | Relief granted, allowances, amounts transferred |
| Règlements | Montant réglé, Paiement en cours | Amount paid; mobile payments not yet confirmed by the operator |
| RAR | Reste à payer | What the DGI says is still owed |

A total row closes the table. In the sample, the first seven years are fully paid and five years remain to pay, all with nothing paid. These are arrears, and no notice in MAAGI would show them.

How MAAGI uses it (P0.4f, by hand; read automatically in P1.0 DOC-b):

- The agency records the statement on the taxpayer with its date and the file. Each row is matched to a tax file by article number, else by fiscal year and cadastral reference; a row without a tax file creates a past-year tax file holding the arrears, with the amount issued, as the notice by its total ("lines to complete").
- Penalties and relief become their own lines on that year's obligation; nothing typed earlier is overwritten.
- The DGI's "paid" against MAAGI's recorded payments: when MAAGI has less (the migration case), the difference becomes the opening position (source `dgi_statement`, dated at the statement); when MAAGI has more, the row is a difference for the agency to look at (a receipt the DGI has not booked).
- "Remaining to pay" is then what MAAGI shows as arrears. They enter the catch-up (P0.4g) and the plan's spread, unless an agreed arrears payment plan covers them. The year-end release keeps them back (1e).
- One statement a year per taxpayer is the expected rhythm (product owner); a statement older than the year shows as "statement to request" on the register (P0.5).

**Reference sheet gap explained (2026-12-22).** About 25M of the 2026 payments on the agency's sheet have no record in MAAGI because those tax expenses were not in the import; the next re-import will bring them. Until then the E2E Test Agency, which has a more recent subset, is the better example to test with.

**Delivery order (updated 2026-12-26).** Done: P0.4f, P0.4d, then P0.5 (a, d, b, c, e), brought forward by the product owner. In one batch (`feat/tax-p04-catchup`, product owner 2026-12-26): done, P0.4g (catch-up schedule and arrears payment plans) with two fixes to the owner report's schedule (send the day after a period ends, not on its last day; open the report screens on the latest year with tax files, so January still shows the closing year), P0.4c (advance at payment time), P0.2e (instalment terms from the notice) and P0.4e steps 1 to 3 (expenses linked to the tax files); the old path retired and the opening position import in place: P0.4e complete. After the batch: P1.0 (documents read automatically). In January the agency opens the 2027 fiscal year (rule set `ci-2027`); what each taxpayer still owes for 2026 is carried onto the 2027 tax files, which is what the catch-up spreads.

**Architecture document (requested 2026-12-22).** One architecture reference for the whole property tax area, written from what has shipped: the model (tax files, notices, instalments, payments by source, credits, statements, withholding proofs, funding plans and set-asides, Payment Center allocations), the flows, the events, the country pack's boundary, and each decision with its reason (the W, WH, N, PC and F answers, the soft statement file, allocation chosen by the agent, encrypted account numbers). It goes in `docs/architecture/`, like the commission rules architecture, and replaces reading this proposal's revisions to learn how tax works. Written: `docs/architecture/property-tax-architecture.md` (v1.0, 2026-12-22).

### Implementation status

**P0.1 implemented** (branch `feat/tax-fiscal-profiles`), with the product owner's extensions of 14 December 2026.

- `tax.property_tax_accounts` is the taxpayer profile in place (same ids): `taxpayer_type` (pre-filled from the owner record, nullable only for an owner with no type, changeable by the agency), `dge_dme_sector` (optional), `tax_regime`, `origin` (`manual`, `import`) and an optional declaration fee override.
- The taxpayer classification and each fiscal profile version's `asset_holding` feed estimates only; `ResolveRateCategory` and `EstimateTax` resolve the pair and answer with an error code when an input is missing or inconsistent, while saving is never blocked (§3.0).
- Country rules are a versioned catalog (`tax.rules_catalog`, with its `tax.rules_context`); the yearly rule sets for 2025, 2026 and 2027 are the resolver's output and each rule names its catalog entry. `GET /tax/rules-catalog` exposes the catalog read only. Estimates carry `projection`, their `basis` and the DGI-authoritative note; TVHA uses the base the rule specifies (§3.1).
- `tax.property_fiscal_profiles` is effective-dated; a change closes the current row the day before the new one starts and never edits facts; every version after the first records `change_reason`, `created_by` and `created_at`. `tax.taxable_assets` and `tax.taxable_asset_properties` link an asset to several properties or units. All three tables have forced row-level security.
- The Côte d'Ivoire pack carries rule sets for 2026 and 2027, all `unverified`: rates in basis points (IRF, IPF, TVHA), the fee scale (decree 2024-1115, article 9, per slice, VAT 18%, agency policies allowed), the supplementary triggers (CGI article 177), the statutory calendar snapshot with concrete dates, the internal calendar, legal references and `official_extensions`. The pack's `calendar_template` generates any year's snapshot.
- The agency can charge the declaration fee at the scale, at a discount or not at all (`tax.declaration_fee.*`, owner override on the profile); the forgone fees report lists what it gives up per owner and property.
- `RuleSet.CanDriveAutomation()` is false unless the rule set is `verified` with who and when. Nothing consumes automation yet; `EstimateTax` produces labelled projections only.
- Endpoints: fiscal profiles, taxable assets, rule sets, fee preview and the forgone fees report under `/api/v1/tax/*` (reads `tax:view`, writes `tax:manage`).
**P0.2 backend implemented** (branch `feat/tax-dossiers`, API 1.53.0, migration `20261219072036_tax_fiscal_years_and_dossiers.sql`).

- `tax.fiscal_years` (one per tenant, country and year, with the rule set of that year) and `tax.annual_dossiers` (one per taxable asset and 1 January taxpayer; current owner, registered taxpayer and funding party start as that taxpayer; mutation status; origin), both with forced row-level security.
- `POST /tax/fiscal-years` opens a year, or refreshes an open one, from the active tax engagements: a missing taxpayer profile is created with the classification pre-filled from the owner, a property without a taxable asset gets a parcel named after it, and what the same taxpayer still owed on the asset at the end of the previous year is carried forward. Opening is manual for now; a periodic opening job can follow.
- `tax.tax_notices` holds the DGI notice as the assessment (amounts per tax, currency, source, verification) and `tax.tax_installments` the obligations (dossier, source notice, source). `POST /tax/notices` records a notice and creates its instalments from the year's calendar (4 × 25% for individuals, 2 × 50% for individual enterprises and legal entities, the last taking the rounding remainder); one notice per tax file at a time, and `PATCH /tax/notices/{id}` cancels it with its unpaid instalments. An unknown taxpayer type keeps the notice and returns a warning instead of instalments.
- `GET /tax/dossiers` (paged, search, notice missing or recorded), `GET /tax/dossiers/{id}` and `GET /tax/obligations` (paged, status, due before). An unpaid instalment past its due date reads as overdue; nothing has to mark it.
- Screens (branch `feat/tax-file-screens`): Tax files in the Tax menu (between Declarations and Taxpayers). The list per fiscal year opens a year that is not open yet, searches owner and property, filters on notice missing or recorded, and pages on the server; it shows the notice, paid, still owed (with last year's arrears) and the next due date or overdue count. The tax file shows the taxpayer, asset and properties, totals, the DGI notice (record it with IRF, IPF, TVHA and penalties as on the document, or cancel it) and the instalments with their status. Live e2e test `tests/e2e/live/tax-files.live.ts`.
- The daily installment-due sweep skips instalments of a tax file (decided 2026-12-19): they raise no `tax.installment.due` and draft no owner expense. They are shown on the tax file and paid when the agency pays them, from the owner's tax reserve once P0.3 and P0.4 land. Instalments without a tax file keep the old path until P0.4 retires it.
- Deferred, with their increment: `tax.fiscal_year.opened` and `tax.assessment.recorded` events (P1.2, their first consumer); a notice covering several assets (W5); comparing the notice with the estimate on the tax file screen; linking previously imported declarations, instalments and payments to tax files (§8 steps 3 to 5) with the `tax_records` import re-pointed to tax files.

**P0.3 part A implemented** (branch `feat/tax-funding-plans`, API 1.54.0, migrations `20261219085129_tax_funding_plans.sql` and `20261219085130_ledger_owner_tax_reserve_bucket.sql`).

- `tax.funding_plans` and `tax.funding_plan_versions` (forced row-level security). Versions follow §4.2: draft, proposed, approved, active, superseded, terminated, rejected, withdrawn; only one version is in negotiation at a time and a proposed version is never edited. Approval in the owner portal records the portal user, time, IP and version; an approved version whose `effective_from` is reached becomes active and supersedes the previous one. `termination_handling` (`release_to_owner`, `apply_to_obligations`) is stored on each version. New permission `tax:plan_propose`.
- Owner tax reserve: `owner_bucket = tax_reserve` on owner ledger legs. A set-aside posts two owner legs that net to zero (out of available funds, into the reserve; categories `owner_tax_reserve` and `owner_tax_reserve_release` for a release), so the balance does not move and the reserve is read from the ledger. The funds read model returns `tax_reserved` and `available = balance + deferred − in_progress − tax_reserved`; the payout and advance funds checks exclude the reserve. Each movement is a `reserve_held` statement line.
- Not yet: deductions hooked into rent allocation and payouts (step 3), funding requests, approval by SMS or WhatsApp link with a one-time code, the owner notification on proposal, a daily job activating versions approved before their start, the owner withdrawing an approval. Vendor payments and expense approval have no available-funds check today, so the reserve is protected where the payout and advance checks apply. Open questions W8 and W10 are modelled as version fields.
- The declaration model of §3 and the workflow of §10 P1.3 are design only; implementation is P1.3. Today's Declarations screen (yearly tax records with instalment payments) stays until then.
- P0.1 screens (branch `feat/tax-fiscal-ui`): the Tax menu reads Overview, Declarations, Taxpayers and Reports; taxpayer profile card on the taxpayer detail; agency default declaration fee in Agency configuration; Reports gains Declaration fees (owners paged, most forgone first, search on owner and property, active owners by default with inactive ones counted and badged, deleted owners left out) and Tax rates. Owners are named with their title where the agency shows titles.

**P0.2d implemented** (branch `feat/combo-import-tax`, API 1.77.0, migrations `20261221224215_tax_rules_ci_notice_line_nature_codes.sql` and `20261221224221_tax_notices_as_printed.sql`).

- **Lines as printed.** `tax.tax_notice_lines` gains `position`, `nature_code`, `nature_label`, `base_amount` and `rate_bps`; `component_code` becomes optional (a line needs a nature code or a component). `POST /tax/notices` takes each line as printed (`nature_code`, `nature_label`, optional `base` and `rate_bps`, `amount`); the component comes from the pack's mapping of the code unless the line names one. A component recorded without a nature code still appears once; two printed codes may map to the same component. Lines recorded before keep their component and have no nature code. The notice total is the sum of the lines; `total`, when sent, must equal it (`tax.assessment.total_mismatch`). Instalments are created from the total as before.
- **Article number.** `tax.tax_notices.article_number`, entered on the notice form; spaces are removed and only digits are accepted (`tax.assessment.invalid_article_number`). The 13-digit, tax-year prefix shape is the authority's and is not enforced in code.
- **Total-only notices.** `total_only: true` with `total` and no lines records a notice by its total (migration of a past year); it is stored with `lines_status = to_complete` and its instalments come from the total. `PATCH /tax/notices/{id}` with `action: complete_lines` enters its lines (and the article number when not yet recorded). Rule chosen: the lines must add up to the recorded total. The instalments were created from that total, so a different total is a correction made the existing way (cancel the notice and record it again), never a silent change of the assessment or of the instalments. The notice's total stays in `tax.tax_notices.amount`, which the tax file totals and the tax set-aside (`spread_assessment`) now read instead of summing lines, so a total-only notice counts.
- **Nature codes in the pack.** New catalog rule key `notice.dgi_codes` (entry `ci.notice.dgi_codes.v1`, from 2025), resolved into each rule set as `dgi_codes` (code, the label as printed, labels per language, optional component); `RuleSet.NatureCodeLookup` is the lookup, and a rule set is invalid if a code maps to a component the year does not have. Delivered with `cmd/tax-country-rules` (merge migration `20261221224215`), so the stored rule sets equal the resolver's output. v1 seeded code 000 unmapped. v2 (`ci.notice.dgi_codes.v2`, merge migration `20261221234524`) maps the four codes seen on sample notices of 2022, 2024 and 2026:

  | Code | Nature as printed | Rates seen | Component |
  |---|---|---|---|
  | 000 | Patrimoine foncier non bâti sans revenu | 1% | IPF |
  | 001 | Patrimoine foncier bâti sans revenu | 4% company (2024); 0.5% individual (2026, three notices) | IPF |
  | 005 | Patrimoine foncier bâti avec revenu | 9% individual | IPF |
  | 014 | Revenu foncier bâti | 3% individual | IRF |

  The three "patrimoine foncier" codes are the same tax (IPF) on property with or without income; only the base and the rate differ, which the classification and the five base kinds of P0.2c cover. The 2022 notice (014 at 3% and 005 at 9%, individual) matches the pack's IRF and IPF rates. Codes not seen yet (TVHA, penalties, apartments in co-ownership) stay unmapped until a notice shows them.
- **Unmapped lines.** A code the pack does not know, or knows without a component, is kept with the printed label and flagged (`unmapped: true` on the line, `unmapped_lines` on the notice); it is never forced into a component. `GET /tax/dossiers/{id}` returns the year's `nature_codes` for the form.
- **Component split tolerant.** The split by component is used today only by renter withholding credits (`credits_components`): there is no estimate comparison or component report yet. A credit against components is held (`held: true`, totals `credits_held`) when the tax file has a notice and no line of it is mapped to one of those components (a total-only notice, or unmapped lines only); a held credit does not reduce what is outstanding until the lines carry such a component. Without any notice the credit behaves as before. The list and the detail compute it the same way.
- **Screens.** The notice form takes the article number and a lines editor (code with the pack's codes as suggestions, nature filled from the pack for a known code, base, rate in percent, amount computed from base × rate until typed, the tax a code counts as or "Not linked to a tax"), or "Record the total only" with the total. The notice shows its lines, an "unmapped" flag per line, the "Lines to complete" badge and an "Enter the lines" form that only saves when the lines equal the total. The tax file list marks a file whose notice has lines to complete; the tax file shows held credits. Live e2e test `tests/e2e/live/tax-files.live.ts` updated.
- **Not yet.** Mapping more nature codes (needs more sample notices) and the generic `other` component; reading the notice automatically (P1.0); the article number as the matching key for receipts and account statements (P0.4b, P1.0); releasing a held credit by hand (it applies as soon as a corrected notice carries a mapped line).

**P0.4a implemented** (branch `feat/combo-import-tax`, API 1.78.0, migrations `20261221232549_tax_installment_paid_from_payments.sql` and `20261221232550_tax_funding_plan_payment_records.sql`).

- **Paying from the reserve.** New ledger category and source type `owner_tax_reserve_payment`. `OwnerTaxReserveService.PayFromReserve` posts one owner leg in the `tax_reserve` bucket (negative, purpose `paid_on_owner_behalf`), sourced on the caller's record (the allocation of P0.4b) and keyed on a ledger transaction id derived from the tenant and that source, so paying the same source again posts nothing. It needs no plan version, runs in the tenant's transaction under the owner account lock, is refused with `tax_reserve_insufficient` above what the reserve holds, and moves the stored owner balance with the leg. The reserve and the balance go down together; available funds do not move. Each payment is its own ledger transaction: the projector's replay guard skips any transaction that already has legs, so the owner legs cannot share the disbursement's transaction as §10 first planned. The owner funds sheet shows the leg as an expense line. Nothing calls it yet (P0.4b).
- **`tax_payment` projected.** A sent tax authority disbursement now posts its agency legs, keyed on the disbursement: leg 0 agency cash out (`agency_tax_payment`); leg 1, for the part not drawn from owners' reserves, a debit of the agency's commission bucket (`agency_tax_payment_cost`), the agency's own cost. The disbursement will carry the reserve part as `from_reserve_amount` in P0.4b; until then the whole amount is the agency's cost. Decision taken (to confirm): a payment with no allocations charges no owner (decision of 2026-12-19: nothing is charged to an owner before a payment is allocated to their instalment). It nets out exactly as a vendor payment the agency bears (commission −X at accrual, cash −X at payment). Posting the cash leg alone, as §10 first said for "the agency's own tax", would leave client cash short with nothing owed against it. Charging an owner would mean guessing whose tax it is. The advance part of P0.4c will replace leg 1 for the advanced amount.
- **Funding source** `tax_reserve` for tax authority payees (was `tax_withheld`); screens say "Owners' tax reserve" / "Réserve d'impôt des propriétaires", and the payment form's wording no longer speaks of tax withheld from owners.
- **One payee per accounting post.** The payee id of the tax authority is derived from the agency and the accounting post code of the pack (`tax.authority.accounting_posts`), or from the agency alone when no post is named. `POST /disbursements` takes `accounting_post` for payee type `tax_authority` (refused for any other payee, and checked against the pack through the financial module's port `TaxAuthorityPostResolver`, implemented in bootstrap). The server sets the payee id whatever id was sent, and the payee snapshot keeps the post. `GET /tax/authority` returns each post's `payee_id` and the authority's own. The payment form lists the posts, and the saved account of a post is found again. Côte d'Ivoire's pack lists no accounting post yet, so for now the form pays the authority itself, still with one stable payee.
- **Instalment paid amounts recomputed.** `tax.tax_payments.installment_id` links a payment to the instalment it pays, and `property_id` is optional. The paid amount and status of an instalment are recomputed under a row lock from its completed payments, never incremented. Legacy payments without a link still count for the file-less instalment matching their tax account, year and quarter. The `expense.paid` reverse path records the paid expense as the instalment's payment, with an id derived from the expense, so a redelivered event inserts nothing. The handler takes the expense and tenant ids from the wrapping event when the payload lacks them. The record payment path links its payment instead of incrementing. The migration turns each paid tax expense into such a payment row, with the same derived id, so amounts already counted keep counting. P0.4b adds sent allocations to the recompute.
- **Plan records of kind `payment`.** `tax.funding_plan_set_asides.kind` gains `payment`, unique per ledger transaction like a release. What a plan holds is set-asides less releases less payments, so a year-close release no longer counts money already paid. `FundingPlanService.RecordReservePayment` is the seam P0.4b calls once a payment is sent.
- **Also.** The ledger category filters accept `tax_payment` and the three reserve categories.
- **Not yet (P0.4b and later).** The allocations table, `tax_allocations` on `POST /disbursements`, the Pay tax dialog, posting the owner legs on send and committing open drafts' reserve parts in the funds read model (P0.4b); the advance for a shortfall (P0.4c); owner statement lines for payments from the reserve and the reserve summary (P0.4d; until then a reserve payment shows on the funds sheet but not as an owner statement line); the accounting post list for Côte d'Ivoire (pack data to collect from the DGI).

**P0.4b implemented** (branch `feat/combo-import-tax`, API 1.79.0, migration `20261222000200_tax_payment_allocations.sql`).

- **Allocations.** New table `tax.tax_payment_allocations` (forced row-level security on `app.current_tenant()`, grants to `app_user` and `app_readonly`): one row per payment and instalment, with the tax file, owner, taxable asset, first property of the asset, the owner's plan and version covering the asset (when there is one), the accounting post, `amount = from_reserve_amount + advance_amount`, status `planned`, `sent` or `released`, the reserve leg's ledger transaction and the receipt columns P0.4d fills (`receipt_status` starts `missing`). The id is derived from the tenant, the payment and the instalment, so saving it again inserts nothing. No foreign key to the disbursement table: the financial module reaches the table only through its port.
- **On the owners' behalf (decided 2026-12-22).** A new `tax_authority` disbursement must carry `tax_allocations: [{obligation_id, from_reserve, advance}]` (`TAX_ALLOCATIONS_REQUIRED`; refused for any other payee). The P0.4a agency-borne leg (`agency_tax_payment_cost`) now posts only for a tax authority draft created before this change (no allocations) and for the advance part P0.4c will add; a payment with allocations posts none for its reserve part. The generic payment form no longer pays the tax authority: it steers to Pay tax.
- **Draft (locks and checks).** `POST /disbursements` with `tax_allocations` runs in one tenant transaction: the tax module (through the financial module's port `TaxPaymentAllocator`, implemented in `cmd/api/bootstrap/modules/tax_payment_allocation_wiring.go` over `TaxPaymentAllocationService`) locks the instalments in id order and refuses one not found, paid, cancelled or waived, in another currency, at another accounting post than the payment's, or allocated above what it still owes after other open drafts; it saves the allocations as planned. The financial module then locks each owner's account (owner id order, after the instalments: the fixed lock order) and refuses an owner whose reserve part exceeds the reserve less what other open drafts hold (`OwnerTaxReserveService.LockOwnerReserve`). The disbursement row is saved last (its store writes in its own transaction), so a refused draft leaves nothing. `amount` must equal the sum of the allocations; `advance` must be 0 (P0.4c seam, `TAX_PAYMENT_ADVANCE_NOT_AVAILABLE`, `TaxPaymentAdvanceAllowed = false` in the tax domain). Error codes are the design's `tax.payment.*` codes, worded in the disbursement API's style (`TAX_PAYMENT_OBLIGATION_OVERALLOCATED`, `TAX_PAYMENT_RESERVE_INSUFFICIENT`, `TAX_PAYMENT_CURRENCY_MISMATCH`, `TAX_PAYMENT_MIXED_POSTS`, and others in the CHANGELOG).
- **Send.** `mark_deposited` on a payment with planned allocations, in the same transaction: per allocation (owner id order) `PayFromReserve` posts the owner leg out of the reserve, sourced on the allocation (its ledger transaction derived from it); the tax module marks the allocations sent (a replay changes nothing), recomputes each instalment's paid amount and status (the recompute now adds sent allocations to the instalment's payments), records the plan's reserve payment (`FundingPlanService.RecordReservePayment`, kind `payment`) and raises `tax.payment.recorded` per tax file (already bound to `tax-events`); then the disbursement's `tax_payment` transaction is posted with `from_reserve_amount`, so the projector posts the agency cash leg and no agency cost for the reserve part. A payment of instalments is sent in one go (`DISBURSEMENT_PAYS_TAX_IN_FULL` on partial payments) and its amount cannot be edited. A reserve that fell below the payment since the draft (a release in between) refuses the send with `TAX_RESERVE_INSUFFICIENT`.
- **Cancel or fail** before sending releases the planned allocations: the instalments and the reserve parts are free again.
- **Pay tax list.** `GET /tax/obligations` takes `payable=true` (instalments still to pay of every fiscal year, past years first, then by due date), `owner_id` and `accounting_post`, and returns per row `fiscal_year`, `accounting_post` (the pack's code of the post the taxpayer profile names, empty for the authority itself: Côte d'Ivoire's pack lists no post yet), `allocated` and `payable`, and the funding: `reserve_available` (the owner's reserve, read from the ledger through the tax module's port `OwnerReserveReader`), `reserve_committed` (held by open drafts), `proposed_from_reserve` (rows taken in list order per owner, each up to what it still lets allocate, until the free reserve is used) and `shortfall`. `GET /tax/dossiers/{id}` returns `payments` and the same instalment fields.
- **Screens.** Payment Center: a Pay tax action and dialog (design-system components): instalments due grouped by accounting post, arrears of past years badged and first, ticked by default when overdue, of a past year or due within 30 days; per owner the free reserve, what the dialog plans from it and the shortfall, which blocks sending until the amounts are lowered ("Use what the reserve holds" caps them); totals per post and overall; one disbursement per post. The disbursement drawer lists the instalments a tax payment pays; the tax file has a Payments section (status, from reserve, receipt missing) and instalment badges paid, partial and "In a payment". EN and FR. Live e2e test `tests/e2e/live/tax-pay-from-reserve.live.ts` (skips with a reason when no owner has a free reserve and a payable instalment, since a reserve cannot be seeded in one test).
- **Product owner decisions applied (2026-12-22).** `PAY_TAX_DEFAULTS` in the Pay tax helper of the frontend: instalments ordered by due date, arrears included (PC6; the server's `payable=true` list still sorts past years first, and the dialog re-sorts); partial payment allowed up to what the reserve holds, the full remaining amount pre-filled (PC2); one disbursement per accounting post (PC5). The advance stays off (`offerAdvance`, `TaxPaymentAdvanceAllowed = false`) until P0.4c builds it (PC1).
- **Not yet.** The shortfall advance (P0.4c); receipts per tax file and the owner statement lines (P0.4d; until then a reserve payment shows on the owner funds sheet, not as a statement line); committing open drafts' reserve parts in the owner funds read model (they are counted by the Pay tax checks and list, not on the Funds tab); the old `tax.installment.due` path (P0.4e); owner-direct payments and the opening position (P0.4f); accounting posts for Côte d'Ivoire (learnt from notices).

**P0.4f backend implemented** (branch `feat/tax-statements`, API 1.81.0, migration `20261222121643_tax_dgi_account_statements_and_direct_payments.sql`). The screens are the next step.

- **Tables.** `tax.dgi_account_statements` (taxpayer profile, owner, account number as printed, statement date and time, tax label, file id, status `draft` or `recorded`, currency, the total row as printed in nine columns, created and recorded by and when) and `tax.dgi_account_statement_rows` (the statement's columns, then what recording did: tax file, `match`, opening payment, withholding pending, penalty and relief recorded, differences as JSON), both with forced row-level security on `app.current_tenant()` and grants to `app_user` and `app_readonly`. `tax.tax_payments` gains `source` (`owner_direct`, `dgi_statement`, `migration`; older rows stay empty), `dossier_id`, `statement_id`, `payment_group_id`, `receipt_status` (`missing`, `received`, `verified`, `statement`) and the status `in_progress`; `tax.tax_installments.kind` (`instalment`, `penalty`) and source `dgi_statement`; `tax.tax_credits.source` gains `dgi_relief`; `tax.annual_dossiers.origin` gains `dgi_statement`; `tax.tax_notices.accounting_post`, filled from each notice's taxpayer profile.
- **Routes.** `POST/GET /tax/account-statements`, `GET/PATCH /tax/account-statements/{id}` (edit a draft, `action: record`); `PATCH /tax/dossiers/{id}` with `record_owner_payment`, `record_paid_to_date` and `cancel_payment`; `PATCH /tax/notices/{id}` with `set_accounting_post` (and `accounting_post` on `POST /tax/notices`). Reads `tax:view`, writes `tax:manage`, through the existing method gate. `GET /tax/dossiers/{id}` returns `outside_payments` and `accounting_post`.
- **Recording** (one transaction, statement locked, so a statement records once, `tax.statement.already_recorded`). Per row: (1) the tax file by article number, else by fiscal year and the cadastral reference of the taxpayer's assets; a tax file or an asset of another taxpayer refuses the whole statement (`tax.statement.other_taxpayer`, row position in the details); a row with neither a tax file nor an asset of the taxpayer is `unmatched` with a difference. (2) No tax file: the asset's past-year tax file (origin `dgi_statement`) is created, with the fiscal year opened when the tenant has none, a notice recorded by its total (the amount issued, `lines_status to_complete`, the article number, the row's accounting post) and its instalments from the pack's calendar of that year. (3) Penalty: an instalment of kind `penalty`, source `dgi_statement`, due at the statement's date; relief and allowances: one `dgi_relief` credit; transfers stay on the row (F3). Only the difference to what the file already holds is added, so a later statement adds only its delta. (4) Paid: MAAGI's side is the instalments' paid amounts (payments, sent Payment Center allocations, earlier opening payments) plus the credits of renter withholding; the DGI's extra is first attributed to renter withholding still awaiting its proof for that owner, asset and year (`tax.withholding_proofs` not verified or credited, by the year of the rent's period): `withholding_pending`, nothing written; the rest is an opening payment (source `dgi_statement`, dated at the statement, `receipt_status statement`) applied to the instalments by due date. When MAAGI holds more, nothing is written and the row carries `paid_in_maagi_not_booked`. (5) The remaining of the file (instalments less paid less applied credits, arrears carried in left out) is compared with the DGI's reste à payer: a gap is `remaining_gap`. (6) A payment in progress is a payment with status `in_progress` (no instalment, never counted); a later statement replaces it (confirmed: the opening payment above counts it; dropped: cancelled). Differences: `paid_in_maagi_not_booked`, `remaining_gap`, `issued_mismatch`, `penalties_lower`, `relief_lower`, `unmatched`, `unapplied_payment`, `taxpayer_type_required`, `relief_not_recorded`, `no_calendar`.
- **Payment by the owner** (`record_owner_payment`): one `tax.tax_payments` row per instalment (source `owner_direct`, paid by the owner, grouped by `payment_group_id`), counted at once, `receipt_status missing` until a receipt number is given (F6), no ledger leg, the owner's reserve untouched (F5). Without allocations it pays the owner's instalments of the asset, past years first, by due date. It raises `tax.payment.recorded` per tax file touched (payload `source owner_direct`, `payment_id`). `cancel_payment` while no receipt is verified. **Paid to date** (`record_paid_to_date`): the amount above what MAAGI holds, source `migration`, applied by due date to the file's own instalments; below what MAAGI holds it is refused with `tax.payment.paid_to_date_below_held` and `held` in the details; equal writes nothing.
- **F2.** A payment by the owner, or a verified renter withholding credit (`WithholdingProofService`), lowers the opening payments of the same tax file by the amount (oldest instalment first, never below zero, a fully replaced payment is cancelled); the replacement is keyed on the payment or the credit, so a replay replaces nothing twice. A receipt (P0.4d) will do the same through the same method.
- **The accounting post on the notice.** Obligation lists, the tax file and the allocation checks read the post of the file's notice, and the taxpayer profile's only for a file without notice; the profile's post is the default for a new notice. The post is a plain code as printed, not yet checked against the pack (as before).
- **Events.** `tax.account_statement.recorded` (stream `tax-events`, config and architecture test), through the outbox in the recording transaction, with each row's match, opening payment and difference codes. Rows of a failed recording leave nothing behind.
- **Decisions taken, to confirm.** (1) A row matched to a tax file that has no notice records the notice by its total, as for a created file (otherwise there would be no instalment to apply the payment to). (2) A past year the pack has no rule set for takes the instalment calendar of the nearest year the pack has (earlier first), with the same month and day; the fiscal year is opened with that rule set id. (3) The notice's issue date for a created file is the statement's date (the real one is not on the statement). (4) The relief credit needs a property on the asset; without one the row carries `relief_not_recorded`. (5) A statement's account number is stored as typed (not encrypted like the profile's number) and not compared with the profile's; the statement's file id is optional. (6) A payment by the owner, with no allocations, takes the oldest instalments of the same taxpayer and asset up to the file's year; with allocations, any instalment of the same taxpayer. Payments still held by open Payment Center drafts are not deducted from an instalment's room.
- **Not yet.** The screens (account statements tab, payments section actions, owner page statement date). The agency's list of accounting posts learnt from notices and statement rows: no such list exists yet, so nothing is stored; TODO when the posts list is built (number and name from `accounting_post` and `accounting_post_name`). Receipts (P0.4d: `record_receipt`, `verify_receipt` and the `tax.receipt.verified` event). Differences as tasks (P0.5). Reading the statement automatically (P1.0 DOC-b). The live test on the "E2E Tax" owner on dev.

**P0.4f screens implemented** (frontend `maagi-ui`, same branch). Tax menu, "Account statements" (`/property-tax/statements`): list with taxpayer and status filters, "New statement" (`/property-tax/statements/new`) and the statement page (`/property-tax/statements/:id`). Entry: taxpayer picked from the taxpayer profiles, account number, date and time, statement file (files module), then a grid following the paper statement's columns with the total row typed apart and a live "rows add up / differ by X in column" check; Save draft; Record (design system confirm dialog; refused until the rows add up to the total). The recorded page shows each row's outcome (matched by notice number, matched by year and property, past year created, not matched), a link to its tax file, what was recorded (opening payment, withholding pending proof, penalty, relief, payment in progress) and its differences in plain words with the DGI's and MAAGI's amounts. Tax file page: the Payments section lists Payment Center payments and `outside_payments` together with their source, status (In progress shown apart and not counted) and receipt status, cancel where cancellable, and the actions "Record a payment by the owner" (instalments optional, pre-filled by due date) and "Paid to date" (refusal shown with the amount MAAGI holds); penalties show among the instalments; the notice shows and edits its accounting post (`set_accounting_post`) and the tax file shows it. English and French. Pay tax needed no change: it groups by the post the API returns. Not done: the statement date on the owner page, the accounting-post list learnt from notices (no such list yet; the post field suggests the country pack's posts), the instalment choice of an owner payment lists this tax file's instalments only (the automatic spread covers past years), the taxpayer picker loads the first 500 taxpayer profiles (`GET /tax/accounts` has no search).

**P0.4f statement file** (same branch, API 1.81.0). The file is a soft requirement: requiring it before recording stalls an agent who has the paper statement and no scan yet, and invites uploading any file to get past the check. Recording works without it. The statement returns `file_missing`; the list shows a "File missing" badge and filters on it (`file_missing`); the statement page explains it and attaches or replaces the file on a recorded statement (`PATCH /tax/account-statements/{id}`, `action: attach_file`, `file_id`; the typed content does not change). Attaching the file of a recorded statement raises `tax.account_statement.file_attached` (`tax-events`); `tax.account_statement.recorded` carries `file_missing`. Recording asks for confirmation with a sentence saying the statement will be marked until its file is attached. Next, in P0.5: a recorded statement without its file counts as a missing document on the register and opens a task, which the `file_attached` event closes; a statement's differences can only be closed once its file is attached. Not planned: an agency setting "require the statement file before recording", added only if an agency asks. P1.0 (reading the statement automatically) starts from the file, so the file is there by construction.

**P0.4d receipts core implemented** (branch `feat/tax-receipts`, API 1.82.0, migration `20261222171937_tax_receipts.sql`). The backend core of the receipt; the screens, the DGI lookup and the owner side are the next increments.
- **Data.** `tax.tax_receipts` (number, date, post, taxpayer, payer, payment mode and reference, amount, currency, file, the photo kept when the official PDF replaces it, status `reading`, `to_complete`, `received` or `verified`, `verified_source` agent or dgi, `dgi_link`, and the lookup columns `lookup_attempts`, `lookup_error`, `lookup_at` that the lookup task will use without another migration) and `tax.tax_receipt_lines` (one row per allocation or payment; a payment is proven by one receipt only, enforced by a unique index). A number is unique per tenant and post. `receipt_id` on `tax.tax_payment_allocations` and `tax.tax_payments`; the allocation's number, date, document, verified by and at columns are gone (R1), `receipt_status` stays the field every screen reads. Forced row-level security and grants as for the statements. The migration gives each payment by the owner typed with a receipt number a receipt, per tenant, post and number (a number printed once is one receipt even when two payments carry it), status `received`, no file.
- **Service.** Recording checks that each payment exists and was sent (an allocation) or counts (a payment by the owner), is at the receipt's post (a payment whose post is not known fits any), is in the receipt's currency and is proven by no other receipt. A payment id may name a whole payment by the owner (all its rows). The lines need not add up: `gap` is returned (R4). A receipt recorded from its file alone is `to_complete`; a `ReceiptReader` port, nil for now, is where the lookup task queues the reading and sets `reading`. Editing replaces the lines and releases the old payments; verifying needs the file; unverifying and removing send the payments back to received and missing. Writes are tax:manage (there is no finer manager permission in the tax area), reads tax:view.
- **Payments by the owner.** Typed with a receipt number, the payment creates its receipt in the same transaction (or joins the receipt of that number at the same post that is not verified); cancelling takes it off the receipt, which is removed when it has no payment and no file, and waits as `to_complete` when it has a file.
- **Read side.** `receipt_id` and `receipt_number` on `payments` and `outside_payments` of `GET /tax/dossiers/{id}` and on `tax_allocations` of `GET /disbursements/{id}`.
- **Events.** `tax.receipt.recorded` and `tax.receipt.verified` on `tax-events`, with the lines, tax files and owners.
- **Not done.** The DGI lookup (QR link, country pack capability, River job, platform and agency switches); the owner statement's Property tax section; the owner portal endpoints; the owner messages; the screens; `reading` is never set yet.

**P0.4d receipts read from the DGI implemented** (same branch, API 1.82.0, no migration).
- **Country pack.** The `receipt_lookup` capability, Côte d'Ivoire only.
  - It accepts only `https://e-impots.gouv.ci/services/index/document-qrcode/id1/<token>/id2/<number>/id3/<hex>`.
  - It fetches `<link>/direct/1` and reads the PDF's text layer: number, date, accounting post, NCC, payer, payment mode, reference, amount, and the rows of section 04.
  - A layout it does not know, or rows that do not add up to the amount, are refused. Nothing is guessed.
- **QR code.** A receipt recorded from its file has its QR code read at once on the server, in pure Go (gozxing). JPEG and PNG work. For a PDF, the links in its text layer and its embedded JPEG scan are read.
  - The top-right corner is also tried enlarged: on a real scan the code's modules are two or three pixels wide, and the code read only once enlarged.
  - The link fills `dgi_link` and the number. A typed number that differs is refused (`tax.receipt.link_number_mismatch`).
- **Switches.**
  - Platform switch per country: `tax.receipt_lookup.enabled` in the country profile's `tax` section, on unless set to false.
  - Agency setting: `tax.receipts.dgi_lookup`, a bool knob, default on.
  - An agency cannot turn on what the platform turned off.
- **Reading the official PDF.** The text comes from poppler's `pdftotext` (added to the API image): the authority's receipts are written by Word with a hybrid cross-reference that the pure-Go reader cannot open, which stays as the fallback. Checked on a real official receipt (2026-12-22): every field and the three rows read, and the rows add up to the amount.
- **Background job.** Where the lookup is on, the receipt is stored `reading` and the River job `tax_receipt_lookup` (queue `tax_receipts`) fetches the official PDF.
  - Limits: 20 s timeout, 5 MB, PDF only, no redirect off the host, one request per 2 s per process, and only the link is sent.
  - It makes 3 attempts (10 then 50 minutes apart), after which the receipt waits as `to_complete` with `lookup_error`.
- **Result.**
  - On success the official PDF becomes the receipt's file and the photo is kept.
  - Each row is matched to a sent allocation or a completed owner payment without receipt, by notice article number, amount, currency and post. The NCC is compared with the matched payments' taxpayer profile.
  - A receipt that matches fully is `verified` with `verified_source dgi`. Otherwise it is `received` or `to_complete`, with `lookup_issues` codes.
  - Staff screens get `tax_receipt.changed` on the financial SSE stream.
- **Gaps.**
  - No PDF rasteriser: a PDF scan that is not an embedded JPEG, or a vector QR code, gives no link.
  - A receipt whose number was already typed at the same post ends `to_complete` (`duplicate_number`) instead of merging.
  - A receipt recorded with payments ticked is not looked up.
  - A tax file is matched on its first notice's article number only.

**P0.4d owner side implemented** (same branch, API 1.82.0, migration `20261222174746_tax_owner_tax_notices.sql`).
- **Statement.** The owner statement has a "Property tax" section.
  - The tax reserve: opening, set aside, paid to the authority, released, closing. These are read from the `tax_reserve` bucket legs.
  - One line per payment of the period, with its receipt status and number. Agency payments come from the reserve legs through their allocation. Payments by the owner are marked "paid by you".
  - It is kept apart from the expenses, and the balance to remit does not change. It is left out when the owner has no reserve activity and no tax payment.
  - The preview carries `property_tax`.
  - The section is in the statement template `owner_account_statement_modern.hbs`, which tenants receive by upload, so it must be uploaded again to tenants.
- **Portal.**
  - `GET /owners/me/tax/files` lists the owner's tax files: what is paid by source, what remains, the next due date, and the payments.
  - `GET /owners/me/tax/receipts/{id}/file` opens only a verified receipt that covers one of the owner's payments.
- **Messages.** Both go by email, SMS and WhatsApp, from templates the agency can override.
  - When the agency pays from the reserve: one message per owner per disbursement. The right to send is a row of `tax.owner_tax_notices`, inserted before the send.
  - When a receipt is verified: one message per owner per receipt. The email carries the receipt PDF; the texts carry the Tax Center link.
  - A payment by the owner sends nothing.
- **Notes.**
  - The WhatsApp templates `tax_payment_notice` and `tax_receipt_notice` need approval with the provider.
  - A message left in `sending` after a crash is not retried, as for payout notices.
  - The tenant-delete script covers every tax table (fixed 2026-12-28).

**P0.4d screens implemented** (frontend `maagi-ui`, same branch).
- **Tax → Receipts list** (`/property-tax/receipts`).
  - Filters: post, status, file missing, taxpayer, dates, number.
  - Receipts can be added from several PDF, JPEG or PNG files at once. Each file is uploaded and posted with `file_id` only.
  - Receipts being read from the DGI update live on `tax_receipt.changed`, with 10 s polling for 2 minutes if the stream is down.
- **Receipt page** (`/new`, `/:id`).
  - It edits the header, attaches or replaces the file, shows the kept photo and the DGI link, and states every lookup issue in plain words.
  - A picker offers the payments without a receipt at the receipt's post (`GET /tax/receipts/candidates`). Typing an article number ticks the match, amounts default to the payment's, and the gap is shown.
  - Save, Verify (disabled with the reason), Reopen and Delete use the design-system confirm.
- **Tax file, Payments section.** Each receipt number links to its receipt. A paid payment without a receipt offers "Record a receipt", with the payment and post pre-ticked; a received receipt offers a link to verify it.
- **Payment Center drawer.** The receipt status and number per allocation, and "Record a receipt" for the disbursement.
- **Owner portal Tax Center.** A "Tax files" section: assessed, paid by source, remaining, next due, and the payments with their receipt status. "View receipt" appears when the receipt is verified.
- **Agency configuration.** A toggle for "Read receipts from the DGI".
- **Language.** English and French; "receipt" is "quittance" in French.
- **Live test.** `tests/e2e/live/tax-receipts.live.ts` covers recording from the tax file, verify, reopen and delete, and a receipt from its file alone.
- **Not done.**
  - Owner and instalment on saved receipt lines: the response does not carry them.
  - The owner portal section is not covered by a live test: there is no portal user for the test owner.

**P0.4e steps 1 to 3 implemented** (branch `feat/tax-p04-catchup`, API 1.93.0, migrations `20261226191223_tax_expense_links.sql` and `20261226200312_tax_expense_links_earlier_year.sql`). Architecture reference v1.10, §13.11 and §18.
- **Audit**: "Tax paid through expenses" (from the register) lists the agency's paid property tax expenses of owners, with totals and the count of old instalments without a tax file. Money held back for the tax (purpose `reserve_held`, "Provision …") is left out: it was not paid to the tax office. An expense funded by an advance to the owner is marked; it did pay the tax. On dev, the E2E Test Agency shows 32 expenses; 0 old instalments without a tax file.
- **What each expense paid** (product owner, 2026-12-26): the expense names the owner, not the property, and carries only its statement's date, while it may have paid the year before ("Acompte Impôt Oct 25" was collected in October 2025 and sits on a 2026 statement). The agency chooses for each: a tax file of the statement's year or the year before (it pays the instalments by due date, the rest waits until the notice is recorded), or "earlier year, covered by the account statement". Nothing is preselected or linked automatically; the tax file the statement's year would give (the owner's single tax file of that year, or the file of the owner's single property) is a hint. Unlink undoes either.
- **Import**: no automatic linking (the year cannot be told from the line); imported tax expenses wait on the audit page.
- **Old path retired** (product owner, 2026-12-27: production is to be re-imported, so no production audit is needed): the daily instalment-due sweep and its SECURITY DEFINER function, the expense-drafting handler and the reverse handler are removed (migration `20261227065057_tax_drop_installment_due_sweep.sql`, architecture §18).
- **Opening position import** (API 1.94.0, migration `20261228044944_tax_dossier_opening_position.sql`, architecture §13.12): replaces the old `tax_records` import, with the template of "Opening position import" below; the agency's sheet is mapped onto it (column-mapping step, French aliases). Taxpayer account numbers are stored as printed on the notice, without spaces (product owner, 2026-12-28). Tested: service (full entry, arrears paid first, run again, refusals), import (amounts, validation, errors), mapping (the example sheet's headers), smoke `scripts/ops/smoke-e2e-tax-record-import.sh` on dev. Started from the register and the tax files list ("Import the opening position"), which open the import on its template step: the template downloads as `situation_fiscale_ouverture_modele.csv` (`tax_opening_position_template.csv` in English) with the columns described next to it; also from Settings → Data management. The old declarations page and dashboard no longer start it. Live `tests/e2e/live/tax-opening-import.live.ts`. The example sheet, matched against the hierarchy export, gives 63 rows ready to import; the rest wait for the review and the revised format (product owner: data issues are corrected when new guidance comes; the notice upload stays the preferred route).
- **Tests.** Domain (hint), service (apply by due date, waiting, unlink frees for the waiting link, the year window, earlier year, refusals, notice applies links), integration (repository, the `expense` source, the earlier-year kind, row-level security), page, live `tests/e2e/live/tax-expense-links.live.ts`.

**P0.2e implemented** (branch `feat/tax-p04-catchup`, API 1.92.0, migration `20261226183033_tax_notice_instalment_terms.sql`). Architecture reference v1.9, §13.10.
- **Notice terms**: the record-notice form asks for the instalment terms printed on the notice (the year's distinct schedules, defaulted from the taxpayer's category: two for a company, SCI included); they are recorded on the notice and the instalments follow them.
- **Correction**: the notice shows its terms with a change action; the instalments are rescheduled from the notice's total, while none is paid or being paid (else: cancel the notice and record it again).
- **Tests.** Service (terms as printed, default, unknown taxpayer type with terms, invalid terms, reschedule, in use), integration (reschedule replaces unreferenced instalments, refused once paid, row-level security), front end (distinct schedules), live `tests/e2e/live/tax-notice-instalment-terms.live.ts` (the change path skips on dev, where the test owner's only notice has a paid instalment; the integration test covers it).

**P0.4c implemented** (branch `feat/tax-p04-catchup`, API 1.91.0, no migration). Architecture reference v1.8, §13.9.
- **Pay tax** offers, for each owner short of reserve, "The agency advances {amount}, recovered from the owner's rent". Each row draws on the owner's free reserve first, oldest due first; the rest is its advance part.
- **Advance**: one owner advance per owner and payment, requested with the draft, agency-funded, approved through the existing advance approval (approval only commits the agency funds; it cannot be paid on its own). The payment cannot be sent while an advance waits or after it is rejected; sending pays the advances; cancelling withdraws them. The advances list shows a translated reason for these advances.
- **Ledger**: the advanced part posts on the agency leg (`agency_tax_payment_advance`); rent recovers each advance as for any agency-funded advance.
- **Decision recorded**: tax shortfall advances are agency-funded only (the default); trust funding is not offered for them, since the payment already moves the client cash (architecture §19).
- **Tests.** Domain (source, withdraw), service (request per owner, send held then paid, rejected blocks, cancel withdraws), projector (advance leg), integration (approval commits only, pay, withdraw), front end (Pay tax split and dialog), live `tests/e2e/live/tax-pay-advance.live.ts`.

**P0.4g implemented** (branch `feat/tax-p04-catchup`, API 1.90.0, migration `20261226172132_tax_arrears_plans.sql`), with the two report-schedule fixes (API 1.89.0). Architecture reference v1.7, §13.8.
- **Live arrears.** Past years' arrears are read from the past years' tax files (a payment towards a past year lowers them), on the tax file and the register, instead of the amount carried in at opening.
- **Catch-up** per tax file, computed on read: owed (the year's instalments, credits applied, arrears outside an agreed plan, less payments being prepared) spread evenly over the coming due dates, all due at once after the last one. On the tax file, the register, the owner's report (template version 3), and pre-filled in Pay tax for each asset behind (oldest due first).
- **Arrears payment plans** on the taxpayer's page: reference, date agreed, dates and amounts, agreement; progress per date (met, left, overdue); cancel returns the arrears to the catch-up.
- **Set-aside**: spread plans also fund the arrears (outside plans, and plan dates of the year), within their caps.
- **Report schedule fixes**: the scheduled report goes the day after a period ends (1 to 7 January for the closing report), and the report screens open on the latest year with tax files.
- **Tests.** Domain (spread, uneven split, after the last date, plan progress), service (plan coverage, Pay tax pre-fill, set-aside arrears, default year), integration under row-level security (live arrears falling after a payment towards a past year, plans), live `tests/e2e/live/tax-catch-up.live.ts`.

**P0.5e implemented** (branch `feat/tax-p05b-documents`, API 1.88.0, migration `20261226152354_tax_expanded_service.sql`). Architecture reference v1.6, §13.7. P0.5 is complete.
- **Prices** (Tax → Tax services): every service of the expanded offer with the agency's price, zero until set (RG9).
- **What the owner signed** (the taxpayer's documents page): the services and prices the owner signed with the engagement or an amendment, and the date. Nothing is charged for a service not signed or before the signature.
- **Work done**, once per source: a certificate recorded with its file, a tax office visit marked done on the visit sheet (each taxpayer on it), or work the agent records (reconstruction, years of history, representation). Signed work becomes an agency fee on the owner's account, listed on the owner statement like the yearly fee; charged work cannot be removed.
- **Agency report**: per owner the work done, the fees and the time logged on tax tasks (agents log time from My Work), with the fee per hour.
- **The owner's tax report** lists the year's services and fees.
- **Tests.** Unit (prices, signed services, charging rules, once per source, report, certificates and visits as work), integration under row-level security, the charge through the real financial module listed on the owner statement, live `tests/e2e/live/tax-services.live.ts` (no charge on dev).

**P0.5c implemented** (branch `feat/tax-p05b-documents`, API 1.87.0, migration `20261226144035_tax_owner_reports.sql`). Architecture reference v1.5, §13.6.
- **The owner's tax report**, read live from the records: per tax file the year's tax (an estimate before the notice), the payments with receipt numbers, credits, what remains with the reasons for any delay and the agent's note, arrears; for the year the totals, the reserve, the monthly set-asides, the next due dates, the documents and certificates. On the taxpayer's documents page and in the owner portal.
- **Printed** with the tax statement template's new version 2 (the yearly statement endpoint prints it too) and **sent** by email with the PDF attached (`tax_report_notice`), on demand or on its schedule (RG7): a daily job sends within a week after each quarter end to individuals and after June and December to legal entities, once per owner and period.
- **The document pack**: the files held for chosen years and kinds in one ZIP with a contents list of what is missing and why, for the agency and for the owner in the portal.
- **Found by the live test.** The template's labels used the agency's brand secondary colour and were unreadable with a light brand; the delay reasons did not print (the template engine has no `.length` on lists). Both fixed in version 2 before it ships. A clock drift on the dev database host had stopped every background job; resyncing the clock fixed it.
- **Tests.** Unit (report from the records, schedule periods, once per period, on demand, document pack), integration under row-level security, template rendering, live `tests/e2e/live/tax-owner-report.live.ts` (the email reached the dev mail catcher with the PDF).

**P0.5b1 implemented** (branch `feat/tax-p05b-documents`, API 1.86.0, migration `20261226121039_tax_documents_and_certificates.sql`). Architecture reference v1.3, §13.4.
- **Documents per taxpayer** (Tax → Taxpayers → Documents, `GET/PATCH /tax/accounts/{id}/documents`): every notice, yearly statement, receipt and certificate with its state (held from the records, missing, requested, not available with the reason); ask the tax office for a selection, mark not available, reset. Linked from the taxpayer list, the register and the tasks.
- **Tasks.** `documents_at_office` per accounting post (closes when each document is held or reset) and `statement_to_request` from 1 February (RG3), which P0.5a left as a flag.
- **Certificates** (`/tax/certificates`): kinds from the country pack (`certificates_ci.go`: the tax compliance certificate, attests the previous year, valid to 31 December of its issue year, blocked while tax is overdue, its requirements as the checklist); recorded with issue date, office, validity and file.
- **Found by the live test.** A payment without receipt broke the documents read (a NULL receipt id); fixed and covered by the integration test. The statement error codes of P0.5a and P0.5d now answer the documented statuses.
- **Tests.** Unit (document states, actions, certificates, the two task kinds), integration under row-level security, live `tests/e2e/live/tax-documents.live.ts`.
- **P0.5b2 implemented on the same branch** (migration `20261226134826_tax_authorizations_and_owner_requests.sql`, architecture reference v1.4 §13.5), as designed below: the owner's tax authorization (from the contract, or proposed and approved in the portal; the tax office needs it), the printable visit sheet per accounting post, requests to the owner (one message, portal upload or "I do not have it", send back with a reason, one reminder after 7 days), and the tasks `documents_from_owner` and `documents_to_check`. Live tests `tax-documents.live.ts` and `tax-documents-owner.live.ts`; the owner's email reached the dev mail catcher.
- **Follow-ups done on the same branch** (migration `20261226142000_tax_authorization_request_notice.sql`): proposing an authorization sends the owner a message asking them to approve it (`tax_authorization_request`), and the owner opens the documents the agency holds from the portal (`GET /owners/me/tax/documents/file`, a 15-minute link; a receipt once verified).

**P0.5d implemented** (branch `feat/tax-p05d-statement-parts`, API 1.85.0, migration `20261225082555_tax_statement_payments_and_withholdings.sql`). Architecture reference v1.2, §10.
- **Reading a downloaded statement.** `PATCH /tax/account-statements/{id}` `action: read_file` reads the draft's PDF (text layer) through the country pack's reader (`statement_reading_ci.go`): header, Part 1 rows and total (7 or 9 amount columns), Part 2 payments, Parts 3 and 4. `read_issues` reports totals that differ, rows that do not add up, an unreadable date. A file of another taxpayer's account is refused. The statement page has "Read the file"; the agent checks the grid and records. On the statement shared on 2026-12-24 the reader found all 27 rows and 13 payments, totals agreeing, and the one row that does not add up (checked locally, nothing copied).
- **Part 2 at recording.** Payments MAAGI does not hold become dated payments with their receipt numbers, within what the DGI shows paid beyond what MAAGI holds; receipt numbers MAAGI holds are matched (a different amount is a difference on the line and its row); the rest stays the opening payment.
- **Rows that do not add up** carry `row_inconsistent` and stay as printed.
- **Parts 3 and 4** are stored and shown ("Tax withheld by renters, applied by the DGI"; "Tax withheld, not yet applied").
- **Tests.** Reader on a made-up text fixture and on a made-up PDF (with and without pdftotext); service tests for Part 2 recording and reading; integration against Postgres (parts stored, Part 2 recorded, a later statement matched); live `tests/e2e/live/tax-statement-read.live.ts`.
- **P0.5d2 (product owner, 2026-12-26: keep the WH-d rule and flag).** A withholding proof whose owner, renter (by taxpayer number) and fiscal year appear in Part 3 of a recorded statement carries `dgi_statement` (statement, date, amount applied, receipt numbers). The withholding screen shows "On the DGI statement" and, on the proof, what the statement shows with a link to it. Nothing is verified or credited by it: each agency decides what the DGI's line is worth, and verifying still needs the renter's documents.
- **Not done.** Receipt records are not created from Part 2 lines (the payment carries the number and the statement is its proof).

**P0.5a implemented** (branch `feat/tax-p05-document-register`, API 1.84.0, migration `20261225061035_tax_tasks_and_statement_resolutions.sql`). The architecture reference describes it in §13 of `docs/architecture/property-tax-architecture.md` (v1.1).
- **Register** (`GET /tax/register`, Tax → Register). One row per tax file of the year, one query over the records the tax file reads. Last year's notice for the same asset stands in for the estimate, since no estimate is stored. The register shows paid by source, owed, the owner's free reserve and shortfall, documents, flags and the reasons a payment is late. Totals per accounting post count each owner's reserve once. Filters, search, and an `.xlsx` export built in the browser (`fflate`).
- **Tax tasks.** The tasks module gains sourced tasks (`source`, `source_key`, `source_params`, unique among open tasks) and category `tax`; a sourced task is closed by its source only (`409 TASK_MANAGED_BY_SOURCE`); the time spent is recorded (`set_time_spent`). Tax opens `statement_file_missing`, `statement_difference`, `receipt_to_collect` (due 14 days after the payment) and `taxpayer_account_missing`, recomputed from the records 5 seconds after any tax write or sent tax payment (`tax_task_sync`) and nightly (`tax_task_sync_all`, 01:30 UTC). My Work and the tax file word them in the viewer's language and link to the record.
- **Resolving a difference.** `PATCH /tax/account-statements/{id}` `action: resolve_difference` (outcome and note, the statement's file required, once per row), event `tax.account_statement.difference_resolved`; the statement page has "Resolve".
- **Note for the owner.** `PATCH /tax/dossiers/{id}` `action: set_owner_note`; the tax file has a follow-up card with the note and its tasks ("Add a task" creates a tax task about the file).
- **Tests.** Unit (sync, owned tasks, register figures and reasons, resolution, the job, the middleware); integration against Postgres with row-level security (`tasks` repository, the extended statement test with the register and task queries); API smoke `scripts/ops/smoke-e2e-tax-register.sh` (`--write` for the note and the sync); live `tests/e2e/live/tax-register.live.ts`.
- **Found on dev.** The tax routes set the tenant in the request context as a string; the sync middleware first read only a typed ID and asked for nothing. Fixed, with a test.
- **Not in P0.5a.** "Statement to request" is a flag only; its task comes with the document requests (P0.5b). The live resolve step skips when the test owner has no statement with its file and an open difference.

**P0.3 part B implemented** (branch `feat/tax-deductions`, API 1.76.0, migration `20261221065300_tax_funding_plan_set_asides.sql`).

- **Deduction run (§4.3).** When a renter payment is allocated and the owner's share is credited (`InvoiceLedgerPoster`), the owner's active funding plan version covering the property with frequency `monthly` sets money aside into the tax reserve in the same flow, after the commission and before advance recovery (advances are recovered from what the set-aside leaves). The financial module holds only a port (`TaxSetAsideCalculator`); `cmd/api/bootstrap/modules/tax_set_aside_wiring.go` implements it over the tax `TaxSetAsideService`. No active approved version, another currency, a property the version does not cover or a frequency other than monthly: no deduction.
- **Amount.** `fixed` is the period amount once a month; `percent_of_rent` is the percentage of the rent portion of each allocation; `spread_assessment` and `spread_estimate` spread what is left of the year's DGI assessment (notice lines of the owner's tax files whose asset covers the property) over the months left in the fiscal year or in the version's period (rounded up). The per-period and per-year caps and the reserve ceiling limit the amount; the owner's share limits what is left. The period is the calendar month and the fiscal year the calendar year, in UTC.
- **Idempotency.** `tax.funding_plan_set_asides` keeps one row per allocation (unique), so a replay changes nothing, and the ledger transaction id is derived from the allocation. The decision is recorded after the money is posted; a decision with amount 0 is recorded too because it carries the gap.
- **Shortfall (§4.4).** What the owner's share could not fund is the shortfall of the month, recorded on the version's period row (`GET /tax/funding-plans/{id}` returns `periods` with planned, set aside and shortfall, and `reserve_held_amount`). `carry_forward` adds the previous month's gap to the next month's target within the caps (it does not cross the fiscal year); a fixed plan also records the months without any allocation as gaps when the next allocation arrives (up to 36 months). `request_funds`, `advance` and `owner_pays` record the gap and carry nothing. Funding requests and the advance itself are not built: the gap is visible, nothing acts on it yet.
- **Activation job.** A daily River job (00:10 UTC, `TAX_FUNDING_PLAN_ACTIVATION_CRON`) activates approved versions whose `effective_from` is reached, superseding the previous one (`FundingPlanService.ActivateDue`), registered on the single River job host.
- **Releases.** `PATCH /tax/funding-plans/versions/{id}` with `action: release_reserve` and `fiscal_year` releases the plan's reserve at year close: what the plan holds (its own set-asides less its releases, read from its records) less the owner's unpaid obligations of that year, posted as `owner_tax_reserve_release` (statement line "Tax reserve released"). Terminating the last running version releases per `termination_handling`: `release_to_owner` all of it, `apply_to_obligations` all less the unpaid obligations already due (the rest stays reserved until P0.4 pays them from the reserve). Both are idempotent and capped by what the owner's reserve holds.
- **Statement line.** "Set aside for property tax (plan vN)" and "Tax reserve released (plan vN)", worded in the statement language (`StatementTaxReserveSetAside`, `StatementTaxReserveReleased`), purpose `reserve_held`.
- **Decisions taken, to confirm.** (1) A tax engagement is an engagement per property, so `covers_all_properties` covers the engagement's own property; a list covers the listed properties. (2) Spread over the calendar year, whatever the country's fiscal calendar. (3) `spread_estimate` has no estimate to spread: no tax estimate is stored anywhere yet (`EstimateTax` is a function with no caller), so it rests on the recorded assessment and stays inert until a notice exists, exactly like `spread_assessment`. (4) A carry-forward gap does not cross a fiscal year.
- **Not yet.** Frequencies `quarterly`, `per_installment` and `annual` are inert: they are not deducted from rent, and the owner payout run has no single hook to deduct at (the payout is generated per statement and per disbursement); they wait for a decision on where those deductions run. Funding requests (`request_funds`) and the advance for a shortfall (`advance`). Owner notification of a shortfall. An automatic year-close trigger (the release is an action the agency takes). P0.4 (paying the tax from the reserve, allocation to obligations).

**P1.1 WH-a implemented** (branch `feat/tax-renter-withholding`, 2026-12-20).

- Catalog entry `ci.withholding.rent_at_source.v1` (12% for the individual rate category, 15% for individual enterprises and companies; renters company, association, government; no lease type filter; proofs and `credits_components` irf and ipf), resolved into each rule set as `rent_withholding`; merge migration `20261220065213`.
- `rental.leases.withholding_from` and `withholding_to` (migration `20261220065454`); set on create and PATCH (`rent_withholding`, `{"from": null}` clears), checked against the rule for the renter type and lease type, re-checked when the renter or the lease type changes. `GET /leases/withholding-rule` gives the rule to the lease form.
- The three lease imports read `withholds_tax` and `withholding_from`; a refused row creates its lease without withholding and reports a warning. A lease created without a lease type takes it from the unit's type.
- Screens: the switch on the new lease form (company-type renters only, with the rate by owner), a withholding card on the lease page.
- WH-b: the recurring rent invoice gets a `rent_withholding` line for a period the renter withholds (the rate of the property owner: the tax profile's category, else the owner type's), the rent notice shows it as a deduction under the rent, and commission is on the full rent (`Invoice.RentCommissionBase` grosses the cash rent portion up; the poster, the reconciliation and credit application share it). An owner whose rate cannot be resolved stops the invoice rather than billing the gross.
- WH-c: `tax.withholding_proofs` and `tax.withholding_proof_documents` (migration `20261220083208`). Proof requests are derived from the rent invoices' `rent_withholding` lines each time they are listed (no copy of the withheld amounts: the invoices are the source), one per lease, owner and due date. The due date is the first instalment date of the owner's instalment category (pack calendar) on or after the day the renter must pay the authority (the remittance day of the month after the rent period): for a company owner January and February are due on 15 March, March to July on 15 June, and later months on the next 15 March. Requests no invoice backs any more are removed while still expected and without documents. Documents are files uploaded through the files module, attached under a proof code; every required code gives `received`, and the agency then verifies (locked). Withholding tab under Tax; API 1.61.0. The owner statement data carries the withheld amount per renter and site, and its fallback commission is on the full rent.
- SCI rate (2026-12-20, catalog entries `ci.taxpayer.categories.v2` and `ci.withholding.rent_at_source.v2`, merge migration `20261220114224`): the company category gains the subcategories `sci_location`, `sci_construction_vente`, `sci_copropriete` and `sci_gestion`; the rule's `rate_category_by_subcategory` maps `sci_location` to the individual rate category, so such an owner is withheld at 12%. The subcategory is read from the same tax profile as the category, ahead of it. API 1.62.1.
- WH-d: the official request (`withholding_proof_request` templates for email, SMS and WhatsApp in French and English; email, then WhatsApp or else SMS; each message logged in `tax.withholding_proof_requests`), sent once by a daily River job (08:00 UTC) when the owner's instalment date passed with documents missing, or by hand from the Withholding tab; no reminders. Verifying a proof creates `tax.tax_credits` rows (one per fiscal year of the rent covered, on the property and owner, against the pack's `credits_components`) and the request becomes credited; tax file totals subtract credits from what remains. The owner account statement template (`owner_account_statement_modern.hbs`, uploaded per agency) shows a "Retenue locataire" column when there is withholding. API 1.62.0.
- Not yet: the owner's own tax file instalment dates (the pack calendar is used), credits applied to specific instalments (they reduce the file's total outstanding), the first invoice's prepaid rent (withholding is applied from the first recurring invoice), several owners with different rates on one property (the owner/agency split posts to the property owner only), proof tracking (WH-c), requests and owner credits (WH-d).
