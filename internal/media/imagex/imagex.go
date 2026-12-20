// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 基于 FileSystem 的基础图片处理
// +----------------------------------------------------------------------

package imagex

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"path"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// DefaultMaxPixels 默认图片像素上限（50MP）。
const DefaultMaxPixels int64 = 50_000_000

// Options 图片输出配置。
type Options struct {
	Format    string
	Quality   int
	Overwrite bool
	// MaxPixels 解码像素上限；0 使用 DefaultMaxPixels。
	MaxPixels int64
}

// Codec 可选图片编解码器；用于 WebP/AVIF 等标准库不支持的格式。
type Codec struct {
	Decode       func(io.Reader) (image.Image, error)
	DecodeConfig func(io.Reader) (image.Config, error)
	Encode       func(io.Writer, image.Image, Options) error
	ContentType  string
}

var codecs = make(map[string]Codec)

// RegisterCodec 注册图片编解码器；format 使用小写扩展名。
func RegisterCodec(format string, codec Codec) {
	format = strings.ToLower(strings.TrimPrefix(format, "."))
	if format == "" || codec.Encode == nil {
		return
	}
	codecs[format] = codec
}

// Decode 解码图片并返回格式；默认限制 50MP。
func Decode(r io.Reader) (image.Image, string, error) {
	return DecodeWithLimit(r, DefaultMaxPixels)
}

// DecodeWithLimit 解码图片并限制总像素数。
func DecodeWithLimit(r io.Reader, maxPixels int64) (image.Image, string, error) {
	if maxPixels <= 0 {
		maxPixels = DefaultMaxPixels
	}
	data, readErr := io.ReadAll(r)
	if readErr != nil {
		return nil, "", fmt.Errorf("image: decode: %w", readErr)
	}
	config, format, configErr := image.DecodeConfig(bytes.NewReader(data))
	if configErr == nil {
		if err := checkPixels(config.Width, config.Height, maxPixels); err != nil {
			return nil, "", err
		}
		img, decodedFormat, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", fmt.Errorf("image: decode: %w", err)
		}
		if decodedFormat != "" {
			format = decodedFormat
		}
		if format == "jpeg" {
			img = applyEXIFOrientation(data, img)
		}
		return img, format, nil
	}
	for name, codec := range codecs {
		if codec.Decode == nil {
			continue
		}
		if codec.DecodeConfig != nil {
			config, configErr := codec.DecodeConfig(bytes.NewReader(data))
			if configErr == nil {
				if err := checkPixels(config.Width, config.Height, maxPixels); err != nil {
					return nil, "", err
				}
			}
		}
		decoded, decodeErr := codec.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			continue
		}
		if err := checkPixels(decoded.Bounds().Dx(), decoded.Bounds().Dy(), maxPixels); err != nil {
			return nil, "", err
		}
		return decoded, name, nil
	}
	return nil, "", fmt.Errorf("image: decode: %w", configErr)
}

func checkPixels(width, height int, maxPixels int64) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("image: invalid dimensions %dx%d", width, height)
	}
	if int64(width)*int64(height) > maxPixels {
		return fmt.Errorf("%w: image %dx%d exceeds %d pixels", core.ErrTooLarge, width, height, maxPixels)
	}
	return nil
}

// Resize 高质量缩放：缩小使用区域平均，放大使用双线性插值。
func Resize(src image.Image, width, height int) (image.Image, error) {
	if width <= 0 || height <= 0 || width > 20000 || height > 20000 {
		return nil, fmt.Errorf("image: invalid size %dx%d", width, height)
	}
	bounds := src.Bounds()
	srcWidth := bounds.Dx()
	srcHeight := bounds.Dy()
	if srcWidth <= 0 || srcHeight <= 0 {
		return nil, fmt.Errorf("image: empty source")
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	if width <= srcWidth || height <= srcHeight {
		resizeBox(src, dst, bounds, width, height)
	} else {
		resizeBilinear(src, dst, bounds, width, height)
	}
	return dst, nil
}

func resizeBox(src image.Image, dst *image.RGBA, bounds image.Rectangle, width, height int) {
	srcWidth := bounds.Dx()
	srcHeight := bounds.Dy()
	for y := 0; y < height; y++ {
		y0 := bounds.Min.Y + y*srcHeight/height
		y1 := bounds.Min.Y + (y+1)*srcHeight/height
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < width; x++ {
			x0 := bounds.Min.X + x*srcWidth/width
			x1 := bounds.Min.X + (x+1)*srcWidth/width
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, b, a uint64
			var count uint64
			for sy := y0; sy < y1 && sy < bounds.Max.Y; sy++ {
				for sx := x0; sx < x1 && sx < bounds.Max.X; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					b += uint64(cb)
					a += uint64(ca)
					count++
				}
			}
			if count == 0 {
				continue
			}
			dst.Set(x, y, color.RGBA64{
				R: uint16(r / count), G: uint16(g / count),
				B: uint16(b / count), A: uint16(a / count),
			})
		}
	}
}

