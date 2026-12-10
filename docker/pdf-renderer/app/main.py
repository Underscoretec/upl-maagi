"""maagi-pdf-renderer HTTP API.

POST /render/html   multipart: html (file or field), options (JSON), assets (files)
POST /render/typst  multipart: template (file or field), data (JSON), assets (files)
GET  /health, GET /metrics

The render routes need "Authorization: Bearer <PDF_RENDERER_TOKEN>". Without a
token configured they refuse every request (fail closed); /health and /metrics
stay open (the container is on an internal network only).

Responses: 200 application/pdf (X-Pages, X-Render-Ms); 413 input too large;
422 document refused (resource, image, page count, Typst error); 503 busy
(Retry-After); 504 render timeout (worker killed and replaced); 500 worker crash.
"""

from __future__ import annotations

import hmac
import json
import os
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse, Response
from prometheus_client import CONTENT_TYPE_LATEST, Counter, Gauge, Histogram, generate_latest

from app.pool import Busy, RenderFailed, RenderPool, RenderTimeout, WorkerCrashed


def _env(name: str, default: int) -> int:
    try:
        return int(os.environ.get(name, default))
    except ValueError:
        return default


POOL_SIZE = _env("POOL_SIZE", 2)
RENDER_TIMEOUT_S = _env("RENDER_TIMEOUT_S", 30)
MAX_RENDERS_PER_WORKER = _env("MAX_RENDERS_PER_WORKER", 200)
WORKER_MEMORY_MB = _env("WORKER_MEMORY_MB", 1024)
MAX_WAITING = _env("MAX_WAITING", 16)
MAX_HTML_BYTES = _env("MAX_HTML_BYTES", 2 * 1024 * 1024)
MAX_REQUEST_BYTES = _env("MAX_REQUEST_BYTES", 16 * 1024 * 1024)
TOKEN = os.environ.get("PDF_RENDERER_TOKEN", "").strip()


class Metrics:
    renders = Counter("pdf_renderer_renders_total", "Renders by engine and outcome", ["engine", "outcome"])
    duration = Histogram(
        "pdf_renderer_render_seconds", "Render time in the worker", ["engine"],
        buckets=(0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 30, 60),
    )
    pages = Histogram("pdf_renderer_pages", "Pages per document", ["engine"], buckets=(1, 2, 5, 10, 50, 100, 300))
    busy = Gauge("pdf_renderer_workers_busy", "Workers rendering now")
    waiting = Gauge("pdf_renderer_requests_waiting", "Requests waiting for a worker")
    worker_restarts = Counter("pdf_renderer_worker_restarts_total", "Workers replaced", ["reason"])
    refused = Counter("pdf_renderer_refused_total", "Documents refused", ["engine", "code"])


pool = RenderPool(POOL_SIZE, RENDER_TIMEOUT_S, MAX_RENDERS_PER_WORKER, WORKER_MEMORY_MB, MAX_WAITING, Metrics)


@asynccontextmanager
async def lifespan(_app: FastAPI):
    await pool.start()
    yield


app = FastAPI(title="maagi-pdf-renderer", lifespan=lifespan, docs_url=None, redoc_url=None, openapi_url=None)


def _error(status: int, code: str, detail: str = "", headers: dict | None = None) -> JSONResponse:
    return JSONResponse({"error": code, "detail": detail}, status_code=status, headers=headers)


def _unauthorized(request: Request) -> JSONResponse | None:
    """Checks the bearer token; refuses everything when none is configured."""
    if not TOKEN:
        return _error(503, "renderer_not_configured", "PDF_RENDERER_TOKEN is not set")
    header = request.headers.get("authorization", "")
    scheme, _, given = header.partition(" ")
    if scheme.lower() != "bearer" or not hmac.compare_digest(given.strip().encode(), TOKEN.encode()):
        return _error(401, "unauthorized")
    return None


async def _read_form(request: Request, main_field: str, json_field: str):
    length = int(request.headers.get("content-length") or 0)
    if length > MAX_REQUEST_BYTES:
        return None, _error(413, "request_too_large", f"{length} > {MAX_REQUEST_BYTES}")
    form = await request.form(max_files=64, max_fields=16, max_part_size=MAX_REQUEST_BYTES)
    main = form.get(main_field)
    if main is None:
        return None, _error(400, "missing_field", main_field)
    body = await main.read() if hasattr(main, "read") else str(main).encode("utf-8")
    if len(body) > MAX_HTML_BYTES:
        return None, _error(413, "document_too_large", f"{len(body)} > {MAX_HTML_BYTES}")
    extra = form.get(json_field) or "{}"
    if hasattr(extra, "read"):
        extra = (await extra.read()).decode("utf-8")
    assets: dict[str, bytes] = {}
    total = 0
    for item in form.getlist("assets"):
        if not hasattr(item, "read"):
            continue
        blob = await item.read()
        total += len(blob)
        assets[os.path.basename(item.filename or "")] = blob
    if total > MAX_REQUEST_BYTES:
        return None, _error(413, "assets_too_large", f"{total} bytes")
    return (body.decode("utf-8"), extra, assets), None


async def _render(engine: str, job: dict) -> Response:
    try:
        result = await pool.render(job)
    except Busy as e:
        Metrics.renders.labels(engine, "busy").inc()
        return _error(503, "renderer_busy", str(e), {"Retry-After": "5"})
    except RenderTimeout as e:
        Metrics.renders.labels(engine, "timeout").inc()
        return _error(504, "render_timeout", str(e))
    except WorkerCrashed as e:
        Metrics.renders.labels(engine, "crashed").inc()
        return _error(500, "render_crashed", str(e))
    except RenderFailed as e:
        if e.kind == "refused":
            Metrics.renders.labels(engine, "refused").inc()
            Metrics.refused.labels(engine, e.code).inc()
            return _error(422, e.code, e.detail)
        Metrics.renders.labels(engine, "error").inc()
        return _error(500, e.code, e.detail)
    Metrics.renders.labels(engine, "ok").inc()
    Metrics.duration.labels(engine).observe(result["render_ms"] / 1000)
    Metrics.pages.labels(engine).observe(result["pages"])
    return Response(
        result["pdf"], media_type="application/pdf",
        headers={"X-Pages": str(result["pages"]), "X-Render-Ms": f"{result['render_ms']:.1f}"},
    )


@app.post("/render/html")
async def render_html(request: Request):
    if denied := _unauthorized(request):
        return denied
    parsed, err = await _read_form(request, "html", "options")
    if err:
        return err
    html, options, assets = parsed
    try:
        opts = json.loads(options)
    except ValueError:
        return _error(400, "bad_options")
    return await _render("html", {"engine": "html", "html": html, "options": opts, "assets": assets})


@app.post("/render/typst")
async def render_typst(request: Request):
    if denied := _unauthorized(request):
        return denied
    parsed, err = await _read_form(request, "template", "data")
    if err:
        return err
    template, data, assets = parsed
    return await _render("typst", {"engine": "typst", "template": template, "data": data, "assets": assets})


@app.get("/health")
async def health():
    s = pool.stats()
    alive = s["idle"] + s["busy"]
    body = {"status": "ok" if alive > 0 else "starting", "auth": bool(TOKEN), **s}
    return JSONResponse(body, status_code=200 if alive > 0 else 503)


@app.get("/metrics")
async def metrics():
    return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)
