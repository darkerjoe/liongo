// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：requester_test.go
// +----------------------------------------------------------------------

package api

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestProject(t *testing.T) {
	request := httptest.NewRequest("GET", "https://example.com/task/1.json?id=2", nil)
	request.Header.Set("X-Requested-With", "XMLHttpRequest")
	projected, err := (Requester{}).Project(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if projected.Entry != "api" || projected.Authority != "example.com" ||
		projected.Protocol != "https" || projected.Operation != "GET" ||
		projected.Target != "/task/1.json" || projected.Format != "json" {
		t.Fatalf("projected=%+v", projected)
	}
	if projected.Params["id"] != "2" || projected.Attributes["api.ajax"] != true {
		t.Fatalf("params=%v attrs=%v", projected.Params, projected.Attributes)
	}
}

func TestProjectRejectsNonHTTP(t *testing.T) {
	if _, err := (Requester{}).Project(context.Background(), "x"); err == nil {
		t.Fatal("non-http request should fail")
	}
}
