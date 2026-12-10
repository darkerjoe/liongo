package dto_test

import (
	"testing"

	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

func TestParseSearchRequest(t *testing.T) {
	var req dto.SearchRequest
	err := req.Parse(map[string]any{
		"where": `[{"field":"status","op":"eq","value":"todo"}]`,
		"order": `[{"field":"created_at","direction":"desc"}]`,
		"page":  "1",
		"size":  "10",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Where) != 1 || req.Where[0].Field != "status" {
		t.Fatalf("where = %+v", req.Where)
	}
	if req.Page != 1 || req.Size != 10 {
		t.Fatalf("page=%d size=%d", req.Page, req.Size)
	}
}
