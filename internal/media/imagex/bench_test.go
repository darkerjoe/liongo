package imagex_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/darkerjoe/liongo/internal/media/imagex"
)

func BenchmarkResize(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 100, A: 255})
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := imagex.Resize(img, 32, 32); err != nil {
			b.Fatal(err)
		}
	}
}
