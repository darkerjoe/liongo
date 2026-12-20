// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：integration_test.go
// +----------------------------------------------------------------------

package s3

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

func integrationFS(t *testing.T) core.FileSystem {
	t.Helper()
	endpoint := os.Getenv("LIONGO_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("LIONGO_S3_ENDPOINT is not set")
	}
	fs, err := New(map[string]any{
		"endpoint":         endpoint,
		"region":           envOr("LIONGO_S3_REGION", "us-east-1"),
		"bucket":           envOr("LIONGO_S3_BUCKET", "liongo-test"),
		"access_key":       envOr("LIONGO_S3_ACCESS_KEY", "minio"),
		"secret_key":       envOr("LIONGO_S3_SECRET_KEY", "minio123"),
		"force_path_style": true,
		"prefix":           "integration",
	})
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func TestS3IntegrationCRUDAndMultipart(t *testing.T) {
	fs := integrationFS(t)
	if err := fs.(*S3).EnsureBucket(context.Background()); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("run-%d.txt", time.Now().UnixNano())
	if err := fs.WriteFile(key, []byte("integration"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer fs.Remove(key)
	data, err := fs.ReadFile(key)
	if err != nil || string(data) != "integration" {
		t.Fatalf("data = %q, err = %v", data, err)
	}
	if info, err := fs.Stat(key); err != nil || info.Size != 11 {
		t.Fatalf("info = %+v, err = %v", info, err)
	}
	entries, err := fs.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range entries {
		if entry.Name() == key {
			found = true
		}
	}
	if !found {
		t.Fatalf("ReadDir did not find %s", key)
	}

	native := fs.(core.MultipartFileSystem)
	uploadID, err := native.InitMultipart(context.Background(), key+".multipart")
	if err != nil {
		t.Fatal(err)
	}
	firstPart := bytes.Repeat([]byte("a"), 5<<20)
	lastPart := []byte("world")
	if _, err := native.PutPart(context.Background(), uploadID, key+".multipart", 0, bytes.NewReader(firstPart), int64(len(firstPart))); err != nil {
		t.Fatal(err)
	}
	if _, err := native.PutPart(context.Background(), uploadID, key+".multipart", 1, bytes.NewReader(lastPart), int64(len(lastPart))); err != nil {
		t.Fatal(err)
	}
	parts, err := native.ListParts(context.Background(), uploadID, key+".multipart")
	if err != nil || len(parts) != 2 {
		t.Fatalf("parts = %v, err = %v", parts, err)
	}
	if _, err := native.CompleteMultipart(context.Background(), uploadID, key+".multipart", parts); err != nil {
		t.Fatal(err)
	}
	defer fs.Remove(key + ".multipart")
	multipartData, err := fs.ReadFile(key + ".multipart")
	if err != nil || len(multipartData) != len(firstPart)+len(lastPart) {
		t.Fatalf("multipart size = %d, err = %v", len(multipartData), err)
	}
}

func TestS3IntegrationPresignedURL(t *testing.T) {
	fs := integrationFS(t)
	if err := fs.(*S3).EnsureBucket(context.Background()); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("presign-%d.txt", time.Now().UnixNano())
	if err := fs.WriteFile(key, []byte("presigned"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer fs.Remove(key)
	urlFS := fs.(core.URLFileSystem)
	url, err := urlFS.TemporaryURL(key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	body, _ := io.ReadAll(response.Body)
	if string(body) != "presigned" {
		t.Fatalf("body = %q", body)
	}
}
