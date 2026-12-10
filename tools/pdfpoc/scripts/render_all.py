"""Render every fixture through pdf-renderer.

  python render_all.py --url http://pdfpoc-renderer:8000 --out /work/out

HTML fixtures (out/html/*.html + options .json) go to /render/html and land in
out/weasyprint/. Typst ports (tools/pdfpoc/typst/*.typ, run with the fixture
data in out/data/) go to /render/typst and land in out/typst/.
"""

import os
import argparse
import json
import pathlib
import sys
import time

import re

import httpx

# Automatic CSS adjustments for WeasyPrint (--compat), applied to the rendered
# HTML the way a versioned template update would apply them to the template.
COMPAT_REWRITES = [
    # WeasyPrint sizes inline-flex boxes too narrow and wraps their text
    # (the "pills" of the rent notice family). inline-block keeps the look.
    (re.compile(r"display:\s*inline-flex;"), "display: inline-block; white-space: nowrap;"),
]


def compat(html: str) -> tuple[str, int]:
    n = 0
    for rx, repl in COMPAT_REWRITES:
        html, k = rx.subn(repl, html)
        n += k
    return html, n

TYPST_PORTS = {
    # Typst template -> (fixture data file, language) it is rendered with.
    # The owner statement port follows the agency "owner_statement_modern"
    # layout (the platform default fails today, see §9); its sample data is
    # French, so the English run only switches the labels.
    "rent_notice.typ": [("rent_notice_en_a4", "en"), ("rent_notice_fr_a4", "fr"), ("rent_notice_fr_a4", "fr-a5")],
    "owner_statement.typ": [("agency_owner_statement_modern_fr", "fr"), ("agency_owner_statement_modern_fr", "en")],
    "lease_contract.typ": [("lease_en_a4", "en"), ("lease_fr_a4", "fr"), ("lease_fr_a4", "fr-stamped")],
    # Contracts with their own sample data (typst/samples/*.json), branded like
    # the platform lease.
    "commercial_lease.typ": [("sample:commercial_lease", "fr-stamped"), ("sample:commercial_lease_individual", "fr")],
    "lease_renewal.typ": [("sample:lease_renewal", "fr-stamped"), ("sample:lease_renewal_increase", "fr")],
}
TYPST_PORTS["rent_notice.typ"].append(("rent_notice_fr_a4", "fr-stamped"))
TYPST_PORTS["owner_statement.typ"] += [("agency_owner_statement_modern_fr", "fr-stamped"),
                                       ("sample:owner_statement_deductions", "fr-stamped")]


def typst_payload(out: pathlib.Path, tdir: pathlib.Path, fid: str):
    """Fixture data for a Typst run: a harness data file, or a sample next to
    the templates wrapped with the platform lease's branding."""
    if fid.startswith("sample:"):
        f = tdir / "samples" / f"{fid.removeprefix('sample:')}.json"
        if not f.exists():
            return None
        base = json.loads((out / "data" / "lease_fr_a4.json").read_text())
        return {"language": "fr", "page_size": "A4", "branding": base["branding"], "data": json.loads(f.read_text())}
    f = out / "data" / f"{fid}.json"
    return json.loads(f.read_text()) if f.exists() else None


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", default="http://pdfpoc-renderer:8000")
    ap.add_argument("--out", default="/work/out")
    ap.add_argument("--typst-dir", default="/work/typst")
    ap.add_argument("--only", default="")
    ap.add_argument("--compat", action="store_true", help="apply COMPAT_REWRITES, write to weasyprint-compat/")
    a = ap.parse_args()
    out = pathlib.Path(a.out)
    rows = []
    with httpx.Client(base_url=a.url, timeout=120, headers={"Authorization": "Bearer " + os.environ.get("PDF_RENDERER_TOKEN", "poc-token")}) as c:
        if a.only in ("", "html"):
            wdir = out / ("weasyprint-compat" if a.compat else "weasyprint")
            wdir.mkdir(parents=True, exist_ok=True)
            for f in sorted((out / "html").glob("*.html")):
                opts = (f.with_suffix(".json")).read_text()
                html = f.read_text()
                if a.compat:
                    html, n = compat(html)
                    if not n:
                        continue
                t = time.perf_counter()
                r = c.post("/render/html", files={"html": ("index.html", html.encode(), "text/html")},
                           data={"options": opts})
                ms = (time.perf_counter() - t) * 1000
                if r.status_code == 200:
                    (wdir / f"{f.stem}.pdf").write_bytes(r.content)
                rows.append(("weasyprint", f.stem, r.status_code, r.headers.get("x-pages", ""), f"{ms:.0f}",
                             "" if r.status_code == 200 else r.text[:300]))
                print(*rows[-1], sep="\t", flush=True)
        if a.only in ("", "typst"):
            (out / "typst").mkdir(parents=True, exist_ok=True)
            tdir = pathlib.Path(a.typst_dir)
            for tpl, ids in TYPST_PORTS.items():
                if not (tdir / tpl).exists():
                    continue
                src = (tdir / tpl).read_text()
                for fid, variant in ids:
                    payload = typst_payload(out, tdir, fid)
                    if payload is None:
                        print("missing data", fid, file=sys.stderr)
                        continue
                    # variant: language, then optional "a5" and "stamped"
                    lang, *flags = variant.split("-")
                    payload["language"] = lang
                    if "a5" in flags:
                        payload["page_size"] = "A5"
                    if "stamped" in flags:
                        payload["branding"]["stamp"] = "stamp.png"
                    files = [("template", ("main.typ", src, "text/plain"))]
                    files += [("assets", (m.name, m.read_bytes(), "text/plain"))
                              for m in sorted(tdir.glob("*.typ")) if m.name not in TYPST_PORTS]
                    files += [("assets", (img, (out / "data" / img).read_bytes(), "image/png"))
                              for img in ("logo.png", "stamp.png")]
                    files += [("assets", (a.name, a.read_bytes(), "image/png"))
                              for a in sorted((tdir / "assets").glob("*.png"))]
                    t = time.perf_counter()
                    r = c.post("/render/typst", files=files, data={"data": json.dumps(payload)})
                    ms = (time.perf_counter() - t) * 1000
                    name = f"{tpl.removesuffix('.typ')}__{fid.removeprefix('sample:')}__{variant}"
                    if r.status_code == 200:
                        (out / "typst" / f"{name}.pdf").write_bytes(r.content)
                    rows.append(("typst", name, r.status_code, r.headers.get("x-pages", ""), f"{ms:.0f}",
                                 "" if r.status_code == 200 else r.text[:600]))
                    print(*rows[-1], sep="\t", flush=True)
    with open(out / f"render_{a.only or 'all'}.tsv", "w") as fh:
        for r in rows:
            fh.write("\t".join(map(str, r)) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
