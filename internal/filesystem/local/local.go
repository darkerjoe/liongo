// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 本地文件系统驱动
// +----------------------------------------------------------------------

package local

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

func init() {
	core.RegisterFileSystem("local", New)
}

type config struct {
	Root           string        `json:"root"`
	BaseURL        string        `json:"base_url"`
	Public         bool          `json:"public"`
	Perm           string        `json:"perm"`
	MaxUploadSize  int64         `json:"max_upload_size"`
	FollowSymlinks bool          `json:"follow_symlinks"`
	Upload         uploadConfig  `json:"upload"`
	Chunked        chunkedConfig `json:"chunked"`
}

type uploadConfig struct {
	Dir              string   `json:"dir"`
	Naming           string   `json:"naming"`
	MaxSize          int64    `json:"max_size"`
	AllowedExt       []string `json:"allowed_ext"`
	AllowedMIME      []string `json:"allowed_mime"`
	Overwrite        bool     `json:"overwrite"`
	PreserveOriginal bool     `json:"preserve_original"`
	Timezone         string   `json:"timezone"`
}

type chunkedConfig struct {
	Enabled      *bool  `json:"enabled"`
	TempDir      string `json:"temp_dir"`
	ChunkSize    int64  `json:"chunk_size"`
	MaxChunks    int    `json:"max_chunks"`
	MaxTotalSize int64  `json:"max_total_size"`
	SessionTTL   string `json:"session_ttl"`
	Checksum     string `json:"checksum"`
}

// Local 本地磁盘文件系统。
type Local struct {
	root           string
	baseURL        string
	public         bool
	perm           fs.FileMode
	maxUploadSize  int64
	followSymlinks bool
	upload         core.UploadDefaults
	chunked        core.ChunkedConfig
	stats          localStats
}

type localStats struct {
	opens        atomic.Uint64
	reads        atomic.Uint64
	writes       atomic.Uint64
	removes      atomic.Uint64
	lists        atomic.Uint64
	stats        atomic.Uint64
	errors       atomic.Uint64
	bytesRead    atomic.Int64
	bytesWritten atomic.Int64
	durMu        sync.Mutex
	durations    map[string][]float64
}

func (l *Local) recordDuration(operation string, start time.Time) {
	seconds := time.Since(start).Seconds()
	if seconds < 0 {
		return
	}
	l.stats.durMu.Lock()
	if l.stats.durations == nil {
		l.stats.durations = make(map[string][]float64)
	}
	l.stats.durations[operation] = append(l.stats.durations[operation], seconds)
	l.stats.durMu.Unlock()
}

func (l *Local) DrainFileSystemDurations() map[string][]float64 {
	l.stats.durMu.Lock()
	defer l.stats.durMu.Unlock()
	out := l.stats.durations
	l.stats.durations = make(map[string][]float64)
	return out
}

func (l *Local) FileSystemStats() core.FileSystemStats {
	return core.FileSystemStats{
		Opens: l.stats.opens.Load(), Reads: l.stats.reads.Load(),
		Writes: l.stats.writes.Load(), Removes: l.stats.removes.Load(),
		Lists: l.stats.lists.Load(), Stats: l.stats.stats.Load(),
		Errors: l.stats.errors.Load(), BytesRead: l.stats.bytesRead.Load(),
		BytesWritten: l.stats.bytesWritten.Load(),
	}
}

