// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FileSystem 的只读 http.FileSystem 适配
// +----------------------------------------------------------------------

package httpfs

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

// FileSystem 只读 http.FileSystem 适配器。
type FileSystem struct {
	fs core.FileSystem
}

// New 创建只读适配器。
func New(fs core.FileSystem) http.FileSystem {
	return &FileSystem{fs: fs}
}

func (h *FileSystem) Open(name string) (http.File, error) {
	if h == nil || h.fs == nil {
		return nil, fs.ErrInvalid
	}
	clean := strings.TrimPrefix(path.Clean("/"+name), "/")
	if clean == "" {
		clean = "."
	}
	if strings.HasPrefix(clean, "../") || strings.Contains(clean, "\\") {
		return nil, fs.ErrInvalid
	}
	file, err := h.fs.Open(clean)
	if err != nil {
		return nil, err
	}
	return &httpFile{File: file, fs: h.fs, name: clean}, nil
}

type httpFile struct {
	core.File
	fs       core.FileSystem
	name     string
	readDir  bool
	dirIndex int
}

func (f *httpFile) Readdir(count int) ([]fs.FileInfo, error) {
	info, err := f.File.Stat()
	if err != nil {
		return nil, err
	}
	if !info.IsDir {
		return nil, errors.New("httpfs: not a directory")
	}
	entries, err := f.fs.ReadDir(f.name)
	if err != nil {
		return nil, err
	}
	if f.readDir && count <= 0 {
		entries = nil
	}
	f.readDir = true
	infos := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		item, err := entry.Info()
		if err != nil {
			return nil, err
		}
		infos = append(infos, item)
	}
	if count <= 0 {
		return infos, nil
	}
	if f.dirIndex >= len(infos) {
		return nil, fs.ErrNotExist
	}
	end := f.dirIndex + count
	if end > len(infos) {
		end = len(infos)
	}
	page := infos[f.dirIndex:end]
	f.dirIndex = end
	return page, nil
}

func (f *httpFile) Stat() (fs.FileInfo, error) {
	info, err := f.File.Stat()
	if err != nil {
		return nil, err
	}
	return coreFileInfo{FileInfo: info}, nil
}

type coreFileInfo struct {
	FileInfo *core.FileInfo
}

func (i coreFileInfo) Name() string       { return i.FileInfo.Name }
func (i coreFileInfo) Size() int64        { return i.FileInfo.Size }
func (i coreFileInfo) Mode() fs.FileMode  { return i.FileInfo.Mode }
func (i coreFileInfo) ModTime() time.Time { return i.FileInfo.ModTime }
func (i coreFileInfo) IsDir() bool        { return i.FileInfo.IsDir }
func (i coreFileInfo) Sys() any           { return nil }
