// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 文件上传策略
// +----------------------------------------------------------------------

package upload

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/google/uuid"
)

// SaveUpload 将 multipart 文件保存到 FileSystem。
func SaveUpload(fs core.FileSystem, header *multipart.FileHeader, opts core.UploadOptions) (*core.FileInfo, error) {
	if fs == nil || header == nil {
		return nil, core.ErrInvalidPath
	}
	defaults := core.UploadDefaults{Dir: "uploads", Naming: "{date:2006/01/02}/{uuid}{ext}", MaxSize: 10 << 20}
	if provider, ok := fs.(core.UploadDefaultsProvider); ok {
		defaults = provider.UploadDefaults()
	}
	hardLimit := int64(0)
	if limiter, ok := fs.(core.UploadLimiter); ok {
		hardLimit = limiter.MaxUploadSize()
	}
	if opts.MaxSize <= 0 {
		opts.MaxSize = defaults.MaxSize
	}
	if hardLimit > 0 && opts.MaxSize > hardLimit {
		return nil, core.ErrTooLarge
	}
	if opts.MaxSize > 0 && header.Size > opts.MaxSize {
		return nil, core.ErrTooLarge
	}
	if opts.Dir == "" {
		opts.Dir = defaults.Dir
	}
	if opts.Naming == "" {
		opts.Naming = defaults.Naming
	}
	if opts.Perm == 0 {
		opts.Perm = 0o644
	}
	if len(opts.AllowedExt) == 0 {
		opts.AllowedExt = defaults.AllowedExt
	}
	if len(opts.AllowedMIME) == 0 {
		opts.AllowedMIME = defaults.AllowedMIME
	}
	opts.Overwrite = opts.Overwrite || defaults.Overwrite

	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("filesystem upload: open %q: %w", header.Filename, err)
	}
	defer file.Close()

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
	if len(opts.AllowedExt) > 0 && !containsFold(opts.AllowedExt, ext) {
		return nil, fmt.Errorf("filesystem upload: extension %q is not allowed", ext)
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	contentType := http.DetectContentType(head[:n])
	if len(opts.AllowedMIME) > 0 && !containsMIME(opts.AllowedMIME, contentType) {
		return nil, fmt.Errorf("filesystem upload: mime %q is not allowed", contentType)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	var contentHash string
	if strings.Contains(opts.Naming, "{hash") {
		contentHash, err = hashReader(file)
		if err != nil {
			return nil, err
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}

	name := opts.Name
	if name == "" {
		name, err = renderName(opts.Naming, namingData{
			Filename: header.Filename,
			Ext:      ext,
			Hash:     contentHash,
			Timezone: defaults.Timezone,
		})
		if err != nil {
			return nil, err
		}
	}
	if !isValidPath(name) || !isValidPath(opts.Dir) {
		return nil, core.ErrInvalidPath
	}
	name = path.Join(opts.Dir, name)
	if !isValidPath(name) {
		return nil, core.ErrInvalidPath
	}

	metadata := map[string]string{"original_name": header.Filename}
	reader := io.Reader(file)
	if opts.MaxSize > 0 {
		reader = io.LimitReader(file, opts.MaxSize+1)
	}
	info, err := fs.Put(name, reader,
		core.WithOverwriteIf(opts.Overwrite),
		core.WithPerm(opts.Perm),
		core.WithContentType(contentType),
		core.WithMetadata(metadata),
	)
	if err != nil {
		return nil, err
	}
	if opts.MaxSize > 0 && info.Size > opts.MaxSize {
		_ = fs.Remove(name)
		return nil, core.ErrTooLarge
	}
	info.Metadata = metadata
	return info, nil
}

type namingData struct {
	Filename string
	Ext      string
	Hash     string
	Timezone string
}

func renderName(template string, data namingData) (string, error) {
	if strings.Contains(template, "{original}") {
		return "", fmt.Errorf("filesystem upload: {original} cannot be used in path naming")
	}
	loc := time.Local
	if data.Timezone != "" && data.Timezone != "Local" {
		loaded, err := time.LoadLocation(data.Timezone)
		if err != nil {
			return "", fmt.Errorf("filesystem upload: timezone %q: %w", data.Timezone, err)
		}
		loc = loaded
	}
	now := time.Now().In(loc)
	ext := ""
	if data.Ext != "" {
		ext = "." + data.Ext
	}
	base := strings.TrimSuffix(filepath.Base(data.Filename), filepath.Ext(data.Filename))
	base = sanitizeName(base)
	value := template
	value = strings.ReplaceAll(value, "{uuid}", uuid.NewString())
	value = strings.ReplaceAll(value, "{timestamp}", fmt.Sprintf("%d", now.Unix()))
	value = strings.ReplaceAll(value, "{ext}", ext)
	value = strings.ReplaceAll(value, "{name}", base)
	value = replaceDate(value, now)
	value = replaceRand(value)
	if strings.Contains(value, "{hash") {
		hash := data.Hash
		if hash == "" {
			return "", fmt.Errorf("filesystem upload: hash unavailable")
		}
		value = replaceHash(value, hash)
	}
	if strings.Contains(value, "{") || strings.Contains(value, "}") {
		return "", fmt.Errorf("filesystem upload: unknown naming token in %q", template)
	}
	return value, nil
}

func replaceDate(value string, now time.Time) string {
	for {
		start := strings.Index(value, "{date:")
		if start < 0 {
			return value
		}
		end := strings.IndexByte(value[start:], '}')
		if end < 0 {
			return value
		}
		end += start
		layout := value[start+6 : end]
		value = value[:start] + now.Format(layout) + value[end+1:]
	}
}

func replaceRand(value string) string {
	for {
		start := strings.Index(value, "{rand:")
		if start < 0 {
			return value
		}
		end := strings.IndexByte(value[start:], '}')
		if end < 0 {
			return value
		}
		end += start
		var size int
		if _, err := fmt.Sscanf(value[start+6:end], "%d", &size); err != nil || size <= 0 || size > 64 {
			return value
		}
		buf := make([]byte, (size+1)/2)
		_, _ = rand.Read(buf)
		random := hex.EncodeToString(buf)[:size]
		value = value[:start] + random + value[end+1:]
	}
}

func replaceHash(value, hash string) string {
	for {
		start := strings.Index(value, "{hash")
		if start < 0 {
			return value
		}
		end := strings.IndexByte(value[start:], '}')
		if end < 0 {
			return value
		}
		end += start
		n := 32
		token := value[start : end+1]
		if strings.HasPrefix(token, "{hash:") {
			algo := strings.TrimSuffix(strings.TrimPrefix(token, "{hash:"), "}")
			if algo != "sha256" {
				return value
			}
		} else if token != "{hash}" {
			return value
		}
		if len(hash) < n {
			n = len(hash)
		}
		value = value[:start] + hash[:n] + value[end+1:]
	}
}

func hashReader(reader io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, reader); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sanitizeName(name string) string {
	name = filepath.Base(name)
	var b strings.Builder
	for _, r := range name {
		if r < 32 || r == '/' || r == '\\' {
			continue
		}
		b.WriteRune(r)
	}
	if b.Len() == 0 {
		return "file"
	}
	return b.String()
}

func containsFold(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func containsMIME(values []string, target string) bool {
	target = strings.TrimSpace(strings.SplitN(target, ";", 2)[0])
	for _, value := range values {
		value = strings.TrimSpace(strings.SplitN(value, ";", 2)[0])
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func isValidPath(name string) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	clean := path.Clean(name)
	if clean != name || clean == "." || strings.HasPrefix(clean, "../") {
		return false
	}
	return true
}
