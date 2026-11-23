/**
 * MAAGI Migration_Tool_Transform.gs
 *
 * Google Apps Script port of scripts/legacy-migrate/transform.py.
 * Lets the customer run the same legacy-data → MAAGI-format transform
 * directly inside Google Sheets, without needing a local Python install.
 *
 * Sibling to Migration_Tool.gs (which generates ARRAYFORMULA cells for
 * column-by-column field mapping). This file handles the harder cases the
 * formula approach can't express: bundle-driven lease resolution,
 * mandatory-field validation (rejected-rows feature), opening-balance
 * accumulation, and reason tracking for unresolved/ambiguous/rejected rows.
 *
 * MUST stay in sync with scripts/legacy-migrate/transform.py. Whenever the
 * Python validators or resolver change, mirror the change here. The Python
 * test_transform.py test suite is the contract; if those tests change,
 * inspect this file's parallel functions.
 *
 * --- Customer flow ---
 *  1. Open the migration spreadsheet, paste raw data into "_Legacy" sheet.
 *  2. Paste the appropriate bundle:
 *       - "_Bundle"          (lease export, used by renter_payments)
 *       - "_PropertiesBundle" (property export, used by owner_disbursements + expenses)
 *  3. Paste the mapping JSON (same shape as Python's mapping.json) into "_Config" sheet, cell A1.
 *  4. Use the menu "🚀 MAAGI Tools" → "Transform: Renter Payments (with Bundle)" / etc.
 *  5. Output sheets are created/replaced:
 *       Output_Resolved_<type>     — clean rows, ready for MAAGI import
 *       Output_Rejected_<type>     — rows that would be rejected by the API
 *       Output_Unresolved_<type>   — rows that didn't auto-resolve (bundle pipeline)
 *       Output_Ambiguous_<type>    — rows matching multiple leases (lease bundle only)
 *       Output_Report_<type>       — counts + reasons summary
 *  6. File → Download → CSV on the Output_Resolved sheet → upload to MAAGI.
 */

/* eslint-disable no-var */

// ---------------------------------------------------------------------------
// Constants — mirror transform.py
// ---------------------------------------------------------------------------

var MTT_RESOLVED = "resolved";
var MTT_UNRESOLVED = "unresolved";
var MTT_AMBIGUOUS = "ambiguous";
var MTT_REJECTED = "rejected";

var MTT_DATE_FORMAT_MAP = {
  "YYYY-MM-DD": ["yyyy", "MM", "dd", "-"],
  "DD/MM/YYYY": ["dd", "MM", "yyyy", "/"],
  "DD-MM-YYYY": ["dd", "MM", "yyyy", "-"],
  "MM/DD/YYYY": ["MM", "dd", "yyyy", "/"],
  "DD.MM.YYYY": ["dd", "MM", "yyyy", "."]
};

var MTT_RENTER_PAYMENT_VALID_STATUSES = {
  paid: 1, partial: 1, overdue: 1, cancelled: 1, pending: 1
};

var MTT_OWNER_DISBURSEMENT_VALID_STATUSES = {
  completed: 1, pending: 1, cancelled: 1
};

// Mirrors financial/domain/expense_category.go's validExpenseCategories.
var MTT_EXPENSE_VALID_CATEGORIES = {
  maintenance: 1, repair: 1, insurance: 1, utilities: 1, hoa_fees: 1,
  property_tax: 1, land_tax: 1, cleaning: 1, security: 1, gardening: 1,
  office_rent: 1, software_subscription: 1, marketing: 1,
  professional_legal: 1, professional_accounting: 1, bank_fees: 1,
  office_supplies: 1, travel: 1,
  damage: 1, late_penalty: 1,
  other: 1
};

var MTT_EXPENSE_VALID_BEARER_TYPES = {
  owner: 1, renter: 1, agency: 1, passthrough: 1
};

var MTT_HEADERS = {
  renter_payments: [
    "lease_id", "renter_code", "property_id", "unit_id",
    "amount_due", "amount_paid", "due_date", "paid_date",
    "status", "payment_method", "transaction_reference",
    "late_fee_amount", "notes", "attachment_files",
    "currency", "skip_ledger", "opening_balance"
  ],
  owner_disbursements: [
    "owner_code", "owner_email", "property_id",
    "amount", "commission_rate", "net_amount",
    "disbursement_date", "period_start", "period_end",
    "payment_method", "transaction_reference",
    "status", "notes",
    "currency", "skip_ledger", "opening_balance"
  ],
  expenses: [
    "category", "description", "reference",
    "amount", "tax_amount",
    "bearer_type", "bearer_identifier", "property_reference",
    "vendor_name", "incurred_date", "due_date",
    "status", "notes", "currency"
  ]
};

// ---------------------------------------------------------------------------
// Validators — mirror _validate_*_row in transform.py
// ---------------------------------------------------------------------------

function mttIsBlank_(v) {
  return v === null || v === undefined || String(v).trim() === "";
}

function mttToNum_(v) {
  if (v === null || v === undefined) return null;
  var s = String(v).trim();
  if (s === "") return null;
  var n = Number(s);
  return isNaN(n) ? null : n;
}

function mttValidateRenterPaymentRow(row) {
  if (mttIsBlank_(row["amount_due"])) return "amount_due is required";
  var amtDue = mttToNum_(row["amount_due"]);
  if (amtDue === null) return "amount_due is not a valid number";
  if (amtDue <= 0) return "amount_due must be positive";

  if (mttIsBlank_(row["amount_paid"])) return "amount_paid is required";
  var amtPaid = mttToNum_(row["amount_paid"]);
  if (amtPaid === null) return "amount_paid is not a valid number";
  if (amtPaid < 0) return "amount_paid cannot be negative";

  if (mttIsBlank_(row["due_date"])) return "due_date is required";

  var status = String(row["status"] || "").trim();
  if (!status) return "status is required";
  if (!MTT_RENTER_PAYMENT_VALID_STATUSES[status]) {
    return "status must be one of: " +
      Object.keys(MTT_RENTER_PAYMENT_VALID_STATUSES).sort().join(", ");
  }
  return null;
}

function mttValidateOwnerDisbursementRow(row) {
  if (mttIsBlank_(row["property_id"])) return "property_id is required";

  // Owner identifier soft transition (mirrors backend Phase 2):
  // owner_code is preferred (stable, not PII). owner_email still accepted but
  // emits a deprecation log at import time. At least one is required;
  // email format is only validated when email is the SOLE identifier present.
  var ownerCode = String(row["owner_code"] || "").trim();
  var email = String(row["owner_email"] || "").trim();
  if (!ownerCode && !email) return "owner_code or owner_email is required";
  if (!ownerCode) {
    if (email.indexOf("@") < 0 || email.split("@").pop().indexOf(".") < 0) {
      return "owner_email is not a valid email";
    }
  }

  if (mttIsBlank_(row["amount"])) return "amount is required";
  var amt = mttToNum_(row["amount"]);
  if (amt === null || amt <= 0) return "amount must be a positive number";

  if (mttIsBlank_(row["disbursement_date"])) return "disbursement_date is required";

  var status = String(row["status"] || "").trim().toLowerCase();
  if (!status) return "status is required";
  if (!MTT_OWNER_DISBURSEMENT_VALID_STATUSES[status]) {
    return "status must be one of: " +
      Object.keys(MTT_OWNER_DISBURSEMENT_VALID_STATUSES).sort().join(", ");
  }
  return null;
}

function mttValidateExpenseRow(row) {
  var category = String(row["category"] || "").trim();
  if (!category) return "category is required";
  if (!MTT_EXPENSE_VALID_CATEGORIES[category]) {
    return "category is not a valid ExpenseCategory: " + category;
  }

  var description = String(row["description"] || "").trim();
  if (!description) return "description is required";
  if (description.length > 2000) return "description exceeds 2000 characters";

  if (mttIsBlank_(row["amount"])) return "amount is required";
  var amt = mttToNum_(row["amount"]);
  if (amt === null) return "amount must be a valid positive decimal number";
  if (amt <= 0) return "amount must be positive";

  var bearer = String(row["bearer_type"] || "").trim();
  if (!bearer) return "bearer_type is required";
  if (!MTT_EXPENSE_VALID_BEARER_TYPES[bearer]) {
    return "bearer_type must be one of: " +
      Object.keys(MTT_EXPENSE_VALID_BEARER_TYPES).sort().join(", ");
  }

  if (mttIsBlank_(row["incurred_date"])) return "incurred_date is required";
  return null;
}