// New 创建本地文件系统。
func New(raw map[string]any) (core.FileSystem, error) {
	var cfg config
	if raw != nil {
		if err := maps.Map2Struct(raw, &cfg); err != nil {
			return nil, fmt.Errorf("filesystem local: convert config: %w", err)
		}
	}
	root := cfg.Root
	if root == "" {
		root = "./storage"
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("filesystem local: root %q: %w", root, err)
	}
	perm := fs.FileMode(0o755)
	if cfg.Perm != "" {
		value, err := strconv.ParseUint(cfg.Perm, 8, 32)
		if err != nil {
			return nil, fmt.Errorf("filesystem local: invalid perm %q: %w", cfg.Perm, err)
		}
		perm = fs.FileMode(value)
	}
	if err := os.MkdirAll(abs, perm); err != nil {
		return nil, fmt.Errorf("filesystem local: create root: %w", err)
	}
	maxSize := cfg.MaxUploadSize
	if maxSize <= 0 {
		maxSize = 10 << 20
	}
	uploadDir := cfg.Upload.Dir
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	naming := cfg.Upload.Naming
	if naming == "" {
		naming = "{date:2006/01/02}/{uuid}{ext}"
	}
	uploadMax := cfg.Upload.MaxSize
	if uploadMax <= 0 {
		uploadMax = maxSize
	}
	chunked := core.ChunkedConfig{
		Enabled:      true,
		TempDir:      cfg.Chunked.TempDir,
		ChunkSize:    cfg.Chunked.ChunkSize,
		MaxChunks:    cfg.Chunked.MaxChunks,
		MaxTotalSize: cfg.Chunked.MaxTotalSize,
		SessionTTL:   24 * time.Hour,
		Checksum:     cfg.Chunked.Checksum,
	}
	if cfg.Chunked.Enabled != nil {
		chunked.Enabled = *cfg.Chunked.Enabled
	}
	if chunked.TempDir == "" {
		chunked.TempDir = ".uploads"
	}
	if chunked.ChunkSize <= 0 {
		chunked.ChunkSize = 5 << 20
	}
	if chunked.MaxChunks <= 0 {
		chunked.MaxChunks = 10000
	}
	if chunked.MaxTotalSize <= 0 {
		chunked.MaxTotalSize = 5 << 30
	}
	if cfg.Chunked.SessionTTL != "" {
		ttl, err := time.ParseDuration(cfg.Chunked.SessionTTL)
		if err != nil {
			return nil, fmt.Errorf("filesystem local: invalid chunked.session_ttl %q: %w", cfg.Chunked.SessionTTL, err)
		}
		chunked.SessionTTL = ttl
	}
	if chunked.Checksum == "" {
		chunked.Checksum = "sha256"
	}
	return &Local{
		root:           abs,
		baseURL:        strings.TrimRight(cfg.BaseURL, "/"),
		public:         cfg.Public,
		perm:           perm,
		maxUploadSize:  maxSize,
		followSymlinks: cfg.FollowSymlinks,
		upload: core.UploadDefaults{
			Dir:              uploadDir,
			Naming:           naming,
			MaxSize:          uploadMax,
			AllowedExt:       cfg.Upload.AllowedExt,
			AllowedMIME:      cfg.Upload.AllowedMIME,
			Overwrite:        cfg.Upload.Overwrite,
			PreserveOriginal: cfg.Upload.PreserveOriginal,
			Timezone:         cfg.Upload.Timezone,
		},
		chunked: chunked,
	}, nil
}

// ChunkedConfig 返回切片上传默认配置。
func (l *Local) ChunkedConfig() core.ChunkedConfig {
	return l.chunked
}

func (l *Local) resolve(name string) (string, error) {
	if name == "" || !fs.ValidPath(name) || strings.Contains(name, "\\") {
		return "", core.ErrInvalidPath
	}
	clean := path.Clean(name)
	full := filepath.Join(l.root, filepath.FromSlash(clean))
	abs, err := filepath.Abs(full)
	if err != nil {
		return "", core.ErrInvalidPath
	}
	if !withinRoot(l.root, abs) {
		return "", core.ErrInvalidPath
	}
	if !l.followSymlinks {
		existing := abs
		for {
			if resolved, err := filepath.EvalSymlinks(existing); err == nil {
				if !withinRoot(l.root, resolved) {
					return "", core.ErrInvalidPath
				}
				break
			}
			parent := filepath.Dir(existing)
			if parent == existing {
				break
			}
			existing = parent
		}
	}
	return abs, nil
}

