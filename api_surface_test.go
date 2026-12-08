package liongo_test

import (
	"mime/multipart"
	"net/http"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
)

// 这些编译期赋值用于冻结 v0.7.x 的关键 public API 签名。
var (
	_ func(liongo.Options) (*liongo.App, error)                                                = liongo.New
	_ func(string, map[string]any) (core.FileSystem, error)                                    = liongo.NewFileSystem
	_ func(core.FileSystem) http.FileSystem                                                    = liongo.HTTPFileSystem
	_ func(core.FileSystem) http.Handler                                                       = liongo.FileHandler
	_ func(core.FileSystem, liongo.HTTPUploadOptions) http.Handler                             = liongo.UploadHandler
	_ func(core.FileSystem, *multipart.FileHeader, core.UploadOptions) (*core.FileInfo, error) = liongo.SaveUpload
	_ func(core.FileSystem) (liongo.UploadManager, error)                                      = liongo.NewUploadManager
)