var MTT_VALIDATORS_BY_TYPE = {
  renter_payments: mttValidateRenterPaymentRow,
  owner_disbursements: mttValidateOwnerDisbursementRow,
  expenses: mttValidateExpenseRow
};

// ---------------------------------------------------------------------------
// Date / value helpers — mirror parse_date and map_value
// ---------------------------------------------------------------------------

function mttParseDate(value, fmt) {
  if (mttIsBlank_(value)) return value;
  var s = String(value).trim();
  // Already ISO?
  if (/^\d{4}-\d{2}-\d{2}$/.test(s)) return s;

  var formats = (fmt === "auto" || !fmt)
    ? Object.keys(MTT_DATE_FORMAT_MAP)
    : [fmt];

  for (var i = 0; i < formats.length; i++) {
    var spec = MTT_DATE_FORMAT_MAP[formats[i]];
    if (!spec) continue;
    var sep = spec[3];
    var parts = s.split(sep);
    if (parts.length !== 3) continue;
    var idx = { yyyy: -1, MM: -1, dd: -1 };
    for (var k = 0; k < 3; k++) idx[spec[k]] = k;
    if (idx.yyyy < 0 || idx.MM < 0 || idx.dd < 0) continue;
    var y = parts[idx.yyyy], m = parts[idx.MM], d = parts[idx.dd];
    if (!/^\d+$/.test(y) || !/^\d+$/.test(m) || !/^\d+$/.test(d)) continue;
    if (y.length === 4 && Number(m) >= 1 && Number(m) <= 12 &&
        Number(d) >= 1 && Number(d) <= 31) {
      return y + "-" + (m.length === 1 ? "0" + m : m) + "-" + (d.length === 1 ? "0" + d : d);
    }
  }
  return value;
}

function mttMapValue(value, mapName, valueMaps) {
  var vmap = (valueMaps || {})[mapName] || {};
  var key = String(value || "").trim();
  if (Object.prototype.hasOwnProperty.call(vmap, key.toUpperCase())) {
    return vmap[key.toUpperCase()];
  }
  if (Object.prototype.hasOwnProperty.call(vmap, key)) {
    return vmap[key];
  }
  return value;
}

// ---------------------------------------------------------------------------
// Month-bounds derive primitive — mirror _derive_month_bound in transform.py
//
// Replaces an ISO YYYY-MM-DD date with the first or last day of its month.
// On parse failure or unknown kind, returns the input unchanged.
// ---------------------------------------------------------------------------

function mttDeriveMonth_(isoDate, kind) {
  if (typeof isoDate !== "string") return isoDate;
  var s = isoDate.trim();
  var m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s);
  if (!m) return isoDate;
  var year = Number(m[1]);
  var month = Number(m[2]);
  if (month < 1 || month > 12) return isoDate;
  if (kind === "month_start") {
    return m[1] + "-" + m[2] + "-01";
  }
  if (kind === "month_end") {
    // Date(year, month, 0) returns the last day of month-1 in 1-indexed terms;
    // since month is 1-indexed here, new Date(year, month, 0) gives last day
    // of `month`.
    var last = new Date(year, month, 0).getDate();
    var dd = last < 10 ? "0" + last : String(last);
    return m[1] + "-" + m[2] + "-" + dd;
  }
  return isoDate;
}

// ---------------------------------------------------------------------------
// Column-mapping shape helpers — mirror _iter_mappings / _iter_column_mappings
// in transform.py. A per-source-column config is either a single mapping
// (dict) or an array of mappings, so one source value can populate several
// output targets (used by the `derive` primitive for period_start +
// period_end).
// ---------------------------------------------------------------------------

function mttIterMappings_(cfg) {
  if (cfg && Array.isArray(cfg)) return cfg;
  return [cfg];
}

function mttApplyColumnMapping_(value, mapping, valueMaps, output) {
  // Apply value_map / date_format / derive / scale in the same order as
  // transform.py's _apply_column_mapping, then write to output[target].
  var target = mapping.target;
  if (mapping.value_map) value = mttMapValue(value, mapping.value_map, valueMaps);
  if (mapping.date_format) value = mttParseDate(value, mapping.date_format);
  if (mapping.derive) value = mttDeriveMonth_(value, mapping.derive);
  if (mapping.scale !== undefined) {
    var n = Number(value);
    if (!isNaN(n)) {
      var scaled = n * mapping.scale;
      value = (mapping.truncate_decimals || scaled === Math.floor(scaled))
        ? String(Math.floor(scaled))
        : String(scaled);
    }
  }
  output[target] = value;
  return value;
}

// ---------------------------------------------------------------------------
// D4 commission derivation — mirrors compute_implied_commission +
// _apply_commission_derivation in transform.py. Same edge guards, same
// warning text shape, same output values for the same inputs.
// ---------------------------------------------------------------------------

function mttToDecimalLoose_(value) {
  if (value === null || value === undefined) return 0.0;
  var s = String(value).trim().split(" ").join("").split(" ").join("");
  if (s === "") return 0.0;
  if (s.indexOf(",") >= 0 && s.indexOf(".") < 0) s = s.split(",").join(".");
  var n = Number(s);
  return isNaN(n) ? 0.0 : n;
}

function mttComputeImpliedCommission_(totalCollected, expenses, deposit,
                                      netDisbursed, priorBalance) {
  // Returns { commissionAmount, commissionRate, isValid }.
  var implied = totalCollected - expenses - deposit - netDisbursed + priorBalance;
  if (totalCollected === 0) {
    // Cannot derive a percentage; not necessarily an error (zero-rent period).
    return { commissionAmount: 0.0, commissionRate: 0.0, isValid: true };
  }
  if (implied < 0) {
    return { commissionAmount: 0.0, commissionRate: 0.0, isValid: false };
  }
  var rate = implied / totalCollected * 100.0;
  if (rate > 100.0) {
    return { commissionAmount: 0.0, commissionRate: 0.0, isValid: false };
  }
  return { commissionAmount: implied, commissionRate: rate, isValid: true };
}

function mttApplyCommissionDerivation_(legacyRow, output, commissionDerivation,
                                       warnings, rowLabel) {
  if (!commissionDerivation) return;
  if (commissionDerivation.method !== "implied_from_balance_equation") return;
  var inputs = commissionDerivation.inputs || {};
  if (!inputs.total_collected && !inputs.expenses && !inputs.deposit
      && !inputs.net_disbursed && !inputs.prior_balance) {
    return;
  }
  var totalCollected = mttToDecimalLoose_(legacyRow[inputs.total_collected || ""]);
  var expenses       = mttToDecimalLoose_(legacyRow[inputs.expenses || ""]);
  var deposit        = mttToDecimalLoose_(legacyRow[inputs.deposit || ""]);
  var netDisbursed   = mttToDecimalLoose_(legacyRow[inputs.net_disbursed || ""]);
  var priorBalance   = mttToDecimalLoose_(legacyRow[inputs.prior_balance || ""]);

  var res = mttComputeImpliedCommission_(
    totalCollected, expenses, deposit, netDisbursed, priorBalance
  );
  var commissionAmount = res.commissionAmount;
  var commissionRate = res.commissionRate;
  if (!res.isValid) {
    var impliedRaw = totalCollected - expenses - deposit - netDisbursed + priorBalance;
    if (warnings) {
      var label = rowLabel || "(row)";
      warnings.push(
        label + ": implied_commission=" + impliedRaw.toFixed(2)
          + " is out of valid range [0, " + totalCollected.toFixed(2)
          + "]; using commission_amount=0, rate=0 (fallback)"
      );
    }
    commissionAmount = 0.0;
    commissionRate = 0.0;
  }

  // Format consistent with the Python pipeline.
  if (commissionAmount === Math.floor(commissionAmount)) {
    output["commission_amount"] = String(Math.floor(commissionAmount));
  } else {
    output["commission_amount"] = String(commissionAmount);
  }
  output["commission_rate"] = commissionRate.toFixed(4);
}

// ---------------------------------------------------------------------------
// Row transformer — mirrors transform_row + _transform_payment_fields
// ---------------------------------------------------------------------------

