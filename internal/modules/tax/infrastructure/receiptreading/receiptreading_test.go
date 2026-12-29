package receiptreading

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	xdraw "golang.org/x/image/draw"

	"maagi/internal/modules/tax/infrastructure/countrypack"
)

// Invented link and receipt: nothing here is real.
const testLink = "https://e-impots.gouv.ci/services/index/document-qrcode/id1/AbC123xyz/id2/QUIT25010012345/id3/9f8e7d"

func encode(t *testing.T, img image.Image, format string) []byte {
	t.Helper()
	var buf bytes.Buffer
	switch format {
	case "png":
		require.NoError(t, png.Encode(&buf, img))
	default:
		require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}))
	}
	return buf.Bytes()
}

// page puts a QR code at the top right of a white page, like the receipt's.
func page(t *testing.T, w, h, qr int) image.Image {
	t.Helper()
	code, err := EncodeTestQR(testLink, qr)
	require.NoError(t, err)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	at := image.Pt(w-qr-20, 20)
	draw.Draw(out, image.Rectangle{Min: at, Max: at.Add(image.Pt(qr, qr))}, code, image.Point{}, draw.Src)
	return out
}

func TestDecodeImageQR(t *testing.T) {
	code, err := EncodeTestQR(testLink, 300)
	require.NoError(t, err)

	got, err := DecodeImageQR(encode(t, code, "png"))
	require.NoError(t, err)
	assert.Equal(t, testLink, got)

	// A photo-like page: the code in the top right corner, in a JPEG.
	got, err = DecodeImageQR(encode(t, page(t, 1240, 1754, 260), "jpeg"))
	require.NoError(t, err)
	assert.Equal(t, testLink, got)

	// A page with no code, and bytes that are no image.
	blank := image.NewRGBA(image.Rect(0, 0, 400, 400))
	draw.Draw(blank, blank.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	_, err = DecodeImageQR(encode(t, blank, "png"))
	assert.ErrorIs(t, err, ErrNoQRCode)
	_, err = DecodeImageQR([]byte("not an image"))
	assert.Error(t, err)
}

func TestQRCandidatesOfImages(t *testing.T) {
	got, err := QRCandidates(encode(t, page(t, 900, 1200, 220), "png"))
	require.NoError(t, err)
	assert.Equal(t, []string{testLink}, got)

	got, err = QRCandidates([]byte("garbage"))
	assert.Error(t, err)
	assert.Empty(t, got)
}

// --- a PDF built by hand: a text layer in Courier, and a scan ---

func cp1252(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r == '’':
			out = append(out, 0x92)
		case r < 256:
			out = append(out, byte(r))
		default:
			out = append(out, '?')
		}
	}
	return out
}

