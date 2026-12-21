"""Engine-level latency for one document through pdf-renderer.

  python bench.py --engine html  --doc rent_notice_fr_a4 --n 20 --burst 50 --conc 4
  python bench.py --engine typst --doc rent_notice_fr_a4 --n 20 --burst 50 --conc 4

Two warm-up renders, then n sequential renders (p50/p95), then a burst of
`burst` documents sent `conc` at a time. Latency is measured by the client and
includes the HTTP round trip. Prints one JSON line.
"""

import os
import argparse
import concurrent.futures as cf
import json
import pathlib
import sys
import time

import httpx


def summary(v):
    if not v:
        return None
    s = sorted(v)

    def q(p):
        return round(s[int(p * (len(s) - 1) + 0.5)], 1)

    return {"p50": q(0.5), "p95": q(0.95), "max": round(s[-1], 1), "min": round(s[0], 1)}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", default="http://pdfpoc-renderer:8000")
    ap.add_argument("--out", default="/work/out")
    ap.add_argument("--typst-dir", default="/work/typst")
    ap.add_argument("--engine", choices=["html", "typst"], required=True)
    ap.add_argument("--doc", default="rent_notice_fr_a4")
    ap.add_argument("--typst-template", default="rent_notice.typ")
    ap.add_argument("--n", type=int, default=20)
    ap.add_argument("--burst", type=int, default=50)
    ap.add_argument("--conc", type=int, default=2)
    a = ap.parse_args()
    out = pathlib.Path(a.out)

    if a.engine == "html":
        html = (out / "html" / f"{a.doc}.html").read_bytes()
        opts = (out / "html" / f"{a.doc}.json").read_text()

        def one(c):
            return c.post("/render/html", files={"html": ("index.html", html, "text/html")}, data={"options": opts})
    else:
        tdir = pathlib.Path(a.typst_dir)
        src = (tdir / a.typst_template).read_bytes()
        lib = (tdir / "maagi.typ").read_bytes()
        logo = (out / "data" / "logo.png").read_bytes()
        data = (out / "data" / f"{a.doc}.json").read_text()

        def one(c):
            return c.post("/render/typst", data={"data": data}, files=[
                ("template", ("main.typ", src, "text/plain")),
                ("assets", ("maagi.typ", lib, "text/plain")),
                ("assets", ("logo.png", logo, "image/png"))])

    res = {"engine": a.engine, "doc": a.doc, "conc": a.conc}
    limits = httpx.Limits(max_connections=max(a.conc, 1) * 2)
    with httpx.Client(base_url=a.url, timeout=300, limits=limits, headers={"Authorization": "Bearer " + os.environ.get("PDF_RENDERER_TOKEN", "poc-token")}) as c:
        for _ in range(2):
            one(c).raise_for_status()
        lat, server = [], []
        for _ in range(a.n):
            t = time.perf_counter()
            r = one(c)
            r.raise_for_status()
            lat.append((time.perf_counter() - t) * 1000)
            server.append(float(r.headers.get("x-render-ms", 0)))
        res["single_ms"] = summary(lat)
        res["single_server_ms"] = summary(server)

        if a.burst:
            blat, errors = [], {}

            def timed(_):
                t = time.perf_counter()
                r = one(c)
                return r.status_code, (time.perf_counter() - t) * 1000

            t0 = time.perf_counter()
            with cf.ThreadPoolExecutor(max_workers=a.conc) as ex:
                for code, ms in ex.map(timed, range(a.burst)):
                    if code == 200:
                        blat.append(ms)
                    else:
                        errors[code] = errors.get(code, 0) + 1
            wall = time.perf_counter() - t0
            res["burst"] = {"n": a.burst, "errors": errors, "wall_s": round(wall, 2),
                            "docs_per_s": round(len(blat) / wall, 2), "latency_ms": summary(blat)}
    print(json.dumps(res))
    return 0


if __name__ == "__main__":
    sys.exit(main())
