#!/usr/bin/env bash
# PDF renderer PoC driver. Every container it starts is named pdfpoc-*.
#
#   bash tools/pdfpoc/run.sh images              build pdfpoc-chromium, pdfpoc-client, pdfpoc-renderer
#   bash tools/pdfpoc/run.sh html                render fixtures to HTML (Go Handlebars engine)
#   bash tools/pdfpoc/run.sh chromium            baseline PDFs through the current Chromium path
#   bash tools/pdfpoc/run.sh up | down           start / stop the renderer (compose project pdfpoc)
#   bash tools/pdfpoc/run.sh client SCRIPT ARGS  run a scripts/*.py in the client container
#   bash tools/pdfpoc/run.sh chromium-bench ARGS pdfpoc bench in a fresh Chromium container,
#                                                then print its cgroup peak memory
#
# OUT defaults to tools/pdfpoc/out (git-ignored).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
POC="$ROOT/tools/pdfpoc"
OUT="${OUT:-$POC/out}"
COMPOSE=(podman compose -p pdfpoc -f "$ROOT/docker/pdf-renderer/docker-compose.pdf-renderer.yml")
mkdir -p "$OUT"

cmd="${1:-}"
shift || true
case "$cmd" in
  images)
    (cd "$ROOT" && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$POC/bin/pdfpoc-linux" ./tools/pdfpoc)
    podman build -t localhost/pdfpoc-chromium:poc -f "$POC/Dockerfile.chromium" "$POC"
    podman build -t localhost/pdfpoc-client:poc -f "$POC/Dockerfile.client" "$POC"
    podman build --format docker -t localhost/pdfpoc-renderer:poc "$ROOT/docker/pdf-renderer"
    ;;
  html)
    (cd "$ROOT" && go run ./tools/pdfpoc html -out "$OUT" "$@")
    ;;
  chromium)
    podman run --rm --name pdfpoc-chromium-baseline --user 0 -v "$OUT:/work:Z" \
      localhost/pdfpoc-chromium:poc pdf -in /work/html -out /work/chromium "$@"
    ;;
  chromium-bench)
    podman run --rm --name pdfpoc-chromium-bench --user 0 --cpus 4 --memory 4g -v "$OUT:/work:Z" \
      --entrypoint /bin/sh localhost/pdfpoc-chromium:poc \
      -c '/usr/local/bin/pdfpoc bench "$@" && echo "peak_bytes $(cat /sys/fs/cgroup/memory.peak 2>/dev/null || echo n/a)"' bench "$@"
    ;;
  up)
    "${COMPOSE[@]}" up -d "$@"
    for _ in $(seq 1 60); do
      if podman exec pdfpoc-renderer python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8000/health', timeout=2)" 2>/dev/null; then
        echo "pdfpoc-renderer ready"
        exit 0
      fi
      sleep 1
    done
    echo "pdfpoc-renderer not ready" >&2
    exit 1
    ;;
  down)
    "${COMPOSE[@]}" down "$@"
    ;;
  bench-renderer)
    # One fresh renderer per engine and concurrency, so the cgroup peak memory
    # belongs to that run. Memory limit raised to 4g to measure, not to cap.
    : > "$OUT/bench_renderer.jsonl"
    for conc in 2 4 8; do
      for engine in html typst; do
        "${COMPOSE[@]}" down >/dev/null 2>&1 || true
        POOL_SIZE=$conc PDF_RENDERER_MEMORY=4g bash "$0" up >/dev/null
        idle=$(podman exec pdfpoc-renderer cat /sys/fs/cgroup/memory.current)
        line=$(bash "$0" client bench.py --engine "$engine" --conc "$conc" "$@")
        peak=$(podman exec pdfpoc-renderer cat /sys/fs/cgroup/memory.peak)
        echo "${line%\}}, \"idle_bytes\": $idle, \"peak_bytes\": $peak}" | tee -a "$OUT/bench_renderer.jsonl"
      done
    done
    "${COMPOSE[@]}" down >/dev/null 2>&1 || true
    ;;
  bench-chromium)
    : > "$OUT/bench_chromium.jsonl"
    for conc in 2 4 8; do
      bash "$0" chromium-bench -html /work/html/rent_notice_fr_a4.html -n 20 -burst 50 -conc "$conc" "$@" \
        | grep -v '^{"level"' | tee -a "$OUT/bench_chromium.jsonl"
    done
    ;;
  client)
    script="$1"
    shift
    podman run --rm --name "pdfpoc-client-$$" --network pdfpoc-internal -e PDF_RENDERER_TOKEN="${PDF_RENDERER_TOKEN:-poc-token}" \
      -v "$OUT:/work/out:Z" -v "$POC/scripts:/work/scripts:ro,Z" -v "$POC/typst:/work/typst:ro,Z" \
      localhost/pdfpoc-client:poc python "/work/scripts/$script" "$@"
    ;;
  *)
    sed -n '2,14p' "$0"
    exit 2
    ;;
esac
