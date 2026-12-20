// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 阿里云 OSS 原生驱动
// +----------------------------------------------------------------------

package oss

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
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

func init() {
	core.RegisterFileSystem("oss", New)
}

type config struct {
	Endpoint        string `json:"endpoint"`
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Prefix          string `json:"prefix"`
	PublicBaseURL   string `json:"public_base_url"`
	ForcePathStyle  bool   `json:"force_path_style"`
	Insecure        bool   `json:"insecure"`
	MaxBufferedPut  int64  `json:"max_buffered_put"`
	Timeout         string `json:"timeout"`
	MaxRetries      int    `json:"max_retries"`
	RetryBackoff    string `json:"retry_backoff"`
}

// OSS 阿里云 OSS 文件系统。
type OSS struct {
	endpoint       *url.URL
	bucket         string
	accessKeyID    string
	accessSecret   string
	prefix         string
	publicBaseURL  string
	pathStyle      bool
	maxBufferedPut int64
	maxRetries     int
	retryBackoff   time.Duration
	client         *http.Client
	stats          fsstats.Counters
}

func (o *OSS) FileSystemStats() core.FileSystemStats { return o.stats.Snapshot() }

// New 创建 OSS 文件系统。
func New(raw map[string]any) (core.FileSystem, error) {
	var cfg config
	if raw != nil {
		if err := maps.Map2Struct(raw, &cfg); err != nil {
			return nil, fmt.Errorf("filesystem oss: config: %w", err)
		}
	}
	if cfg.Bucket == "" || cfg.Endpoint == "" {
		return nil, fmt.Errorf("filesystem oss: endpoint and bucket are required")
	}
	endpoint, err := url.Parse(cfg.Endpoint)
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return nil, fmt.Errorf("filesystem oss: invalid endpoint %q", cfg.Endpoint)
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
		return nil, fmt.Errorf("filesystem oss: invalid timeout %q", cfg.Timeout)
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RetryBackoff == "" {
		cfg.RetryBackoff = "200ms"
	}
	backoff, err := time.ParseDuration(cfg.RetryBackoff)
	if err != nil || backoff <= 0 {
		return nil, fmt.Errorf("filesystem oss: invalid retry_backoff %q", cfg.RetryBackoff)
	}
	prefix := strings.Trim(cfg.Prefix, "/")
	if prefix != "" {
		prefix = path.Clean(prefix)
		if prefix == "." || prefix == ".." || strings.HasPrefix(prefix, "../") {
			return nil, fmt.Errorf("filesystem oss: invalid prefix %q", cfg.Prefix)
		}
	}
	return &OSS{
		endpoint:       endpoint,
		bucket:         cfg.Bucket,
		accessKeyID:    cfg.AccessKeyID,
		accessSecret:   cfg.AccessKeySecret,
		prefix:         prefix,
		publicBaseURL:  strings.TrimRight(cfg.PublicBaseURL, "/"),
		pathStyle:      cfg.ForcePathStyle,
		maxBufferedPut: cfg.MaxBufferedPut,
		maxRetries:     cfg.MaxRetries,
		retryBackoff:   backoff,
		client:         &http.Client{Timeout: timeout},
	}, nil
}

func (o *OSS) Open(name string) (core.File, error) {
	start := time.Now()
	defer func() { o.stats.Duration("open", time.Since(start).Seconds()) }()
	body, info, err := o.get(context.Background(), name)
	o.stats.Open(err)
	if err != nil {
		return nil, err
	}
	return &ossReader{body: body, info: info}, nil
}

func (o *OSS) Create(name string) (core.File, error) {
	if _, err := o.key(name); err != nil {
		return nil, err
	}
	return &ossWriter{fs: o, logical: name, maxBuffer: o.maxBufferedPut}, nil
}

func (o *OSS) ReadFile(name string) (data []byte, err error) {
	start := time.Now()
	defer func() { o.stats.Duration("read", time.Since(start).Seconds()) }()
	body, _, err := o.get(context.Background(), name)
	if err != nil {
		o.stats.Read(0, err)
		return nil, err
	}
	defer body.Close()
	data, err = io.ReadAll(body)
	o.stats.Read(len(data), err)
	return data, err
}

