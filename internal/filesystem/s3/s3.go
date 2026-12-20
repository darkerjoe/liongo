// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: S3 兼容对象存储驱动
// +----------------------------------------------------------------------

package s3

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/fsstats"
	"github.com/darkerjoe/liongo/v8/internal/x/maps"
)

const emptyPayloadHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func init() {
	core.RegisterFileSystem("s3", New)
}

type config struct {
	Endpoint       string `json:"endpoint"`
	Region         string `json:"region"`
	Bucket         string `json:"bucket"`
	AccessKey      string `json:"access_key"`
	SecretKey      string `json:"secret_key"`
	SessionToken   string `json:"session_token"`
	Prefix         string `json:"prefix"`
	PublicBaseURL  string `json:"public_base_url"`
	ForcePathStyle bool   `json:"force_path_style"`
	Insecure       bool   `json:"insecure"`
	MaxBufferedPut int64  `json:"max_buffered_put"`
	Timeout        string `json:"timeout"`
	MaxRetries     int    `json:"max_retries"`
	RetryBackoff   string `json:"retry_backoff"`
}

// S3 S3 兼容对象存储。
type S3 struct {
	endpoint       *url.URL
	region         string
	bucket         string
	accessKey      string
	secretKey      string
	sessionToken   string
	prefix         string
	publicBaseURL  string
	pathStyle      bool
	maxBufferedPut int64
	maxRetries     int
	retryBackoff   time.Duration
	client         *http.Client
	stats          fsstats.Counters
}

func (s *S3) FileSystemStats() core.FileSystemStats { return s.stats.Snapshot() }

// New 创建 S3 文件系统。
func New(raw map[string]any) (core.FileSystem, error) {
	var cfg config
	if raw != nil {
		if err := maps.Map2Struct(raw, &cfg); err != nil {
			return nil, fmt.Errorf("filesystem s3: config: %w", err)
		}
	}
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("filesystem s3: bucket is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "https://s3." + cfg.Region + ".amazonaws.com"
	}
	endpoint, err := url.Parse(cfg.Endpoint)
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return nil, fmt.Errorf("filesystem s3: invalid endpoint %q", cfg.Endpoint)
	}
	if cfg.Insecure {
		endpoint.Scheme = "http"
	}
	if cfg.MaxBufferedPut <= 0 {
		cfg.MaxBufferedPut = 32 << 20
	}
	if cfg.Timeout == "" {
		cfg.Timeout = "5m"
	}
	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil || timeout <= 0 {
		return nil, fmt.Errorf("filesystem s3: invalid timeout %q", cfg.Timeout)
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RetryBackoff == "" {
		cfg.RetryBackoff = "200ms"
	}
	backoff, err := time.ParseDuration(cfg.RetryBackoff)
	if err != nil || backoff <= 0 {
		return nil, fmt.Errorf("filesystem s3: invalid retry_backoff %q", cfg.RetryBackoff)
	}
	prefix := strings.Trim(cfg.Prefix, "/")
	if prefix != "" {
		prefix = path.Clean(prefix)
		if prefix == "." || prefix == ".." || strings.HasPrefix(prefix, "../") {
			return nil, fmt.Errorf("filesystem s3: invalid prefix %q", cfg.Prefix)
		}
	}
	return &S3{
		endpoint:       endpoint,
		region:         cfg.Region,
		bucket:         cfg.Bucket,
		accessKey:      cfg.AccessKey,
		secretKey:      cfg.SecretKey,
		sessionToken:   cfg.SessionToken,
		prefix:         prefix,
		publicBaseURL:  strings.TrimRight(cfg.PublicBaseURL, "/"),
		pathStyle:      cfg.ForcePathStyle,
		maxBufferedPut: cfg.MaxBufferedPut,
		maxRetries:     cfg.MaxRetries,
		retryBackoff:   backoff,
		client:         &http.Client{Timeout: timeout},
	}, nil
}

