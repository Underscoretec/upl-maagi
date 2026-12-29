// Package receiptreading reads what a receipt file holds, in pure Go: the QR code of a photo or a scan, and the
// text layer and embedded scans of a PDF (property tax redesign P0.4d, section 8). Nothing here talks to the
// network.
package receiptreading

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	xdraw "golang.org/x/image/draw"
)

// maxImagePixels bounds what is decoded: a photo from a phone is about 12 megapixels.
const maxImagePixels = 50_000_000

// ErrNoQRCode: the image holds no readable QR code.
var ErrNoQRCode = errors.New("no QR code found")

// DecodeImageQR decodes the QR code of an image (a photo or a scan, JPEG or PNG). The receipt's QR code is at the
// top right of the page, so the top-right third is tried first, then the whole image, then the whole image at half
// size (which helps a noisy full-resolution photo). It returns the text of the code.
func DecodeImageQR(data []byte) (string, error) {
	cfg, _, err := image.DecodeConfig(bytesReader(data))
	if err != nil {
		return "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxImagePixels {
		return "", errors.New("image too large")
	}
	img, _, err := image.Decode(bytesReader(data))
	if err != nil {
		return "", err
	}
	return decodeQR(img)
}

func decodeQR(img image.Image) (string, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	corner := crop(img, image.Rect(b.Min.X+w*2/3, b.Min.Y, b.Max.X, b.Min.Y+h/3))
	top := crop(img, image.Rect(b.Min.X+w*2/3, b.Min.Y, b.Max.X, b.Min.Y+h/6))
	attempts := []func() image.Image{
		func() image.Image { return corner },
		func() image.Image { return img },
		// On a scan the code's modules are often only two or three pixels wide and the decoder misreads the
		// code's size; enlarging the corner fixes it.
		func() image.Image { return enlarge(top, 2) },
		func() image.Image { return enlarge(corner, 1.5) },
		func() image.Image { return enlarge(corner, 2) },
	}
	if w >= 800 && h >= 800 {
		attempts = append(attempts, func() image.Image { return halve(img) })
	}
	for _, a := range attempts {
		if text, ok := tryQR(a()); ok {
			return text, nil
		}
	}
	return "", ErrNoQRCode
}

// enlarge scales an image up with a smooth filter.
func enlarge(img image.Image, f float64) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, int(float64(b.Dx())*f), int(float64(b.Dy())*f)))
	xdraw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
	return out
}

func tryQR(img image.Image) (text string, ok bool) {
	defer func() {
		if recover() != nil { // a decoder must never take the request down
			text, ok = "", false
		}
	}()
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", false
	}
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	res, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil || res == nil {
		return "", false
	}
	return res.GetText(), true
}

// crop copies a region into its own image: the decoder needs the origin at 0,0.
func crop(img image.Image, r image.Rectangle) image.Image {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out
}

// halve averages 2x2 blocks into a gray image.
func halve(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			var sum uint32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					g := color.GrayModel.Convert(img.At(b.Min.X+x*2+dx, b.Min.Y+y*2+dy)).(color.Gray)
					sum += uint32(g.Y)
				}
			}
			out.SetGray(x, y, color.Gray{Y: uint8(sum / 4)})
		}
	}
	return out
}

// EncodeTestQR renders a QR code image of text (tests, and tools that need a code); size is the image's side.
func EncodeTestQR(text string, size int) (image.Image, error) {
	m, err := qrcode.NewQRCodeWriter().EncodeWithoutHint(text, gozxing.BarcodeFormat_QR_CODE, size, size)
	if err != nil {
		return nil, err
	}
	out := image.NewGray(image.Rect(0, 0, m.GetWidth(), m.GetHeight()))
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			if m.Get(x, y) {
				out.SetGray(x, y, color.Gray{Y: 0})
			} else {
				out.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	return out, nil
}