func (o *OSS) WriteFile(name string, data []byte, perm fs.FileMode) error {
	_, err := o.Put(name, bytes.NewReader(data), core.WithOverwrite())
	return err
}

func (o *OSS) Put(name string, reader io.Reader, opts ...core.PutOption) (info *core.FileInfo, err error) {
	start := time.Now()
	defer func() { o.stats.Duration("write", time.Since(start).Seconds()) }()
	defer func() {
		size := int64(0)
		if info != nil {
			size = info.Size
		}
		o.stats.Write(size, err)
	}()
	options := &core.PutOptions{Perm: 0o644}
	for _, opt := range opts {
		opt(options)
	}
	body, err := readLimited(reader, o.maxBufferedPut)
	if err != nil {
		return nil, err
	}
	key, err := o.key(name)
	if err != nil {
		return nil, err
	}
	if !options.Overwrite {
		if exists, err := o.Exists(name); err != nil {
			return nil, err
		} else if exists {
			return nil, core.ErrExist
		}
	}
	headers := make(http.Header)
	headers.Set("Content-Type", options.ContentType)
	for k, v := range options.Metadata {
		headers.Set("x-oss-meta-"+strings.ToLower(k), v)
	}
	if err := o.do(context.Background(), http.MethodPut, key, nil, headers, body); err != nil {
		return nil, err
	}
	return o.Stat(name)
}

func (o *OSS) Stat(name string) (*core.FileInfo, error) {
	start := time.Now()
	defer func() { o.stats.Duration("stat", time.Since(start).Seconds()) }()
	info, err := o.stat(name)
	o.stats.Stat(err)
	return info, err
}

