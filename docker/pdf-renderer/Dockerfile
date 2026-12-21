# maagi-pdf-renderer: hardened WeasyPrint (HTML templates) and Typst (platform
# templates) behind one small HTTP API. Architecture:
# docs/proposals/operations/platform-image-versions/pdf-rendering-architecture.md
#
# Released as ghcr.io/ethoscloud/maagi/pdf-renderer:<VERSION> (the VERSION file,
# built for amd64 and arm64 by .github/workflows/build-pdf-renderer-image.yml).
# Bump VERSION with every change here; the compose files pin that tag.
#
# Run it read-only, non-root, with cap_drop ALL, no-new-privileges, /tmp on tmpfs
# and no outbound network (see the maagi-pdf-renderer service in each compose
# file). The render routes need PDF_RENDERER_TOKEN.
# The exact Open Sans build the API image renders with today (alpine
# font-opensans): Debian's older Open Sans has different weights and metrics.
FROM docker.io/library/alpine:3.24 AS fonts
RUN apk --no-cache add font-opensans

FROM docker.io/library/python:3.13.17-slim-trixie

# Pango/HarfBuzz for WeasyPrint. Fonts live in the image only: Open Sans is the
# only font the current Chromium path has, DejaVu covers glyphs Open Sans
# lacks. fc-cache runs at build time (the root fs is read-only at run time).
RUN apt-get update && apt-get install -y --no-install-recommends \
        libpango-1.0-0 libpangoft2-1.0-0 libharfbuzz-subset0 \
        fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*
COPY --from=fonts /usr/share/fonts/opensans/ /usr/share/fonts/opensans/
COPY fonts.conf /etc/fonts/local.conf
RUN fc-cache -f

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 \
    PIP_DISABLE_PIP_VERSION_CHECK=1

WORKDIR /srv
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY app/ ./app/

RUN groupadd -g 1001 renderer && useradd -u 1001 -g renderer -M -d /nonexistent -s /usr/sbin/nologin renderer
USER 1001:1001

# Pool size is the concurrency; one render per worker process at a time.
ENV POOL_SIZE=2 \
    RENDER_TIMEOUT_S=30 \
    MAX_RENDERS_PER_WORKER=200 \
    WORKER_MEMORY_MB=1024 \
    MAX_WAITING=16 \
    MAX_HTML_BYTES=2097152 \
    MAX_REQUEST_BYTES=16777216 \
    MAX_PAGES=300 \
    MAX_IMAGE_PIXELS=25000000 \
    TMPDIR=/tmp \
    XDG_CACHE_HOME=/tmp/cache \
    TYPST_FONT_DIRS=/usr/share/fonts

LABEL org.opencontainers.image.title="maagi-pdf-renderer" \
      org.opencontainers.image.source="https://github.com/ethoscloud/maagi" \
      org.opencontainers.image.description="WeasyPrint and Typst PDF renderer"

EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["python", "-c", "import urllib.request,sys; sys.exit(0 if urllib.request.urlopen('http://127.0.0.1:8000/health', timeout=3).status == 200 else 1)"]

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "1", "--no-server-header"]
