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

package cli

import (
	"context"
	"testing"
)

func TestRequesterCommand(t *testing.T) {
	projected, err := (Requester{}).Project(context.Background(), []string{"task:read", "--id=1"})
	if err != nil {
		t.Fatal(err)
	}
	if projected.Entry != "cli" || projected.Operation != "task:read" ||
		projected.Target != "task:read" || projected.Params["id"] != "1" {
		t.Fatalf("projected=%+v", projected)
	}
}

func TestRequesterLegacyAPI(t *testing.T) {
	projected, err := (Requester{ProjectAPI: true}).Project(context.Background(),
		[]string{"-url", "http://example.com/task/1", "-method", "GET"})
	if err != nil {
		t.Fatal(err)
	}
	if projected.Protocol != "http" || projected.Target != "http://example.com/task/1" {
		t.Fatalf("projected=%+v", projected)
	}
}
