package imagex_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/darkerjoe/liongo/internal/filesystem/local"
	"github.com/darkerjoe/liongo/internal/media/imagex"
)

func testImage(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 40), G: uint8(y * 80), B: 100, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestResizeFile(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("src.png", testImage(t), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := imagex.ResizeFile(fs, "src.png", "out.jpg", 2, 1, imagex.Options{Format: "jpg", Quality: 80, Overwrite: true})
	if err != nil {
		t.Fatal(err)
	}
	if info.Size == 0 {
		t.Fatal("empty output")
	}
	file, err := fs.Open("out.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, format, err := imagex.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if format != "jpeg" || img.Bounds().Dx() != 2 || img.Bounds().Dy() != 1 {
		t.Fatalf("format = %s, size = %v", format, img.Bounds())
	}
}

func TestThumbnailFile(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("src.png", testImage(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := imagex.ThumbnailFile(fs, "src.png", "thumb.png", 3, 3, imagex.Options{Overwrite: true}); err != nil {
		t.Fatal(err)
	}
	file, err := fs.Open("thumb.png")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, _, err := imagex.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 3 || img.Bounds().Dy() != 1 {
		t.Fatalf("thumb = %v", img.Bounds())
	}
}

func TestInvalidOptions(t *testing.T) {
	if _, err := imagex.Resize(image.NewRGBA(image.Rect(0, 0, 1, 1)), 0, 1); err == nil {
		t.Fatal("expected invalid size")
	}
}
