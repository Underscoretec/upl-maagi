import json,sys,collections,re
sys.path.insert(0,"scratch/synthesis"); from rc_defs import RC,RESID
rows={r["id"]:r for r in json.load(open("scratch/synthesis/findings.json"))}
adj={"AUTH-01":"High","AZA-01":"High","IMP-04":"Critical"}
for r in rows.values(): r["sa"]=adj.get(r["id"],r["sev"])
assign={}
for k,d in RC.items():
    for i in d[7].split():
        assert i in rows and i not in assign,(k,i); assign[i]=k
resid_of=lambda p:[k for k,(t,ps) in RESID.items() if p in ps.split()][0]
for i,r in rows.items():
    if i in assign: continue
    if r["sa"] in("Low","Info"):
        assign[i]="ERRORS" if re.search(r"raw (error|err|db)|err\.Error|error text",r["title"],re.I) else resid_of(i.split("-")[0])
    else: raise SystemExit("unassigned "+i)
assert len(assign)==425
ORD={"Critical":0,"High":1,"Medium":2,"Low":3,"Info":4}; S=["Critical","High","Medium","Low","Info"]
groups=collections.defaultdict(list)
for i,k in assign.items(): groups[k].append(rows[i])
mix=lambda rs: collections.Counter(r["sa"] for r in rs)
rcsev=lambda rs: min((r["sa"] for r in rs),key=lambda s:ORD[s])
def conf(rs):
    ch=[r for r in rs if r["sa"] in("Critical","High")] or rs
    c=sum(1 for r in ch if r["conf"].startswith("Confirmed")); l=sum(1 for r in ch if r["conf"].startswith("Likely")); n=len(ch)-c-l
    s=f"Confirmed {c}/{len(ch)}"
    if l: s+=f", Likely {l}"
    if n: s+=f", Needs verification {n}"
    return s
order=list(RC.keys())+list(RESID.keys())
meta={k:(RC[k][:7] if k in RC else (RESID[k][0],"Low and informational items that did not fit a root cause above; fix opportunistically.","various","M",[],"dev fix",[])) for k in order}
sev={k:rcsev(groups[k]) for k in order if groups.get(k)}
ranked=sorted([k for k in order if k in sev],key=lambda k:(ORD[sev[k]],order.index(k)))
num={k:f"RC-{n:02d}" for n,k in enumerate(ranked,1)}
idlist=lambda rs: ", ".join(r["id"] for r in sorted(rs,key=lambda r:(ORD[r["sa"]],r["id"])))
rcs_by=collections.Counter(sev[k] for k in ranked)
raw=collections.Counter(r["sev"] for r in rows.values()); adjc=collections.Counter(r["sa"] for r in rows.values())
dep=lambda k: ", ".join(num[d] for d in meta[k][4] if d in num) or "none"
L=[]; A=L.append
A("# MAAGI audit: synthesis of Phases 0–2\n")
A("Date: 2026-11-19 · Commit audited: `4a1761f32` · Method: static review of code, configuration, deploy workflows, git history and dependencies, plus read-only scans. **Phases 3 (UI review and Playwright runs) and 4 (end-to-end flow runs) were not done and are handed to other tools** (see section 6).\n")
A("## 1. Executive summary\n")
A(f"- {len(rows)} findings from 19 reports merge into **{len(ranked)} root causes** ({rcs_by['Critical']} Critical, {rcs_by['High']} High, {rcs_by['Medium']} Medium, {rcs_by['Low']} Low); a root cause takes the severity of its worst instance.")
A("- The dominant pattern: identity, privilege and tenant boundaries are enforced in scattered application code. Tokens are trusted without server-side checks, platform privilege hangs on a role name, many routes check only that the caller is logged in, and several tables have no database-level tenant scoping.")
A("- The second pattern is financial correctness: unit and currency conversions, a ledger that does not have to balance, and money-moving operations with no idempotency or locking.")
A("- The third is operations: backups are unproven, alerting is minimal, the audit trail stops on 2027-02-01, and the Go and test pipeline lacks gates.")
A("- Several Critical items depend on state I could not see (flags that are off today, production data, firewalls). Seven checks on real environments are in section 4; they are yours to run.")
A("- Suggested order: small, high-leverage fixes first (token validation, reserved platform names, the unvalidated sort field, the real-time tenant filter, gRPC, default credentials, audit partitions); then one permission model for route groups; then money and ledger work with tests written first. `97-backlog.md` has effort, dependencies and owners.")
A("- Three severities were adjusted from the agents' ratings (two lowered, one raised; see the note under the counts).\n")
A("## 2. Counts\n")
A("| Severity | Findings, as the agents rated them | Findings, after my 3 adjustments | Root causes after dedup |\n|---|---|---|---|")
for s in S: A(f"| {s} | {raw[s]} | {adjc[s]} | {rcs_by.get(s,0)} |")
A(f"| **Total** | **{sum(raw.values())}** | **{sum(adjc.values())}** | **{len(ranked)}** |\n")
A("Adjustments: the public self-registration finding was lowered to High (its enabling flag is off in every deployed config); the cross-agency template-version read was lowered to High (it needs an unguessable identifier); the stale import-archive finding was raised to Critical (cross-tenant data access with weak preconditions). Raw counts still contain overlaps between reports, for example two reports describing the same platform-privilege defect; the dedup column removes them.\n")
def block(k):
    t,d,mods,eff,deps,own,files=meta[k]; rs=groups[k]; m=mix(rs)
    A(f"**{num[k]} · {sev[k]} · {t}**  \n{d}  \nInstances ({len(rs)}; {' / '.join(str(m.get(s,0))+s[0] for s in S)}): {idlist(rs)}  \nModules: {mods} · Confidence: {conf(rs)}\n")
