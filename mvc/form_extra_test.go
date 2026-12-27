// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC form binding, route access and validation edge tests
// +----------------------------------------------------------------------
package mvc_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

type formChild struct {
	ID int `form:"id"`
}

type formEdgeTarget struct {
	Age     int            `form:"age"`
	Count   uint           `form:"count"`
	Ratio   float64        `form:"ratio"`
	Flag    bool           `form:"flag"`
	When    time.Time      `form:"when"`
	Tags    []string       `form:"tags"`
	Nums    []int          `form:"nums"`
	Numbers []int          `form:"numbers"`
	Ptr     *int           `form:"ptr"`
	Child   formChild      `form:"child"`
	Meta    map[string]int `form:"meta"`
	Skip    string         `json:"-"`
	Plain   string
}

func TestBindFormAllScalarAndStructuredFields(t *testing.T) {
	values := url.Values{
		"age":     {"18"},
		"count":   {"5"},
		"ratio":   {"1.5"},
		"flag":    {"true"},
		"when":    {"2026-12-27T04:00:00Z"},
		"tags":    {"a", "b"},
		"nums":    {"1", "2"},
		"numbers": {`[3,4]`},
		"ptr":     {"7"},
		"child":   {`{"id":9}`},
		"meta":    {`{"k":1}`},
		"Skip":    {"ignored"},
		"Plain":   {"plain"},
	}
	req := httptest.NewRequest(http.MethodGet, "/en/bind/submit?"+values.Encode(), nil)
	ctx := bindContext(t, req)
	var target formEdgeTarget
	if err := ctx.BindForm(&target); err != nil {
		t.Fatal(err)
	}
	if target.Age != 18 || target.Count != 5 || target.Ratio != 1.5 || !target.Flag {
		t.Fatalf("scalar fields=%+v", target)
	}
	if target.When.IsZero() || len(target.Tags) != 2 || len(target.Nums) != 2 || len(target.Numbers) != 2 {
		t.Fatalf("slice/time fields=%+v", target)
	}
	if target.Ptr == nil || *target.Ptr != 7 || target.Child.ID != 9 || target.Meta["k"] != 1 {
		t.Fatalf("structured fields=%+v", target)
	}
	if target.Skip != "" || target.Plain != "plain" {
		t.Fatalf("skip/plain fields=%+v", target)
	}
}

func TestBindFormRawValueTypes(t *testing.T) {
	ctx := bindContext(t, httptest.NewRequest(http.MethodGet, "/en/bind/submit", nil))
	ctx.Request.LawParams()["name"] = []any{"joe"}
	ctx.Request.LawParams()["age"] = 21
	var target struct {
		Name string `form:"name"`
		Age  int    `form:"age"`
	}
	if err := ctx.BindForm(&target); err != nil {
		t.Fatal(err)
	}
	if target.Name != "joe" || target.Age != 21 {
		t.Fatalf("raw target=%+v", target)
	}
	if errs := ctx.Validate(&target); errs != nil {
		t.Fatalf("nil validator returned errors: %v", errs)
	}
	if err := ctx.BindAndValidate(&target); err != nil {
		t.Fatalf("BindAndValidate error=%v", err)
	}
}

func TestRoutesAndValidateEdges(t *testing.T) {
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	if routes := d.Routes(); len(routes) != 0 {
		t.Fatalf("initial routes=%v", routes)
	}
	d.Route(mvc.Route{Path: "/items/{id}", Controller: "item", Action: "show"})
	if routes := d.Routes(); len(routes) != 1 || routes[0].Name != "item.show" {
		t.Fatalf("routes=%+v", routes)
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("JSON view Validate error=%v", err)
	}
	var nilDispatcher *mvc.Dispatcher
	if nilDispatcher.Routes() != nil || nilDispatcher.Validate() != nil {
		t.Fatal("nil dispatcher guards failed")
	}
}