// EnsureBucket 创建当前配置的 bucket；已存在视为成功。
func (s *S3) EnsureBucket(ctx context.Context) error {
	response, err := s.request(ctx, http.MethodPut, "", nil, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusOK || response.StatusCode == http.StatusNoContent || response.StatusCode == http.StatusConflict {
		return nil
	}
	return s.responseError(response)
}

func (s *S3) Open(name string) (core.File, error) {
	start := time.Now()
	defer func() { s.stats.Duration("open", time.Since(start).Seconds()) }()
	body, info, err := s.get(context.Background(), name)
	s.stats.Open(err)
	if err != nil {
		return nil, err
	}
	return &s3Reader{body: body, fs: s, logical: name, info: info}, nil
}

func (s *S3) Create(name string) (core.File, error) {
	if _, err := s.key(name); err != nil {
		return nil, err
	}
	return &s3Writer{fs: s, logical: name, maxBuffer: s.maxBufferedPut}, nil
}

func (s *S3) ReadFile(name string) (data []byte, err error) {
	start := time.Now()
	defer func() { s.stats.Duration("read", time.Since(start).Seconds()) }()
	body, _, err := s.get(context.Background(), name)
	if err != nil {
		s.stats.Read(0, err)
		return nil, err
	}
	defer body.Close()
	data, err = io.ReadAll(body)
	s.stats.Read(len(data), err)
	return data, err
}

func (s *S3) WriteFile(name string, data []byte, perm fs.FileMode) error {
	_, err := s.Put(name, bytes.NewReader(data), core.WithOverwrite(), core.WithPerm(perm))
	return err
}

func (s *S3) Put(name string, reader io.Reader, opts ...core.PutOption) (info *core.FileInfo, err error) {
	start := time.Now()
	defer func() { s.stats.Duration("write", time.Since(start).Seconds()) }()
	defer func() {
		size := int64(0)
		if info != nil {
			size = info.Size
		}
		s.stats.Write(size, err)
	}()
	options := &core.PutOptions{Perm: 0o644}
	for _, opt := range opts {
		opt(options)
	}
	body, err := readLimited(reader, s.maxBufferedPut)
	if err != nil {
		return nil, err
	}
	key, err := s.key(name)
	if err != nil {
		return nil, err
	}
	if !options.Overwrite {
		exists, err := s.Exists(name)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, core.ErrExist
		}
	}
	headers := make(http.Header)
	if options.ContentType != "" {
		headers.Set("Content-Type", options.ContentType)
	}
	for k, v := range options.Metadata {
		if k == "" || v == "" {
			continue
		}
		headers.Set("x-amz-meta-"+strings.ToLower(k), v)
	}
	if err := s.do(context.Background(), http.MethodPut, key, nil, headers, body); err != nil {
		return nil, err
	}
	return s.Stat(name)
}

func (s *S3) Stat(name string) (*core.FileInfo, error) {
	start := time.Now()
	defer func() { s.stats.Duration("stat", time.Since(start).Seconds()) }()
	info, err := s.stat(name)
	s.stats.Stat(err)
	return info, err
}

