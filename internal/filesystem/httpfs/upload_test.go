// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：upload_test.go
// +----------------------------------------------------------------------

package httpfs

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

func multipartBody(t *testing.T, field, name string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, writer.FormDataContentType()
}

func TestUploadHandler(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	handler := UploadHandler(fs, UploadOptions{
		Dir: "uploads", Field: "file", MaxSize: 100,
	})
	body, contentType := multipartBody(t, "file", "hello.txt", []byte("hello"))
	request := httptest.NewRequest(http.MethodPost, "/upload", body)
	request.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	path, _ := response["path"].(string)
	if path == "" {
		t.Fatalf("response = %v", response)
	}
	if ok, _ := fs.Exists(path); !ok {
		t.Fatalf("uploaded file %s missing", path)
	}

	request = httptest.NewRequest(http.MethodGet, "/upload", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status = %d", recorder.Code)
	}
}

func TestUploadHandlerTooLarge(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	handler := UploadHandler(fs, UploadOptions{Field: "file", MaxSize: 2, MaxBodySize: 100})
	body, contentType := multipartBody(t, "file", "large.txt", []byte("hello"))
	request := httptest.NewRequest(http.MethodPost, "/upload", body)
	request.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
}
