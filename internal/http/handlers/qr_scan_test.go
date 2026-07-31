package handlers

import (
	"image"
	"image/color"
	"testing"

	"github.com/liyue201/goqr"
)

func TestGeneratedQRCodeScansToPermanentBusinessNumberURL(t *testing.T) {
	const want = "https://expo.yoguide.africa/b/50001"
	bitmap, err := encodeQRBitmap(want)
	if err != nil {
		t.Fatal(err)
	}
	const quiet, scale = 4, 8
	side := (len(bitmap) + quiet*2) * scale
	img := image.NewGray(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y, row := range bitmap {
		for x, on := range row {
			if !on {
				continue
			}
			for py := 0; py < scale; py++ {
				for px := 0; px < scale; px++ {
					img.SetGray((x+quiet)*scale+px, (y+quiet)*scale+py, color.Gray{Y: 0})
				}
			}
		}
	}
	codes, err := goqr.Recognize(img)
	if err != nil {
		t.Fatalf("generated QR did not scan: %v", err)
	}
	if len(codes) != 1 {
		t.Fatalf("decoded %d QR codes, want 1", len(codes))
	}
	if string(codes[0].Payload) != want {
		t.Fatalf("decoded payload = %q, want %q", codes[0].Payload, want)
	}
}
