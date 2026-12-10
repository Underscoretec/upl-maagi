// spec-route-drift.cjs — compares the OpenAPI spec's operations with the routes
// the API registers (gin's startup route table), so drift shows up as a list.
//
//   make api-route-drift          # uses the dev API's log (/tmp/app.log); what it runs:
//
//   # routes from the dev API's startup log (last startup only)
//   L=$(grep -n "GIN-debug\] GET    /api/v1/reporting/health" /tmp/app.log | tail -1 | cut -d: -f1)
//   tail -n +$L /tmp/app.log | grep -E "^\[GIN-debug\] (GET|POST|PUT|PATCH|DELETE) " | awk '{print $2, $3}' | sort -u > routes.txt
//   node scripts/api/spec-route-drift.cjs . routes.txt -v
//
// "undocumented" = served but missing from the spec; "phantom" = in the spec
// but not served. Deprecated /rental/* aliases and infra endpoints (swagger,
// metrics, …) are counted apart: they are left out of the spec on purpose.
const fs = require('fs'), path = require('path')
const yaml = require(path.resolve(process.argv[2], 'frontend/maagi-ui/node_modules/js-yaml'))
const apiDir = path.resolve(process.argv[2], 'docs/api')
const root = yaml.load(fs.readFileSync(path.join(apiDir, 'openapi.yaml'), 'utf8'))
const cache = {}
const loadFile = (f) => (cache[f] ??= yaml.load(fs.readFileSync(path.join(apiDir, f), 'utf8')))
const unescape = (p) => p.replace(/~1/g, '/').replace(/~0/g, '~')
const norm = (p) => p.replace(/[:*][A-Za-z0-9_]+/g, '{}').replace(/\{[^}]+\}/g, '{}').replace(/\/$/, '')
const METHODS = ['get', 'post', 'put', 'patch', 'delete']
const spec = new Map()
for (const [p, item0] of Object.entries(root.paths || {})) {
  let item = item0
  if (item.$ref) {
    const [file, ptr] = item.$ref.split('#')
    item = loadFile(file)[unescape(ptr.slice(1))]
    if (!item) { console.error('BROKEN REF', p, item0.$ref); continue }
  }
  // A path-level servers override (site root, not /api/v1) is served without the prefix.
  const base = item.servers && item.servers.length && !/\/api\/v1\/?$/.test(item.servers[0].url) ? '' : '/api/v1'
  for (const m of METHODS) if (item[m]) spec.set(`${m.toUpperCase()} ${norm(base + p)}`, { p, deprecated: !!item[m].deprecated })
}
const live = new Map()
for (const line of fs.readFileSync(process.argv[3], 'utf8').split('\n').filter(Boolean)) {
  const [m, p] = line.split(' ')
  live.set(`${m} ${norm(p)}`, p)
}
const infra = /^(GET|POST|PUT|PATCH|DELETE) \/(swagger|docs|api-docs|api-ui|metrics|test|health|ready|live)/
const undocumented = [...live.keys()].filter((k) => !spec.has(k))
const phantom = [...spec.keys()].filter((k) => !live.has(k))
const rentalAlias = (k) => / \/api\/v1\/rental\//.test(k)
console.log(`live ops: ${live.size}, spec ops: ${spec.size}`)
console.log(`undocumented (live, not in spec): ${undocumented.length} (rental aliases ${undocumented.filter(rentalAlias).length}, infra/non-v1 ${undocumented.filter((k) => infra.test(k) || !k.includes('/api/v1')).length})`)
console.log(`phantom (in spec, not served): ${phantom.length}`)
if (process.argv[4] === '-v') {
  console.log('\n## UNDOCUMENTED'); undocumented.filter((k) => !rentalAlias(k) && !infra.test(k) && k.includes('/api/v1')).sort().forEach((k) => console.log(live.get(k).padEnd(0), k))
  console.log('\n## PHANTOM'); phantom.sort().forEach((k) => console.log(k))
}
