"""Hardening checks for both engines (proposal §5 step 4).

  python hardening.py --out /work/out

Each hostile document must be refused (4xx) or stopped (504), and the next
normal render must succeed (the worker came back). Writes out/hardening.tsv.
"""

import os
import argparse
import base64
import io
import pathlib
import sys
import time

import httpx
from PIL import Image

NORMAL_HTML = "<html><body><h1>Avis d'échéance</h1><p>350 000 FCFA</p></body></html>"
NORMAL_TYP = "#set page(paper: \"a4\")\n= Avis d'échéance\n350 000 FCFA\n"


def bomb_png(side: int = 20000) -> bytes:
    """A 20000 x 20000 one-bit PNG: tiny file, 400 MP once decoded."""
    buf = io.BytesIO()
    Image.new("1", (side, side), 1).save(buf, "PNG", optimize=True)
    return buf.getvalue()


def html_cases(png: bytes):
    b64 = base64.b64encode(png).decode()
    pages = "".join(f'<div style="page-break-after: always">Page {i}</div>' for i in range(5000))
    nested = "<div style='display:flex'>" * 2000 + "x" + "</div>" * 2000
    rows = "".join(f"<tr><td>{i}</td><td>Loyer {i}</td><td>350 000 FCFA</td></tr>" for i in range(30000))
    return [
        ("external URL (img https)", {"html": '<img src="https://example.com/logo.png">'}, None),
        ("external URL (CSS @import)", {"html": '<style>@import url("http://example.com/a.css");</style><p>x</p>'}, None),
        ("external URL (CSS url() font)", {"html": "<style>@font-face{font-family:X;src:url(https://fonts.gstatic.com/x.woff2)}"
                                                    "p{font-family:X}</style><p>x</p>"}, None),
        ("local file (img file:///etc/passwd)", {"html": '<img src="file:///etc/passwd">'}, None),
        ("local file (stylesheet file:)", {"html": '<link rel="stylesheet" href="file:///etc/passwd"><p>x</p>'}, None),
        ("local file (relative ../../etc/passwd)", {"html": '<img src="../../../etc/passwd">'}, None),
        ("oversized image (data: URI, 20000x20000)", {"html": f'<img src="data:image/png;base64,{b64}">'}, None),
        ("oversized image (attached asset)", {"html": '<img src="logo.png">'}, ("logo.png", png)),
        ("5,000 pages", {"html": pages}, None),
        ("30,000-row table (1.9 MB)", {"html": f"<table>{rows}</table>"}, None),
        ("2,000 nested flex boxes", {"html": nested}, None),
        ("HTML over the size limit (3 MB)", {"html": "<p>" + "x" * 3_000_000 + "</p>"}, None),
    ]


def typst_cases(png: bytes):
    return [
        ("external URL (image https)", '#image("https://example.com/logo.png")', None),
        ("local file (read /etc/passwd)", '#read("/etc/passwd")', None),
        ("local file (read ../../etc/passwd)", '#read("../../../../etc/passwd")', None),
        ("oversized image (attached asset)", '#image("logo.png")', ("logo.png", png)),
        ("5,000 pages", '#for i in range(5000) [Page #i #pagebreak()]', None),
        ("exponential recursion f(60) (Typst memoises it: renders)",
         "#let f(n) = if n == 0 { 0 } else { f(n - 1) + f(n - 1) }\n#f(60)", None),
        ("endless render (nested loops, 10^12 steps)",
         "#let n = 0\n#for i in range(1000000) { for j in range(1000000) { n += 1 } }\n#n", None),
        ("endless loop (while true)", "#let i = 0\n#while true { i += 1 }", None),
        ("memory bomb (100M-element array)", "#let a = range(100000000).map(x => x * 2)\n#a.len()", None),
    ]


def check(c: httpx.Client, engine: str) -> str:
    if engine == "html":
        r = c.post("/render/html", files={"html": ("index.html", NORMAL_HTML, "text/html")}, data={"options": "{}"})
    else:
        r = c.post("/render/typst", files={"template": ("main.typ", NORMAL_TYP, "text/plain")}, data={"data": "{}"})
    return "ok" if r.status_code == 200 else f"FAILED {r.status_code}"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", default="http://pdfpoc-renderer:8000")
    ap.add_argument("--out", default="/work/out")
    a = ap.parse_args()
    png = bomb_png()
    rows = [("engine", "case", "status", "outcome", "ms", "next render", "detail")]
    with httpx.Client(base_url=a.url, timeout=120, headers={"Authorization": "Bearer " + os.environ.get("PDF_RENDERER_TOKEN", "poc-token")}) as c:
        for name, payload, asset in html_cases(png):
            files = [("html", ("index.html", payload["html"].encode(), "text/html"))]
            if asset:
                files.append(("assets", (asset[0], asset[1], "image/png")))
            t = time.perf_counter()
            r = c.post("/render/html", files=files, data={"options": "{}"})
            ms = (time.perf_counter() - t) * 1000
            body = r.json() if r.headers.get("content-type", "").startswith("application/json") else {}
            outcome = body.get("error", f"rendered, {r.headers.get('x-pages')} pages" if r.status_code == 200 else "")
            rows.append(("weasyprint", name, r.status_code, outcome, f"{ms:.0f}", check(c, "html"),
                         str(body.get("detail", ""))[:140].replace("\n", " ")))
            print(*rows[-1], sep="\t", flush=True)
        for name, src, asset in typst_cases(png):
            files = [("template", ("main.typ", src, "text/plain"))]
            if asset:
                files.append(("assets", (asset[0], asset[1], "image/png")))
            t = time.perf_counter()
            r = c.post("/render/typst", files=files, data={"data": "{}"})
            ms = (time.perf_counter() - t) * 1000
            body = r.json() if r.headers.get("content-type", "").startswith("application/json") else {}
            outcome = body.get("error", f"rendered, {r.headers.get('x-pages')} pages" if r.status_code == 200 else "")
            rows.append(("typst", name, r.status_code, outcome, f"{ms:.0f}", check(c, "typst"),
                         str(body.get("detail", ""))[:140].replace("\n", " ")))
            print(*rows[-1], sep="\t", flush=True)
        metrics = c.get("/metrics").text
    restarts = [ln for ln in metrics.splitlines() if ln.startswith("pdf_renderer_worker_restarts_total")]
    with open(pathlib.Path(a.out) / "hardening.tsv", "w") as fh:
        for r in rows:
            fh.write("\t".join(map(str, r)) + "\n")
        fh.write("\n# " + "\n# ".join(restarts) + "\n")
    print("\n".join(restarts))
    return 0


if __name__ == "__main__":
    sys.exit(main())
