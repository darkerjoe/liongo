package liongo

import (
	"context"
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func TestLegacyRoute(t *testing.T) {
	route, err := LegacyRoute(apientry.RouteArgs{
		Pattern: "/task/{id}", Method: "GET",
		Handler: func(apientry.Request, apientry.Response) {},
		Options: &apientry.RouteOptions{
			Domain: []string{"example.com"}, Ext: []string{"json"},
			Regex: map[string]string{"id": `^\d+$`}, Default: map[string]string{"page": "1"},
			Append: map[string]string{"sort": "desc"},
		},
	}, "legacy.task")
	if err != nil {
		t.Fatal(err)
	}
	if route.Target != "/task/{id}" || route.Protocols[0] != "http" ||
		route.Authority[0] != "example.com" || route.Formats[0] != "json" {
		t.Fatalf("route=%+v", route)
	}
	if route.Regex["id"] == "" || route.Defaults["page"] != "1" || route.Append["sort"] != "desc" {
		t.Fatalf("route options=%+v", route)
	}
}

func TestLegacyHandlerAction(t *testing.T) {
	writer := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/task/1", nil)
	handler := LegacyHandlerAction(func(_ apientry.Request, res apientry.Response) {
		_ = res.SetCode(http.StatusAccepted).SetData("ok").Send()
	})
	reply, err := handler(context.Background(), core.Invocation{Attributes: map[string]any{
		"api.request": request, "api.response": writer,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if handled, _ := reply.Attr("api.handled"); handled != true {
		t.Fatalf("reply=%+v", reply)
	}
	if writer.Code != http.StatusAccepted {
		t.Fatalf("status=%d", writer.Code)
	}
}
