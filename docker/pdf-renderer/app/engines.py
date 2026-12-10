"""Render functions run inside pool workers (one process each).

Everything here assumes hostile input: a document may only load data: URIs and
the assets attached to its request. Proposal §4.2 (WeasyPrint) and §4.3 (Typst).
"""

from __future__ import annotations

import base64
import io
import json
import os
import re
import tempfile
from urllib.parse import unquote

ASSET_SCHEME = "asset:///"


def _int_env(name: str, default: int) -> int:
    try:
        return int(os.environ.get(name, default))
    except ValueError:
        return default


MAX_PAGES = _int_env("MAX_PAGES", 300)
MAX_IMAGE_PIXELS = _int_env("MAX_IMAGE_PIXELS", 25_000_000)  # 25 MP, e.g. 5000 x 5000
MAX_RESOURCE_BYTES = _int_env("MAX_RESOURCE_BYTES", 10 * 1024 * 1024)
FONT_DIRS = [d for d in os.environ.get("TYPST_FONT_DIRS", "/usr/share/fonts").split(":") if d]


class Refused(Exception):
    """The document asked for something it may not have (422)."""

    def __init__(self, code: str, detail: str = ""):
        super().__init__(f"{code}: {detail}")
        self.code = code
        self.detail = detail


def _limit_pages() -> None:
    """Stop WeasyPrint layout as soon as it passes MAX_PAGES.

    layout_document() collects make_all_pages(), a generator of page boxes,
    on each pagination pass; wrapping it refuses a huge document at page
    MAX_PAGES + 1 instead of laying out every page until the timeout.
    """
    import weasyprint.layout as wlayout

    original = wlayout.make_all_pages

    def limited(*args, **kwargs):
        for i, page in enumerate(original(*args, **kwargs), start=1):
            if i > MAX_PAGES:
                raise Refused("too_many_pages", f"more than {MAX_PAGES} pages")
            yield page

    wlayout.make_all_pages = limited


def warm() -> None:
    """Import the engines once per worker so the first render is not slow."""
    import sys

    import typst  # noqa: F401
    import weasyprint  # noqa: F401
    from PIL import Image

    Image.MAX_IMAGE_PIXELS = MAX_IMAGE_PIXELS
    _limit_pages()
    sys.setrecursionlimit(3000)


def _check_image(data: bytes, label: str) -> None:
    """Refuse images whose decoded size would be too large (decompression bombs)."""
    from PIL import Image

    try:
        with Image.open(io.BytesIO(data)) as im:
            w, h = im.size
    except Image.DecompressionBombError as e:
        raise Refused("image_too_large", f"{label}: {e}") from e
    except Exception:
        return  # not a raster image Pillow knows (e.g. SVG); size limit still applies
    if w * h > MAX_IMAGE_PIXELS:
        raise Refused("image_too_large", f"{label}: {w}x{h} px")


_DATA_RE = re.compile(r"^data:([^,;]*)((?:;[^,;]*)*?)(;base64)?,(.*)$", re.S)


def _parse_data_uri(url: str) -> tuple[str, bytes]:
    m = _DATA_RE.match(url)
    if not m:
        raise Refused("bad_data_uri", url[:60])
    mime = m.group(1) or "text/plain"
    payload = m.group(4)
    if m.group(3):
        data = base64.b64decode(payload)
    else:
        data = unquote(payload).encode("utf-8")
    return mime, data


def _guess_mime(name: str) -> str:
    ext = name.rsplit(".", 1)[-1].lower()
    return {
        "png": "image/png", "jpg": "image/jpeg", "jpeg": "image/jpeg", "gif": "image/gif",
        "svg": "image/svg+xml", "webp": "image/webp", "css": "text/css",
        "ttf": "font/ttf", "otf": "font/otf", "woff": "font/woff", "woff2": "font/woff2",
    }.get(ext, "application/octet-stream")