function mttTransformPaymentFields(legacyRow, columnConfig, valueMaps, defaults,
                                   commissionDerivation, warnings, rowLabel) {
  // Used by the bundle pipeline. Skips entity lookups (the bundle handles
  // those), translates value_maps, dates, derive primitives, and amount
  // scaling. Supports the array-of-mappings shape so one source column can
  // populate multiple output targets (e.g. period_start + period_end via
  // `derive`).
  //
  // When commissionDerivation is supplied, the D4 balance equation runs as a
  // post-processing step and OVERWRITES whatever the column loop produced
  // for commission_amount / commission_rate.
  var output = {};
  for (var k in defaults) if (Object.prototype.hasOwnProperty.call(defaults, k)) output[k] = defaults[k];

  for (var legacyCol in columnConfig) {
    if (!Object.prototype.hasOwnProperty.call(columnConfig, legacyCol)) continue;
    var cfg = columnConfig[legacyCol];
    var raw = legacyRow[legacyCol];
    var value = (raw === null || raw === undefined) ? "" : String(raw).trim();
    if (!value) continue;

    var mappings = mttIterMappings_(cfg);
    for (var mi = 0; mi < mappings.length; mi++) {
      var mapping = mappings[mi];
      if (mapping.lookup) continue;  // bundle resolver owns entity lookups
      mttApplyColumnMapping_(value, mapping, valueMaps, output);
    }
  }

  // --- D4 commission derivation (post-processing) ---
  mttApplyCommissionDerivation_(legacyRow, output, commissionDerivation, warnings, rowLabel);
  return output;
}

function mttTransformRow(legacyRow, columnConfig, entityMap, valueMaps, defaults,
                         commissionDerivation, warnings, rowLabel) {
  // Used by the legacy (non-bundle) pipeline. Includes entity lookups.
  // Supports per-source-column array-of-mappings (see mttIterMappings_) so
  // one column can populate multiple output targets via `derive`.
  //
  // When commissionDerivation is supplied, the D4 balance equation runs as a
  // post-processing step and OVERWRITES whatever the column loop produced
  // for commission_amount / commission_rate.
  var output = {};
  for (var k in defaults) if (Object.prototype.hasOwnProperty.call(defaults, k)) output[k] = defaults[k];

  for (var legacyCol in columnConfig) {
    if (!Object.prototype.hasOwnProperty.call(columnConfig, legacyCol)) continue;
    var cfg = columnConfig[legacyCol];
    var raw = legacyRow[legacyCol];
    var value = (raw === null || raw === undefined) ? "" : String(raw).trim();
    if (!value) continue;

    var mappings = mttIterMappings_(cfg);
    for (var mi = 0; mi < mappings.length; mi++) {
      var mapping = mappings[mi];
      var target = mapping.target;
      var current = value;

      if (mapping.lookup) {
        var entityType = mapping.lookup;
        var entMappings = ((entityMap[entityType] || {}).mappings) || {};
        var resolved = entMappings[String(current)];
        if (resolved === undefined) {
          return { row: null, error: "unmapped_" + entityType + ": " + current };
        }
        if (resolved !== null && typeof resolved === "object") {
          var explicit = mapping.field;
          if (explicit && Object.prototype.hasOwnProperty.call(resolved, explicit)) {
            output[target] = resolved[explicit];
          } else if (Object.prototype.hasOwnProperty.call(resolved, "lease_number")) {
            output["lease_id"] = resolved["lease_number"];
            if (resolved["renter_code"]) output["renter_code"] = resolved["renter_code"];
            if (resolved["property_code"]) output["property_id"] = resolved["property_code"];
            if (resolved["unit_number"]) output["unit_id"] = resolved["unit_number"];
          } else if (Object.prototype.hasOwnProperty.call(resolved, target)) {
            output[target] = resolved[target];
          } else {
            for (var rk in resolved) if (Object.prototype.hasOwnProperty.call(resolved, rk)) output[rk] = resolved[rk];
          }
          continue;
        }
        current = String(resolved);
      }

      mttApplyColumnMapping_(current, mapping, valueMaps, output);
    }
  }

  // --- D4 commission derivation (post-processing) ---
  mttApplyCommissionDerivation_(legacyRow, output, commissionDerivation, warnings, rowLabel);
  return { row: output, error: null };
}

// ---------------------------------------------------------------------------
// Bundle loader + 3-strategy resolver — mirror load_bundle + resolve_lease
// ---------------------------------------------------------------------------

function mttEmptyBundle_() {
  return {
    leasesByLegacyLeaseId: {},
    leasesByLegacyLeaseNumber: {},
    rentersByLegacyRenterId: {},
    propertiesByLegacyPropertyId: {},
    unitsByLegacyUnitId: {},
    leasesByRenterProperty: {},
    leasesByRenterUnit: {},
    allLeases: []
  };
}

function mttBundleFromRows(rows) {
  var bundle = mttEmptyBundle_();
  for (var i = 0; i < rows.length; i++) {
    var raw = rows[i];
    var norm = {};
    for (var k in raw) if (Object.prototype.hasOwnProperty.call(raw, k)) {
      var v = raw[k];
      norm[k] = (v === null || v === undefined) ? "" : String(v).trim();
    }
    bundle.allLeases.push(norm);

    var legacyLeaseId = norm["legacy_lease_id"] || "";
    var legacyLeaseNumber = norm["legacy_lease_number"] || "";
    var legacyRenterId = norm["legacy_renter_id"] || "";
    var legacyPropertyId = norm["legacy_property_id"] || "";
    var legacyUnitId = norm["legacy_unit_id"] || "";

    if (legacyLeaseId) bundle.leasesByLegacyLeaseId[legacyLeaseId] = norm;
    if (legacyLeaseNumber) bundle.leasesByLegacyLeaseNumber[legacyLeaseNumber] = norm;
    if (legacyRenterId && !bundle.rentersByLegacyRenterId[legacyRenterId]) {
      bundle.rentersByLegacyRenterId[legacyRenterId] = norm;
    }
    if (legacyPropertyId && !bundle.propertiesByLegacyPropertyId[legacyPropertyId]) {
      bundle.propertiesByLegacyPropertyId[legacyPropertyId] = norm;
    }
    if (legacyUnitId && !bundle.unitsByLegacyUnitId[legacyUnitId]) {
      bundle.unitsByLegacyUnitId[legacyUnitId] = norm;
    }
    if (legacyRenterId && legacyPropertyId) {
      var rpKey = legacyRenterId + "\x1f" + legacyPropertyId;
      (bundle.leasesByRenterProperty[rpKey] = bundle.leasesByRenterProperty[rpKey] || []).push(norm);
    }
    if (legacyRenterId && legacyUnitId) {
      var ruKey = legacyRenterId + "\x1f" + legacyUnitId;
      (bundle.leasesByRenterUnit[ruKey] = bundle.leasesByRenterUnit[ruKey] || []).push(norm);
    }
  }
  return bundle;
}

function mttParseBundleDate_(value) {
  if (!value) return null;
  var s = String(value).trim();
  if (!s) return null;
  if (!/^\d{4}-\d{2}-\d{2}$/.test(s)) return null;
  var d = new Date(s + "T00:00:00Z");
  return isNaN(d.getTime()) ? null : d;
}

