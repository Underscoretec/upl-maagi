"""
maagi-ocr sidecar — Phase 10 Generic OCR Capability
====================================================
Minimal FastAPI wrapper around PaddleOCR that the Go backend calls over the
internal container network. This is intentionally simple: the extraction logic
is basic, and the field-extraction post-processing lives in the Go extractor
package (internal/shared/infrastructure/ocr/extractors/).

Design choices:
- Single uvicorn worker; concurrency limited by MAX_CONCURRENT_REQUESTS semaphore.
- Models are downloaded on first run and cached in MODEL_CACHE_DIR (named volume).
- TrOCR (handwriting) is opt-in via TROCR_ENABLED env var — disabled by default
  to stay within the 1.5 GB memory budget on the 4 vCPU / 8 GB production VPS.
- /metrics endpoint exposes Prometheus counters and latency histograms wired into
  the existing Grafana stack.

Phase 10 scope: PaddleOCR extraction only. TrOCR path and paid-cloud fallbacks
are stubbed with clear TODO comments for follow-up phases.
"""

import asyncio
import io
import logging
import os
import time
from typing import Any

from fastapi import FastAPI, File, Form, HTTPException, UploadFile
from fastapi.responses import JSONResponse
from prometheus_client import Counter, Histogram, generate_latest, CONTENT_TYPE_LATEST
from starlette.responses import Response

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
MODEL_CACHE_DIR = os.environ.get("MODEL_CACHE_DIR", "/models")
PADDLE_LANG = os.environ.get("PADDLE_OCR_LANG", "fr,en")
USE_GPU = os.environ.get("PADDLE_OCR_USE_GPU", "false").lower() == "true"
TROCR_ENABLED = os.environ.get("TROCR_ENABLED", "false").lower() == "true"
MAX_CONCURRENT = int(os.environ.get("MAX_CONCURRENT_REQUESTS", "2"))

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("maagi-ocr")

# ---------------------------------------------------------------------------
# Prometheus metrics
# ---------------------------------------------------------------------------
REQUEST_COUNT = Counter(
    "ocr_requests_total", "Total OCR extraction requests", ["document_type", "status"]
)
LATENCY = Histogram(
    "ocr_extraction_duration_seconds", "OCR extraction latency", ["document_type"]
)
CONFIDENCE_HISTOGRAM = Histogram(
    "ocr_field_confidence", "Distribution of extracted field confidence scores",
    buckets=[0.1, 0.3, 0.5, 0.6, 0.7, 0.8, 0.85, 0.9, 0.95, 1.0],
)

# ---------------------------------------------------------------------------
# PaddleOCR initialisation — deferred so the import error is visible at startup
# ---------------------------------------------------------------------------
_paddle_ocr = None
_semaphore: asyncio.Semaphore | None = None
_ready = False


def _init_paddle():
    """Initialise PaddleOCR once at startup. Downloads models if not cached."""
    global _paddle_ocr, _ready
    try:
        # Set HOME before importing so PaddleOCR caches models in the named volume.
        os.makedirs(MODEL_CACHE_DIR, exist_ok=True)
        os.environ["HOME"] = MODEL_CACHE_DIR

        from paddleocr import PaddleOCR  # noqa: PLC0415

        # PaddleOCR language model selection:
        # - "fr" loads the Latin-script recognition model which handles BOTH
        #   French and English (same alphabet). This is the correct choice for
        #   MAAGI's Francophone West Africa market where documents mix French
        #   and English text (vendor names, bank references, etc.).
        # - "ch" (Chinese) also recognizes Latin chars but is optimized for CJK
        #   and produces worse results on French diacritics (é, è, ê, ç, etc.).
        # - The detection model (text region finding) is language-agnostic.
        ocr_lang = "fr"

        # First try ONNX Runtime backend (lighter, no AVX2 requirement).
        # If ONNX conversion fails, fall back to native Paddle inference.
        try:
            _paddle_ocr = PaddleOCR(
                use_angle_cls=True,
                lang=ocr_lang,
                use_gpu=USE_GPU,
                use_onnx=True,
                show_log=False,
            )
            logger.info("PaddleOCR loaded with ONNX backend (lang=%s)", ocr_lang)
        except Exception as onnx_err:
            logger.warning("ONNX backend failed (%s), falling back to native Paddle", onnx_err)
            _paddle_ocr = PaddleOCR(
                use_angle_cls=True,
                lang=ocr_lang,
                use_gpu=USE_GPU,
                show_log=False,
            )
            logger.info("PaddleOCR loaded with native backend (lang=%s)", ocr_lang)

        _ready = True
    except Exception as exc:  # noqa: BLE001
        logger.error("Failed to load PaddleOCR: %s", exc)
        _ready = False