func withinRoot(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (l *Local) Open(name string) (core.File, error) {
	start := time.Now()
	defer func() { l.recordDuration("open", start) }()
	l.stats.opens.Add(1)
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	file, err := os.Open(full)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	return &localFile{file: file, logical: name, fs: l}, nil
}

func (l *Local) Create(name string) (core.File, error) {
	full, err := l.resolve(name)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(full), l.perm); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(full, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &localFile{file: file, logical: name, fs: l, discard: full}, nil
}

func (l *Local) ReadFile(name string) ([]byte, error) {
	start := time.Now()
	defer func() { l.recordDuration("read", start) }()
	l.stats.reads.Add(1)
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	l.stats.bytesRead.Add(int64(len(data)))
	return data, nil
}

func (l *Local) WriteFile(name string, data []byte, perm fs.FileMode) error {
	start := time.Now()
	defer func() { l.recordDuration("write", start) }()
	l.stats.writes.Add(1)
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), l.perm); err != nil {
		l.stats.errors.Add(1)
		return err
	}
	if perm == 0 {
		perm = 0o644
	}
	if err := os.WriteFile(full, data, perm); err != nil {
		l.stats.errors.Add(1)
		return err
	}
	l.stats.bytesWritten.Add(int64(len(data)))
	return nil
}

func (l *Local) Put(name string, reader io.Reader, opts ...core.PutOption) (info *core.FileInfo, err error) {
	start := time.Now()
	defer func() { l.recordDuration("write", start) }()
	l.stats.writes.Add(1)
	defer func() {
		if err != nil {
			l.stats.errors.Add(1)
			return
		}
		if info != nil {
			l.stats.bytesWritten.Add(info.Size)
		}
	}()
	options := &core.PutOptions{Perm: 0o644}
	for _, opt := range opts {
		opt(options)
	}
	full, err := l.resolve(name)
	if err != nil {
		return nil, err
	}
	if !options.Overwrite {
		if _, err := os.Stat(full); err == nil {
			return nil, core.ErrExist
		}
	}
	if err := os.MkdirAll(filepath.Dir(full), l.perm); err != nil {
		return nil, err
	}
	tempDir := filepath.Join(l.root, ".tmp")
	if err := os.MkdirAll(tempDir, l.perm); err != nil {
		return nil, err
	}
	temp, err := os.CreateTemp(tempDir, "put-*")
	if err != nil {
		return nil, err
	}
	tempName := temp.Name()
	defer func() {
		_ = temp.Close()
		_ = os.Remove(tempName)
	}()
	if _, err := io.Copy(temp, reader); err != nil {
		return nil, err
	}
	if err := temp.Sync(); err != nil {
		return nil, err
	}
	if err := temp.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(tempName, options.Perm); err != nil {
		return nil, err
	}
	if options.Overwrite {
		_ = os.Remove(full)
	}
	if err := os.Rename(tempName, full); err != nil {
		return nil, err
	}
	return l.Stat(name)
}

func (l *Local) Stat(name string) (*core.FileInfo, error) {
	start := time.Now()
	defer func() { l.recordDuration("stat", start) }()
	l.stats.stats.Add(1)
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	info, err := os.Stat(full)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	return l.info(name, info), nil
}

func (l *Local) Exists(name string) (bool, error) {
	_, err := l.Stat(name)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (l *Local) Remove(name string) error {
	start := time.Now()
	defer func() { l.recordDuration("remove", start) }()
	l.stats.removes.Add(1)
	if name == "." {
		l.stats.errors.Add(1)
		return core.ErrInvalidPath
	}
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return err
	}
	if err := os.Remove(full); err != nil {
		l.stats.errors.Add(1)
		return err
	}
	return nil
}

func (l *Local) RemoveAll(name string) error {
	l.stats.removes.Add(1)
	if name == "." {
		l.stats.errors.Add(1)
		return core.ErrInvalidPath
	}
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return err
	}
	if err := os.RemoveAll(full); err != nil {
		l.stats.errors.Add(1)
		return err
	}
	return nil
}

