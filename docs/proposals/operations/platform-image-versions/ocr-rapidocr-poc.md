# OCR: Slimmer PaddleOCR Image and a RapidOCR PoC

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-27 | First version: current OCR service, dependency analysis, quick trim, RapidOCR PoC plan and decision criteria. |

Part of [Platform Image Versions](README.md); tracked in [IMPLEMENTATION-PLAN.md](IMPLEMENTATION-PLAN.md), phase 4.

## 1. Current state

- **Service.** `docker/ocr` is a FastAPI sidecar (`app/main.py`) behind `POST /extract`. It returns `{fields, raw_text, pages, language}` to the Go client `internal/shared/infrastructure/ocr/providers/selfhosted_http.go`. `/health` and `/metrics` are also exposed. A Tesseract provider exists in Go as an alternative.
- **Engine.** PaddleOCR 2.7 with `lang="fr"`, which is the Latin-script recognition model covering French and English, plus angle classification. It tries `use_onnx=True` first and falls back to native PaddlePaddle. Without explicit ONNX model paths the ONNX attempt can't succeed, so production most likely runs native Paddle. Check the startup log line (`loaded with ONNX backend` or `native backend`).
- **Models** are downloaded on first start into a named volume, which needs internet access from the server and makes start-up depend on the download.
- **Limits.** `MAX_CONCURRENT_REQUESTS=2`, one uvicorn worker. TrOCR (handwriting) is behind `TROCR_ENABLED`, which is off. Its dependencies aren't in `requirements.txt`, so enabling it today would fail.
- **Image:** 2.75 GB on disk, 644 MB compressed. The resolved dependencies are 97 packages and 487 MB compressed (about 2 GB installed):

| Package(s) | Compressed | Needed to serve? |
|---|---|---|
| `paddlepaddle` 2.6 | 121 MB | yes, for the native backend |
| `opencv-python`, `opencv-contrib-python`, `opencv-python-headless` | 172 MB | only `opencv-python-headless` |
| `scipy`, `scikit-image`, `pandas`, `matplotlib`, `visualdl`, `babel`, `fonttools`, `lxml`, … | ~90 MB | no: training and plotting extras of `paddleocr` 2.7 |
| `onnxruntime`, `pymupdf`, `numpy`, FastAPI stack | ~70 MB | yes |
| apt `libgl1`, `libsm6`, `libxext6`, `libxrender1` | — | no, once only the headless OpenCV remains |

## 2. Step 1: trim the current image (phase 4.1, low risk)

- Install `paddleocr` with `--no-deps` and list the runtime dependencies explicitly: `paddlepaddle`, `opencv-python-headless`, `shapely`, `pyclipper`, `numpy`, `pillow`, `pymupdf`, `onnxruntime`, plus the API stack. Drop the X/GL apt packages.
- Bake the models into the image at build time (a `RUN` that triggers the download into `/models`) instead of downloading at first start.
- Expected: about 1 GB less on disk, and no runtime download.
- Check: the PoC sample set (§4) gives the same `raw_text` and `fields` before and after.

## 3. Step 2: RapidOCR PoC (phase 4.2)

[RapidOCR](https://github.com/RapidAI/RapidOCR) runs the PaddleOCR detection, classification and recognition models converted to ONNX on `onnxruntime`, without PaddlePaddle.

- Install: `pip install rapidocr onnxruntime`. The older package is `rapidocr-onnxruntime`.
- Models: a PP-OCR detection model plus a **Latin** recognition model with its dictionary, for French. The official mirror ships `latin_PP-OCRv3_rec_infer.onnx`; community ONNX conversions provide PP-OCRv5 Latin. The model and dictionary file names must be confirmed against the RapidOCR docs during the PoC; the PoC compares both models.
- Expected footprint: a few hundred MB image, lower memory, faster start (no Paddle runtime), models of about 10–20 MB baked into the image. Also no Python 3.11 constraint, so phase 6.4 becomes moot.

### Design for the PoC

- An `OCR_ENGINE=paddle|rapid` switch in `app/main.py` behind a small engine interface (`detect_and_recognise(image) -> lines with boxes and confidence`). PDF page rendering (PyMuPDF), field extraction and the HTTP contract stay as they are, so the Go client doesn't change.
- A separate Dockerfile (`docker/ocr/Dockerfile.rapid`) for the RapidOCR image.
- Both images run side by side on dev on different ports. A small script sends the sample set to each and writes a comparison report.

## 4. Sample set and measurements

- **Sample set:** 30–50 real documents of the kinds the API sends (vendor invoices and receipts, bank transfer slips, utility bills, photographed and scanned, FR/EN, including low-quality phone photos), with hand-written ground truth for the extracted fields (amount, currency, date, vendor or issuer, reference). Store it outside the repo if it contains personal data. Keep only redacted samples in the repo.
- **Measurements, per engine:**

| Metric | How |
|---|---|
| Field accuracy | exact match per field against ground truth |
| Text quality | character error rate of `raw_text` against a reference transcription for 10 documents |
| Accents and symbols | é è ê ç à, «», FCFA/XOF amounts with space thousands separators |
| Latency | p50/p95 per page, single and with 2 concurrent requests |
| Memory | peak RSS (`podman stats`) |
| Image | compressed and on-disk size |
| Start-up | container start → `/health` ready |

- **Decision criteria for switching to RapidOCR:**
  - field accuracy at least equal to PaddleOCR;
  - character error rate no more than 1 point worse;
  - p95 latency no worse;
  - image under 600 MB;
  - peak memory at most half of today's.

  If it misses on accuracy only, keep PaddleOCR with the step 1 trim.

## 5. Rollout (if adopted)

1. Ship the RapidOCR image under the same service name and contract, with `OCR_ENGINE=rapid` the default and the Paddle engine kept for one release.
2. Dev → staging (one week, watching field accuracy in the UI and the OCR metrics) → production.
3. Remove PaddlePaddle and the Paddle engine. Move Python to a current version. Record sizes and accuracy in the plan's log.
