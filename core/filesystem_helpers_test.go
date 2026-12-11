// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：filesystem_helpers_test.go
// +----------------------------------------------------------------------

package core

import (
	"errors"
	"io/fs"
	"testing"
)

func TestFileSystemErrorHelpers(t *testing.T) {
	if !IsNotExist(fs.ErrNotExist) || IsNotExist(errors.New("x")) {
		t.Fatal("IsNotExist failed")
	}
	if !IsExist(fs.ErrExist) || IsExist(errors.New("x")) {
		t.Fatal("IsExist failed")
	}
	if !IsPermission(fs.ErrPermission) || IsPermission(errors.New("x")) {
		t.Fatal("IsPermission failed")
	}
}

func TestFileSystemPutOptions(t *testing.T) {
	options := &PutOptions{}
	WithOverwrite()(options)
	WithPerm(0o600)(options)
	WithContentType("text/plain")(options)
	WithMetadata(map[string]string{"a": "b"})(options)
	if !options.Overwrite || options.Perm != 0o600 || options.ContentType != "text/plain" || options.Metadata["a"] != "b" {
		t.Fatalf("options = %+v", options)
	}
	noop := &PutOptions{}
	WithOverwriteIf(false)(noop)
	if noop.Overwrite {
		t.Fatal("WithOverwriteIf(false) set overwrite")
	}
}

func TestFileSystemRegistry(t *testing.T) {
	name := "test-filesystem-registry"
	RegisterFileSystem(name, func(map[string]any) (FileSystem, error) {
		return nil, ErrUnsupported
	})
	if _, err := NewFileSystem(name, nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("factory err = %v", err)
	}
	if _, err := NewFileSystem("not-registered", nil); err == nil {
		t.Fatal("expected not-found error")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate registration should panic")
		}
	}()
	RegisterFileSystem(name, nil)
}
