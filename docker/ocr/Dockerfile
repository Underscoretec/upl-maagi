FROM python:3.11-slim

# System libraries required by PaddleOCR (OpenCV, libGL)
# libglib2.0-0, libsm6, libxext6, libxrender1, libgl1 are runtime deps for cv2.
# curl is needed for the HEALTHCHECK instruction.
RUN apt-get update && apt-get install -y --no-install-recommends \
    libglib2.0-0 \
    libsm6 \
    libxext6 \
    libxrender1 \
    libgl1 \
    libgomp1 \
    curl \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Install Python dependencies first so the layer is cached across app changes.
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy application code.
COPY app/ ./app/

# PaddleOCR configuration. Models are downloaded on first run and cached in
# MODEL_CACHE_DIR, which is a named volume in both dev and production compose files.
# TrOCR is disabled by default (production budget constraint: 4 vCPU / 8 GB total).
# Enable it per-tenant via the TROCR_ENABLED env var (adds ~1.5 GB to working set).
ENV PADDLE_OCR_LANG=fr,en \
    PADDLE_OCR_USE_GPU=false \
    MODEL_CACHE_DIR=/models \
    MAX_CONCURRENT_REQUESTS=2 \
    TROCR_ENABLED=false

EXPOSE 8000

# Healthcheck — waits up to 90 s for the model to load on first start.
HEALTHCHECK --interval=30s --timeout=10s --start-period=90s --retries=3 \
    CMD curl -f http://localhost:8000/health || exit 1

# Single worker: PaddleOCR's Python GIL makes multiple uvicorn workers wasteful.
# Concurrency is controlled by the MAX_CONCURRENT_REQUESTS semaphore inside the app.
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "1"]
