// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 切片上传 / 断点续传
// +----------------------------------------------------------------------

package upload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/google/uuid"
)

// Manager 基于 FileSystem 的切片上传管理器。
type Manager struct {
	fs       core.FileSystem
	native   core.MultipartFileSystem
	cfg      core.ChunkedConfig
	defaults core.UploadDefaults
	now      func() time.Time
}

type sessionMeta struct {
	ID          string            `json:"id"`
	Dir         string            `json:"dir"`
	Filename    string            `json:"filename"`
	Naming      string            `json:"naming"`
	TotalSize   int64             `json:"total_size"`
	ChunkSize   int64             `json:"chunk_size"`
	TotalChunks int               `json:"total_chunks"`
	SHA256      string            `json:"sha256,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Overwrite   bool              `json:"overwrite"`
	Native      bool              `json:"native,omitempty"`
	MultipartID string            `json:"multipart_id,omitempty"`
	FinalKey    string            `json:"final_key,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	ExpiresAt   time.Time         `json:"expires_at"`
}

// NewManager 创建切片上传管理器；配置来自 FileSystem 驱动或默认值。
func NewManager(fs core.FileSystem) (*Manager, error) {
	cfg := core.ChunkedConfig{
		Enabled:      true,
		TempDir:      ".uploads",
		ChunkSize:    5 << 20,
		MaxChunks:    10000,
		MaxTotalSize: 5 << 30,
		SessionTTL:   24 * time.Hour,
		Checksum:     "sha256",
	}
	defaults := core.UploadDefaults{Dir: "uploads", Naming: "{date:2006/01/02}/{uuid}{ext}", MaxSize: 10 << 20}
	if provider, ok := fs.(core.ChunkedConfigProvider); ok {
		cfg = provider.ChunkedConfig()
	}
	if provider, ok := fs.(core.UploadDefaultsProvider); ok {
		defaults = provider.UploadDefaults()
	}
	return NewManagerWithConfig(fs, cfg, defaults)
}

// NewManagerWithConfig 使用显式配置创建管理器。
func NewManagerWithConfig(fs core.FileSystem, cfg core.ChunkedConfig, defaults core.UploadDefaults) (*Manager, error) {
	if fs == nil {
		return nil, core.ErrInvalidPath
	}
	if !cfg.Enabled {
		return nil, core.ErrUnsupported
	}
	if cfg.TempDir == "" || !isValidPath(path.Clean(cfg.TempDir)) {
		return nil, fmt.Errorf("filesystem upload: invalid chunked.temp_dir %q", cfg.TempDir)
	}
	if cfg.ChunkSize <= 0 || cfg.MaxChunks <= 0 || cfg.MaxTotalSize <= 0 {
		return nil, fmt.Errorf("filesystem upload: invalid chunked limits")
	}
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 24 * time.Hour
	}
	if cfg.Checksum == "" {
		cfg.Checksum = "sha256"
	}
	if !strings.EqualFold(cfg.Checksum, "sha256") {
		return nil, fmt.Errorf("filesystem upload: unsupported checksum %q", cfg.Checksum)
	}
	if defaults.Dir == "" {
		defaults.Dir = "uploads"
	}
	if defaults.Naming == "" {
		defaults.Naming = "{date:2006/01/02}/{uuid}{ext}"
	}
	native, _ := fs.(core.MultipartFileSystem)
	return &Manager{fs: fs, native: native, cfg: cfg, defaults: defaults, now: time.Now}, nil
}

