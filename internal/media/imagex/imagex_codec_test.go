// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Codec registration, upscale resize and save format tests
// +----------------------------------------------------------------------
package imagex_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"io"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/filesystem/local"
	"github.com/darkerjoe/liongo/internal/media/imagex"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

type captureFS struct {
	core.FileSystem
	contentType string
	data        []byte
}

func (c *captureFS) Put(name string, r io.Reader, opts ...core.PutOption) (*core.FileInfo, error) {
	options := &core.PutOptions{}
	for _, opt := range opts {
		opt(options)
	}
	c.contentType = options.ContentType
	c.data, _ = io.ReadAll(r)
	return &core.FileInfo{Path: name, Name: name, ContentType: options.ContentType}, nil
}

func TestDecodeReadErrorsAndInvalidData(t *testing.T) {
	if _, _, err := imagex.DecodeWithLimit(failingReader{}, 0); err == nil {
		t.Fatal("read error should be returned")
	}
	if _, _, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("not an image")), 0); err == nil {
		t.Fatal("invalid data should be rejected")
	}
}

func TestRegisterCodec(t *testing.T) {
	// Invalid registrations are ignored rather than panicking.
	imagex.RegisterCodec("", imagex.Codec{Encode: func(io.Writer, image.Image, imagex.Options) error { return nil }})
	imagex.RegisterCodec("nop", imagex.Codec{})

	imagex.RegisterCodec(".FAKE", imagex.Codec{
		Decode: func(r io.Reader) (image.Image, error) {
			data, err := io.ReadAll(r)
			if err != nil {
				return nil, err
			}
			if string(data) != "FAKE-IMAGE" {
				return nil, errors.New("not fake image")
			}
			img := image.NewRGBA(image.Rect(0, 0, 2, 2))
			img.Set(0, 0, color.RGBA{R: 255, A: 255})
			return img, nil
		},
		DecodeConfig: func(io.Reader) (image.Config, error) {
			return image.Config{Width: 2, Height: 2}, nil
		},
		Encode: func(w io.Writer, _ image.Image, _ imagex.Options) error {
			_, err := io.WriteString(w, "FAKE-IMAGE")
			return err
		},
		ContentType: "image/fake",
	})

	decoded, format, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("FAKE-IMAGE")), 0)
	if err != nil {
		t.Fatal(err)
	}
	if format != "fake" || decoded.Bounds().Dx() != 2 {
		t.Fatalf("format=%q bounds=%v", format, decoded.Bounds())
	}
	if _, _, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("FAKE-IMAGE")), 1); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("pixel limit error=%v", err)
	}
	if _, _, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("wrong")), 0); err == nil {
		t.Fatal("codec decode failure should surface")
	}
}

func TestDecodeCustomCodecWithoutConfig(t *testing.T) {
	imagex.RegisterCodec("webp", imagex.Codec{
		Decode: func(r io.Reader) (image.Image, error) {
			data, err := io.ReadAll(r)
			if err != nil {
				return nil, err
			}
			if string(data) != "WEBP" {
				return nil, errors.New("not webp")
			}
			return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
		},
		Encode: func(w io.Writer, _ image.Image, _ imagex.Options) error {
			_, err := io.WriteString(w, "WEBP")
			return err
		},
	})
	if _, format, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("WEBP")), 0); err != nil || format != "webp" {
		t.Fatalf("format=%q err=%v", format, err)
	}
	if _, _, err := imagex.DecodeWithLimit(bytes.NewReader([]byte("WEBP")), 1); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("decoded pixel limit error=%v", err)
	}
}

func TestResizeUpscaleAndThumbnailEdges(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 0, color.RGBA{G: 255, A: 255})
	dst, err := imagex.Resize(src, 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	if dst.Bounds().Dx() != 5 || dst.Bounds().Dy() != 3 {
		t.Fatalf("upscaled bounds=%v", dst.Bounds())
	}
	// Upstream clamping is exercised by sampling at the top-left corner.
	if _, _, _, a := dst.At(0, 0).RGBA(); a == 0 {
		t.Fatal("upscaled image lost alpha")
	}

	same, err := imagex.Thumbnail(src, 10, 10)
	if err != nil || same.Bounds() != src.Bounds() {
		t.Fatalf("thumbnail should not upscale: bounds=%v err=%v", same.Bounds(), err)
	}
	if _, err := imagex.Thumbnail(src, 0, 1); err == nil {
		t.Fatal("invalid thumbnail size should fail")
	}
	if _, err := imagex.Resize(image.NewRGBA(image.Rect(0, 0, 0, 0)), 1, 1); err == nil {
		t.Fatal("empty source should fail")
	}
}

func TestSaveFormatPaths(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))

	info, err := imagex.Save(fs, "out.gif", img, imagex.Options{Overwrite: true})
	if err != nil || info.ContentType != "image/gif" {
		t.Fatalf("gif info=%+v err=%v", info, err)
	}
	// No format and no extension falls back to PNG.
	info, err = imagex.Save(fs, "plain", img, imagex.Options{Overwrite: true})
	if err != nil {
		t.Fatalf("default png err=%v", err)
	}
	file, err := fs.Open("plain")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, format, err := imagex.Decode(file); err != nil || format != "png" {
		t.Fatalf("default format=%q err=%v", format, err)
	}
	// Out-of-range quality falls back to the default encoder quality.
	if _, err := imagex.Save(fs, "out.jpg", img, imagex.Options{Quality: 999, Overwrite: true}); err != nil {
		t.Fatalf("jpeg quality fallback error=%v", err)
	}
	if _, err := imagex.Save(fs, "out.bmp", img, imagex.Options{Overwrite: true}); err == nil {
		t.Fatal("unsupported format should fail")
	}
	capture := &captureFS{FileSystem: fs}
	info, err = imagex.Save(capture, "out.fake", img, imagex.Options{Format: "fake", Overwrite: true})
	if err != nil || info.ContentType != "image/fake" || string(capture.data) != "FAKE-IMAGE" {
		t.Fatalf("fake codec info=%+v data=%q err=%v", info, capture.data, err)
	}
	// Registered codec without contentType falls back to octet-stream.
	imagex.RegisterCodec("nct", imagex.Codec{
		Encode: func(w io.Writer, _ image.Image, _ imagex.Options) error {
			_, err := w.Write([]byte("NCT"))
			return err
		},
	})
	info, err = imagex.Save(capture, "out.nct", img, imagex.Options{Overwrite: true})
	if err != nil || info.ContentType != "application/octet-stream" {
		t.Fatalf("nct info=%+v err=%v", info, err)
	}
	// Encoder failures are returned to the caller.
	imagex.RegisterCodec("badenc", imagex.Codec{
		Encode: func(io.Writer, image.Image, imagex.Options) error {
			return errors.New("encode failed")
		},
	})
	if _, err := imagex.Save(fs, "out.badenc", img, imagex.Options{Overwrite: true}); err == nil {
		t.Fatal("encode failure should be returned")
	}
}