def make_url_fetcher(assets: dict[str, bytes], refused: list[str]):
    """WeasyPrint URL fetcher: data: URIs and attached assets only.

    http(s), file:, ftp and everything else are refused, including CSS @import
    and url() in stylesheets, which go through the same fetcher. With
    STRICT_RESOURCES (default) a refused resource stops the render.
    """
    from weasyprint.urls import URLFetcher, URLFetcherResponse

    strict = os.environ.get("STRICT_RESOURCES", "true") == "true"

    class SandboxFetcher(URLFetcher):
        def __init__(self):
            # No protocol allowed for the parent's urllib handlers; fetch()
            # below never calls them.
            super().__init__(allowed_protocols=(), allow_redirects=False, fail_on_errors=strict)

        def fetch(self, url, headers=None):
            if url.startswith("data:"):
                mime, data = _parse_data_uri(url)
            elif url.startswith(ASSET_SCHEME):
                name = unquote(url[len(ASSET_SCHEME):])
                if name not in assets:
                    refused.append(url)
                    raise Refused("resource_refused", url[:200])
                data, mime = assets[name], _guess_mime(name)
            else:
                refused.append(url)
                raise Refused("resource_refused", url[:200])
            if len(data) > MAX_RESOURCE_BYTES:
                raise Refused("resource_too_large", f"{len(data)} bytes")
            if mime.startswith("image/"):
                _check_image(data, url[:40])
            return URLFetcherResponse(url, body=data, headers={"Content-Type": mime})

    return SandboxFetcher()


def render_html(job: dict) -> dict:
    from weasyprint import CSS, HTML

    html: str = job["html"]
    assets: dict[str, bytes] = job.get("assets") or {}
    opts: dict = job.get("options") or {}
    for name, data in assets.items():
        if _guess_mime(name).startswith("image/"):
            _check_image(data, name)

    refused: list[str] = []
    fetcher = make_url_fetcher(assets, refused)
    size = opts.get("page_size", "A4")
    orientation = opts.get("orientation", "portrait")
    margins = " ".join(
        opts.get(k) or "10mm" for k in ("margin_top", "margin_right", "margin_bottom", "margin_left")
    )
    # A user stylesheet: the template's own @page (author origin) still wins.
    page_css = CSS(string=f"@page {{ size: {size} {orientation}; margin: {margins}; }}")
    from weasyprint.urls import FatalURLFetchingError

    try:
        doc = HTML(string=html, base_url=ASSET_SCHEME, url_fetcher=fetcher).render(
            stylesheets=[page_css], presentational_hints=True
        )
    except FatalURLFetchingError as e:  # a BaseException that stops the render
        cause = e.__cause__
        if isinstance(cause, Refused):
            raise Refused(cause.code, cause.detail) from None
        raise Refused("resource_refused", str(e)[:200]) from None
    except RecursionError:
        raise Refused("too_complex", "nesting too deep") from None
    if refused and os.environ.get("STRICT_RESOURCES", "true") == "true":
        raise Refused("resource_refused", ", ".join(u[:120] for u in refused[:5]))
    pages = len(doc.pages)
    if pages > MAX_PAGES:
        raise Refused("too_many_pages", f"{pages} > {MAX_PAGES}")
    pdf = doc.write_pdf()
    return {"pdf": pdf, "pages": pages, "refused": refused}


_SAFE_NAME = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,100}$")


def render_typst(job: dict) -> dict:
    import typst
    from pypdf import PdfReader

    source: str = job["template"]
    data: str = job.get("data") or "{}"
    json.loads(data)  # must be JSON
    assets: dict[str, bytes] = job.get("assets") or {}
    with tempfile.TemporaryDirectory(dir=os.environ.get("TMPDIR", "/tmp")) as root:
        for name, blob in assets.items():
            if not _SAFE_NAME.match(name) or name == "main.typ":
                raise Refused("bad_asset_name", name)
            if _guess_mime(name).startswith("image/"):
                _check_image(blob, name)
            with open(os.path.join(root, name), "wb") as f:
                f.write(blob)
        main = os.path.join(root, "main.typ")
        with open(main, "w", encoding="utf-8") as f:
            f.write(source)
        try:
            # Typst reads nothing outside `root` and has no network access.
            # Fonts: only the ones in the image (system fonts ignored).
            pdf = typst.compile(
                main, root=root, font_paths=FONT_DIRS, ignore_system_fonts=True,
                sys_inputs={"data": data},
            )
        except Exception as e:  # compile errors are the document's fault
            # The diagnostic carries file, line and column; strip the temp root.
            msg = (getattr(e, "diagnostic", None) or str(e)).replace(root, "")
            code = "typst_error"
            if "outside of project root" in msg or "access denied" in msg.lower():
                code = "resource_refused"
            raise Refused(code, msg[:500]) from e
    pages = len(PdfReader(io.BytesIO(pdf)).pages)
    if pages > MAX_PAGES:
        raise Refused("too_many_pages", f"{pages} > {MAX_PAGES}")
    return {"pdf": pdf, "pages": pages, "refused": []}


def render(job: dict) -> dict:
    if job["engine"] == "html":
        return render_html(job)
    if job["engine"] == "typst":
        return render_typst(job)
    raise Refused("unknown_engine", job["engine"])