func (m *Manager) Init(ctx context.Context, req core.InitUpload) (*core.UploadSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.TotalSize <= 0 || req.TotalSize > m.cfg.MaxTotalSize {
		return nil, core.ErrTooLarge
	}
	if req.Dir == "" {
		req.Dir = m.defaults.Dir
	}
	if req.Naming == "" {
		req.Naming = m.defaults.Naming
	}
	if req.ChunkSize <= 0 {
		req.ChunkSize = m.cfg.ChunkSize
	}
	totalChunks := int((req.TotalSize + req.ChunkSize - 1) / req.ChunkSize)
	if req.TotalChunks <= 0 {
		req.TotalChunks = totalChunks
	}
	if req.TotalChunks != totalChunks || req.TotalChunks > m.cfg.MaxChunks {
		return nil, fmt.Errorf("filesystem upload: invalid total_chunks %d (want %d)", req.TotalChunks, totalChunks)
	}
	if !isValidPath(req.Dir) {
		return nil, core.ErrInvalidPath
	}
	if strings.TrimSpace(req.Filename) == "" {
		return nil, core.ErrInvalidPath
	}
	if strings.Contains(req.Naming, "{original}") {
		return nil, fmt.Errorf("filesystem upload: {original} cannot be used in path naming")
	}
	id := uuid.NewString()
	now := m.now()
	native := m.native != nil && !strings.Contains(req.Naming, "{hash")
	finalKey := ""
	multipartID := ""
	if native {
		ext := strings.TrimPrefix(strings.ToLower(path.Ext(req.Filename)), ".")
		name, err := renderName(req.Naming, namingData{
			Filename: req.Filename,
			Ext:      ext,
			Timezone: m.defaults.Timezone,
		})
		if err != nil {
			return nil, err
		}
		if !isValidPath(name) {
			return nil, core.ErrInvalidPath
		}
		finalKey = path.Join(req.Dir, name)
		if !isValidPath(finalKey) {
			return nil, core.ErrInvalidPath
		}
		if !req.Overwrite {
			if exists, err := m.fs.Exists(finalKey); err != nil {
				return nil, err
			} else if exists {
				return nil, core.ErrExist
			}
		}
		multipartID, err = m.native.InitMultipart(ctx, finalKey)
		if err != nil {
			return nil, err
		}
	}
	meta := sessionMeta{
		ID:          id,
		Dir:         req.Dir,
		Filename:    req.Filename,
		Naming:      req.Naming,
		TotalSize:   req.TotalSize,
		ChunkSize:   req.ChunkSize,
		TotalChunks: totalChunks,
		SHA256:      strings.ToLower(req.SHA256),
		Metadata:    req.Metadata,
		Overwrite:   req.Overwrite,
		Native:      native,
		MultipartID: multipartID,
		FinalKey:    finalKey,
		CreatedAt:   now,
		ExpiresAt:   now.Add(m.cfg.SessionTTL),
	}
	if err := m.saveMeta(meta); err != nil {
		if meta.Native {
			_ = m.native.AbortMultipart(ctx, meta.MultipartID, meta.FinalKey)
		}
		return nil, err
	}
	return &core.UploadSession{
		ID:          id,
		ChunkSize:   req.ChunkSize,
		TotalChunks: totalChunks,
		ExpiresAt:   meta.ExpiresAt,
	}, nil
}

