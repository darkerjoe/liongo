package dto_test

import (
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
	"github.com/darkerjoe/liongo/internal/entry/api"
	_ "github.com/darkerjoe/liongo/internal/request"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestParseForm(t *testing.T) {
	var req dto.CreateRequest
	params := map[string]any{"title": url.Values{"title": {"form task"}}, "status": url.Values{"status": {"doing"}}}
	if err := req.Parse(params); err != nil {
		t.Fatal(err)
	}
	if req.Title != "form task" || req.Status != "doing" {
		t.Fatalf("req = %+v", req)
	}
}

func TestParseJSONRequest(t *testing.T) {
	httpReq := httptest.NewRequest(http.MethodPost, "http://example.com/en/task/create",
		strings.NewReader(`{"title":"json task","status":"doing"}`))
	httpReq.Header.Set("Content-Type", "application/json")

	request, err := api.NewRequest("api", httpReq, httptest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	request.InitRawQuery()

	var req dto.CreateRequest
	if err := req.Parse(request.LawParams()); err != nil {
		t.Fatal(err)
	}
	if req.Title != "json task" || req.Status != "doing" {
		t.Fatalf("req = %+v, params = %#v", req, request.LawParams())
	}
}