# ---------------------------------------------------------------------------
# FastAPI application
# ---------------------------------------------------------------------------
app = FastAPI(title="maagi-ocr", version="1.0.0-phase10")


@app.on_event("startup")
async def startup():
    global _semaphore
    _semaphore = asyncio.Semaphore(MAX_CONCURRENT)
    # Run model loading in a thread so it doesn't block the event loop.
    loop = asyncio.get_event_loop()
    await loop.run_in_executor(None, _init_paddle)


@app.get("/health")
async def health():
    """
    Healthcheck endpoint. Returns 200 only after PaddleOCR has loaded its model.
    The HEALTHCHECK in the Dockerfile polls this endpoint during container startup.
    """
    if not _ready:
        raise HTTPException(status_code=503, detail="Model not yet loaded")
    return {"status": "healthy", "provider": "paddleocr"}


@app.get("/metrics")
async def metrics():
    """Prometheus metrics endpoint — wired into the Grafana stack via otel-collector."""
    return Response(content=generate_latest(), media_type=CONTENT_TYPE_LATEST)


@app.post("/extract")
async def extract(
    file: UploadFile = File(...),
    document_type: str = Form("receipt"),
    language: str = Form("fr"),
):
    """
    Extract text and structured fields from an uploaded document image or PDF.

    Returns:
        fields:       dict of field_name -> extracted_value (document-type specific)
        raw_text:     full extracted text concatenated from all lines
        pages:        number of pages processed
        language:     effective language used
    """
    if not _ready or _paddle_ocr is None:
        raise HTTPException(status_code=503, detail="OCR model not ready")

    content = await file.read()
    if not content:
        raise HTTPException(status_code=400, detail="Empty file")

    async with _semaphore:
        start = time.monotonic()
        try:
            result = await _run_paddle(content, document_type, language)
            latency = time.monotonic() - start
            LATENCY.labels(document_type=document_type).observe(latency)
            REQUEST_COUNT.labels(document_type=document_type, status="success").inc()
            return JSONResponse(content=result)
        except Exception as exc:  # noqa: BLE001
            REQUEST_COUNT.labels(document_type=document_type, status="error").inc()
            # Log full traceback — some PaddleOCR errors have empty str(exc).
            logger.exception("Extraction error for %s: %r", document_type, exc)
            detail = str(exc) or repr(exc) or exc.__class__.__name__
            raise HTTPException(status_code=500, detail=detail) from exc


async def _run_paddle(content: bytes, document_type: str, language: str) -> dict[str, Any]:
    """Run PaddleOCR in a thread pool and return a normalised response dict."""
    loop = asyncio.get_event_loop()
    return await loop.run_in_executor(None, _paddle_extract_sync, content, document_type, language)


