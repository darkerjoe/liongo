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

package upload

import (
	"bytes"
	"errors"
	"mime/multipart"
	"path"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

func uploadHeader(t *testing.T, name string, data []byte) *multipart.FileHeader {
	t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(&buffer, writer.Boundary())
	form, err := reader.ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	return form.File["file"][0]
}

func TestSaveUploadDefaultsAndValidation(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	header := uploadHeader(t, "hello.txt", []byte("hello"))
	info, err := SaveUpload(fs, header, core.UploadOptions{
		Dir:         "uploads",
		Naming:      "{date:2006/01/02}/{uuid}{ext}",
		MaxSize:     1024,
		AllowedExt:  []string{"txt"},
		AllowedMIME: []string{"text/plain"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Metadata["original_name"] != "hello.txt" || !strings.HasSuffix(info.Path, ".txt") {
		t.Fatalf("info = %+v", info)
	}
	if _, err := SaveUpload(fs, header, core.UploadOptions{MaxSize: 2}); !errors.Is(err, core.ErrTooLarge) {
		t.Fatalf("too large err = %v", err)
	}
	if _, err := SaveUpload(fs, header, core.UploadOptions{Dir: "../escape"}); !errors.Is(err, core.ErrInvalidPath) {
		t.Fatalf("invalid dir err = %v", err)
	}
	imageHeader := uploadHeader(t, "hello.png", []byte("not an image"))
	if _, err := SaveUpload(fs, imageHeader, core.UploadOptions{AllowedExt: []string{"txt"}}); err == nil {
		t.Fatal("expected extension rejection")
	}
}

func TestRenderNameTokens(t *testing.T) {
	data := namingData{Filename: "photo.jpg", Ext: "jpg", Hash: strings.Repeat("a", 64), Timezone: "UTC"}
	name, err := renderName("{date:2006/01/02}/{uuid}/{rand:8}/{hash:sha256}/{name}{ext}", data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, "/photo.jpg") || strings.Contains(name, "{") {
		t.Fatalf("name = %q", name)
	}
	if _, err := renderName("{original}", data); err == nil {
		t.Fatal("expected original rejection")
	}
	if _, err := renderName("{unknown}", data); err == nil {
		t.Fatal("expected unknown token rejection")
	}
	if _, err := renderName("{date:bad-layout}", data); err != nil {
		// Go layout "bad-layout" is legal; this branch only documents behavior.
		t.Log(err)
	}
	if got := path.Clean("{date:2006/01/02}"); got == "" {
		t.Fatal("path clean")
	}
}
