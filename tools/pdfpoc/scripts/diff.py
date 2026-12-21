"""Visual and text diff of each candidate PDF against the Chromium baseline.

  python diff.py --out /work/out --candidate weasyprint

Pages are rasterised with `pdftoppm -r 100`. Per document (all pages summed):
  px%   share of all pixels that differ (any channel by more than 40 of 255)
  ink%  differing pixels as a share of the pixels that carry ink in either
        image (a page that is mostly white hides differences in px%)
  ink4% the same, but an ink pixel only counts when the other image has no
        ink within 4 px (ignores anti-aliasing and the small vertical drift from line-height rounding; this
        is the figure used to judge fidelity)
Per document: page counts, the worst page, and the words of the baseline text
(pdftotext) missing from the candidate (catches lost accents, FCFA, dropped
content). A side-by-side image (baseline | candidate | differences in red) is
written for every page into out/diff/<candidate>/.
"""

import argparse
import collections
import pathlib
import re
import subprocess
import sys
import tempfile

from PIL import Image, ImageChops, ImageFilter

THRESH = 40


def raster(pdf: pathlib.Path, tmp: pathlib.Path, tag: str) -> list[pathlib.Path]:
    prefix = tmp / tag
    subprocess.run(["pdftoppm", "-r", "100", "-png", str(pdf), str(prefix)], check=True)
    return sorted(tmp.glob(f"{tag}-*.png"))


def words(pdf: pathlib.Path) -> collections.Counter:
    txt = subprocess.run(["pdftotext", "-enc", "UTF-8", str(pdf), "-"], capture_output=True, text=True).stdout
    txt = re.sub(r"-\n", "", txt)  # words hyphenated at a line end
    # Case-insensitive: Chromium writes text-transform: uppercase into the
    # text layer, WeasyPrint keeps the source case.
    return collections.Counter(w.lower() for w in re.findall(r"[\w'’«»€%]+", txt))


def compare(a: Image.Image, b: Image.Image):
    w, h = max(a.width, b.width), max(a.height, b.height)
    ca = Image.new("RGB", (w, h), "white"); ca.paste(a.convert("RGB"))
    cb = Image.new("RGB", (w, h), "white"); cb.paste(b.convert("RGB"))
    diff = ImageChops.difference(ca, cb).convert("L").point(lambda v: 255 if v > THRESH else 0)
    ink_a = ca.convert("L").point(lambda v: 255 if v < 235 else 0)
    ink_b = cb.convert("L").point(lambda v: 255 if v < 235 else 0)
    ink = ImageChops.lighter(ink_a, ink_b)
    nd = diff.histogram()[255]
    ni = max(ink.histogram()[255], 1)
    grow_a = ink_a.filter(ImageFilter.MaxFilter(9))
    grow_b = ink_b.filter(ImageFilter.MaxFilter(9))
    only_a = ImageChops.subtract(ink_a, grow_b)
    only_b = ImageChops.subtract(ink_b, grow_a)
    n2 = only_a.histogram()[255] + only_b.histogram()[255]
    side = Image.new("RGB", (w * 3, h), "white")
    side.paste(ca, (0, 0)); side.paste(cb, (w, 0))
    red = Image.new("RGB", (w, h), (220, 0, 0))
    base = ca.convert("L").convert("RGB").point(lambda v: 160 + v * 95 // 255)
    side.paste(Image.composite(red, base, diff), (2 * w, 0))
    return nd, w * h, ni, n2, side


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default="/work/out")
    ap.add_argument("--baseline", default="chromium")
    ap.add_argument("--candidate", default="weasyprint")
    a = ap.parse_args()
    out = pathlib.Path(a.out)
    ddir = out / "diff" / a.candidate
    ddir.mkdir(parents=True, exist_ok=True)
    rows = []
    for base_pdf in sorted((out / a.baseline).glob("*.pdf")):
        cand = out / a.candidate / base_pdf.name
        if not cand.exists():
            rows.append((base_pdf.stem, "", "", "", "", "", "", "candidate missing"))
            continue
        with tempfile.TemporaryDirectory() as t:
            tmp = pathlib.Path(t)
            pa, pb = raster(base_pdf, tmp, "a"), raster(cand, tmp, "b")
            tot = [0, 0, 0, 0]  # differing px, all px, ink px, differing ink (4 px)
            for i in range(max(len(pa), len(pb))):
                if i >= len(pa) or i >= len(pb):
                    # a page only one engine produced: all its ink differs
                    img = Image.open((pa + pb)[i if i < len(pa) else len(pa) + i]).convert("L")
                    ink_px = img.point(lambda v: 255 if v < 235 else 0).histogram()[255]
                    tot = [tot[0] + ink_px, tot[1] + img.width * img.height, tot[2] + ink_px, tot[3] + ink_px]
                    continue
                nd, npx, ni, n2, side = compare(Image.open(pa[i]), Image.open(pb[i]))
                side.save(ddir / f"{base_pdf.stem}-p{i + 1}.png", optimize=True)
                tot = [tot[0] + nd, tot[1] + npx, tot[2] + ni, tot[3] + n2]
        wa, wb = words(base_pdf), words(cand)
        missing = sorted((wa - wb).elements())
        ni = max(tot[2], 1)
        rows.append((base_pdf.stem, len(pa), len(pb), f"{100 * tot[0] / tot[1]:.1f}", f"{100 * tot[0] / ni:.1f}",
                     f"{100 * tot[3] / ni:.1f}",
                     f"{sum(wa.values())}", " ".join(missing[:25]) + (" …" if len(missing) > 25 else "")))
        print(*rows[-1], sep="\t", flush=True)
    with open(out / f"diff_{a.candidate}.tsv", "w") as fh:
        fh.write("id\tpages_base\tpages_cand\tpx%\tink%\tink4%\twords_base\twords_missing\n")
        for r in rows:
            fh.write("\t".join(map(str, r)) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
