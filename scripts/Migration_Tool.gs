function onOpen() {
  var ui = SpreadsheetApp.getUi();
  ui.createMenu('🚀 MAAGI Tools')
    .addItem('1. Run Data Migration', 'showMigrationDialog')
    .addItem('2. Compare Two Sheets', 'showComparisonDialog')
    .addItem('3. Highlight Errors', 'highlightMigrationErrors')
    .addSeparator()
    .addItem('4. Freeze Data (Values Only)', 'freezeMigrationData')
    .addToUi();
}

// ---------------------------------------------------------------------------
// Migration engine (V4) — builds ARRAYFORMULA columns from a mapping sheet
// ---------------------------------------------------------------------------

function runUltimateMigration(params) {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var mappingSheet = ss.getSheetByName(params.mapping);
  var legacySheet = ss.getSheetByName(params.legacy);
  var targetSheet = ss.getSheetByName(params.target) || ss.insertSheet(params.target);

  // 1. Setup and Clean
  targetSheet.clear().clearFormats();
  // Finite timeout — if a later phase dies, the toast still clears on its own.
  ss.toast("Initializing migration engine...", "Status: Running", 5);

  var legacyHeaders = legacySheet.getRange(3, 1, 1, legacySheet.getLastColumn()).getValues()[0];
  var legacyLastRow = legacySheet.getLastRow();
  var dataRowCount = Math.max(0, legacyLastRow - 3); // data starts at row 4
  var mapData = mappingSheet.getRange("A2:C" + mappingSheet.getLastRow()).getValues();

  var finalHeaders = [];
  var finalFormulas = [];
  // Use Row 4 as the height anchor for the V4 sheet
  var anchorRange = "'" + legacySheet.getName() + "'!A4:A";

  // 2. Build Formulas Column-by-Column
  mapData.forEach(function(row) {
    var targetName = row[0];
    if (!targetName) return;

    var functionName = row[1] ? row[1].toString().trim() : "";
    var searchHeaderRaw = row[2] ? row[2].toString().trim() : "";
    finalHeaders.push(targetName);

    // Case: Totally blank mapping - Force blank column
    if (functionName === "" && searchHeaderRaw === "") {
      finalFormulas.push("=ARRAYFORMULA(IF(ROW(" + anchorRange + "), \"\"))");
      return;
    }

    var headerParts = searchHeaderRaw.split(",");
    var dynamicRanges = [];
    var allFound = true;
    var primaryRange = "";

    headerParts.forEach(function(part, index) {
      var trimmedPart = part.trim();
      var isQuoted = /^["'].*["']$/.test(trimmedPart);
      var isNumber = !isNaN(trimmedPart) && trimmedPart !== "";

      if (isQuoted || isNumber) {
        dynamicRanges.push(trimmedPart);
      }
      else if (trimmedPart.toUpperCase().startsWith("SELF:")) {
        var targetLookup = trimmedPart.split(":")[1].trim();
        var targetIndex = finalHeaders.indexOf(targetLookup);
        if (targetIndex > -1) {
          var targetColLetter = columnToLetter(targetIndex + 1);
          var range = targetColLetter + "2:" + targetColLetter;
          dynamicRanges.push(range);
          if (index === 0) primaryRange = range;
        } else { allFound = false; }
      }
      else {
        var colIndex = legacyHeaders.indexOf(trimmedPart);
        if (colIndex > -1) {
          var colLetter = columnToLetter(colIndex + 1);
          var range = "'" + legacySheet.getName() + "'!" + colLetter + "4:" + colLetter;
          // PURE DATA: No auto-trim here to preserve Numbers/Dates
          dynamicRanges.push(range);
          if (index === 0) primaryRange = range;
        } else { allFound = false; }
      }
    });

    // 3. Wrap and Push Formula
    if (allFound && dynamicRanges.length > 0) {
      var joinedRanges = dynamicRanges.join(", ");
      var baseFormula = functionName ? functionName + "(" + joinedRanges + ")" : joinedRanges;

      // Blank-Safe Wrapper: If the primary source cell is empty, return empty (not 0)
      var wrappedFormula = primaryRange !== ""
        ? "=ARRAYFORMULA(IF(" + primaryRange + "=\"\",, " + baseFormula + "))"
        : "=ARRAYFORMULA(IF(ROW(" + anchorRange + "), " + baseFormula + "))";

      finalFormulas.push(wrappedFormula);
    } else {
      // Fallback if header is missing/misspelled
      finalFormulas.push("=ARRAYFORMULA(IF(ROW(" + anchorRange + "), \"\"))");
    }
  });

  // 4. Batch Write to Sheet
  targetSheet.getRange(1, 1, 1, finalHeaders.length).setValues([finalHeaders]).setFontWeight("bold");
  targetSheet.getRange(2, 1, 1, finalFormulas.length).setFormulas([finalFormulas]);
  targetSheet.setFrozenRows(1);

  // 5. Finishing Touches — cosmetic only. Wrap each so a per-step timeout
  // (common on wide sheets with many rows) does NOT wipe the formulas above.
  var cosmeticWarnings = [];
  try {
    targetSheet.autoResizeColumns(1, finalHeaders.length);
  } catch (e) {
    cosmeticWarnings.push("autoResizeColumns: " + (e && e.message ? e.message : e));
  }
  try {
    formatDateColumns(targetSheet, finalHeaders, dataRowCount);
  } catch (e) {
    cosmeticWarnings.push("formatDateColumns: " + (e && e.message ? e.message : e));
  }

  var msg = "Migration complete: " + finalHeaders.length + " columns × " + dataRowCount + " rows.";
  if (cosmeticWarnings.length > 0) {
    msg += " (Skipped: " + cosmeticWarnings.join("; ") + ")";
  }
  ss.toast(msg, "Success", 8);
}

/**
 * Applies YYYY-MM-DD format to columns whose header contains "date".
 *
 * `dataRowCount` is the number of data rows to format (derived from the legacy
 * sheet's getLastRow). We previously used getMaxRows() which can be tens of
 * thousands even when most are blank — multiplied by several date columns that
 * was the most common cause of "Service Spreadsheets failed" exceptions.
 *
 * When dataRowCount is falsy we fall back to a conservative cap so we still
 * format SOMETHING useful without writing millions of cell formats.
 */
function formatDateColumns(sheet, headers, dataRowCount) {
  var rowCount = (typeof dataRowCount === "number" && dataRowCount > 0)
    ? dataRowCount
    : Math.min(sheet.getMaxRows() - 1, 5000);
  if (rowCount <= 0) return;
  headers.forEach(function(header, i) {
    if (header.toLowerCase().includes("date")) {
      sheet.getRange(2, i + 1, rowCount).setNumberFormat("yyyy-mm-dd");
    }
  });
}

// ---------------------------------------------------------------------------
// UI dialogs — both use the spinner pattern from Migration_Tool_Transform.gs:
// button disables + status div appears, dialog auto-closes on success or shows
// an inline error on failure.
// ---------------------------------------------------------------------------

function showMigrationDialog() {
  var html = HtmlService.createHtmlOutput(
    '<html><body style="font-family:sans-serif;padding:20px">' +
    '<h3>Migration Parameters</h3>' +
    '<label>Mapping Sheet:</label><br><input id="mapping" value="MAAGI_Mapping_Control" style="width:100%"><br><br>' +
    '<label>Legacy Data Sheet (V4):</label><br><input id="legacy" value="V4" style="width:100%"><br><br>' +
    '<label>New Sheet Name:</label><br><input id="target" value="Final_Migration" style="width:100%"><br><br>' +
    '<button id="runBtn" onclick="run()" style="background:#4285f4;color:white;border:none;padding:10px 20px;width:100%;cursor:pointer;border-radius:4px">Start Migration</button>' +
    '<div id="status" style="margin-top:14px;color:#444;font-size:0.9em;display:none"></div>' +
    '<script>' +
    'function run() {' +
    '  var btn = document.getElementById("runBtn");' +
    '  var status = document.getElementById("status");' +
    '  btn.disabled = true; btn.style.opacity = "0.6"; btn.textContent = "Running…";' +
    '  status.style.display = "block";' +
    '  status.innerHTML = "⏳ Building formulas… this can take a minute for wide mappings. The window will close automatically when done.";' +
    '  var params = {' +
    '    mapping: document.getElementById("mapping").value,' +
    '    legacy: document.getElementById("legacy").value,' +
    '    target: document.getElementById("target").value' +
    '  };' +
    '  google.script.run.withSuccessHandler(function(){google.script.host.close()})' +
    '    .withFailureHandler(function(e){' +
    '      btn.disabled = false; btn.style.opacity = "1"; btn.textContent = "Start Migration";' +
    '      status.innerHTML = "<span style=\\"color:#c00\\">❌ " + (e.message || e) + "</span>";' +
    '    })' +
    '    .runUltimateMigration(params);' +
    '}' +
    '</script></body></html>'
  ).setWidth(380).setHeight(420);
  SpreadsheetApp.getUi().showModalDialog(html, 'Migration Engine');
}

function showComparisonDialog() {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var sheets = ss.getSheets().map(function(s){ return s.getName(); });

  var html = HtmlService.createHtmlOutput(
    '<html><body style="font-family:sans-serif;padding:20px">' +
    '<h3>Compare Two Sheets</h3>' +
    '<label>Base Sheet (Old):</label><br>' +
    '<select id="oldSheet" style="width:100%;margin-bottom:15px">' +
    sheets.map(function(name){ return '<option value="'+name+'">'+name+'</option>'; }).join('') +
    '</select><br>' +
    '<label>Target Sheet (New):</label><br>' +
    '<select id="newSheet" style="width:100%;margin-bottom:15px">' +
    sheets.map(function(name){ return '<option value="'+name+'">'+name+'</option>'; }).join('') +
    '</select><br>' +
    '<button id="runBtn" onclick="run()" style="background:#4285f4;color:white;border:none;padding:10px 20px;cursor:pointer;width:100%;border-radius:4px">Run Comparison</button>' +
    '<div id="status" style="margin-top:14px;color:#444;font-size:0.9em;display:none"></div>' +
    '<script>' +
    'function run() {' +
    '  var btn = document.getElementById("runBtn");' +
    '  var status = document.getElementById("status");' +
    '  btn.disabled = true; btn.style.opacity = "0.6"; btn.textContent = "Comparing…";' +
    '  status.style.display = "block";' +
    '  status.innerHTML = "⏳ Comparing cells… large sheets can take several minutes. The window will close automatically when done.";' +
    '  var oldS = document.getElementById("oldSheet").value;' +
    '  var newS = document.getElementById("newSheet").value;' +
    '  google.script.run.withSuccessHandler(function(){google.script.host.close()})' +
    '    .withFailureHandler(function(e){' +
    '      btn.disabled = false; btn.style.opacity = "1"; btn.textContent = "Run Comparison";' +
    '      status.innerHTML = "<span style=\\"color:#c00\\">❌ " + (e.message || e) + "</span>";' +
    '    })' +
    '    .compareAnyTwoSheets(oldS, newS);' +
    '}' +
    '</script></body></html>'
  ).setWidth(380).setHeight(360);
  SpreadsheetApp.getUi().showModalDialog(html, 'Version Comparison Tool');
}

// ---------------------------------------------------------------------------
// Comparison engine
// ---------------------------------------------------------------------------

function compareAnyTwoSheets(oldName, newName) {
  var ss = SpreadsheetApp.getActiveSpreadsheet();

  // Instant feedback so you know it's alive
  ss.toast("Initializing comparison engine...", "Status: Running", -1);

  var s1 = ss.getSheetByName(oldName);
  var s2 = ss.getSheetByName(newName);

  var reportName = "Diff_" + oldName.substring(0,5) + "_vs_" + newName.substring(0,5);
  var reportSheet = ss.getSheetByName(reportName) || ss.insertSheet(reportName);
  reportSheet.clear().clearFormats();

  var data1 = s1.getDataRange().getValues();
  var data2 = s2.getDataRange().getValues();

  var rows = Math.max(data1.length, data2.length);
  var cols = Math.max(data1[0].length, data2[0].length);

  var colDiffCounts = new Array(cols).fill(0);
  var headerRow = s1.getRange(1, 1, 1, cols).getValues()[0];

  var diffOutput = data1.map(function(row, r) {
    // The identifier is always the first column (Column A) of the row
    var rowIdentifier = row[0] ? "🆔 " + String(row[0]) : "Row " + (r + 1);

    return row.map(function(cell, c) {
      // Always put the identifier in the first column of the report
      if (c === 0) return rowIdentifier;

      var v1 = String(cell || "");
      var v2 = (data2[r] && data2[r][c] !== undefined) ? String(data2[r][c]) : "";

      if (v1 !== v2) {
        if (r > 0) colDiffCounts[c]++;
        return "❌ [" + v1 + "] ➔ [" + v2 + "]";
      }
      return "";
    });
  });

  // Update Summary Header
  var summaryRow = headerRow.map(function(name, i) {
    if (i === 0) return "ROW IDENTIFIER";
    return colDiffCounts[i] > 0 ? name + " (" + colDiffCounts[i] + ")" : name + " (OK)";
  });

  // Write Batch
  reportSheet.getRange(1, 1, 1, cols).setValues([summaryRow]);
  if (diffOutput.length > 0) {
    reportSheet.getRange(2, 1, diffOutput.length, cols).setValues(diffOutput);
  }

  // Final Styling
  reportSheet.getRange(1, 1, 1, cols).setFontWeight("bold").setBackground("#343a40").setFontColor("white");

  // Rule to highlight ONLY the errors (not the identifiers)
  var rule = SpreadsheetApp.newConditionalFormatRule()
    .whenTextStartsWith("❌")
    .setBackground("#fce8e6")
    .setFontColor("#a61c00")
    .setRanges([reportSheet.getRange(2, 2, diffOutput.length, cols - 1)])
    .build();

  reportSheet.setConditionalFormatRules([rule]);
  reportSheet.setFrozenRows(1);
  reportSheet.setFrozenColumns(1);
  reportSheet.autoResizeColumns(1, cols);

  ss.toast("Comparison finished for " + rows + " rows.", "Success");
}

// ---------------------------------------------------------------------------
// Test harness — runs the V4 engine against a fixed target sheet name so the
// output can be diffed against the live "Final_Migration" sheet.
// ---------------------------------------------------------------------------

function runMigrationV4() {
  var params = {
    mapping: "MAAGI_Mapping_Control",
    legacy: "V4",
    target: "Migration_Test_V4"
  };

  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var mappingSheet = ss.getSheetByName(params.mapping);
  var legacySheet = ss.getSheetByName(params.legacy);
  var targetSheet = ss.getSheetByName(params.target) || ss.insertSheet(params.target);
  targetSheet.clear();

  var legacyHeaders = legacySheet.getRange(3, 1, 1, legacySheet.getLastColumn()).getValues()[0];
  var mapData = mappingSheet.getRange("A2:C" + mappingSheet.getLastRow()).getValues();

  var finalHeaders = [];
  var finalFormulas = [];
  var anchorRange = "'" + legacySheet.getName() + "'!A4:A";

  mapData.forEach(function(row) {
    var targetName = row[0];
    if (!targetName) return;

    var functionName = row[1] ? row[1].toString().trim() : "";
    var searchHeaderRaw = row[2] ? row[2].toString().trim() : "";
    finalHeaders.push(targetName);

    if (functionName === "" && searchHeaderRaw === "") {
      finalFormulas.push("=ARRAYFORMULA(IF(ROW(" + anchorRange + "), \"\"))");
      return;
    }

    var headerParts = searchHeaderRaw.split(",");
    var dynamicRanges = [];
    var allFound = true;
    var primaryRange = "";

    headerParts.forEach(function(part, index) {
      var trimmedPart = part.trim();
      var isQuoted = /^["'].*["']$/.test(trimmedPart);
      var isNumber = !isNaN(trimmedPart) && trimmedPart !== "";

      if (isQuoted || isNumber) {
        dynamicRanges.push(trimmedPart);
      }
      else if (trimmedPart.toUpperCase().startsWith("SELF:")) {
        var targetLookup = trimmedPart.split(":")[1].trim();
        var targetIndex = finalHeaders.indexOf(targetLookup);
        if (targetIndex > -1) {
          var targetColLetter = columnToLetter(targetIndex + 1);
          var range = targetColLetter + "2:" + targetColLetter;
          dynamicRanges.push(range);
          if (index === 0) primaryRange = range;
        } else { allFound = false; }
      }
      else {
        var colIndex = legacyHeaders.indexOf(trimmedPart);
        if (colIndex > -1) {
          var colLetter = columnToLetter(colIndex + 1);
          var range = "'" + legacySheet.getName() + "'!" + colLetter + "4:" + colLetter;
          dynamicRanges.push(range);
          if (index === 0) primaryRange = range;
        } else { allFound = false; }
      }
    });

    if (allFound && dynamicRanges.length > 0) {
      var joinedRanges = dynamicRanges.join(", ");
      var baseFormula = functionName ? functionName + "(" + joinedRanges + ")" : joinedRanges;

      var wrappedFormula = primaryRange !== ""
        ? "=ARRAYFORMULA(IF(" + primaryRange + "=\"\",, " + baseFormula + "))"
        : "=ARRAYFORMULA(IF(ROW(" + anchorRange + "), " + baseFormula + "))";

      finalFormulas.push(wrappedFormula);
    } else {
      finalFormulas.push("=ARRAYFORMULA(IF(ROW(" + anchorRange + "), \"\"))");
    }
  });

  targetSheet.getRange(1, 1, 1, finalHeaders.length).setValues([finalHeaders]).setFontWeight("bold");
  targetSheet.getRange(2, 1, 1, finalFormulas.length).setFormulas([finalFormulas]);
  targetSheet.setFrozenRows(1);
  ss.toast("Test Version V4 Complete in Migration_Test_V4 tab", "Success");
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

function highlightMigrationErrors(sheet) {
  var range = sheet.getDataRange();
  var rule = SpreadsheetApp.newConditionalFormatRule()
    .whenFormulaSatisfied("=ISERROR(A1)")
    .setBackground("#f4cccc")
    .setFontColor("#990000")
    .setRanges([range])
    .build();
  var rules = sheet.getConditionalFormatRules();
  rules.push(rule);
  sheet.setConditionalFormatRules(rules);
}

function freezeMigrationData() {
  var sheet = SpreadsheetApp.getActiveSheet();
  var ui = SpreadsheetApp.getUi();
  if (ui.alert('Freeze Data?', 'Convert formulas to text?', ui.ButtonSet.YES_NO) == ui.Button.YES) {
    sheet.clearConditionalFormatRules();
    var range = sheet.getDataRange();
    range.copyTo(range, {contentsOnly: true});
  }
}

function columnToLetter(column) {
  var temp, letter = "";
  while (column > 0) {
    temp = (column - 1) % 26;
    letter = String.fromCharCode(temp + 65) + letter;
    column = (column - temp - 1) / 26;
  }
  return letter;
}