func (o *OSS) stat(name string) (*core.FileInfo, error) {
	key, err := o.key(name)
	if err != nil {
		return nil, err
	}
	response, err := o.request(context.Background(), http.MethodHead, key, nil, nil, nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := o.responseError(response); err != nil {
		return nil, err
	}
	return o.info(name, response.Header), nil
}

func (o *OSS) Exists(name string) (bool, error) {
	_, err := o.Stat(name)
	if err == nil {
		return true, nil
	}
	if errorsIsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (o *OSS) Remove(name string) (err error) {
	start := time.Now()
	defer func() { o.stats.Duration("remove", time.Since(start).Seconds()) }()
	defer func() { o.stats.Remove(err) }()
	key, err := o.key(name)
	if err != nil {
		return err
	}
	response, err := o.request(context.Background(), http.MethodDelete, key, nil, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return o.responseError(response)
}

func (o *OSS) RemoveAll(name string) error {
	key, err := o.key(name)
	if err != nil {
		return err
	}
	keys, err := o.listKeys(context.Background(), key)
	if err != nil {
		return err
	}
	for _, item := range keys {
		if err := o.removeKey(item); err != nil {
			return err
		}
	}
	if len(keys) == 0 {
		if err := o.Remove(name); err != nil && !errorsIsNotExist(err) {
			return err
		}
	}
	return nil
}

func (o *OSS) Rename(oldName, newName string) error {
	if err := o.Copy(oldName, newName); err != nil {
		return err
	}
	return o.Remove(oldName)
}

func (o *OSS) Copy(src, dst string) error {
	srcKey, err := o.key(src)
	if err != nil {
		return err
	}
	dstKey, err := o.key(dst)
	if err != nil {
		return err
	}
	headers := make(http.Header)
	headers.Set("x-oss-copy-source", "/"+o.bucket+"/"+ossEncodePath(srcKey))
	return o.do(context.Background(), http.MethodPut, dstKey, nil, headers, nil)
}

func (o *OSS) MkdirAll(name string, perm fs.FileMode) error {
	_, err := o.key(name)
	return err
}

func (o *OSS) ReadDir(name string) (entries []fs.DirEntry, err error) {
	start := time.Now()
	defer func() { o.stats.Duration("list", time.Since(start).Seconds()) }()
	defer func() { o.stats.List(err) }()
	key, err := o.key(name)
	if err != nil {
		return nil, err
	}
	prefix := key
	if prefix != "" {
		prefix += "/"
	}
	result, err := o.list(context.Background(), prefix, "/")
	if err != nil {
		return nil, err
	}
	entries = make([]fs.DirEntry, 0, len(result.Contents)+len(result.CommonPrefixes))
	for _, item := range result.Contents {
		if item.Key == prefix {
			continue
		}
		entries = append(entries, &dirEntry{
			name: path.Base(item.Key),
			info: &core.FileInfo{
				Path:    strings.TrimPrefix(item.Key, o.prefix+"/"),
				Name:    path.Base(item.Key),
				Size:    item.Size,
				ModTime: parseTime(item.LastModified),
				ETag:    strings.Trim(item.ETag, `"`),
			},
		})
	}
	for _, item := range result.CommonPrefixes {
		entries = append(entries, &dirEntry{
			name:  path.Base(strings.TrimSuffix(item.Prefix, "/")),
			isDir: true,
			info: &core.FileInfo{
				Path:  strings.TrimPrefix(strings.TrimSuffix(item.Prefix, "/"), o.prefix+"/"),
				Name:  path.Base(strings.TrimSuffix(item.Prefix, "/")),
				IsDir: true,
			},
		})
	}
	return entries, nil
}

func (o *OSS) Walk(root string, fn fs.WalkDirFunc) error {
	key, err := o.key(root)
	if err != nil {
		return err
	}
	prefix := key
	if prefix != "" {
		prefix += "/"
	}
	result, err := o.list(context.Background(), prefix, "")
	if err != nil {
		return err
	}
	for _, item := range result.Contents {
		logical := strings.TrimPrefix(item.Key, o.prefix+"/")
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

func (o *OSS) URL(name string) (string, error) {
	key, err := o.key(name)
	if err != nil {
		return "", err
	}
	if o.publicBaseURL != "" {
		return o.publicBaseURL + "/" + ossEncodePath(key), nil
	}
	return o.objectURL(key).String(), nil
}

func (o *OSS) TemporaryURL(name string, ttl time.Duration) (string, error) {
	key, err := o.key(name)
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		ttl = time.Hour
	}
	expires := time.Now().Add(ttl).Unix()
	stringToSign := "GET\n\n\n" + strconv.FormatInt(expires, 10) + "\n" + o.canonicalResource(key, nil)
	mac := hmac.New(sha1.New, []byte(o.accessSecret))
	_, _ = mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	u := o.objectURL(key)
	query := u.Query()
	query.Set("OSSAccessKeyId", o.accessKeyID)
	query.Set("Expires", strconv.FormatInt(expires, 10))
	query.Set("Signature", signature)
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func (o *OSS) get(ctx context.Context, name string) (io.ReadCloser, *core.FileInfo, error) {
	key, err := o.key(name)
	if err != nil {
		return nil, nil, err
	}
	response, err := o.request(ctx, http.MethodGet, key, nil, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	if err := o.responseError(response); err != nil {
		response.Body.Close()
		return nil, nil, err
	}
	return response.Body, o.info(name, response.Header), nil
}

func (o *OSS) key(name string) (string, error) {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return "", core.ErrInvalidPath
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", core.ErrInvalidPath
	}
	if clean == "." {
		return o.prefix, nil
	}
	if o.prefix == "" {
		return clean, nil
	}
	return path.Join(o.prefix, clean), nil
}

func (o *OSS) objectURL(key string) *url.URL {
	u := *o.endpoint
	if o.pathStyle {
		u.Path = path.Join(u.Path, o.bucket, key)
	} else {
		u.Host = o.bucket + "." + u.Host
		u.Path = path.Join(u.Path, key)
	}
	return &u
}

func (o *OSS) do(ctx context.Context, method, key string, query url.Values, headers http.Header, body []byte) error {
	response, err := o.request(ctx, method, key, query, headers, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return o.responseError(response)
}

func (o *OSS) request(ctx context.Context, method, key string, query url.Values, headers http.Header, body []byte) (*http.Response, error) {
	u := o.objectURL(key)
	if query != nil {
		u.RawQuery = query.Encode()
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
	request.Header.Set("Date", now.Format(http.TimeFormat))
	contentType := request.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
		request.Header.Set("Content-Type", contentType)
	}
	canonicalHeaders := canonicalOSSHeaders(request.Header)
	resource := o.canonicalResource(key, query)
	stringToSign := method + "\n" + request.Header.Get("Content-MD5") + "\n" +
		contentType + "\n" + request.Header.Get("Date") + "\n" + canonicalHeaders + resource
	mac := hmac.New(sha1.New, []byte(o.accessSecret))
	_, _ = mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	request.Header.Set("Authorization", "OSS "+o.accessKeyID+":"+signature)
	return o.doWithRetry(request, body)
}

func (o *OSS) doWithRetry(request *http.Request, body []byte) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		attemptRequest := request.Clone(request.Context())
		if body != nil {
			attemptRequest.Body = io.NopCloser(bytes.NewReader(body))
			attemptRequest.ContentLength = int64(len(body))
		}
		response, err := o.client.Do(attemptRequest)
		if err == nil && !retryableStatus(response.StatusCode) {
			return response, nil
		}
		if attempt >= o.maxRetries || !retryableMethod(request.Method) || request.Context().Err() != nil {
			return response, err
		}
		if response != nil {
			response.Body.Close()
		}
		wait := o.retryBackoff << attempt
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

func (o *OSS) canonicalResource(key string, query url.Values) string {
	resource := "/" + o.bucket + "/" + key
	if query == nil {
		return resource
	}
	keys := make([]string, 0, len(query))
	for name := range query {
		if isOSSSubresource(name) {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return resource
	}
	var parts []string
	for _, name := range keys {
		values := query[name]
		if len(values) == 0 || (len(values) == 1 && values[0] == "") {
			parts = append(parts, name)
			continue
		}
		for _, value := range values {
			parts = append(parts, name+"="+value)
		}
	}
	return resource + "?" + strings.Join(parts, "&")
}

func isOSSSubresource(name string) bool {
	switch name {
	case "acl", "uploads", "uploadId", "partNumber", "delete", "location", "cors",
		"logging", "lifecycle", "website", "referer", "symlink", "restore",
		"objectMeta", "append", "position", "security-token", "callback", "callback-var", "x-oss-process":
		return true
	}
	return strings.HasPrefix(name, "response-")
}

func (o *OSS) responseError(response *http.Response) error {
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	switch response.StatusCode {
	case http.StatusNotFound:
		return fs.ErrNotExist
	case http.StatusForbidden:
		return fs.ErrPermission
	}
	return fmt.Errorf("filesystem oss: %s", response.Status)
}

func (o *OSS) info(name string, header http.Header) *core.FileInfo {
	size, _ := strconv.ParseInt(header.Get("Content-Length"), 10, 64)
	metadata := make(map[string]string)
	for key, values := range header {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "x-oss-meta-") && len(values) > 0 {
			metadata[strings.TrimPrefix(lower, "x-oss-meta-")] = values[0]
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
	IsTruncated bool   `xml:"IsTruncated"`
	NextMarker  string `xml:"NextMarker"`
}

func (o *OSS) list(ctx context.Context, prefix, delimiter string) (*listResult, error) {
	var result listResult
	marker := ""
	for {
		query := url.Values{"prefix": {prefix}}
		if delimiter != "" {
			query.Set("delimiter", delimiter)
		}
		if marker != "" {
			query.Set("marker", marker)
		}
		response, err := o.request(ctx, http.MethodGet, "", query, nil, nil)
		if err != nil {
			return nil, err
		}
		if err := o.responseError(response); err != nil {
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
		if !page.IsTruncated || page.NextMarker == "" {
			break
		}
		marker = page.NextMarker
	}
	return &result, nil
}

func (o *OSS) listKeys(ctx context.Context, prefix string) ([]string, error) {
	result, err := o.list(ctx, strings.TrimSuffix(prefix, "/")+"/", "")
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(result.Contents))
	for _, item := range result.Contents {
		keys = append(keys, item.Key)
	}
	return keys, nil
}

func (o *OSS) removeKey(key string) error {
	response, err := o.request(context.Background(), http.MethodDelete, key, nil, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return o.responseError(response)
}

// InitMultipart 初始化 OSS 原生分片。
func (o *OSS) InitMultipart(ctx context.Context, key string) (string, error) {
	objectKey, err := o.key(key)
	if err != nil {
		return "", err
	}
	response, err := o.request(ctx, http.MethodPost, objectKey, url.Values{"uploads": {""}}, nil, nil)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if err := o.responseError(response); err != nil {
		return "", err
	}
	var result struct {
		UploadID string `xml:"UploadId"`
	}
	if err := xml.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.UploadID == "" {
		return "", fmt.Errorf("filesystem oss: empty multipart upload id")
	}
	return result.UploadID, nil
}

// PutPart 上传 OSS 原生分片。
func (o *OSS) PutPart(ctx context.Context, uploadID, key string, index int, reader io.Reader, size int64) (string, error) {
	objectKey, err := o.key(key)
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	if size > 0 && int64(len(body)) != size {
		return "", fmt.Errorf("filesystem oss: part %d size %d, want %d", index, len(body), size)
	}
	query := url.Values{"partNumber": {strconv.Itoa(index + 1)}, "uploadId": {uploadID}}
	response, err := o.request(ctx, http.MethodPut, objectKey, query, nil, body)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if err := o.responseError(response); err != nil {
		return "", err
	}
	return strings.Trim(response.Header.Get("ETag"), `"`), nil
}

// ListParts 列出 OSS 原生分片。
func (o *OSS) ListParts(ctx context.Context, uploadID, key string) ([]core.MultipartPart, error) {
	objectKey, err := o.key(key)
	if err != nil {
		return nil, err
	}
	response, err := o.request(ctx, http.MethodGet, objectKey, url.Values{"uploadId": {uploadID}}, nil, nil)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := o.responseError(response); err != nil {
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

// CompleteMultipart 完成 OSS 原生分片。
func (o *OSS) CompleteMultipart(ctx context.Context, uploadID, key string, parts []core.MultipartPart) (*core.FileInfo, error) {
	objectKey, err := o.key(key)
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
	response, err := o.request(ctx, http.MethodPost, objectKey, url.Values{"uploadId": {uploadID}}, nil, body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if err := o.responseError(response); err != nil {
		return nil, err
	}
	return o.Stat(key)
}

// AbortMultipart 取消 OSS 原生分片。
func (o *OSS) AbortMultipart(ctx context.Context, uploadID, key string) error {
	objectKey, err := o.key(key)
	if err != nil {
		return err
	}
	response, err := o.request(ctx, http.MethodDelete, objectKey, url.Values{"uploadId": {uploadID}}, nil, nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return o.responseError(response)
}

type ossReader struct {
	body   io.ReadCloser
	info   *core.FileInfo
	closed bool
}

func (r *ossReader) Read(p []byte) (int, error) { return r.body.Read(p) }
func (r *ossReader) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	return r.body.Close()
}
func (r *ossReader) Write([]byte) (int, error) { return 0, core.ErrUnsupported }
func (r *ossReader) Seek(int64, int) (int64, error) {
	return 0, core.ErrUnsupported
}
func (r *ossReader) Stat() (*core.FileInfo, error) { return r.info, nil }
func (r *ossReader) Discard() error                { return r.Close() }

type ossWriter struct {
	fs        *OSS
	logical   string
	buffer    bytes.Buffer
	maxBuffer int64
	closed    bool
}

func (w *ossWriter) Read([]byte) (int, error) { return 0, core.ErrUnsupported }
func (w *ossWriter) Write(p []byte) (int, error) {
	if w.maxBuffer > 0 && int64(w.buffer.Len()+len(p)) > w.maxBuffer {
		return 0, core.ErrTooLarge
	}
	return w.buffer.Write(p)
}
func (w *ossWriter) Seek(int64, int) (int64, error) {
	return 0, core.ErrUnsupported
}
func (w *ossWriter) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	_, err := w.fs.Put(w.logical, bytes.NewReader(w.buffer.Bytes()), core.WithOverwrite())
	return err
}
func (w *ossWriter) Discard() error { w.closed = true; return nil }
func (w *ossWriter) Stat() (*core.FileInfo, error) {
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

type dirInfo struct{ source *core.FileInfo }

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

func canonicalOSSHeaders(header http.Header) string {
	keys := make([]string, 0)
	for key := range header {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "x-oss-") {
			keys = append(keys, lower)
		}
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		builder.WriteString(key)
		builder.WriteString(":")
		builder.WriteString(strings.TrimSpace(header.Get(key)))
		builder.WriteString("\n")
	}
	return builder.String()
}

func ossEncodePath(value string) string {
	parts := strings.Split(value, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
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

var _ core.FileSystem = (*OSS)(nil)
var _ core.URLFileSystem = (*OSS)(nil)
var _ core.MultipartFileSystem = (*OSS)(nil)