func (m *Manager) PutChunk(ctx context.Context, id string, index int, r io.Reader, size int64, checksum string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	meta, err := m.loadMeta(id)
	if err != nil {
		return err
	}
	if m.expired(meta) {
		return core.ErrUploadExpired
	}
	if index < 0 || index >= meta.TotalChunks {
		return fmt.Errorf("filesystem upload: chunk index %d out of range", index)
	}
	expected := meta.ChunkSize
	if index == meta.TotalChunks-1 {
		expected = meta.TotalSize - int64(index)*meta.ChunkSize
	}
	if size == 0 {
		size = expected
	}
	if size != expected {
		return fmt.Errorf("filesystem upload: chunk %d size %d, want %d", index, size, expected)
	}
	if r == nil {
		return core.ErrInvalidPath
	}

	if meta.Native {
		data, err := io.ReadAll(io.LimitReader(r, expected+1))
		if err != nil {
			return err
		}
		if int64(len(data)) != expected {
			return fmt.Errorf("filesystem upload: chunk %d size %d, want %d", index, len(data), expected)
		}
		if checksum != "" {
			sum := sha256.Sum256(data)
			if !strings.EqualFold(checksum, hex.EncodeToString(sum[:])) {
				return core.ErrChunkMismatch
			}
		}
		_, err = m.native.PutPart(ctx, meta.MultipartID, meta.FinalKey, index, bytes.NewReader(data), expected)
		return err
	}

	hash := sha256.New()
	reader := io.TeeReader(io.LimitReader(r, expected+1), hash)
	partPath := m.partPath(meta.ID, index)
	info, err := m.fs.Put(partPath, reader,
		core.WithOverwrite(),
		core.WithPerm(0o644),
		core.WithContentType("application/octet-stream"),
	)
	if err != nil {
		return err
	}
	if info.Size != expected {
		_ = m.fs.Remove(partPath)
		return fmt.Errorf("filesystem upload: chunk %d size %d, want %d", index, info.Size, expected)
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if checksum != "" && !strings.EqualFold(checksum, actual) {
		_ = m.fs.Remove(partPath)
		return core.ErrChunkMismatch
	}
	return nil
}

func (m *Manager) Status(ctx context.Context, id string) (*core.UploadStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	meta, err := m.loadMeta(id)
	if err != nil {
		return nil, err
	}
	if m.expired(meta) {
		return nil, core.ErrUploadExpired
	}
	if meta.Native {
		parts, err := m.native.ListParts(ctx, meta.MultipartID, meta.FinalKey)
		if err != nil {
			return nil, err
		}
		status := &core.UploadStatus{ID: meta.ID, ExpiresAt: meta.ExpiresAt}
		for _, part := range parts {
			status.Uploaded = append(status.Uploaded, part.Index)
			status.Received += part.Size
		}
		sort.Ints(status.Uploaded)
		return status, nil
	}
	entries, err := m.fs.ReadDir(m.sessionDir(meta.ID))
	if err != nil {
		return nil, err
	}
	status := &core.UploadStatus{ID: meta.ID, ExpiresAt: meta.ExpiresAt}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".part") || entry.Name() == "final.part" {
			continue
		}
		index, err := strconv.Atoi(strings.TrimSuffix(entry.Name(), ".part"))
		if err != nil || index < 0 || index >= meta.TotalChunks {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		status.Uploaded = append(status.Uploaded, index)
		status.Received += info.Size()
	}
	sort.Ints(status.Uploaded)
	return status, nil
}

func (m *Manager) Complete(ctx context.Context, id string) (*core.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	meta, err := m.loadMeta(id)
	if err != nil {
		return nil, err
	}
	if m.expired(meta) {
		return nil, core.ErrUploadExpired
	}
	status, err := m.Status(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(status.Uploaded) != meta.TotalChunks || status.Received != meta.TotalSize {
		return nil, core.ErrUploadIncomplete
	}

	if meta.Native {
		parts, err := m.native.ListParts(ctx, meta.MultipartID, meta.FinalKey)
		if err != nil {
			return nil, err
		}
		info, err := m.native.CompleteMultipart(ctx, meta.MultipartID, meta.FinalKey, parts)
		if err != nil {
			return nil, err
		}
		if meta.SHA256 != "" {
			actual, err := m.hashObject(ctx, meta.FinalKey)
			if err != nil {
				return nil, err
			}
			if !strings.EqualFold(meta.SHA256, actual) {
				if removeErr := m.fs.Remove(meta.FinalKey); removeErr != nil {
					return nil, fmt.Errorf("%w: remove object: %v", core.ErrChunkMismatch, removeErr)
				}
				return nil, core.ErrChunkMismatch
			}
		}
		info.Metadata = map[string]string{"original_name": meta.Filename}
		for k, v := range meta.Metadata {
			info.Metadata[k] = v
		}
		_ = m.fs.RemoveAll(m.sessionDir(meta.ID))
		return info, nil
	}

	finalTemp := path.Join(m.sessionDir(meta.ID), "final.part")
	out, err := m.fs.Create(finalTemp)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = out.Discard()
			_ = m.fs.Remove(finalTemp)
		}
	}()

	hash := sha256.New()
	for index := 0; index < meta.TotalChunks; index++ {
		part, err := m.fs.Open(m.partPath(meta.ID, index))
		if err != nil {
			return nil, err
		}
		_, copyErr := io.Copy(io.MultiWriter(out, hash), part)
		closeErr := part.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
	}
	if err := out.Close(); err != nil {
		return nil, err
	}
	actualHash := hex.EncodeToString(hash.Sum(nil))
	if meta.SHA256 != "" && !strings.EqualFold(meta.SHA256, actualHash) {
		return nil, core.ErrChunkMismatch
	}

	name, err := renderName(meta.Naming, namingData{
		Filename: meta.Filename,
		Ext:      strings.TrimPrefix(strings.ToLower(path.Ext(meta.Filename)), "."),
		Hash:     actualHash,
		Timezone: m.defaults.Timezone,
	})
	if err != nil {
		return nil, err
	}
	if !isValidPath(name) || !isValidPath(meta.Dir) {
		return nil, core.ErrInvalidPath
	}
	finalPath := path.Join(meta.Dir, name)
	if !isValidPath(finalPath) {
		return nil, core.ErrInvalidPath
	}
	if !meta.Overwrite {
		if ok, err := m.fs.Exists(finalPath); err != nil {
			return nil, err
		} else if ok {
			return nil, core.ErrExist
		}
	} else {
		_ = m.fs.Remove(finalPath)
	}
	if err := m.fs.MkdirAll(path.Dir(finalPath), 0o755); err != nil {
		return nil, err
	}
	if err := m.fs.Rename(finalTemp, finalPath); err != nil {
		return nil, err
	}
	cleanup = false
	info, err := m.fs.Stat(finalPath)
	if err != nil {
		return nil, err
	}
	info.Metadata = map[string]string{"original_name": meta.Filename}
	for k, v := range meta.Metadata {
		info.Metadata[k] = v
	}
	_ = m.fs.RemoveAll(m.sessionDir(meta.ID))
	return info, nil
}

