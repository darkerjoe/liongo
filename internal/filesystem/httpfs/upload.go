// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: multipart 上传 HTTP handler
// +----------------------------------------------------------------------

package httpfs

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/darkerjoe/liongo/v8/core"
	fupload "github.com/darkerjoe/liongo/v8/internal/filesystem/upload"
)

// UploadOptions 上传 handler 配置。
type UploadOptions struct {
	Dir         string
	Field       string
	MaxSize     int64
	MaxMemory   int64
	MaxBodySize int64
	Naming      string
	AllowedExt  []string
	AllowedMIME []string
	Overwrite   bool
}

// UploadHandler 返回一个 multipart 上传 handler；不包含鉴权，需由调用方保护。
func UploadHandler(fs core.FileSystem, opts UploadOptions) http.Handler {
	if opts.Field == "" {
		opts.Field = "file"
	}
	if opts.Dir == "" {
		opts.Dir = "uploads"
	}
	if opts.MaxMemory <= 0 {
		opts.MaxMemory = 32 << 20
	}
	if opts.MaxBodySize <= 0 && opts.MaxSize > 0 {
		opts.MaxBodySize = opts.MaxSize + (1 << 20)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if opts.MaxBodySize > 0 {
			r.Body = http.MaxBytesReader(w, r.Body, opts.MaxBodySize)
		}
		if err := r.ParseMultipartForm(opts.MaxMemory); err != nil {
			writeUploadError(w, err)
			return
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		file, header, err := r.FormFile(opts.Field)
		if err != nil {
			writeUploadError(w, err)
			return
		}
		_ = file.Close()
		info, err := fupload.SaveUpload(fs, header, core.UploadOptions{
			Dir:         opts.Dir,
			MaxSize:     opts.MaxSize,
			Naming:      opts.Naming,
			AllowedExt:  opts.AllowedExt,
			AllowedMIME: opts.AllowedMIME,
			Overwrite:   opts.Overwrite,
		})
		if err != nil {
			writeUploadError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path":         info.Path,
			"size":         info.Size,
			"content_type": info.ContentType,
			"etag":         info.ETag,
			"metadata":     info.Metadata,
		})
	})
}

func writeUploadError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	var maxBytesError *http.MaxBytesError
	switch {
	case errors.Is(err, core.ErrTooLarge) || errors.As(err, &maxBytesError):
		status = http.StatusRequestEntityTooLarge
	case errors.Is(err, core.ErrInvalidPath):
		status = http.StatusBadRequest
	case errors.Is(err, core.ErrPermission):
		status = http.StatusForbidden
	default:
		status = http.StatusInternalServerError
	}
	http.Error(w, fmt.Sprintf("upload: %v", err), status)
}