def _paddle_extract_sync(content: bytes, document_type: str, language: str) -> dict[str, Any]:
    """Synchronous PaddleOCR call — runs in a thread pool executor.

    Handles both image files (JPG/PNG/etc.) and PDFs. PDFs are rendered page-by-page
    via PyMuPDF at 200 DPI (good balance between OCR accuracy and memory footprint)
    and each rendered page is passed through PaddleOCR. Results are concatenated.
    """
    import numpy as np  # noqa: PLC0415

    images = _load_images(content)

    lines = []
    for image in images:
        # PaddleOCR expects a numpy array in BGR order (OpenCV convention).
        # PIL gives RGB, so flip the channels.
        arr = np.array(image)[:, :, ::-1]
        ocr_result = _paddle_ocr.ocr(arr, cls=True)
        for page in (ocr_result or []):
            for line in (page or []):
                if line and len(line) >= 2:
                    text = line[1][0] if isinstance(line[1], (list, tuple)) else str(line[1])
                    conf = float(line[1][1]) if isinstance(line[1], (list, tuple)) and len(line[1]) > 1 else 1.0
                    lines.append({"text": text, "confidence": conf})
                    CONFIDENCE_HISTOGRAM.observe(conf)

    raw_text = "\n".join(l["text"] for l in lines)

    # Basic field extraction: delegate to document-type-specific heuristics.
    # The Go extractor package (receipt_extractor.go etc.) applies richer logic.
    fields = _extract_fields(lines, document_type, language)

    return {
        "fields": fields,
        "raw_text": raw_text,
        "pages": len(images),
        "language": language,
    }


def _load_images(content: bytes) -> list:
    """Decode upload bytes into a list of PIL RGB images.

    - PDF (magic bytes ``%PDF-``): render each page to a 200 DPI bitmap via PyMuPDF.
    - Otherwise: treat as a single image and decode with PIL.

    PyMuPDF (``fitz``) is self-contained (ships its own MuPDF build), so we don't
    need poppler-utils in the base image.
    """
    from PIL import Image  # noqa: PLC0415

    # Detect PDF: check magic bytes, or scan the first 1024 bytes for the PDF header
    # (some PDFs have leading whitespace, BOM, or other preamble before %PDF-)
    is_pdf = content[:5] == b"%PDF-" or b"%PDF-" in content[:1024]
    if is_pdf:
        import fitz  # noqa: PLC0415  # PyMuPDF

        images = []
        with fitz.open(stream=content, filetype="pdf") as doc:
            # 200 DPI ≈ zoom 2.78× — legible for OCR without blowing up memory.
            # PaddleOCR detection works well in the 150-300 DPI range.
            matrix = fitz.Matrix(200 / 72, 200 / 72)
            for page in doc:
                pix = page.get_pixmap(matrix=matrix, alpha=False)
                img = Image.frombytes("RGB", (pix.width, pix.height), pix.samples)
                images.append(img)
        if not images:
            raise ValueError("PDF contains no pages")
        return images

    return [Image.open(io.BytesIO(content)).convert("RGB")]


def _extract_fields(lines: list[dict], document_type: str, _language: str) -> dict[str, Any]:
    """
    Minimal heuristic field extraction keyed by document type.
    The Go extractor package applies richer post-processing on top of this output.
    This layer provides raw candidate values with confidence scores so the Go side
    has structured input to work with.

    TODO(phase10 follow-up): improve per-type patterns as more real-world documents
    are processed and the Go extractors are tuned.
    """
    fields: dict[str, Any] = {}

    if not lines:
        return fields

    # For receipts, propagate all line texts as candidates — the Go extractor
    # applies pattern matching on vendor_name, date, amounts, etc.
    if document_type in ("receipt", "maintenance_invoice"):
        fields["_lines"] = [{"text": l["text"], "confidence": l["confidence"]} for l in lines]
        # Attempt to surface the first high-confidence line as a vendor candidate.
        for line in lines:
            if line["confidence"] > 0.85 and len(line["text"]) > 3:
                fields.setdefault("vendor_name", line["text"])
                break

    elif document_type in ("check", "cheque"):
        # Accepts both "check" (canonical) and "cheque" (legacy) for backward compat.
        # TODO(phase10 follow-up): add check-specific patterns when check
        # capture UI is wired (§9bis.8).
        fields["_lines"] = [{"text": l["text"], "confidence": l["confidence"]} for l in lines]

    elif document_type == "maintenance_estimate":
        # TODO(phase10 follow-up): wire maintenance estimate extraction (§9bis.9).
        fields["_lines"] = [{"text": l["text"], "confidence": l["confidence"]} for l in lines]

    else:
        # Fallback: expose raw lines for any document type.
        fields["_lines"] = [{"text": l["text"], "confidence": l["confidence"]} for l in lines]

    return fields
