// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: FileSystem 文件存储契约
// +----------------------------------------------------------------------

package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"
)

// IsNotExist / IsExist / IsPermission 统一判断文件系统错误。
func IsNotExist(err error) bool   { return errors.Is(err, fs.ErrNotExist) }
func IsExist(err error) bool      { return errors.Is(err, fs.ErrExist) }
func IsPermission(err error) bool { return errors.Is(err, fs.ErrPermission) }

var (
	ErrNotExist    = fs.ErrNotExist
	ErrExist       = fs.ErrExist
	ErrPermission  = fs.ErrPermission
	ErrInvalidPath = errors.New("filesystem: invalid path")
	ErrTooLarge    = errors.New("filesystem: file too large")
	ErrUnsupported = errors.New("filesystem: unsupported operation")

	ErrUploadNotFound   = errors.New("filesystem: upload session not found")
	ErrUploadExpired    = errors.New("filesystem: upload session expired")
	ErrUploadIncomplete = errors.New("filesystem: upload is incomplete")
	ErrChunkMismatch    = errors.New("filesystem: chunk checksum mismatch")
)

// UploadDefaults 驱动提供的上传默认值。
type UploadDefaults struct {
	Dir              string
	Naming           string
	MaxSize          int64
	AllowedExt       []string
	AllowedMIME      []string
	Overwrite        bool
	PreserveOriginal bool
	Timezone         string
}

// UploadDefaultsProvider 可选：驱动提供上传默认配置。
type UploadDefaultsProvider interface {
	UploadDefaults() UploadDefaults
}

// UploadLimiter 可选：驱动提供上传硬上限。
type UploadLimiter interface {
	MaxUploadSize() int64
}

// ChunkedConfig 切片上传配置。
type ChunkedConfig struct {
	Enabled      bool
	TempDir      string
	ChunkSize    int64
	MaxChunks    int
	MaxTotalSize int64
	SessionTTL   time.Duration
	Checksum     string
}

// ChunkedConfigProvider 可选：驱动提供切片上传默认配置。
type ChunkedConfigProvider interface {
	ChunkedConfig() ChunkedConfig
}

// InitUpload 初始化切片上传。
type InitUpload struct {
	Dir         string
	Filename    string
	Naming      string
	TotalSize   int64
	ChunkSize   int64
	TotalChunks int
	SHA256      string
	Metadata    map[string]string
	Overwrite   bool
}

// UploadSession 切片上传会话。
type UploadSession struct {
	ID          string
	ChunkSize   int64
	TotalChunks int
	ExpiresAt   time.Time
}

// UploadStatus 切片上传状态。
type UploadStatus struct {
	ID        string
	Uploaded  []int
	Received  int64
	ExpiresAt time.Time
}

// MultipartPart 对象存储原生分片。
type MultipartPart struct {
	Index int
	ETag  string
	Size  int64
}

// MultipartFileSystem 可选：对象存储原生 multipart 能力。
type MultipartFileSystem interface {
	InitMultipart(ctx context.Context, key string) (string, error)
	PutPart(ctx context.Context, uploadID, key string, index int, r io.Reader, size int64) (string, error)
	ListParts(ctx context.Context, uploadID, key string) ([]MultipartPart, error)
	CompleteMultipart(ctx context.Context, uploadID, key string, parts []MultipartPart) (*FileInfo, error)
	AbortMultipart(ctx context.Context, uploadID, key string) error
}

// UploadManager 切片上传管理器。
type UploadManager interface {
	Init(ctx context.Context, req InitUpload) (*UploadSession, error)
	PutChunk(ctx context.Context, id string, index int, r io.Reader, size int64, checksum string) error
	Status(ctx context.Context, id string) (*UploadStatus, error)
	Complete(ctx context.Context, id string) (*FileInfo, error)
	Abort(ctx context.Context, id string) error
	Cleanup(ctx context.Context) (int, error)
}

// FileSystem 统一文件存储抽象。
type FileSystem interface {
	Open(name string) (File, error)
	Create(name string) (File, error)

	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte, perm fs.FileMode) error
	Put(name string, r io.Reader, opts ...PutOption) (*FileInfo, error)

	Stat(name string) (*FileInfo, error)
	Exists(name string) (bool, error)

	Remove(name string) error
	RemoveAll(name string) error
	Rename(oldName, newName string) error
	Copy(src, dst string) error

	MkdirAll(name string, perm fs.FileMode) error
	ReadDir(name string) ([]fs.DirEntry, error)
	Walk(root string, fn fs.WalkDirFunc) error
}

// File 打开的文件；Create 返回的文件 Close 时提交。
type File interface {
	io.Reader
	io.Writer
	io.Seeker
	io.Closer
	Stat() (*FileInfo, error)
	Discard() error
}

// FileInfo 文件元信息；同时实现 fs.FileInfo。
type FileInfo struct {
	Path        string
	Name        string
	Size        int64
	Mode        fs.FileMode
	ModTime     time.Time
	IsDir       bool
	ContentType string
	ETag        string
	Metadata    map[string]string
}

// PutOptions 流式写入配置。
type PutOptions struct {
	Overwrite   bool
	Perm        fs.FileMode
	ContentType string
	Metadata    map[string]string
}

// PutOption 写入选项。
type PutOption func(*PutOptions)

func WithOverwrite() PutOption { return func(o *PutOptions) { o.Overwrite = true } }

// WithOverwriteIf 按条件设置覆盖。
func WithOverwriteIf(enabled bool) PutOption {
	if enabled {
		return WithOverwrite()
	}
	return func(*PutOptions) {}
}
func WithPerm(mode fs.FileMode) PutOption { return func(o *PutOptions) { o.Perm = mode } }
func WithContentType(mime string) PutOption {
	return func(o *PutOptions) { o.ContentType = mime }
}
func WithMetadata(kv map[string]string) PutOption {
	return func(o *PutOptions) { o.Metadata = kv }
}

// UploadOptions 上传配置；Dir/Name/Naming 由调用方决定。
type UploadOptions struct {
	Dir          string
	Name         string
	MaxSize      int64
	AllowedExt   []string
	AllowedMIME  []string
	Overwrite    bool
	Perm         fs.FileMode
	Naming       string
	PreserveName bool
}

// URLFileSystem 可选 URL 能力。
type URLFileSystem interface {
	URL(name string) (string, error)
	TemporaryURL(name string, ttl time.Duration) (string, error)
}

// FileSystemFactory 文件系统工厂。
type FileSystemFactory func(config map[string]any) (FileSystem, error)

var fileSystemStore = make(map[string]FileSystemFactory)

// RegisterFileSystem 注册文件系统驱动。
func RegisterFileSystem(name string, factory FileSystemFactory) {
	if _, exists := fileSystemStore[name]; exists {
		panic(fmt.Sprintf("the FileSystem component %s already registered", name))
	}
	fileSystemStore[name] = factory
}

// NewFileSystem 实例化文件系统驱动。
func NewFileSystem(name string, config map[string]any) (FileSystem, error) {
	if factory, ok := fileSystemStore[name]; ok {
		return factory(config)
	}
	return nil, fmt.Errorf("the FileSystem component %s not found", name)
}