func (l *Local) Rename(oldName, newName string) error {
	oldFull, err := l.resolve(oldName)
	if err != nil {
		return err
	}
	newFull, err := l.resolve(newName)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(newFull), l.perm); err != nil {
		return err
	}
	return os.Rename(oldFull, newFull)
}

func (l *Local) Copy(src, dst string) error {
	source, err := l.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	_, err = l.Put(dst, source, core.WithOverwrite())
	return err
}

func (l *Local) MkdirAll(name string, perm fs.FileMode) error {
	full, err := l.resolve(name)
	if err != nil {
		return err
	}
	if perm == 0 {
		perm = l.perm
	}
	return os.MkdirAll(full, perm)
}

func (l *Local) ReadDir(name string) ([]fs.DirEntry, error) {
	start := time.Now()
	defer func() { l.recordDuration("list", start) }()
	l.stats.lists.Add(1)
	full, err := l.resolve(name)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		l.stats.errors.Add(1)
		return nil, err
	}
	return entries, nil
}

func (l *Local) Walk(root string, fn fs.WalkDirFunc) error {
	full, err := l.resolve(root)
	if err != nil {
		return err
	}
	return filepath.WalkDir(full, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fn(current, entry, walkErr)
		}
		rel, err := filepath.Rel(l.root, current)
		if err != nil {
			return fn(current, entry, err)
		}
		return fn(filepath.ToSlash(rel), entry, nil)
	})
}

func (l *Local) URL(name string) (string, error) {
	if !l.public || l.baseURL == "" {
		return "", core.ErrUnsupported
	}
	full, err := l.resolve(name)
	if err != nil {
		return "", err
	}
	_ = full
	return l.baseURL + "/" + strings.TrimLeft(name, "/"), nil
}

func (l *Local) TemporaryURL(name string, ttl time.Duration) (string, error) {
	_ = name
	_ = ttl
	return "", core.ErrUnsupported
}

// UploadDefaults 返回驱动上传默认配置。
func (l *Local) UploadDefaults() core.UploadDefaults {
	return l.upload
}

// MaxUploadSize 返回驱动上传硬上限。
func (l *Local) MaxUploadSize() int64 {
	return l.maxUploadSize
}

func (l *Local) info(name string, info fs.FileInfo) *core.FileInfo {
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &core.FileInfo{
		Path:        name,
		Name:        info.Name(),
		Size:        info.Size(),
		Mode:        info.Mode(),
		ModTime:     info.ModTime(),
		IsDir:       info.IsDir(),
		ContentType: contentType,
		ETag:        fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano()),
	}
}

type localFile struct {
	file    *os.File
	logical string
	fs      *Local
	discard string
	closed  bool
}

func (f *localFile) Read(p []byte) (int, error)  { return f.file.Read(p) }
func (f *localFile) Write(p []byte) (int, error) { return f.file.Write(p) }
func (f *localFile) Seek(offset int64, whence int) (int64, error) {
	return f.file.Seek(offset, whence)
}
func (f *localFile) Close() error {
	if f.closed {
		return nil
	}
	f.closed = true
	return f.file.Close()
}
func (f *localFile) Stat() (*core.FileInfo, error) {
	info, err := f.file.Stat()
	if err != nil {
		return nil, err
	}
	return f.fs.info(f.logical, info), nil
}
func (f *localFile) Discard() error {
	if f.closed {
		return nil
	}
	f.closed = true
	err := f.file.Close()
	if f.discard != "" {
		_ = os.Remove(f.discard)
	}
	return err
}

var _ core.FileSystem = (*Local)(nil)
var _ core.URLFileSystem = (*Local)(nil)
var _ core.UploadDefaultsProvider = (*Local)(nil)
var _ core.ChunkedConfigProvider = (*Local)(nil)
