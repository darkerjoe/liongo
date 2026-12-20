// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：exif_test.go
// +----------------------------------------------------------------------

package imagex_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/darkerjoe/liongo/v8/internal/media/imagex"
)

func jpegWithOrientation(t *testing.T, orientation uint16) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 40), G: uint8(y * 80), B: 100, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, nil); err != nil {
		t.Fatal(err)
	}
	tiff := make([]byte, 26)
	copy(tiff, "II")
	binary.LittleEndian.PutUint16(tiff[2:4], 42)
	binary.LittleEndian.PutUint32(tiff[4:8], 8)
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	binary.LittleEndian.PutUint16(tiff[10:12], 0x0112)
	binary.LittleEndian.PutUint16(tiff[12:14], 3)
	binary.LittleEndian.PutUint32(tiff[14:18], 1)
	binary.LittleEndian.PutUint16(tiff[18:20], orientation)
	segment := append([]byte("Exif\x00\x00"), tiff...)
	app1 := []byte{0xFF, 0xE1, 0x00, 0x00}
	binary.BigEndian.PutUint16(app1[2:4], uint16(len(segment)+2))
	data := encoded.Bytes()
	out := make([]byte, 0, len(data)+len(app1)+len(segment))
	out = append(out, data[:2]...)
	out = append(out, app1...)
	out = append(out, segment...)
	out = append(out, data[2:]...)
	return out
}

func TestJPEGEXIFOrientation(t *testing.T) {
	img, format, err := imagex.Decode(bytes.NewReader(jpegWithOrientation(t, 6)))
	if err != nil {
		t.Fatal(err)
	}
	if format != "jpeg" {
		t.Fatalf("format = %s", format)
	}
	if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 4 {
		t.Fatalf("bounds = %v, want 2x4", img.Bounds())
	}
}