function mttResolveLease(paymentRow, bundle) {
  function v(key) {
    var x = paymentRow[key];
    return (x === null || x === undefined) ? "" : String(x).trim();
  }

  var legacyLeaseId = v("legacy_lease_id");
  var legacyLeaseNumber = v("legacy_lease_number");
  var legacyRenterId = v("legacy_renter_id");
  var legacyPropertyId = v("legacy_property_id");
  var legacyUnitId = v("legacy_unit_id");
  var legacyOwnerId = v("legacy_owner_id");
  var paymentDt = mttParseBundleDate_(v("payment_date"));

  function filterByDate(cands) {
    if (paymentDt === null) return cands;
    var out = [];
    for (var i = 0; i < cands.length; i++) {
      var lease = cands[i];
      var sd = mttParseBundleDate_(lease["start_date"] || "");
      var ed = mttParseBundleDate_(lease["end_date"] || "");
      if (sd !== null && paymentDt < sd) continue;
      if (ed !== null && paymentDt > ed) continue;
      out.push(lease);
    }
    return out;
  }

  function filterByOwner(cands) {
    if (!legacyOwnerId || cands.length <= 1) return cands;
    var ownerFiltered = [];
    for (var i = 0; i < cands.length; i++) {
      if ((cands[i]["legacy_owner_id"] || "") === legacyOwnerId) ownerFiltered.push(cands[i]);
    }
    return ownerFiltered.length > 0 ? ownerFiltered : cands;
  }

  // Strategy 1: direct by legacy_lease_id.
  if (legacyLeaseId && bundle.leasesByLegacyLeaseId[legacyLeaseId]) {
    return { outcome: MTT_RESOLVED, payload: bundle.leasesByLegacyLeaseId[legacyLeaseId], reason: "" };
  }
  // Strategy 2: direct by legacy_lease_number.
  if (legacyLeaseNumber && bundle.leasesByLegacyLeaseNumber[legacyLeaseNumber]) {
    return { outcome: MTT_RESOLVED, payload: bundle.leasesByLegacyLeaseNumber[legacyLeaseNumber], reason: "" };
  }
  // Renter is mandatory for triangulation.
  if (!legacyRenterId) return { outcome: MTT_UNRESOLVED, payload: null, reason: "missing legacy_renter_id" };
  if (!bundle.rentersByLegacyRenterId[legacyRenterId]) {
    return { outcome: MTT_UNRESOLVED, payload: null, reason: "renter not found" };
  }

  // Strategy 0 — direct (renter, unit) lookup. Most precise.
  if (legacyUnitId) {
    var ruKey = legacyRenterId + "\x1f" + legacyUnitId;
    var ruCands = (bundle.leasesByRenterUnit[ruKey] || []).slice();
    if (ruCands.length > 0) {
      var dated = filterByDate(ruCands);
      if (dated.length > 0) ruCands = dated;
      ruCands = filterByOwner(ruCands);
      if (ruCands.length === 1) return { outcome: MTT_RESOLVED, payload: ruCands[0], reason: "" };
      if (ruCands.length > 1) return { outcome: MTT_AMBIGUOUS, payload: ruCands, reason: "multiple leases match unit" };
    }
  }

  // Strategy 3: legacy property triangulation.
  if (!legacyPropertyId) return { outcome: MTT_UNRESOLVED, payload: null, reason: "missing legacy_property_id" };
  if (!bundle.propertiesByLegacyPropertyId[legacyPropertyId]) {
    return { outcome: MTT_UNRESOLVED, payload: null, reason: "property not found" };
  }
  var rpKey = legacyRenterId + "\x1f" + legacyPropertyId;
  var cands = (bundle.leasesByRenterProperty[rpKey] || []).slice();
  if (cands.length === 0) return { outcome: MTT_UNRESOLVED, payload: null, reason: "no lease for renter+property" };

  cands = filterByDate(cands);
  if (cands.length === 0) return { outcome: MTT_UNRESOLVED, payload: null, reason: "no active lease on date" };

  if (legacyUnitId && cands.length > 1) {
    var unitFiltered = [];
    for (var j = 0; j < cands.length; j++) {
      if ((cands[j]["legacy_unit_id"] || "") === legacyUnitId) unitFiltered.push(cands[j]);
    }
    if (unitFiltered.length > 0) cands = unitFiltered;
  }

  cands = filterByOwner(cands);
  if (cands.length === 1) return { outcome: MTT_RESOLVED, payload: cands[0], reason: "" };
  return { outcome: MTT_AMBIGUOUS, payload: cands, reason: "multiple leases match" };
}

function mttBundleResolverInput(legacyRow, columnConfig) {
  var canonical = {
    legacy_lease_id: 1, legacy_lease_number: 1,
    legacy_renter_id: 1, legacy_property_id: 1, legacy_unit_id: 1,
    legacy_owner_id: 1
  };

  var proj = {};
  var paymentDateCol = null;
  var paymentDateFmt = "YYYY-MM-DD";

  for (var legacyCol in columnConfig) {
    if (!Object.prototype.hasOwnProperty.call(columnConfig, legacyCol)) continue;
    var cfgList = mttIterMappings_(columnConfig[legacyCol]);
    for (var mi = 0; mi < cfgList.length; mi++) {
      var mapping = cfgList[mi];
      var target = mapping.target || "";
      if (canonical[target]) {
        var raw = legacyRow[legacyCol];
        proj[target] = (raw === null || raw === undefined) ? "" : String(raw).trim();
      }
      if (target === "due_date") {
        paymentDateCol = legacyCol;
        paymentDateFmt = mapping.date_format || "YYYY-MM-DD";
      } else if (target === "paid_date" && !paymentDateCol) {
        paymentDateCol = legacyCol;
        paymentDateFmt = mapping.date_format || "YYYY-MM-DD";
      }
    }
  }

  if (paymentDateCol) {
    var rawDate = legacyRow[paymentDateCol];
    var s = (rawDate === null || rawDate === undefined) ? "" : String(rawDate).trim();
    proj["payment_date"] = s ? mttParseDate(s, paymentDateFmt) : "";
  } else {
    proj["payment_date"] = "";
  }
  return proj;
}

// ---------------------------------------------------------------------------
// Owner-bundle (property-export) — mirrors transform.py Phase 4
//
// Used by owner_disbursements + expenses to auto-resolve legacy_owner_id /
// legacy_property_id → MAAGI owner_code / property_code.
// ---------------------------------------------------------------------------

function mttEmptyOwnerBundle_() {
  return {
    ownersByLegacyId: {},      // legacy_owner_id -> {owner_code, owner_name, ...}
    propertiesByLegacyId: {},  // legacy_property_id -> {property_code, ...}
    propertiesByUuid: {},      // property_id (UUID) -> {...}
    ownersByUuid: {},          // owner_id (UUID) -> {...}
    allProperties: []
  };
}

function mttOwnerBundleFromRows(rows) {
  var bundle = mttEmptyOwnerBundle_();
  for (var i = 0; i < rows.length; i++) {
    var raw = rows[i];
    var norm = {};
    for (var k in raw) if (Object.prototype.hasOwnProperty.call(raw, k)) {
      var v = raw[k];
      norm[k] = (v === null || v === undefined) ? "" : String(v).trim();
    }
    bundle.allProperties.push(norm);

    var ownerId = norm["owner_id"] || "";
    var ownerCode = norm["owner_code"] || "";
    var propertyId = norm["property_id"] || "";
    var legacyOwnerId = norm["legacy_owner_id"] || "";
    var legacyPropertyId = norm["legacy_property_id"] || "";

    if (legacyOwnerId && ownerCode && !bundle.ownersByLegacyId[legacyOwnerId]) {
      bundle.ownersByLegacyId[legacyOwnerId] = norm;
    }
    if (ownerId && ownerCode && !bundle.ownersByUuid[ownerId]) {
      bundle.ownersByUuid[ownerId] = norm;
    }
    if (legacyPropertyId && !bundle.propertiesByLegacyId[legacyPropertyId]) {
      bundle.propertiesByLegacyId[legacyPropertyId] = norm;
    }
    if (propertyId && !bundle.propertiesByUuid[propertyId]) {
      bundle.propertiesByUuid[propertyId] = norm;
    }
  }
  return bundle;
}

function mttResolveOwnerLegacy(legacyId, bundle) {
  if (!legacyId) return { code: "", name: "", reason: "missing legacy owner identifier" };
  var s = String(legacyId).trim();
  if (!s) return { code: "", name: "", reason: "missing legacy owner identifier" };
  var match = bundle.ownersByLegacyId[s];
  if (!match) return { code: "", name: "", reason: "owner not in bundle" };
  return {
    code: match["owner_code"] || "",
    name: match["owner_name"] || "",
    reason: ""
  };
}

function mttResolvePropertyLegacy(legacyId, bundle) {
  if (!legacyId) return { code: "", ownerCode: "", reason: "missing legacy property identifier" };
  var s = String(legacyId).trim();
  if (!s) return { code: "", ownerCode: "", reason: "missing legacy property identifier" };
  var match = bundle.propertiesByLegacyId[s];
  if (!match) return { code: "", ownerCode: "", reason: "property not in bundle" };
  return {
    code: match["property_code"] || "",
    ownerCode: match["owner_code"] || "",
    reason: ""
  };
}