func (s *S3) stat(name string) (*core.FileInfo, error) {
	key, err := s.key(name)
	if err != nil {
		return nil, err
	}
	response, err := s.request(context.Background(), http.MethodHead, key, nil, nil, nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := s.responseError(response); err != nil {
		return nil, err
	}
	return s.info(name, response.Header), nil
}

func (s *S3) Exists(name string) (bool, error) {
	_, err := s.Stat(name)
	if err == nil {
		return true, nil
	}
	if errorsIsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (s *S3) Remove(name string) (err error) {
	start := time.Now()
	defer func() { s.stats.Duration("remove", time.Since(start).Seconds()) }()
	defer func() { s.stats.Remove(err) }()
	key, err := s.key(name)
	if err != nil {
		return err
	}
	response, err := s.request(context.Background(), http.MethodDelete, key, nil, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return s.responseError(response)
}

func (s *S3) RemoveAll(name string) error {
	key, err := s.key(name)
	if err != nil {
		return err
	}
	keys, err := s.listKeys(context.Background(), key)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := s.removeKey(key); err != nil {
			return err
		}
	}
	if len(keys) == 0 {
		if err := s.Remove(name); err != nil && !errorsIsNotExist(err) {
			return err
		}
	}
	return nil
}

// InitMultipart 初始化 S3 原生分片上传。
func (s *S3) InitMultipart(ctx context.Context, key string) (string, error) {
	objectKey, err := s.key(key)
	if err != nil {
		return "", err
	}
	response, err := s.request(ctx, http.MethodPost, objectKey, url.Values{"uploads": {""}}, nil, nil)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if err := s.responseError(response); err != nil {
		return "", err
	}
	var result struct {
		UploadID string `xml:"UploadId"`
	}
	if err := xml.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.UploadID == "" {
		return "", fmt.Errorf("filesystem s3: empty multipart upload id")
	}
	return result.UploadID, nil
}

// PutPart 上传一个 S3 原生分片。
func (s *S3) PutPart(ctx context.Context, uploadID, key string, index int, reader io.Reader, size int64) (string, error) {
	objectKey, err := s.key(key)
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	if size > 0 && int64(len(body)) != size {
		return "", fmt.Errorf("filesystem s3: part %d size %d, want %d", index, len(body), size)
	}
	query := url.Values{
		"partNumber": {strconv.Itoa(index + 1)},
		"uploadId":   {uploadID},
	}
	response, err := s.request(ctx, http.MethodPut, objectKey, query, nil, body)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if err := s.responseError(response); err != nil {
		return "", err
	}
	return strings.Trim(response.Header.Get("ETag"), `"`), nil
}

// ListParts 列出已上传的 S3 原生分片。
func (s *S3) ListParts(ctx context.Context, uploadID, key string) ([]core.MultipartPart, error) {
	objectKey, err := s.key(key)
	if err != nil {
		return nil, err
	}
	response, err := s.request(ctx, http.MethodGet, objectKey, url.Values{"uploadId": {uploadID}}, nil, nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := s.responseError(response); err != nil {
		return nil, err
	}
	var result struct {
		Parts []struct {
			PartNumber int    `xml:"PartNumber"`
			ETag       string `xml:"ETag"`
			Size       int64  `xml:"Size"`
		} `xml:"Part"`
	}
	if err := xml.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	parts := make([]core.MultipartPart, 0, len(result.Parts))
	for _, part := range result.Parts {
		parts = append(parts, core.MultipartPart{
			Index: part.PartNumber - 1,
			ETag:  strings.Trim(part.ETag, `"`),
			Size:  part.Size,
		})
	}
	return parts, nil
}

// CompleteMultipart 完成 S3 原生分片上传。
func (s *S3) CompleteMultipart(ctx context.Context, uploadID, key string, parts []core.MultipartPart) (*core.FileInfo, error) {
	objectKey, err := s.key(key)
	if err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, core.ErrUploadIncomplete
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
	type partXML struct {
		PartNumber int    `xml:"PartNumber"`
		ETag       string `xml:"ETag"`
	}
	payload := struct {
		XMLName xml.Name  `xml:"CompleteMultipartUpload"`
		Parts   []partXML `xml:"Part"`
	}{}
	for _, part := range parts {
		payload.Parts = append(payload.Parts, partXML{PartNumber: part.Index + 1, ETag: `"` + part.ETag + `"`})
	}
	body, err := xml.Marshal(payload)
	if err != nil {
		return nil, err
	}
	response, err := s.request(ctx, http.MethodPost, objectKey, url.Values{"uploadId": {uploadID}}, nil, body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := s.responseError(response); err != nil {
		return nil, err
	}
	return s.Stat(key)
}

// AbortMultipart 取消 S3 原生分片上传。
func (s *S3) AbortMultipart(ctx context.Context, uploadID, key string) error {
	objectKey, err := s.key(key)
	if err != nil {
		return err
	}
	response, err := s.request(ctx, http.MethodDelete, objectKey, url.Values{"uploadId": {uploadID}}, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return s.responseError(response)
}

func (s *S3) Rename(oldName, newName string) error {
	if err := s.Copy(oldName, newName); err != nil {
		return err
	}
	return s.Remove(oldName)
}

func (s *S3) Copy(src, dst string) error {
	srcKey, err := s.key(src)
	if err != nil {
		return err
	}
	dstKey, err := s.key(dst)
	if err != nil {
		return err
	}
	headers := make(http.Header)
	headers.Set("x-amz-copy-source", "/"+s.bucket+"/"+awsEncodePath(srcKey))
	return s.do(context.Background(), http.MethodPut, dstKey, nil, headers, nil)
}

func (s *S3) MkdirAll(name string, perm fs.FileMode) error {
	_, err := s.key(name)
	return err
}

func (s *S3) ReadDir(name string) (entries []fs.DirEntry, err error) {
	start := time.Now()
	defer func() { s.stats.Duration("list", time.Since(start).Seconds()) }()
	defer func() { s.stats.List(err) }()
	key, err := s.key(name)
	if err != nil {
		return nil, err
	}
	prefix := key
	if prefix != "" {
		prefix += "/"
	}
	result, err := s.list(context.Background(), prefix, "/")
	if err != nil {
		return nil, err
	}
	entries = make([]fs.DirEntry, 0, len(result.Contents)+len(result.CommonPrefixes))
	for _, item := range result.Contents {
		if item.Key == prefix {
			continue
		}
		entries = append(entries, &dirEntry{
			name:  path.Base(item.Key),
			isDir: false,
			info: &core.FileInfo{
				Path:        strings.TrimPrefix(item.Key, s.prefix+"/"),
				Name:        path.Base(item.Key),
				Size:        item.Size,
				ModTime:     parseTime(item.LastModified),
				ContentType: "application/octet-stream",
				ETag:        strings.Trim(item.ETag, `"`),
			},
		})
	}
	for _, item := range result.CommonPrefixes {
		entries = append(entries, &dirEntry{
			name:  path.Base(strings.TrimSuffix(item.Prefix, "/")),
			isDir: true,
			info: &core.FileInfo{
				Path:  strings.TrimPrefix(strings.TrimSuffix(item.Prefix, "/"), s.prefix+"/"),
				Name:  path.Base(strings.TrimSuffix(item.Prefix, "/")),
				IsDir: true,
			},
		})
	}
	return entries, nil
}

func (s *S3) Walk(root string, fn fs.WalkDirFunc) error {
	key, err := s.key(root)
	if err != nil {
		return err
	}
	prefix := key
	if prefix != "" {
		prefix += "/"
	}
	result, err := s.list(context.Background(), prefix, "")
	if err != nil {
		return err
	}
	for _, item := range result.Contents {
		logical := strings.TrimPrefix(item.Key, s.prefix+"/")
		entry := &dirEntry{
			name: path.Base(item.Key),
			info: &core.FileInfo{
				Path:    logical,
				Name:    path.Base(item.Key),
				Size:    item.Size,
				ModTime: parseTime(item.LastModified),
				ETag:    strings.Trim(item.ETag, `"`),
			},
		}
		if err := fn(logical, entry, nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *S3) URL(name string) (string, error) {
	key, err := s.key(name)
	if err != nil {
		return "", err
	}
	if s.publicBaseURL != "" {
		return s.publicBaseURL + "/" + awsEncodePath(key), nil
	}
	u := s.objectURL(key)
	return u.String(), nil
}

func (s *S3) TemporaryURL(name string, ttl time.Duration) (string, error) {
	key, err := s.key(name)
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		ttl = time.Hour
	}
	u := s.objectURL(key)
	query := u.Query()
	now := time.Now().UTC()
	date := now.Format("20060102")
	scope := date + "/" + s.region + "/s3/aws4_request"
	query.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	query.Set("X-Amz-Credential", s.accessKey+"/"+scope)
	query.Set("X-Amz-Date", now.Format("20060102T150405Z"))
	query.Set("X-Amz-Expires", strconv.Itoa(int(ttl.Seconds())))
	query.Set("X-Amz-SignedHeaders", "host")
	if s.sessionToken != "" {
		query.Set("X-Amz-Security-Token", s.sessionToken)
	}
	canonicalQuery := canonicalQueryString(query)
	canonicalRequest := strings.Join([]string{
		http.MethodGet,
		awsEncodePath(u.Path),
		canonicalQuery,
		"host:" + u.Host + "\n",
		"host",
		"UNSIGNED-PAYLOAD",
	}, "\n")
	signature := s.signature(date, scope, canonicalRequest, query.Get("X-Amz-Date"))
	query.Set("X-Amz-Signature", signature)
	u.RawQuery = canonicalQueryString(query)
	return u.String(), nil
}

func (s *S3) get(ctx context.Context, name string) (io.ReadCloser, *core.FileInfo, error) {
	key, err := s.key(name)
	if err != nil {
		return nil, nil, err
	}
	response, err := s.request(ctx, http.MethodGet, key, nil, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	if err := s.responseError(response); err != nil {
		response.Body.Close()
		return nil, nil, err
	}
	return response.Body, s.info(name, response.Header), nil
}

func (s *S3) key(name string) (string, error) {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return "", core.ErrInvalidPath
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", core.ErrInvalidPath
	}
	if clean == "." {
		return s.prefix, nil
	}
	if s.prefix == "" {
		return clean, nil
	}
	return path.Join(s.prefix, clean), nil
}

func (s *S3) objectURL(key string) *url.URL {
	u := *s.endpoint
	if s.pathStyle {
		u.Path = path.Join(u.Path, s.bucket, key)
	} else {
		u.Host = s.bucket + "." + u.Host
		u.Path = path.Join(u.Path, key)
	}
	if !strings.HasPrefix(u.Path, "/") {
		u.Path = "/" + u.Path
	}
	return &u
}

func (s *S3) do(ctx context.Context, method, key string, query url.Values, headers http.Header, body []byte) error {
	response, err := s.request(ctx, method, key, query, headers, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return s.responseError(response)
}

func (s *S3) request(ctx context.Context, method, key string, query url.Values, headers http.Header, body []byte) (*http.Response, error) {
	u := s.objectURL(key)
	if query != nil {
		u.RawQuery = canonicalQueryString(query)
	}
	payloadHash := emptyPayloadHash
	if body != nil {
		sum := sha256.Sum256(body)
		payloadHash = hex.EncodeToString(sum[:])
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, err
	}
	if headers != nil {
		for k, values := range headers {
			for _, value := range values {
				request.Header.Add(k, value)
			}
		}
	}
	now := time.Now().UTC()
	request.Header.Set("x-amz-date", now.Format("20060102T150405Z"))
	request.Header.Set("x-amz-content-sha256", payloadHash)
	if s.sessionToken != "" {
		request.Header.Set("x-amz-security-token", s.sessionToken)
	}
	signed := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	canonicalHeaders := "host:" + u.Host + "\n" +
		"x-amz-content-sha256:" + payloadHash + "\n" +
		"x-amz-date:" + request.Header.Get("x-amz-date") + "\n"
	if s.sessionToken != "" {
		signed = append(signed, "x-amz-security-token")
		canonicalHeaders += "x-amz-security-token:" + s.sessionToken + "\n"
	}
	sort.Strings(signed)
	canonicalRequest := strings.Join([]string{
		method,
		awsEncodePath(u.Path),
		u.RawQuery,
		canonicalHeaders,
		strings.Join(signed, ";"),
		payloadHash,
	}, "\n")
	date := now.Format("20060102")
	scope := date + "/" + s.region + "/s3/aws4_request"
	signature := s.signature(date, scope, canonicalRequest, request.Header.Get("x-amz-date"))
	request.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.accessKey+"/"+scope+
		", SignedHeaders="+strings.Join(signed, ";")+", Signature="+signature)
	return s.doWithRetry(request, body)
}

func (s *S3) doWithRetry(request *http.Request, body []byte) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		attemptRequest := request.Clone(request.Context())
		if body != nil {
			attemptRequest.Body = io.NopCloser(bytes.NewReader(body))
			attemptRequest.ContentLength = int64(len(body))
		}
		response, err := s.client.Do(attemptRequest)
		if err == nil && !retryableStatus(response.StatusCode) {
			return response, nil
		}
		if attempt >= s.maxRetries || !retryableMethod(request.Method) || request.Context().Err() != nil {
			return response, err
		}
		if response != nil {
			response.Body.Close()
		}
		wait := s.retryBackoff << attempt
		if wait > 5*time.Second {
			wait = 5 * time.Second
		}
		timer := time.NewTimer(wait)
		select {
		case <-request.Context().Done():
			timer.Stop()
			return nil, request.Context().Err()
		case <-timer.C:
		}
	}
}

func retryableMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete:
		return true
	}
	return false
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func (s *S3) signature(date, scope, canonicalRequest, amzDate string) string {
	hash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(hash[:])
	key := hmacSHA256([]byte("AWS4"+s.secretKey), date)
	key = hmacSHA256(key, s.region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	return hex.EncodeToString(hmacSHA256(key, stringToSign))
}

func (s *S3) responseError(response *http.Response) error {
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	switch response.StatusCode {
	case http.StatusNotFound:
		return fs.ErrNotExist
	case http.StatusForbidden:
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("%w: %s: %s", fs.ErrPermission, response.Status, strings.TrimSpace(string(body)))
	}
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	return fmt.Errorf("filesystem s3: %s: %s", response.Status, strings.TrimSpace(string(body)))
}

func (s *S3) info(name string, header http.Header) *core.FileInfo {
	size, _ := strconv.ParseInt(header.Get("Content-Length"), 10, 64)
	metadata := make(map[string]string)
	for key, values := range header {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "x-amz-meta-") && len(values) > 0 {
			metadata[strings.TrimPrefix(lower, "x-amz-meta-")] = values[0]
		}
	}
	return &core.FileInfo{
		Path:        name,
		Name:        path.Base(name),
		Size:        size,
		ModTime:     parseTime(header.Get("Last-Modified")),
		ContentType: header.Get("Content-Type"),
		ETag:        strings.Trim(header.Get("ETag"), `"`),
		Metadata:    metadata,
	}
}

type listResult struct {
	Contents []struct {
		Key          string `xml:"Key"`
		Size         int64  `xml:"Size"`
		LastModified string `xml:"LastModified"`
		ETag         string `xml:"ETag"`
	} `xml:"Contents"`
	CommonPrefixes []struct {
		Prefix string `xml:"Prefix"`
	} `xml:"CommonPrefixes"`
	IsTruncated           bool   `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
}

func (s *S3) list(ctx context.Context, prefix, delimiter string) (*listResult, error) {
	var result listResult
	token := ""
	for {
		query := url.Values{"list-type": {"2"}, "prefix": {prefix}}
		if delimiter != "" {
			query.Set("delimiter", delimiter)
		}
		if token != "" {
			query.Set("continuation-token", token)
		}
		response, err := s.request(ctx, http.MethodGet, "", query, nil, nil)
		if err != nil {
			return nil, err
		}
		if err := s.responseError(response); err != nil {
			response.Body.Close()
			return nil, err
		}
		var page listResult
		if err := xml.NewDecoder(response.Body).Decode(&page); err != nil {
			response.Body.Close()
			return nil, err
		}
		response.Body.Close()
		result.Contents = append(result.Contents, page.Contents...)
		result.CommonPrefixes = append(result.CommonPrefixes, page.CommonPrefixes...)
		if !page.IsTruncated || page.NextContinuationToken == "" {
			break
		}
		token = page.NextContinuationToken
	}
	return &result, nil
}

func (s *S3) listKeys(ctx context.Context, prefix string) ([]string, error) {
	listPrefix := strings.TrimSuffix(prefix, "/")
	if listPrefix != "" {
		listPrefix += "/"
	}
	result, err := s.list(ctx, listPrefix, "")
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(result.Contents))
	for _, item := range result.Contents {
		keys = append(keys, item.Key)
	}
	return keys, nil
}

func (s *S3) removeKey(key string) error {
	response, err := s.request(context.Background(), http.MethodDelete, key, nil, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return s.responseError(response)
}

type s3Reader struct {
	body    io.ReadCloser
	fs      *S3
	logical string
	info    *core.FileInfo
	closed  bool
}

func (r *s3Reader) Read(p []byte) (int, error) { return r.body.Read(p) }
func (r *s3Reader) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	return r.body.Close()
}
func (r *s3Reader) Write([]byte) (int, error) { return 0, core.ErrUnsupported }
func (r *s3Reader) Seek(int64, int) (int64, error) {
	return 0, core.ErrUnsupported
}
func (r *s3Reader) Stat() (*core.FileInfo, error) { return r.info, nil }
func (r *s3Reader) Discard() error                { return r.Close() }

type s3Writer struct {
	fs        *S3
	logical   string
	buffer    bytes.Buffer
	maxBuffer int64
	closed    bool
}

func (w *s3Writer) Read([]byte) (int, error) { return 0, core.ErrUnsupported }
func (w *s3Writer) Write(p []byte) (int, error) {
	if w.maxBuffer > 0 && int64(w.buffer.Len()+len(p)) > w.maxBuffer {
		return 0, core.ErrTooLarge
	}
	return w.buffer.Write(p)
}
func (w *s3Writer) Seek(int64, int) (int64, error) {
	return 0, core.ErrUnsupported
}
func (w *s3Writer) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	_, err := w.fs.Put(w.logical, bytes.NewReader(w.buffer.Bytes()), core.WithOverwrite())
	return err
}
func (w *s3Writer) Discard() error {
	w.closed = true
	return nil
}
func (w *s3Writer) Stat() (*core.FileInfo, error) {
	return &core.FileInfo{Path: w.logical, Name: path.Base(w.logical), Size: int64(w.buffer.Len())}, nil
}

type dirEntry struct {
	name  string
	isDir bool
	info  *core.FileInfo
}

func (e *dirEntry) Name() string               { return e.name }
func (e *dirEntry) IsDir() bool                { return e.isDir }
func (e *dirEntry) Type() fs.FileMode          { return e.info.Mode }
func (e *dirEntry) Info() (fs.FileInfo, error) { return dirInfo{source: e.info}, nil }

type dirInfo struct {
	source *core.FileInfo
}

func (i dirInfo) Name() string       { return i.source.Name }
func (i dirInfo) Size() int64        { return i.source.Size }
func (i dirInfo) Mode() fs.FileMode  { return i.source.Mode }
func (i dirInfo) ModTime() time.Time { return i.source.ModTime }
func (i dirInfo) IsDir() bool        { return i.source.IsDir }
func (i dirInfo) Sys() any           { return nil }

func parseTime(value string) time.Time {
	t, _ := http.ParseTime(value)
	return t
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(data))
	return h.Sum(nil)
}

func awsEncodePath(value string) string {
	if value == "" {
		return "/"
	}
	parts := strings.Split(value, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func canonicalQueryString(values url.Values) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var parts []string
	for _, key := range keys {
		items := append([]string(nil), values[key]...)
		sort.Strings(items)
		for _, value := range items {
			parts = append(parts, url.QueryEscape(key)+"="+url.QueryEscape(value))
		}
	}
	return strings.ReplaceAll(strings.Join(parts, "&"), "+", "%20")
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 {
		return io.ReadAll(reader)
	}
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, core.ErrTooLarge
	}
	return data, nil
}

func errorsIsNotExist(err error) bool {
	return core.IsNotExist(err)
}

var _ core.FileSystem = (*S3)(nil)
var _ core.URLFileSystem = (*S3)(nil)
var _ core.MultipartFileSystem = (*S3)(nil)
