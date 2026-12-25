// Package imaging brings uploaded screenshots into the one format Granata stores.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"

	"github.com/HugoSmits86/nativewebp"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

const (
	// Width and Height are the size of every stored image (16:9).
	Width  = 1920
	Height = 1080

	// maxPixels limits the memory a small file can claim once it is decoded.
	maxPixels = 40_000_000
)

var (
	// ErrUnsupportedType means the data is not a PNG, JPEG or WebP image.
	ErrUnsupportedType = errors.New("the file is not a PNG, JPEG or WebP image")
	// ErrDamaged means the data starts like an image but cannot be decoded.
	ErrDamaged = errors.New("the image is damaged")
	// ErrTooLarge means the image has too many pixels.
	ErrTooLarge = errors.New("the image has more than 40 megapixels")
)

type format struct {
	config func(io.Reader) (image.Config, error)
	decode func(io.Reader) (image.Image, error)
}

var formats = map[string]format{
	"image/png":  {png.DecodeConfig, png.Decode},
	"image/jpeg": {jpeg.DecodeConfig, jpeg.Decode},
	"image/webp": {webp.DecodeConfig, webp.Decode},
}

// Normalize decodes an image and returns it as WebP with Width x Height
// pixels. The whole image stays visible: it is scaled to fit and the rest is
// black. The format is detected from the data, not from what the sender claims.
// Metadata of the original, such as EXIF, is not carried over.
func Normalize(data []byte) ([]byte, error) {
	src, err := decode(data)
	if err != nil {
		return nil, err
	}
	// Into memory and not into a file: the encoder does not report write errors.
	var out bytes.Buffer
	err = nativewebp.Encode(&out, letterbox(src), nil)
	return out.Bytes(), err
}

func decode(data []byte) (image.Image, error) {
	f, ok := formats[http.DetectContentType(data)]
	if !ok {
		return nil, ErrUnsupportedType
	}
	// The size comes first: it is cheap to read, decoding is not.
	cfg, err := f.config(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, ErrTooLarge
	}
	img, err := f.decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	return img, nil
}

// letterbox scales the image to fit into Width x Height and fills the rest black.
func letterbox(src image.Image) image.Image {
	dst := image.NewNRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, fit(src.Bounds().Dx(), src.Bounds().Dy()), src, src.Bounds(), draw.Over, nil)
	return dst
}

// fit returns the largest centered rectangle with the aspect ratio of width x
// height inside the target size, at least one pixel in each direction.
func fit(width, height int) image.Rectangle {
	scale := min(Width/float64(width), Height/float64(height))
	w := max(1, int(math.Round(float64(width)*scale)))
	h := max(1, int(math.Round(float64(height)*scale)))
	x, y := (Width-w)/2, (Height-h)/2
	return image.Rect(x, y, x+w, y+h)
}