function mttOwnerBundleResolverInput(legacyRow, columnConfig, importType) {
  var proj = {
    legacy_owner_id: "",
    legacy_property_id: "",
    fallback_owner_value: "",
    fallback_property_value: "",
    fallback_bearer_type: ""
  };
  for (var legacyCol in columnConfig) {
    if (!Object.prototype.hasOwnProperty.call(columnConfig, legacyCol)) continue;
    var cfgList = mttIterMappings_(columnConfig[legacyCol]);
    var raw = legacyRow[legacyCol];
    var val = (raw === null || raw === undefined) ? "" : String(raw).trim();
    for (var mi = 0; mi < cfgList.length; mi++) {
      var lookup = cfgList[mi].lookup;
      if (lookup === "owners" && val) {
        proj.legacy_owner_id = val;
        proj.fallback_owner_value = val;
      } else if (lookup === "properties" && val) {
        proj.legacy_property_id = val;
        proj.fallback_property_value = val;
      }
    }
  }
  if (importType === "expenses") {
    for (var lc in columnConfig) {
      if (!Object.prototype.hasOwnProperty.call(columnConfig, lc)) continue;
      var bearerCfgList = mttIterMappings_(columnConfig[lc]);
      var foundBearer = false;
      for (var bi = 0; bi < bearerCfgList.length; bi++) {
        if (bearerCfgList[bi].target === "bearer_type") {
          var b = legacyRow[lc];
          proj.fallback_bearer_type = (b === null || b === undefined) ? "" : String(b).trim();
          foundBearer = true;
          break;
        }
      }
      if (foundBearer) break;
    }
  }
  return proj;
}

function mttRunTransformWithOwnerBundle(config, legacyRows, bundle, importType, sourceFile) {
  var typeConfig = config[importType] || {};
  var columnConfig = typeConfig.columns || {};
  var defaults = typeConfig.defaults || {};
  var valueMaps = config.value_maps || {};
  var commissionDerivation = typeConfig.commission_derivation || null;

  var resolved = [], unresolved = [], rejected = [];
  var warnings = [];
  var counts = { resolved: 0, unresolved: 0, rejected: 0 };
  var reasonCounts = {};
  var validator = MTT_VALIDATORS_BY_TYPE[importType] || null;

  for (var idx = 0; idx < legacyRows.length; idx++) {
    var raw = legacyRows[idx];
    var proj = mttOwnerBundleResolverInput(raw, columnConfig, importType);
    var baseFields = mttTransformPaymentFields(
      raw, columnConfig, valueMaps, defaults,
      commissionDerivation, warnings, "Row " + (idx + 1)
    );
    var mappedBearer = String(baseFields["bearer_type"] || "").trim().toLowerCase();
    var unresolvedReason = "";

    if (importType === "owner_disbursements") {
      var ownerRes = mttResolveOwnerLegacy(proj.legacy_owner_id, bundle);
      if (ownerRes.code) {
        baseFields["owner_code"] = ownerRes.code;
        // Drop owner_email — owner_code is canonical when bundle resolves.
        delete baseFields["owner_email"];
      } else {
        if (proj.fallback_owner_value) {
          baseFields["owner_email"] = proj.fallback_owner_value;
        }
        unresolvedReason = "owner: " + ownerRes.reason;
      }
      var propRes = mttResolvePropertyLegacy(proj.legacy_property_id, bundle);
      if (propRes.code) {
        baseFields["property_id"] = propRes.code;
      } else if (proj.fallback_property_value) {
        baseFields["property_id"] = proj.fallback_property_value;
        unresolvedReason = unresolvedReason
          ? unresolvedReason + "; property: " + propRes.reason
          : "property: " + propRes.reason;
      } else {
        // Owner-statement-level fallback (mirrors transform.py).
        // No source column carries a property reference. When the owner
        // resolved via the bundle, borrow the owner's first property_code
        // so the row satisfies the backend's mandatory property_id rule.
        // Silent — this is the intended path for statement-level
        // disbursements (one row per owner per period covering all props).
        var ownerEntry = bundle.ownersByLegacyId[proj.legacy_owner_id];
        if (ownerEntry && ownerEntry["property_code"]) {
          baseFields["property_id"] = ownerEntry["property_code"];
        }
      }
    } else if (importType === "expenses") {
      if (mappedBearer === "owner") {
        var ownerRes2 = mttResolveOwnerLegacy(proj.legacy_owner_id, bundle);
        if (ownerRes2.code) {
          baseFields["bearer_identifier"] = ownerRes2.code;
        } else {
          if (proj.fallback_owner_value) {
            baseFields["bearer_identifier"] = proj.fallback_owner_value;
          }
          unresolvedReason = "bearer owner: " + ownerRes2.reason;
        }
      }
      var propRes2 = mttResolvePropertyLegacy(proj.legacy_property_id, bundle);
      if (propRes2.code) {
        baseFields["property_reference"] = propRes2.code;
      } else if (proj.fallback_property_value) {
        baseFields["property_reference"] = proj.fallback_property_value;
        unresolvedReason = unresolvedReason
          ? unresolvedReason + "; property: " + propRes2.reason
          : "property: " + propRes2.reason;
      }
    }

    if (validator) {
      var rejectionReason = validator(baseFields);
      if (rejectionReason) {
        var rejView = mttCloneRow_(raw);
        rejView["_reason"] = rejectionReason;
        rejView["_row_index"] = idx + 1;
        rejected.push(rejView);
        counts.rejected++;
        reasonCounts[rejectionReason] = (reasonCounts[rejectionReason] || 0) + 1;
        continue;
      }
    }

    if (unresolvedReason) {
      var unrView = mttCloneRow_(raw);
      unrView["_reason"] = unresolvedReason;
      unrView["_row_index"] = idx + 1;
      unresolved.push(unrView);
      counts.unresolved++;
      reasonCounts[unresolvedReason] = (reasonCounts[unresolvedReason] || 0) + 1;
    }

    resolved.push(baseFields);
    counts.resolved++;
  }

  var report = {
    source_file: sourceFile,
    total_rows: legacyRows.length,
    resolved_rows: counts.resolved,
    unresolved_rows: counts.unresolved,
    rejected_rows: counts.rejected,
    reason_counts: reasonCounts,
    bundle_property_count: bundle.allProperties.length,
    bundle_owner_count: Object.keys(bundle.ownersByLegacyId).length,
    warnings: warnings
  };
  return { resolved: resolved, unresolved: unresolved, rejected: rejected, report: report };
}

// ---------------------------------------------------------------------------
// Pipelines — mirror run_transform_with_bundle + run_transform
// ---------------------------------------------------------------------------

function mttRunTransformWithBundle(config, legacyRows, bundle, importType, sourceFile) {
  var typeConfig = config[importType] || {};
  var columnConfig = typeConfig.columns || {};
  var defaults = typeConfig.defaults || {};
  var valueMaps = config.value_maps || {};
  var commissionDerivation = typeConfig.commission_derivation || null;

  var resolved = [], unresolved = [], ambiguous = [], rejected = [];
  var warnings = [];
  var counts = { resolved: 0, unresolved: 0, ambiguous: 0, rejected: 0 };
  var reasonCounts = {};

  var validator = MTT_VALIDATORS_BY_TYPE[importType] || null;

  for (var idx = 0; idx < legacyRows.length; idx++) {
    var raw = legacyRows[idx];
    var resolverInput = mttBundleResolverInput(raw, columnConfig);
    var outcome = mttResolveLease(resolverInput, bundle);
    var baseFields = mttTransformPaymentFields(
      raw, columnConfig, valueMaps, defaults,
      commissionDerivation, warnings, "Row " + (idx + 1)
    );

    if (outcome.outcome === MTT_RESOLVED) {
      var leaseRow = outcome.payload;
      baseFields["lease_id"] = leaseRow["lease_number"] || "";
      if (leaseRow["renter_code"]) baseFields["renter_code"] = leaseRow["renter_code"];
      if (leaseRow["property_code"]) baseFields["property_id"] = leaseRow["property_code"];
      if (leaseRow["unit_number"]) baseFields["unit_id"] = leaseRow["unit_number"];

      // Validate against backend mandatory-field rules BEFORE writing.
      if (validator) {
        var rejectionReason = validator(baseFields);
        if (rejectionReason) {
          var rejView = mttCloneRow_(raw);
          rejView["_reason"] = rejectionReason;
          rejView["_row_index"] = idx + 1;
          rejView["_resolved_lease_id"] = baseFields["lease_id"] || "";
          rejected.push(rejView);
          counts.rejected++;
          reasonCounts[rejectionReason] = (reasonCounts[rejectionReason] || 0) + 1;
          continue;
        }
      }

      resolved.push(baseFields);
      counts.resolved++;
    } else if (outcome.outcome === MTT_AMBIGUOUS) {
      var ambNumbers = [];
      for (var c = 0; c < outcome.payload.length; c++) {
        ambNumbers.push(outcome.payload[c]["lease_number"] || "");
      }
      var ambView = mttCloneRow_(raw);
      ambView["_reason"] = outcome.reason;
      ambView["_candidate_lease_numbers"] = ambNumbers.join(",");
      ambView["_row_index"] = idx + 1;
      ambiguous.push(ambView);
      counts.ambiguous++;
      reasonCounts[outcome.reason] = (reasonCounts[outcome.reason] || 0) + 1;
    } else {
      var unrView = mttCloneRow_(raw);
      unrView["_reason"] = outcome.reason;
      unrView["_row_index"] = idx + 1;
      unresolved.push(unrView);
      counts.unresolved++;
      reasonCounts[outcome.reason] = (reasonCounts[outcome.reason] || 0) + 1;
    }
  }

  var report = {
    source_file: sourceFile,
    total_rows: legacyRows.length,
    resolved_rows: counts.resolved,
    unresolved_rows: counts.unresolved,
    ambiguous_rows: counts.ambiguous,
    rejected_rows: counts.rejected,
    reason_counts: reasonCounts,
    bundle_lease_count: bundle.allLeases.length,
    warnings: warnings
  };
  return { resolved: resolved, unresolved: unresolved, ambiguous: ambiguous, rejected: rejected, report: report };
}

