// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：responder_test.go
// +----------------------------------------------------------------------

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestResponderJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := (Responder{}).Respond(context.Background(), recorder, core.Reply{
		Code:     "201",
		Data:     map[string]any{"id": "1"},
		Metadata: map[string][]string{"X-Test": {"1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusCreated || recorder.Header().Get("X-Test") != "1" {
		t.Fatalf("status=%d headers=%v", recorder.Code, recorder.Header())
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["id"] != "1" {
		t.Fatalf("body=%v", body)
	}
}

func TestResponderError(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := (Responder{}).Respond(context.Background(), recorder, core.Reply{Error: errors.New("boom")})
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusInternalServerError || recorder.Body.String() != "boom" {
		t.Fatalf("status=%d body=%q", recorder.Code, recorder.Body.String())
	}
}
