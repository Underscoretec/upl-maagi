package receiptreading

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// pdf.go — the text layer of a PDF with its layout, and the scans (JPEG images) inside it. Text comes from
// poppler's pdftotext when it is installed (the API image has it): the authority's official receipts are written
// by Word with a hybrid cross-reference that the pure-Go reader cannot open. Without pdftotext, ledongthuc/pdf, a
// small pure-Go reader, is used; its glyph positions are turned into lines where a column gap becomes a run of
// spaces, so a parser can tell columns apart.

func bytesReader(b []byte) *bytes.Reader { return bytes.NewReader(b) }

// IsPDF says the data starts like a PDF.
func IsPDF(data []byte) bool {
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	return bytes.Contains(head, []byte("%PDF-"))
}

const maxPDFPages = 6

// pdftotextTimeout bounds one pdftotext run.
const pdftotextTimeout = 15 * time.Second

// ExtractPDFText returns the text layer of the first pages of a PDF, one line per text row, columns separated by
// runs of spaces. An empty text (a scan) is not an error. pdftotext is tried first, then the pure-Go reader.
func ExtractPDFText(data []byte) (string, error) {
	if text, ok := pdftotextLayout(data); ok {
		return text, nil
	}
	return extractPDFTextGo(data)
}

// pdftotextLayout runs `pdftotext -layout` on the data (stdin to stdout); ok is false when the tool is missing or
// fails, so the caller falls back.
func pdftotextLayout(data []byte) (string, bool) {
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), pdftotextTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-layout", "-enc", "UTF-8", "-l", strconv.Itoa(maxPDFPages), "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", false
	}
	return strings.ReplaceAll(out.String(), "\f", "\n"), true
}

// extractPDFTextGo is the pure-Go reading of the text layer.
func extractPDFTextGo(data []byte) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			text, err = "", fmt.Errorf("pdf text: %v", r)
		}
	}()
	rd, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	var out []string
	for i := 1; i <= rd.NumPage() && i <= maxPDFPages; i++ {
		page := rd.Page(i)
		if page.V.IsNull() {
			continue
		}
		out = append(out, layoutPage(page.Content().Text)...)
	}
	return strings.Join(out, "\n"), nil
}

type glyph struct {
	x, y, w, size float64
	s             string
}

// layoutPage turns glyphs into lines: glyphs whose baselines are close share a line; the gap between two glyphs
// becomes nothing, one space (a word gap) or at least three spaces (a column gap); the left margin keeps its
// indent so a parser can tell the left column from the right.
func layoutPage(texts []pdf.Text) []string {
	glyphs := make([]glyph, 0, len(texts))
	minX := math.MaxFloat64
	for _, t := range texts {
		if t.S == "" || t.S == "\n" {
			continue
		}
		size := t.FontSize
		if size <= 0 || size > 200 {
			size = 10
		}
		glyphs = append(glyphs, glyph{x: t.X, y: t.Y, w: t.W, size: size, s: t.S})
		if t.S != " " && t.X < minX {
			minX = t.X
		}
	}
	if len(glyphs) == 0 {
		return nil
	}
	sort.SliceStable(glyphs, func(i, j int) bool { return glyphs[i].y > glyphs[j].y })
	var lines [][]glyph
	for _, g := range glyphs {
		n := len(lines)
		if n > 0 && math.Abs(lines[n-1][0].y-g.y) <= 0.4*g.size {
			lines[n-1] = append(lines[n-1], g)
			continue
		}
		lines = append(lines, []glyph{g})
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		sort.SliceStable(line, func(i, j int) bool { return line[i].x < line[j].x })
		var b strings.Builder
		first := line[0]
		for first.s == " " && len(line) > 1 {
			line = line[1:]
			first = line[0]
		}
		if indent := int(math.Round((first.x - minX) / (0.5 * first.size))); indent > 0 {
			b.WriteString(strings.Repeat(" ", min(indent, 400)))
		}
		var end float64
		for i, g := range line {
			if i > 0 {
				gap := g.x - end
				switch {
				case gap > 1.2*g.size:
					b.WriteString(strings.Repeat(" ", max(3, int(math.Round(gap/(0.5*g.size))))))
				case gap > 0.15*g.size:
					b.WriteByte(' ')
				}
			}
			b.WriteString(g.s)
			adv := g.w
			if adv <= 0.05*g.size {
				adv = 0.5 * g.size
			}
			end = g.x + adv
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

var (
	streamStart = []byte("stream")
	streamEnd   = []byte("endstream")
)

// ExtractPDFJPEGs returns the JPEG images embedded in a PDF (DCT-encoded streams), largest first: a scanned
// receipt is usually one full-page JPEG. Images stored in other encodings (raw or Flate bitmaps) are not
// extracted.
func ExtractPDFJPEGs(data []byte) [][]byte {
	type found struct {
		data []byte
		area int
	}
	var all []found
	pos := 0
	for len(all) < 12 {
		i := bytes.Index(data[pos:], streamStart)
		if i < 0 {
			break
		}
		start := pos + i + len(streamStart)
		pos = start
		if start > len(streamStart)+3 && bytes.HasPrefix(data[start-len(streamStart)-3:], []byte("end")) {
			continue // "endstream"
		}
		if start < len(data) && data[start] == '\r' {
			start++
		}
		if start < len(data) && data[start] == '\n' {
			start++
		}
		if start+3 > len(data) || data[start] != 0xFF || data[start+1] != 0xD8 || data[start+2] != 0xFF {
			continue
		}
		end := bytes.Index(data[start:], streamEnd)
		if end < 0 {
			break
		}
		body := bytes.TrimRight(data[start:start+end], "\r\n")
		pos = start + end
		cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
		if err != nil || cfg.Width*cfg.Height > maxImagePixels {
			continue
		}
		all = append(all, found{data: body, area: cfg.Width * cfg.Height})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].area > all[j].area })
	out := make([][]byte, 0, len(all))
	for _, f := range all {
		out = append(out, f.data)
	}
	return out
}

var linkInText = regexp.MustCompile(`https?://[^\s"'<>]+`)

// QRCandidates lists the texts a receipt file may carry its QR link in: for an image, the code's text; for a PDF,
// the links of its text layer, then the codes of its embedded scans. It never talks to the network. An error
// is returned only when the file is neither a readable image nor a readable PDF; a file with no QR code gives no
// candidates.
func QRCandidates(data []byte) ([]string, error) {
	if IsPDF(data) {
		var out []string
		text, err := ExtractPDFText(data)
		if err != nil && len(ExtractPDFJPEGs(data)) == 0 {
			return nil, err
		}
		for _, m := range linkInText.FindAllString(strings.ReplaceAll(text, "\n", " "), 20) {
			out = append(out, strings.TrimRight(m, ".,;)"))
		}
		for _, img := range ExtractPDFJPEGs(data) {
			if t, err := DecodeImageQR(img); err == nil {
				out = append(out, t)
				break
			}
		}
		return out, nil
	}
	t, err := DecodeImageQR(data)
	switch {
	case err == nil:
		return []string{t}, nil
	case errors.Is(err, ErrNoQRCode):
		return nil, nil
	}
	return nil, err
}