function mttRunTransform(config, legacyRows, importType, sourceFile) {
  // Legacy (non-bundle) pipeline — used for owner_disbursements and expenses.
  // Note: opening-balance computation (Python's calculate_opening_balances)
  // is intentionally simplified here. If a customer needs cutoff-date
  // accumulation, run the Python script for that step. Add complexity only
  // when a customer asks.
  var typeConfig = config[importType] || {};
  var columnConfig = typeConfig.columns || {};
  var defaults = typeConfig.defaults || {};
  var entityMap = config.entity_map || {};
  var valueMaps = config.value_maps || {};
  // D4 commission derivation (absent → behaviour unchanged).
  var commissionDerivation = typeConfig.commission_derivation || null;

  var transformed = [];
  var warnings = [];

  for (var idx = 0; idx < legacyRows.length; idx++) {
    var result = mttTransformRow(
      legacyRows[idx], columnConfig, entityMap, valueMaps, defaults,
      commissionDerivation, warnings, "Row " + (idx + 1)
    );
    if (result.error) {
      warnings.push("Row " + (idx + 1) + ": " + result.error + " -- skipped");
    } else {
      transformed.push(result.row);
    }
  }

  // Mandatory-field validation; route invalid rows to rejected.
  var validator = MTT_VALIDATORS_BY_TYPE[importType] || null;
  var kept = [], rejected = [];
  var rejectionCounts = {};
  if (validator) {
    for (var i = 0; i < transformed.length; i++) {
      var row = transformed[i];
      var reason = validator(row);
      if (reason === null) {
        kept.push(row);
      } else {
        var view = mttCloneRow_(row);
        view["_reason"] = reason;
        view["_row_index"] = i + 1;
        rejected.push(view);
        rejectionCounts[reason] = (rejectionCounts[reason] || 0) + 1;
      }
    }
  } else {
    kept = transformed;
  }

  var report = {
    source_file: sourceFile,
    total_rows: legacyRows.length,
    output_rows: kept.length,
    rejected_rows: rejected.length,
    skipped_rows: legacyRows.length - kept.length - rejected.length,
    reason_counts: rejectionCounts,
    warnings: warnings
  };
  return { transformed: kept, rejected: rejected, report: report };
}

function mttCloneRow_(row) {
  var copy = {};
  for (var k in row) if (Object.prototype.hasOwnProperty.call(row, k)) copy[k] = row[k];
  return copy;
}

// ---------------------------------------------------------------------------
// Sheet I/O
// ---------------------------------------------------------------------------

function mttReadInputSheet_(sheetName, skipRows) {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var sheet = ss.getSheetByName(sheetName);
  if (!sheet) throw new Error("Sheet not found: " + sheetName);
  var lastRow = sheet.getLastRow();
  var lastCol = sheet.getLastColumn();
  if (lastRow < (skipRows + 1) || lastCol === 0) return { rows: [], headers: [] };

  var headerRow = (skipRows || 0) + 1;
  var headers = sheet.getRange(headerRow, 1, 1, lastCol).getValues()[0].map(function (h) {
    return String(h || "").trim();
  });

  var dataStartRow = headerRow + 1;
  var numDataRows = lastRow - dataStartRow + 1;
  if (numDataRows <= 0) return { rows: [], headers: headers };

  var values = sheet.getRange(dataStartRow, 1, numDataRows, lastCol).getValues();
  var rows = [];
  for (var i = 0; i < values.length; i++) {
    var row = {};
    var allEmpty = true;
    for (var c = 0; c < headers.length; c++) {
      var key = headers[c];
      if (!key) continue;
      var v = values[i][c];
      if (v !== "" && v !== null && v !== undefined) allEmpty = false;
      row[key] = (v === null || v === undefined) ? "" : (typeof v === "object" && v instanceof Date)
        ? Utilities.formatDate(v, Session.getScriptTimeZone(), "yyyy-MM-dd")
        : String(v);
    }
    if (!allEmpty) rows.push(row);
  }
  return { rows: rows, headers: headers };
}

function mttReadConfigFromSheet_(sheetName) {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var sheet = ss.getSheetByName(sheetName);
  if (!sheet) throw new Error("Config sheet not found: " + sheetName +
    " — paste the mapping JSON into cell A1 of a sheet named '" + sheetName + "'.");
  var raw = sheet.getRange("A1").getValue();
  if (!raw || String(raw).trim() === "") {
    throw new Error("Config sheet '" + sheetName + "' cell A1 is empty. Paste the mapping JSON there.");
  }
  try {
    return JSON.parse(String(raw));
  } catch (e) {
    throw new Error("Config sheet '" + sheetName + "' cell A1 is not valid JSON: " + e.message);
  }
}

function mttReplaceSheet_(sheetName) {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var existing = ss.getSheetByName(sheetName);
  if (existing) {
    // CLEAR rather than delete + recreate. Deleting a sheet that is currently
    // active in the UI raises "A sheet with the name X already exists" because
    // Apps Script defers the actual deletion. Clearing avoids that race and
    // preserves the sheet's position in the tab strip, which matches what an
    // operator expects on a re-run.
    existing.clear();
    return existing;
  }
  return ss.insertSheet(sheetName);
}

function mttWriteOutputSheet_(sheetName, rows, headers) {
  var sheet = mttReplaceSheet_(sheetName);
  sheet.getRange(1, 1, 1, headers.length).setValues([headers]).setFontWeight("bold");
  sheet.setFrozenRows(1);
  if (rows.length === 0) return;

  // Build values matrix.
  var matrix = new Array(rows.length);
  for (var i = 0; i < rows.length; i++) {
    var row = new Array(headers.length);
    for (var c = 0; c < headers.length; c++) {
      var v = rows[i][headers[c]];
      row[c] = (v === null || v === undefined) ? "" : v;
    }
    matrix[i] = row;
  }
  sheet.getRange(2, 1, rows.length, headers.length).setValues(matrix);
  sheet.autoResizeColumns(1, headers.length);
}

function mttWriteDiagnosticSheet_(sheetName, rows) {
  var sheet = mttReplaceSheet_(sheetName);
  if (rows.length === 0) {
    sheet.getRange(1, 1).setValue("(0 rows)").setFontStyle("italic").setFontColor("#888");
    return;
  }
  // Union of keys, preserving first-seen order (matches Python's _write_diagnostic_csv).
  var keys = [];
  var seen = {};
  for (var i = 0; i < rows.length; i++) {
    for (var k in rows[i]) if (Object.prototype.hasOwnProperty.call(rows[i], k)) {
      if (!seen[k]) { seen[k] = 1; keys.push(k); }
    }
  }
  sheet.getRange(1, 1, 1, keys.length).setValues([keys]).setFontWeight("bold");
  sheet.setFrozenRows(1);

  var matrix = new Array(rows.length);
  for (var r = 0; r < rows.length; r++) {
    var out = new Array(keys.length);
    for (var c2 = 0; c2 < keys.length; c2++) {
      var v = rows[r][keys[c2]];
      out[c2] = (v === null || v === undefined) ? "" : v;
    }
    matrix[r] = out;
  }
  sheet.getRange(2, 1, rows.length, keys.length).setValues(matrix);
}

