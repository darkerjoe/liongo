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

package mq

import (
	"context"
	"testing"
)

func TestRequester(t *testing.T) {
	request, err := (Requester{}).Project(context.Background(), Message{
		ID: "m1", Topic: "tasks", Action: "task.created",
		Payload: map[string]any{"id": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Entry != "mq" || request.Operation != "task.created" ||
		request.Attributes["mq.message_id"] != "m1" || request.Payload == nil {
		t.Fatalf("request=%+v", request)
	}
	if _, err := (Requester{}).Project(context.Background(), "x"); err == nil {
		t.Fatal("non-message should fail")
	}
}
