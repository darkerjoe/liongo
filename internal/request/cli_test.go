// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：cli_test.go
// +----------------------------------------------------------------------

package request

import (
	"errors"
	"flag"
	"os"
	"testing"
)

func withArgs(t *testing.T, args ...string) {
	t.Helper()
	oldArgs := os.Args
	oldVar := cliVar
	cliVar = &CliVar{}
	os.Args = append([]string{"liongo-cli"}, args...)
	t.Cleanup(func() {
		os.Args = oldArgs
		cliVar = oldVar
	})
}

func TestNewCliMissingURL(t *testing.T) {
	withArgs(t)
	if _, err := NewCli(); err == nil {
		t.Fatal("expected missing url error")
	}
}

func TestNewCliInvalidURL(t *testing.T) {
	withArgs(t, "-url", "://bad")
	if _, err := NewCli(); err == nil {
		t.Fatal("expected invalid url error")
	}
}

func TestNewCliHelp(t *testing.T) {
	withArgs(t, "help")
	if _, err := NewCli(); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v", err)
	}
}

func TestNewCliValid(t *testing.T) {
	withArgs(t, "-url", "http://localhost/en/app/ping", "-method", "GET")
	req, err := NewCli()
	if err != nil {
		t.Fatal(err)
	}
	if req.Method() != "GET" {
		t.Fatalf("method = %s", req.Method())
	}
}