function mttWriteReportSheet_(sheetName, report) {
  var sheet = mttReplaceSheet_(sheetName);
  sheet.getRange(1, 1, 1, 2).setValues([["Field", "Value"]]).setFontWeight("bold");
  sheet.setFrozenRows(1);

  var rows = [];
  function flatten(obj, prefix) {
    for (var k in obj) {
      if (!Object.prototype.hasOwnProperty.call(obj, k)) continue;
      var val = obj[k];
      var keyOut = prefix ? prefix + "." + k : k;
      if (val !== null && typeof val === "object" && !Array.isArray(val)) {
        flatten(val, keyOut);
      } else if (Array.isArray(val)) {
        rows.push([keyOut, val.join(", ")]);
      } else {
        rows.push([keyOut, val]);
      }
    }
  }
  flatten(report, "");

  if (rows.length > 0) {
    sheet.getRange(2, 1, rows.length, 2).setValues(rows);
  }
  sheet.autoResizeColumns(1, 2);
}

// ---------------------------------------------------------------------------
// Top-level entry points (one per import type)
// ---------------------------------------------------------------------------

function mttRunRenterPaymentsWithBundle(params) {
  var legacy = mttReadInputSheet_(params.legacy, params.skipRows || 0);
  var bundleData = mttReadInputSheet_(params.bundle, 0);
  var config = mttReadConfigFromSheet_(params.config);

  var bundle = mttBundleFromRows(bundleData.rows);
  var result = mttRunTransformWithBundle(
    config, legacy.rows, bundle, "renter_payments",
    params.legacy + ".csv"
  );

  mttWriteOutputSheet_("Output_Resolved_renter_payments",
                       result.resolved, MTT_HEADERS["renter_payments"]);
  mttWriteDiagnosticSheet_("Output_Rejected_renter_payments", result.rejected);
  mttWriteDiagnosticSheet_("Output_Unresolved_renter_payments", result.unresolved);
  mttWriteDiagnosticSheet_("Output_Ambiguous_renter_payments", result.ambiguous);
  mttWriteReportSheet_("Output_Report_renter_payments", result.report);

  SpreadsheetApp.getActiveSpreadsheet().toast(
    "Resolved " + result.resolved.length + " / Rejected " + result.rejected.length +
    " / Unresolved " + result.unresolved.length + " / Ambiguous " + result.ambiguous.length,
    "Renter payments transform complete"
  );
}

function mttRunOwnerDisbursements(params) {
  var legacy = mttReadInputSheet_(params.legacy, params.skipRows || 0);
  var config = mttReadConfigFromSheet_(params.config);
  var result = mttRunTransform(config, legacy.rows, "owner_disbursements", params.legacy + ".csv");

  mttWriteOutputSheet_("Output_Resolved_owner_disbursements",
                       result.transformed, MTT_HEADERS["owner_disbursements"]);
  mttWriteDiagnosticSheet_("Output_Rejected_owner_disbursements", result.rejected);
  mttWriteReportSheet_("Output_Report_owner_disbursements", result.report);

  SpreadsheetApp.getActiveSpreadsheet().toast(
    "Resolved " + result.transformed.length + " / Rejected " + result.rejected.length,
    "Owner disbursements transform complete"
  );
}

function mttRunOwnerDisbursementsWithBundle(params) {
  var legacy = mttReadInputSheet_(params.legacy, params.skipRows || 0);
  var bundleData = mttReadInputSheet_(params.bundle, 0);
  var config = mttReadConfigFromSheet_(params.config);

  var bundle = mttOwnerBundleFromRows(bundleData.rows);
  var result = mttRunTransformWithOwnerBundle(
    config, legacy.rows, bundle, "owner_disbursements",
    params.legacy + ".csv"
  );

  mttWriteOutputSheet_("Output_Resolved_owner_disbursements",
                       result.resolved, MTT_HEADERS["owner_disbursements"]);
  mttWriteDiagnosticSheet_("Output_Rejected_owner_disbursements", result.rejected);
  mttWriteDiagnosticSheet_("Output_Unresolved_owner_disbursements", result.unresolved);
  mttWriteReportSheet_("Output_Report_owner_disbursements", result.report);

  SpreadsheetApp.getActiveSpreadsheet().toast(
    "Resolved " + result.resolved.length + " / Rejected " + result.rejected.length +
    " / Unresolved " + result.unresolved.length,
    "Owner disbursements transform complete"
  );
}

function mttRunExpenses(params) {
  var legacy = mttReadInputSheet_(params.legacy, params.skipRows || 0);
  var config = mttReadConfigFromSheet_(params.config);
  var result = mttRunTransform(config, legacy.rows, "expenses", params.legacy + ".csv");

  mttWriteOutputSheet_("Output_Resolved_expenses",
                       result.transformed, MTT_HEADERS["expenses"]);
  mttWriteDiagnosticSheet_("Output_Rejected_expenses", result.rejected);
  mttWriteReportSheet_("Output_Report_expenses", result.report);

  SpreadsheetApp.getActiveSpreadsheet().toast(
    "Resolved " + result.transformed.length + " / Rejected " + result.rejected.length,
    "Expenses transform complete"
  );
}

function mttRunExpensesWithBundle(params) {
  var legacy = mttReadInputSheet_(params.legacy, params.skipRows || 0);
  var bundleData = mttReadInputSheet_(params.bundle, 0);
  var config = mttReadConfigFromSheet_(params.config);

  var bundle = mttOwnerBundleFromRows(bundleData.rows);
  var result = mttRunTransformWithOwnerBundle(
    config, legacy.rows, bundle, "expenses",
    params.legacy + ".csv"
  );

  mttWriteOutputSheet_("Output_Resolved_expenses",
                       result.resolved, MTT_HEADERS["expenses"]);
  mttWriteDiagnosticSheet_("Output_Rejected_expenses", result.rejected);
  mttWriteDiagnosticSheet_("Output_Unresolved_expenses", result.unresolved);
  mttWriteReportSheet_("Output_Report_expenses", result.report);

  SpreadsheetApp.getActiveSpreadsheet().toast(
    "Resolved " + result.resolved.length + " / Rejected " + result.rejected.length +
    " / Unresolved " + result.unresolved.length,
    "Expenses transform complete"
  );
}

// ---------------------------------------------------------------------------
// UI — dialogs invoked from the menu
// ---------------------------------------------------------------------------

function mttShowRenterPaymentsDialog() {
  var html = HtmlService.createHtmlOutput(
    '<html><body style="font-family:sans-serif;padding:20px">' +
    '<h3>Transform Renter Payments (with Bundle)</h3>' +
    '<p style="color:#555;font-size:0.9em">Sheet names (defaults usually work):</p>' +
    '<label>Config sheet (JSON in A1):</label><br>' +
    '<input id="config" value="_Config" style="width:100%"><br><br>' +
    '<label>Legacy data sheet:</label><br>' +
    '<input id="legacy" value="_Legacy" style="width:100%"><br><br>' +
    '<label>Bundle (lease export) sheet:</label><br>' +
    '<input id="bundle" value="_Bundle" style="width:100%"><br><br>' +
    '<label>Skip rows before header (Butler: 2):</label><br>' +
    '<input id="skipRows" type="number" value="2" style="width:100%"><br><br>' +
    '<button id="runBtn" onclick="run()" style="background:#4285f4;color:white;border:none;padding:10px 20px;width:100%;cursor:pointer;border-radius:4px">Run</button>' +
    '<div id="status" style="margin-top:14px;color:#444;font-size:0.9em;display:none"></div>' +
    '<script>' +
    'function run() {' +
    '  var btn = document.getElementById("runBtn");' +
    '  var status = document.getElementById("status");' +
    '  btn.disabled = true; btn.style.opacity = "0.6"; btn.textContent = "Running…";' +
    '  status.style.display = "block";' +
    '  status.innerHTML = "⏳ Processing… large imports can take several minutes. This window will close automatically when done.";' +
    '  var p = {' +
    '    config: document.getElementById("config").value,' +
    '    legacy: document.getElementById("legacy").value,' +
    '    bundle: document.getElementById("bundle").value,' +
    '    skipRows: parseInt(document.getElementById("skipRows").value, 10) || 0' +
    '  };' +
    '  google.script.run.withSuccessHandler(function(){google.script.host.close()})' +
    '    .withFailureHandler(function(e){' +
    '      btn.disabled = false; btn.style.opacity = "1"; btn.textContent = "Run";' +
    '      status.innerHTML = "<span style=\\"color:#c00\\">❌ " + (e.message || e) + "</span>";' +
    '    })' +
    '    .mttRunRenterPaymentsWithBundle(p);' +
    '}' +
    '</script></body></html>'
  ).setWidth(380).setHeight(500);
  SpreadsheetApp.getUi().showModalDialog(html, "MAAGI Transform — Renter Payments");
}