A("## 3. Critical and High root causes\n")
A("Mix is Critical / High / Medium / Low / Info instances. Confidence counts the Critical and High instances only.\n")
A("### Critical\n")
for k in ranked:
    if sev[k]=="Critical": block(k)
A("### High\n")
for k in ranked:
    if sev[k]=="High": block(k)
A("### Medium and Low root causes (details in the backlog)\n")
A("| RC | Sev | Root cause | Instances |\n|---|---|---|---|")
for k in ranked:
    if sev[k] in("Medium","Low"): A(f"| {num[k]} | {sev[k]} | {meta[k][0]} | {len(groups[k])} |")
A("")
A("## 4. The seven checks on real environments (yours to run)\n")
A("| # | Check | Why it matters | Related |\n|---|---|---|---|")
for n,(a,b,c) in enumerate([
("On staging and production, are the platform-administrator and demo accounts still on the pre-baseline default credential?","If so, the platform-admin login is publicly known. Critical.","SEC-01, OPS-08"),
("In the backup bucket, check the date and size of the newest nightly dump, and test a restore into a scratch database.","The backup role very likely cannot read the data and nothing alerts; the bucket may hold no usable backup.","OPS-26, OPS-27, OPS-29"),
("Check whether audit partitions exist after January 2027 on staging and production.","Without them every audit insert fails from 2027-02-01.","GAP-28, OPS-05"),
("Is the production Vault port reachable from the internet (firewall)?","Plain-HTTP Vault bound to all interfaces with a broad API policy.","SEC-03, SEC-06"),
("Are the staging GitHub secrets for the signing key and encryption key set and non-empty, and what is staging's environment name?","A missing signing secret means a publicly known key is accepted.","ENV-01, ENV-02"),
("Can the application's object-storage credential read the backup bucket?","If yes, a storage-addressing flaw exposes an all-agency database dump.","DOC-01"),
("Is the key pair printed in the storage docs used by any deployed Garage?","Rotate if so; it looks like dev output.","DOC-22")],1): A(f"| {n} | {a} | {b} | {c} |")
A("\n## 5. Needs verification: requires a running app\n")
A("| ID | What to test |\n|---|---|")
for a,b in [
("AUTH-03","Whether the WebAuthn library's own checks stop the cross-account credential at the login step (the code path is confirmed up to there)."),
("RLEA-01","Whether row-level security on `identity.users` is effective under the application role in each environment; it decides whether the invitation flaw is same-tenant only."),
("PLT-01, PLT-04","Whether renter, owner and vendor tokens are accepted by the WebSocket endpoint and can subscribe to cross-tenant topics."),
("PLT-02","Which database role runs the search queries, what the injection can reach, and whether errors are echoed in each environment."),
("IMP-04","Whether a CSV-only documents job passes upload validation (inferred from IMP-05)."),
("FLED-03, FLED-06","Payout impact on real data; actual grants on the ledger table in staging and production."),
("FPAY-01, FPAY-04, FPAY-09","Enabling a gateway without a webhook secret; concurrent payments to one invoice; webhook and sweeper settling the same payment."),
("OPS-32, SEC-02, GAP-19","Reachability of the gRPC port from a sibling container and from outside; which RPCs succeed without a context."),
("GAP-10","Event-outbox check that no engagement or sales events are ever written."),
("MNT-03","Integration test of the auto-created work-order path with the real domain method."),
("OWN-02, OWN-03, OWN-04","Database state: encryption status of bank-account rows, statement columns that stay empty, zeroed totals."),
("SCAN-01, DOC-07","Whether the upload route decodes TIFF/BMP from untrusted input and how much memory a crafted image uses."),
("TEN-05","Whether the row-level-security execution role is actually applied in each deployed environment."),
("FPAY-14","Whether mock-provider mode can be enabled in production configuration."),
("Frontend (not started)","Role-by-role route reachability, console and network errors, and whether untrusted template content is compiled in the browser (DOC-03, SCAN-05).")]: A(f"| {a} | {b} |")
A("\n## 6. Not done: handed to other tools\n")
A("- **Phase 3 (UI):** the code review of route guards against backend enforcement, translation completeness, date/currency formatting bypasses, error-code handling and accessibility, and the Playwright runs per role with screenshots. Only a structural inventory exists (`00-map.md` section 5); it already shows most routes check login only and the client-side permission check is permissive.")
A("- **Phase 4 (flows):** the seven end-to-end flows were not traced or run as flows. The backend reports cover many of their individual steps; retry and partial-failure behaviour needs a running stack.")
A("- **Not covered anywhere:** the gRPC file and document services, workflow-output handlers, and anything needing runtime state.\n")
A("Reports: `00-map.md`, `10-backend-*.md`, `10-orchestrator-verifications.md`, `20-crosscutting*.md`. Backlog: `97-backlog.md`.")
open("99-summary.md","w").write("\n".join(L)+"\n")
B=[]; P=B.append
P("# MAAGI audit: backlog by root cause\n")
P("One row per root cause, ordered by severity and then by suggested fix order. Effort: S ≈ days, M ≈ 1–3 weeks, L ≈ a month or more (rough, one team). Owner: *dev fix*, *test*, *ops*, *docs*. File paths are repo-relative; `**` marks several files in an area.\n")
P("| RC | Sev | Root cause | Instances (C/H/M/L/I) | Effort | Depends on | Owner | Key files |\n|---|---|---|---|---|---|---|---|")
for k in ranked:
    t,d,mods,eff,deps,own,files=meta[k]; m=mix(groups[k])
    P(f"| {num[k]} | {sev[k]} | {t} | {len(groups[k])} ({'/'.join(str(m.get(s,0)) for s in S)}) | {eff} | {dep(k)} | {own} | {'<br>'.join('`'+f+'`' for f in files) if files else 'various'} |")