func escapePDF(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte(`\`), []byte(`\\`))
	b = bytes.ReplaceAll(b, []byte("("), []byte(`\(`))
	return bytes.ReplaceAll(b, []byte(")"), []byte(`\)`))
}

// buildPDF writes a one-page PDF with the content stream, the font and optional extra objects.
func buildPDF(content []byte, extra map[int][]byte, xobjects string) []byte {
	var buf bytes.Buffer
	var offsets []int
	obj := func(n int, body []byte) {
		for len(offsets) < n {
			offsets = append(offsets, 0)
		}
		offsets[n-1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n", n)
		buf.Write(body)
		buf.WriteString("\nendobj\n")
	}
	buf.WriteString("%PDF-1.4\n")
	obj(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	obj(2, []byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"))
	obj(3, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 1500 1000] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> "+xobjects+" >> >>"))
	stream := append([]byte(fmt.Sprintf("<< /Length %d >>\nstream\n", len(content))), content...)
	obj(4, append(stream, []byte("\nendstream")...))
	var widths strings.Builder
	for i := 32; i <= 255; i++ {
		widths.WriteString("600 ")
	}
	obj(5, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding /FirstChar 32 /LastChar 255 /Widths ["+widths.String()+"] >>"))
	for n := 6; n < 6+len(extra); n++ {
		obj(n, extra[n])
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buf.Bytes()
}

func textPDF(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../countrypack/testdata/ci_receipt_layout.txt")
	require.NoError(t, err)
	var content bytes.Buffer
	content.WriteString("BT\n/F1 8 Tf\n")
	y := 980
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			fmt.Fprintf(&content, "1 0 0 1 10 %d Tm (%s) Tj\n", y, escapePDF(cp1252(line)))
		}
		y -= 10
	}
	content.WriteString("ET\n")
	return buildPDF(content.Bytes(), nil, "")
}

func TestExtractPDFTextKeepsTheLayoutForTheCountryParser(t *testing.T) {
	text, err := ExtractPDFText(textPDF(t))
	require.NoError(t, err)
	assert.Contains(t, text, "QUITTANCE DE PAIEMENT")
	assert.Contains(t, text, "Impôts fonciers Exemple")

	lookup, ok := countrypack.ReceiptLookupFor("CI")
	require.True(t, ok)
	r, err := lookup.ParseReceipt(text)
	require.NoError(t, err, text)
	assert.Equal(t, "QUIT25010012345", r.Number)
	assert.Equal(t, "908", r.PostCode)
	assert.Equal(t, "Impôts fonciers Exemple", r.PostName)
	assert.Equal(t, "1234567X", r.PayerID)
	assert.Equal(t, "KOFFI EXEMPLE AMANI", r.PayerName)
	assert.Equal(t, "Espèces", r.PaymentMode)
	assert.Equal(t, int64(150000), r.Amount)
	assert.Len(t, r.Rows, 2)
}

func scanPDF(t *testing.T, scan []byte) []byte {
	t.Helper()
	img := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1240 /Height 1754 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n", len(scan))
	body := append([]byte(img), scan...)
	body = append(body, []byte("\nendstream")...)
	return buildPDF([]byte("q 1240 0 0 1754 0 0 cm /Im0 Do Q\n"), map[int][]byte{6: body}, "/XObject << /Im0 6 0 R >>")
}

func TestPDFScanQR(t *testing.T) {
	data := scanPDF(t, encode(t, page(t, 1240, 1754, 260), "jpeg"))
	require.True(t, IsPDF(data))
	jpegs := ExtractPDFJPEGs(data)
	require.Len(t, jpegs, 1)

	got, err := QRCandidates(data)
	require.NoError(t, err)
	assert.Equal(t, []string{testLink}, got)

	// The link as text in a PDF's text layer is found too.
	var content bytes.Buffer
	fmt.Fprintf(&content, "BT /F1 8 Tf 1 0 0 1 10 900 Tm (Controlez: %s) Tj ET\n", testLink)
	got, err = QRCandidates(buildPDF(content.Bytes(), nil, ""))
	require.NoError(t, err)
	assert.Equal(t, []string{testLink}, got)

	// A PDF with neither gives no candidate and no error.
	got, err = QRCandidates(buildPDF([]byte("BT /F1 8 Tf 1 0 0 1 10 900 Tm (Rien) Tj ET\n"), nil, ""))
	require.NoError(t, err)
	assert.Empty(t, got)
}

// A scanned A4 receipt: a long link (a large code), a code of about 180 pixels in a 2236 x 3126 page resampled
// to a fractional module size, saved as a JPEG. The decoder misreads such a code's size unless the corner is
// enlarged. Invented link.
func TestDecodeImageQR_SmallCodeOnAScannedPage(t *testing.T) {
	long := "https://e-impots.gouv.ci/services/index/document-qrcode/id1/" + strings.Repeat("Zm9vYmFyMTIz", 18) +
		"%3D/id2/QUIT25010012345/id3/0123456789abcdef0123456789abcdef01234567"
	code, err := EncodeTestQR(long, 200)
	require.NoError(t, err)
	src := image.NewRGBA(image.Rect(0, 0, 2484, 3473))
	draw.Draw(src, src.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	at := image.Pt(2484-200-90, 60)
	draw.Draw(src, image.Rectangle{Min: at, Max: at.Add(image.Pt(200, 200))}, code, image.Point{}, draw.Src)
	scan := image.NewRGBA(image.Rect(0, 0, 2236, 3126))
	xdraw.CatmullRom.Scale(scan, scan.Bounds(), src, src.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, scan, &jpeg.Options{Quality: 75}))

	got, err := DecodeImageQR(buf.Bytes())
	require.NoError(t, err)
	assert.Equal(t, long, got)
}