function mttShowOwnerDisbursementsDialog() {
  mttShowSimpleDialog_("Owner Disbursements", "mttRunOwnerDisbursements");
}

function mttShowOwnerDisbursementsWithBundleDialog() {
  mttShowBundleDialog_("Owner Disbursements (with Bundle)",
                       "mttRunOwnerDisbursementsWithBundle",
                       "_PropertiesBundle");
}

function mttShowExpensesDialog() {
  mttShowSimpleDialog_("Expenses", "mttRunExpenses");
}

function mttShowExpensesWithBundleDialog() {
  mttShowBundleDialog_("Expenses (with Bundle)",
                       "mttRunExpensesWithBundle",
                       "_PropertiesBundle");
}

function mttShowBundleDialog_(label, runnerName, defaultBundleSheet) {
  var html = HtmlService.createHtmlOutput(
    '<html><body style="font-family:sans-serif;padding:20px">' +
    '<h3>Transform ' + label + '</h3>' +
    '<p style="color:#555;font-size:0.9em">Sheet names (defaults usually work):</p>' +
    '<label>Config sheet (JSON in A1):</label><br>' +
    '<input id="config" value="_Config" style="width:100%"><br><br>' +
    '<label>Legacy data sheet:</label><br>' +
    '<input id="legacy" value="_Legacy" style="width:100%"><br><br>' +
    '<label>Bundle (property export) sheet:</label><br>' +
    '<input id="bundle" value="' + defaultBundleSheet + '" style="width:100%"><br><br>' +
    '<label>Skip rows before header:</label><br>' +
    '<input id="skipRows" type="number" value="0" style="width:100%"><br><br>' +
    '<button id="runBtn" onclick="run()" style="background:#4285f4;color:white;border:none;padding:10px 20px;width:100%;cursor:pointer;border-radius:4px">Run</button>' +
    '<div id="status" style="margin-top:14px;color:#444;font-size:0.9em;display:none"></div>' +
    '<script>' +
    'function run() {' +
    '  var btn = document.getElementById("runBtn");' +
    '  var status = document.getElementById("status");' +
    '  btn.disabled = true; btn.style.opacity = "0.6"; btn.textContent = "Running…";' +
    '  status.style.display = "block";' +
    '  status.innerHTML = "⏳ Processing… large imports can take several minutes. This window will close automatically when done.";' +
    '  var p = {' +
    '    config: document.getElementById("config").value,' +
    '    legacy: document.getElementById("legacy").value,' +
    '    bundle: document.getElementById("bundle").value,' +
    '    skipRows: parseInt(document.getElementById("skipRows").value, 10) || 0' +
    '  };' +
    '  google.script.run.withSuccessHandler(function(){google.script.host.close()})' +
    '    .withFailureHandler(function(e){' +
    '      btn.disabled = false; btn.style.opacity = "1"; btn.textContent = "Run";' +
    '      status.innerHTML = "<span style=\\"color:#c00\\">❌ " + (e.message || e) + "</span>";' +
    '    })' +
    '    .' + runnerName + '(p);' +
    '}' +
    '</script></body></html>'
  ).setWidth(380).setHeight(500);
  SpreadsheetApp.getUi().showModalDialog(html, "MAAGI Transform — " + label);
}

function mttShowSimpleDialog_(label, runnerName) {
  var html = HtmlService.createHtmlOutput(
    '<html><body style="font-family:sans-serif;padding:20px">' +
    '<h3>Transform ' + label + '</h3>' +
    '<label>Config sheet (JSON in A1):</label><br>' +
    '<input id="config" value="_Config" style="width:100%"><br><br>' +
    '<label>Legacy data sheet:</label><br>' +
    '<input id="legacy" value="_Legacy" style="width:100%"><br><br>' +
    '<label>Skip rows before header:</label><br>' +
    '<input id="skipRows" type="number" value="0" style="width:100%"><br><br>' +
    '<button id="runBtn" onclick="run()" style="background:#4285f4;color:white;border:none;padding:10px 20px;width:100%;cursor:pointer;border-radius:4px">Run</button>' +
    '<div id="status" style="margin-top:14px;color:#444;font-size:0.9em;display:none"></div>' +
    '<script>' +
    'function run() {' +
    '  var btn = document.getElementById("runBtn");' +
    '  var status = document.getElementById("status");' +
    '  btn.disabled = true; btn.style.opacity = "0.6"; btn.textContent = "Running…";' +
    '  status.style.display = "block";' +
    '  status.innerHTML = "⏳ Processing… large imports can take several minutes. This window will close automatically when done.";' +
    '  var p = {' +
    '    config: document.getElementById("config").value,' +
    '    legacy: document.getElementById("legacy").value,' +
    '    skipRows: parseInt(document.getElementById("skipRows").value, 10) || 0' +
    '  };' +
    '  google.script.run.withSuccessHandler(function(){google.script.host.close()})' +
    '    .withFailureHandler(function(e){' +
    '      btn.disabled = false; btn.style.opacity = "1"; btn.textContent = "Run";' +
    '      status.innerHTML = "<span style=\\"color:#c00\\">❌ " + (e.message || e) + "</span>";' +
    '    })' +
    '    .' + runnerName + '(p);' +
    '}' +
    '</script></body></html>'
  ).setWidth(380).setHeight(440);
  SpreadsheetApp.getUi().showModalDialog(html, "MAAGI Transform — " + label);
}

// ---------------------------------------------------------------------------
// onOpen — self-installing menu
//
// This onOpen owns the "🚀 MAAGI Tools" menu. It auto-detects the legacy
// Migration_Tool.gs handlers (showMigrationDialog, highlightMigrationErrors,
// freezeMigrationData) and surfaces them when present, so:
//
//   * Customer with ONLY this file → menu has just the Transform sub-menu.
//   * Customer with BOTH files     → menu has legacy items + Transform sub-menu.
//   * Customer with ONLY Migration_Tool.gs → that file's own onOpen runs
//                                            (this file isn't loaded).
//
// When both files are present, both define onOpen but the alphabetically-later
// Migration_Tool_Transform.gs wins the JS function-name collision — making
// THIS function the canonical menu builder.
// ---------------------------------------------------------------------------

function onOpen() {
  var ui = SpreadsheetApp.getUi();
  var menu = ui.createMenu('🚀 MAAGI Tools');

  // Surface legacy Migration_Tool.gs items if those handlers exist in the
  // global scope (they're added by Migration_Tool.gs, not this file).
  var hasLegacy = (typeof showMigrationDialog === 'function')
               || (typeof highlightMigrationErrors === 'function')
               || (typeof freezeMigrationData === 'function');

  if (hasLegacy) {
    if (typeof showMigrationDialog === 'function')   menu.addItem('1. Run Data Migration', 'showMigrationDialog');
    if (typeof highlightMigrationErrors === 'function') menu.addItem('2. Highlight Errors', 'highlightMigrationErrors');
    menu.addSeparator();
    if (typeof freezeMigrationData === 'function')   menu.addItem('3. Freeze Data (Values Only)', 'freezeMigrationData');
    menu.addSeparator();
  }

  // Transform sub-menu — always added.
  var transformMenu = ui.createMenu('Transform (CSV-format outputs)')
    .addItem('Renter Payments (with Bundle)',          'mttShowRenterPaymentsDialog')
    .addSeparator()
    .addItem('Owner Disbursements (with Bundle)',      'mttShowOwnerDisbursementsWithBundleDialog')
    .addItem('Owner Disbursements (no bundle)',        'mttShowOwnerDisbursementsDialog')
    .addSeparator()
    .addItem('Expenses (with Bundle)',                 'mttShowExpensesWithBundleDialog')
    .addItem('Expenses (no bundle)',                   'mttShowExpensesDialog');

  menu.addSubMenu(transformMenu).addToUi();
}
