// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：search_test.go
// +----------------------------------------------------------------------

package search_test

import (
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/application/search"
)

func testSchema() search.Schema {
	return search.Schema{
		"title":      {Column: "title", Type: search.String, Ops: []string{"eq", "in", "like", "between"}},
		"status":     {Column: "status", Type: search.String, Ops: []string{"eq", "ne", "in"}},
		"amount":     {Column: "amount", Type: search.Int, Ops: []string{"eq", "gt", "between"}},
		"score":      {Column: "score", Type: search.Float, Ops: []string{"gte", "between"}},
		"created_at": {Column: "created_at", Type: search.Time, Ops: []string{"between", "gte", "lte"}},
	}
}

func TestBuildMultiConditions(t *testing.T) {
	builder := search.NewBuilder()
	query, err := builder.Build(testSchema(), search.Request{
		Where: []search.Filter{
			{Field: "status", Op: "in", Values: []any{"todo", "done"}},
			{Field: "title", Op: "like", Value: "urgent"},
			{Field: "amount", Op: "between", From: 10, To: 20},
			{Field: "score", Op: "gte", Value: 1.5},
			{Field: "created_at", Op: "between", From: "2026-12-03", To: "2026-12-04"},
		},
		Order:  []search.OrderBy{{Field: "created_at", Direction: "desc"}},
		Fields: []string{"title", "created_at"},
		Page:   2,
		Size:   10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(query.Conditions) != 5 {
		t.Fatalf("conditions = %d", len(query.Conditions))
	}
	if query.Limit != 10 || query.Offset != 10 {
		t.Fatalf("limit=%d offset=%d", query.Limit, query.Offset)
	}
	if len(query.Order) != 1 || query.Order[0].Field != "created_at" || query.Order[0].Direction != "DESC" {
		t.Fatalf("order = %+v", query.Order)
	}
	if len(query.Fields) != 2 || query.Fields[1] != "created_at" {
		t.Fatalf("fields = %v", query.Fields)
	}

	condis, params := query.Conditions[0].BuildPreSql()
	if len(condis) != 1 || !strings.Contains(condis[0], "IN") || len(params) != 2 {
		t.Fatalf("IN condis=%v params=%v", condis, params)
	}
	condis, params = query.Conditions[1].BuildPreSql()
	if len(params) != 1 || params[0] != "%urgent%" {
		t.Fatalf("LIKE params=%v", params)
	}
	condis, params = query.Conditions[4].BuildPreSql()
	if len(params) != 2 {
		t.Fatalf("time range params=%v", params)
	}
}

func TestBuildDefaultsAndCaps(t *testing.T) {
	query, err := search.NewBuilder().Build(testSchema(), search.Request{Size: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if query.Page != 1 || query.Size != 200 || query.Offset != 0 {
		t.Fatalf("page=%d size=%d offset=%d", query.Page, query.Size, query.Offset)
	}
}

func TestBuildValidation(t *testing.T) {
	builder := search.NewBuilder()
	cases := []struct {
		name string
		req  search.Request
	}{
		{"unknown field", search.Request{Where: []search.Filter{{Field: "missing", Op: "eq", Value: 1}}}},
		{"op not allowed", search.Request{Where: []search.Filter{{Field: "status", Op: "like", Value: "x"}}}},
		{"bad op", search.Request{Where: []search.Filter{{Field: "status", Op: "regex", Value: "x"}}}},
		{"in without values", search.Request{Where: []search.Filter{{Field: "status", Op: "in"}}}},
		{"between missing to", search.Request{Where: []search.Filter{{Field: "amount", Op: "between", From: 1}}}},
		{"bad int", search.Request{Where: []search.Filter{{Field: "amount", Op: "eq", Value: "abc"}}}},
		{"int like", search.Request{Where: []search.Filter{{Field: "amount", Op: "like", Value: 1}}}},
		{"bad time", search.Request{Where: []search.Filter{{Field: "created_at", Op: "between", From: "not-time", To: "2026-12-04"}}}},
		{"bad order", search.Request{Order: []search.OrderBy{{Field: "missing", Direction: "asc"}}}},
		{"bad direction", search.Request{Order: []search.OrderBy{{Field: "title", Direction: "sideways"}}}},
		{"bad field", search.Request{Fields: []string{"missing"}}},
	}
	for _, item := range cases {
		if _, err := builder.Build(testSchema(), item.req); err == nil {
			t.Fatalf("%s: 应报错", item.name)
		}
	}
}

func TestTimeParseFormats(t *testing.T) {
	for _, value := range []string{"2026-12-03", "2026-12-03 10:11:12", time.Now().Format(time.RFC3339)} {
		if _, err := search.NewBuilder().Build(testSchema(), search.Request{
			Where: []search.Filter{{Field: "created_at", Op: "gte", Value: value}},
		}); err != nil {
			t.Fatalf("%q: %v", value, err)
		}
	}
}
