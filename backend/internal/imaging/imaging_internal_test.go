package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/webp"
)

var red = color.NRGBA{R: 200, A: 255}

func filled(w, h int, c color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestNormalize is the only test that encodes: it takes seconds with the race detector.
func TestNormalize(t *testing.T) {
	data, err := Normalize(pngOf(t, filled(400, 300, red)))
	if err != nil {
		t.Fatalf("Normalize() = %v", err)
	}
	img, err := webp.Decode(bytes.NewReader(data)) // an independent decoder
	if err != nil {
		t.Fatalf("the result is not a WebP image: %v", err)
	}
	if size := img.Bounds().Size(); size != image.Pt(1920, 1080) {
		t.Errorf("size = %v, want 1920x1080", size)
	}
	if !isRed(t, img, 960, 540) || isRed(t, img, 100, 540) {
		t.Error("want the image in the middle and a bar at the side")
	}
}

// isRed reports whether a pixel is (nearly) the red of the test images; if not it must be black.
func isRed(t *testing.T, img image.Image, x, y int) bool {
	t.Helper()
	r, g, b, a := img.At(x, y).RGBA()
	r, g, b, a = r>>8, g>>8, b>>8, a>>8
	red := r > 190 && r < 210
	if (!red && r > 3) || g > 5 || b > 5 || a != 255 {
		t.Errorf("pixel (%d, %d) = %d %d %d %d, want opaque red or black", x, y, r, g, b, a)
	}
	return red
}

func TestTheImageIsFittedIntoBlackBars(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		redAt         [][2]int
		blackAt       [][2]int
	}{
		{"16:9 fills everything", 320, 180, [][2]int{{2, 2}, {1917, 1077}, {960, 540}}, nil},
		// 4:3 is 1440 wide, with bars of 240 pixels
		{"4:3 gets bars at the sides", 400, 300, [][2]int{{245, 5}, {1674, 1074}}, [][2]int{{235, 540}, {1685, 540}}},
		// 16:10 is 1728 wide, with bars of 96 pixels
		{"16:10 gets bars at the sides", 1920, 1200, [][2]int{{100, 5}, {1819, 1074}}, [][2]int{{92, 540}, {1828, 540}}},
		// 21:9 as 2100 x 900 is 823 high, with bars of 128 pixels
		{"ultrawide gets bars above and below", 2100, 900, [][2]int{{5, 134}, {1914, 945}}, [][2]int{{960, 123}, {960, 956}}},
		{"a line stays visible", 4000, 1, [][2]int{{960, 539}}, [][2]int{{960, 500}, {960, 580}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := letterbox(filled(tt.width, tt.height, red))
			for _, p := range tt.redAt {
				if !isRed(t, img, p[0], p[1]) {
					t.Errorf("pixel %v is black, want the image", p)
				}
			}
			for _, p := range tt.blackAt {
				if isRed(t, img, p[0], p[1]) {
					t.Errorf("pixel %v is red, want a black bar", p)
				}
			}
		})
	}
}

func TestEveryFormatIsRead(t *testing.T) {
	src := filled(160, 90, red)
	var asJPEG, asWebP bytes.Buffer
	if err := jpeg.Encode(&asJPEG, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if err := nativewebp.Encode(&asWebP, src, nil); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"png": pngOf(t, src), "jpeg": asJPEG.Bytes(), "webp": asWebP.Bytes()} {
		t.Run(name, func(t *testing.T) {
			img, err := decode(data)
			if err != nil || img.Bounds().Size() != image.Pt(160, 90) || !isRed(t, img, 80, 45) {
				t.Errorf("decode() = %v, want the image", err)
			}
		})
	}
}

func TestTransparencyBecomesBlack(t *testing.T) {
	if isRed(t, letterbox(filled(16, 9, color.NRGBA{R: 200, A: 0})), 960, 540) {
		t.Error("a transparent pixel is visible")
	}
}

// hugePNG is a tiny file that claims to have the given size.
func hugePNG(t *testing.T, width, height uint32) []byte {
	t.Helper()
	data := pngOf(t, filled(1, 1, red))
	// signature (8), length (4), then "IHDR" with width and height, and its checksum
	binary.BigEndian.PutUint32(data[16:], width)
	binary.BigEndian.PutUint32(data[20:], height)
	binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func TestBadFilesAreRefused(t *testing.T) {
	valid := pngOf(t, filled(64, 36, red))
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"nothing", nil, ErrUnsupportedType},
		{"text", []byte("hello"), ErrUnsupportedType},
		{"a GIF", []byte("GIF89a..............."), ErrUnsupportedType},
		{"an SVG", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), ErrUnsupportedType},
		{"only the start of a PNG", valid[:12], ErrDamaged},
		{"a cut off PNG", valid[:len(valid)-30], ErrDamaged},
		{"more than 40 megapixels", hugePNG(t, 8000, 5001), ErrTooLarge},
		{"a decompression bomb", hugePNG(t, 60000, 60000), ErrTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Normalize(tt.data); !errors.Is(err, tt.want) {
				t.Errorf("Normalize() = %v, want %v", err, tt.want)
			}
		})
	}
}