func resizeBilinear(src image.Image, dst *image.RGBA, bounds image.Rectangle, width, height int) {
	srcWidth := bounds.Dx()
	srcHeight := bounds.Dy()
	for y := 0; y < height; y++ {
		sy := (float64(y)+0.5)*float64(srcHeight)/float64(height) - 0.5 + float64(bounds.Min.Y)
		y0 := int(math.Floor(sy))
		y1 := y0 + 1
		wy := sy - float64(y0)
		y0 = clamp(y0, bounds.Min.Y, bounds.Max.Y-1)
		y1 = clamp(y1, bounds.Min.Y, bounds.Max.Y-1)
		for x := 0; x < width; x++ {
			sx := (float64(x)+0.5)*float64(srcWidth)/float64(width) - 0.5 + float64(bounds.Min.X)
			x0 := int(math.Floor(sx))
			x1 := x0 + 1
			wx := sx - float64(x0)
			x0 = clamp(x0, bounds.Min.X, bounds.Max.X-1)
			x1 = clamp(x1, bounds.Min.X, bounds.Max.X-1)
			r00, g00, b00, a00 := src.At(x0, y0).RGBA()
			r10, g10, b10, a10 := src.At(x1, y0).RGBA()
			r01, g01, b01, a01 := src.At(x0, y1).RGBA()
			r11, g11, b11, a11 := src.At(x1, y1).RGBA()
			lerp := func(v00, v10, v01, v11 uint32) uint16 {
				top := float64(v00)*(1-wx) + float64(v10)*wx
				bottom := float64(v01)*(1-wx) + float64(v11)*wx
				return uint16(top*(1-wy) + bottom*wy)
			}
			dst.Set(x, y, color.RGBA64{
				R: lerp(r00, r10, r01, r11),
				G: lerp(g00, g10, g01, g11),
				B: lerp(b00, b10, b01, b11),
				A: lerp(a00, a10, a01, a11),
			})
		}
	}
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// ResizeFile 读取 src，缩放后写入 dst。
func ResizeFile(fs core.FileSystem, src, dst string, width, height int, opts Options) (*core.FileInfo, error) {
	file, err := fs.Open(src)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := DecodeWithLimit(file, opts.MaxPixels)
	if err != nil {
		return nil, err
	}
	resized, err := Resize(img, width, height)
	if err != nil {
		return nil, err
	}
	return Save(fs, dst, resized, opts)
}

// Thumbnail 等比缩放到 maxWidth x maxHeight 内，不放大。
func Thumbnail(src image.Image, maxWidth, maxHeight int) (image.Image, error) {
	if maxWidth <= 0 || maxHeight <= 0 {
		return nil, fmt.Errorf("image: invalid thumbnail size")
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= maxWidth && height <= maxHeight {
		return src, nil
	}
	scaleW := float64(maxWidth) / float64(width)
	scaleH := float64(maxHeight) / float64(height)
	scale := scaleW
	if scaleH < scale {
		scale = scaleH
	}
	dstWidth := int(float64(width) * scale)
	dstHeight := int(float64(height) * scale)
	if dstWidth < 1 {
		dstWidth = 1
	}
	if dstHeight < 1 {
		dstHeight = 1
	}
	return Resize(src, dstWidth, dstHeight)
}

// ThumbnailFile 读取 src，生成缩略图并写入 dst。
func ThumbnailFile(fs core.FileSystem, src, dst string, maxWidth, maxHeight int, opts Options) (*core.FileInfo, error) {
	file, err := fs.Open(src)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := DecodeWithLimit(file, opts.MaxPixels)
	if err != nil {
		return nil, err
	}
	thumb, err := Thumbnail(img, maxWidth, maxHeight)
	if err != nil {
		return nil, err
	}
	return Save(fs, dst, thumb, opts)
}

// Save 将图片编码后写入 FileSystem。
func Save(fs core.FileSystem, dst string, img image.Image, opts Options) (*core.FileInfo, error) {
	format := strings.ToLower(strings.TrimPrefix(opts.Format, "."))
	if format == "" {
		format = strings.ToLower(strings.TrimPrefix(path.Ext(dst), "."))
	}
	if format == "" {
		format = "png"
	}
	var buffer bytes.Buffer
	contentType := ""
	switch format {
	case "jpg", "jpeg":
		quality := opts.Quality
		if quality <= 0 || quality > 100 {
			quality = 85
		}
		if err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
		contentType = "image/jpeg"
	case "png":
		if err := png.Encode(&buffer, img); err != nil {
			return nil, err
		}
		contentType = "image/png"
	case "gif":
		if err := gif.Encode(&buffer, img, nil); err != nil {
			return nil, err
		}
		contentType = "image/gif"
	default:
		codec, ok := codecs[format]
		if !ok || codec.Encode == nil {
			return nil, fmt.Errorf("image: unsupported format %q (register a codec first)", format)
		}
		if err := codec.Encode(&buffer, img, opts); err != nil {
			return nil, err
		}
		contentType = codec.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}
	return fs.Put(dst, &buffer,
		core.WithOverwriteIf(opts.Overwrite),
		core.WithContentType(contentType),
	)
}
