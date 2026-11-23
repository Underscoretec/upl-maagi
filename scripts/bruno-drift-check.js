#!/usr/bin/env node
/**
 * Bruno ⇄ OpenAPI drift/coverage gate.
 *
 * Compares the operations declared in the (bundled, JSON) OpenAPI spec against
 * the requests present in the Bruno collection, matched by each .bru's
 * `meta.name` — which by convention is "METHOD /path" (e.g. "GET /invoices",
 * "PATCH /invoices/{id}"). Prints operations that have no covering request.
 *
 * Usage: node scripts/bruno-drift-check.js <openapi-bundled.json> <bruno-dir> [--strict]
 *
 * Report-only by default (exit 0). Pass --strict to exit non-zero when any spec
 * operation is uncovered — flip the CI gate to strict once coverage is broad.
 */
'use strict';
const fs = require('fs');
const path = require('path');

const [specPath, brunoDir] = process.argv.slice(2).filter((a) => !a.startsWith('--'));
const strict = process.argv.includes('--strict');

if (!specPath || !brunoDir) {
  console.error('usage: bruno-drift-check.js <openapi-bundled.json> <bruno-dir> [--strict]');
  process.exit(2);
}

const METHODS = ['get', 'post', 'put', 'patch', 'delete'];

// 1. Operations declared in the spec.
const spec = JSON.parse(fs.readFileSync(specPath, 'utf8'));
const specOps = new Set();
for (const [p, item] of Object.entries(spec.paths || {})) {
  if (!item || typeof item !== 'object') continue;
  for (const m of Object.keys(item)) {
    if (METHODS.includes(m.toLowerCase())) specOps.add(`${m.toUpperCase()} ${p}`);
  }
}

// 2. Operations covered by a Bruno request (via meta.name = "METHOD /path").
const covered = new Set();
(function walk(dir) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const fp = path.join(dir, e.name);
    if (e.isDirectory()) {
      if (e.name === 'node_modules' || e.name === 'environments') continue;
      walk(fp);
    } else if (e.name.endsWith('.bru')) {
      const txt = fs.readFileSync(fp, 'utf8');
      // Grab the meta `name:` line directly. NB: don't match the whole meta
      // block with a brace-terminated regex — a name like "GET /invoices/{id}"
      // contains a `}` and would be truncated at "{id".
      const name = txt.match(/meta\s*\{[\s\S]*?name:\s*([^\n]+)/);
      if (name) covered.add(name[1].trim());
    }
  }
})(brunoDir);

// 3. Diff.
const missing = [...specOps].filter((o) => !covered.has(o)).sort();
const orphan = [...covered].filter((o) => !specOps.has(o) && /^[A-Z]+ \//.test(o)).sort();

console.log(`OpenAPI operations: ${specOps.size}`);
console.log(`Bruno requests covering an operation: ${covered.size}`);
console.log(`Uncovered operations: ${missing.length}`);
if (missing.length) {
  console.log('\n── Operations with NO Bruno request ──');
  for (const o of missing) console.log(`  ${o}`);
}
if (orphan.length) {
  console.log('\n⚠ Bruno requests whose meta.name matches no spec operation (typo? removed?):');
  for (const o of orphan) console.log(`  ${o}`);
}

if (strict && missing.length) {
  console.error(`\n✗ drift gate (strict): ${missing.length} uncovered operation(s).`);
  process.exit(1);
}
console.log(missing.length ? '\n(report-only — pass --strict to fail on gaps)' : '\n✓ every spec operation has a Bruno request');
