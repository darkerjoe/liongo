// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: gzxuchao@163.com
// +----------------------------------------------------------------------
// | Description: 基于 FileSystem 的基础图片处理
// +----------------------------------------------------------------------
package imagex

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"path"
	"strings"

	"github.com/darkerjoe/liongo/core"
)

// Options 图片输出配置。
type Options struct {
	Format    string
	Quality   int
	Overwrite bool
}

// Decode 解码图片并返回格式。
func Decode(r io.Reader) (image.Image, string, error) {
	img, format, err := image.Decode(r)
	if err != nil {
		return nil, "", fmt.Errorf("image: decode: %w", err)
	}
	return img, format, nil
}

// Resize 最近邻缩放；宽高必须大于 0。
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
	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + y*srcHeight/height
		for x := 0; x < width; x++ {
			srcX := bounds.Min.X + x*srcWidth/width
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}
	return dst, nil
}

// ResizeFile 读取 src，缩放后写入 dst。
func ResizeFile(fs core.FileSystem, src, dst string, width, height int, opts Options) (*core.FileInfo, error) {
	file, err := fs.Open(src)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := Decode(file)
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
	img, _, err := Decode(file)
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
		return nil, fmt.Errorf("image: unsupported format %q", format)
	}
	return fs.Put(dst, &buffer,
		core.WithOverwriteIf(opts.Overwrite),
		core.WithContentType(contentType),
	)
}