func (m *Manager) Abort(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	meta, err := m.loadMeta(id)
	if err != nil {
		return err
	}
	if meta.Native {
		if err := m.native.AbortMultipart(ctx, meta.MultipartID, meta.FinalKey); err != nil {
			return err
		}
	}
	return m.fs.RemoveAll(m.sessionDir(meta.ID))
}

// Cleanup 删除过期会话，返回清理数量。
func (m *Manager) Cleanup(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	entries, err := m.fs.ReadDir(m.cfg.TempDir)
	if err != nil {
		if errorsIsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	removed := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		meta, err := m.loadMeta(entry.Name())
		if err != nil {
			continue
		}
		if m.expired(meta) {
			if meta.Native {
				if err := m.native.AbortMultipart(ctx, meta.MultipartID, meta.FinalKey); err != nil &&
					!errorsIsNotExist(err) {
					return removed, err
				}
			}
			if err := m.fs.RemoveAll(m.sessionDir(meta.ID)); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}

func (m *Manager) hashObject(ctx context.Context, key string) (string, error) {
	file, err := m.fs.Open(key)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (m *Manager) loadMeta(id string) (sessionMeta, error) {
	if _, err := uuid.Parse(id); err != nil {
		return sessionMeta{}, core.ErrUploadNotFound
	}
	var meta sessionMeta
	data, err := m.fs.ReadFile(m.metaPath(id))
	if err != nil {
		if errorsIsNotExist(err) {
			return sessionMeta{}, core.ErrUploadNotFound
		}
		return sessionMeta{}, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return sessionMeta{}, err
	}
	return meta, nil
}

func (m *Manager) saveMeta(meta sessionMeta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	if err := m.fs.MkdirAll(m.sessionDir(meta.ID), 0o755); err != nil {
		return err
	}
	_, err = m.fs.Put(m.metaPath(meta.ID), bytes.NewReader(data),
		core.WithOverwrite(),
		core.WithContentType("application/json"),
	)
	return err
}

func (m *Manager) expired(meta sessionMeta) bool {
	return m.now().After(meta.ExpiresAt)
}

func (m *Manager) sessionDir(id string) string {
	return path.Join(m.cfg.TempDir, id)
}

func (m *Manager) metaPath(id string) string {
	return path.Join(m.sessionDir(id), "meta.json")
}

func (m *Manager) partPath(id string, index int) string {
	return path.Join(m.sessionDir(id), fmt.Sprintf("%06d.part", index))
}

func errorsIsNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, core.ErrNotExist)
}

var _ core.UploadManager = (*Manager)(nil)