P("\n## Instance index (every original ID, by root cause)\n")
for k in ranked: P(f"- **{num[k]}** {meta[k][0]}: {idlist(groups[k])}")
P("\n## Notes on order and dependencies\n")
P("- **Do first (small, high leverage):** "+", ".join(f"{num[k]} ({k.lower()})" for k in ["TOKENS","PLATADMIN","SQLI","REALTIME","GRPC","SECRETS","AUDIT"])+". The audit item has a 2027-02-01 deadline.")
P(f"- **Permission model:** {num['ROLESTR']} (one role and persona definition) comes before {num['PERSONA']} and {num['STAFFGATES']}; add permission names to the catalog in the same change.")
P(f"- **Money:** write the regression tests ({num['TESTS']}) first for {num['MONEYUNITS']}, then {num['IDEMP']}, then {num['LEDGER']}; owner statements, tax, import and sales depend on those.")
P(f"- **Schema work** ({num['TENANTDB']}, {num['AUDIT']}) needs migrations run as the migration role and a backup that is known to restore ({num['BACKUP']}) before it starts.")
open("97-backlog.md","w").write("\n".join(B)+"\n")
print("RCs:",len(ranked),dict(rcs_by)); print("raw",dict(raw)); print("adj",dict(adjc))
print({num[k]:k for k in ranked if sev[k] in('Critical','High')})
