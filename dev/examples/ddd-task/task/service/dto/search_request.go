package dto

import (
	"strconv"
	"strings"

	"github.com/darkerjoe/liongo/ddd/search"
)

// SearchRequest 任务搜索请求
type SearchRequest struct {
	search.Request
}

// Parse 解析搜索请求
func (r *SearchRequest) Parse(params map[string]any) error {
	normalized := normalizeParams(params)
	for _, key := range []string{"page", "size"} {
		if value, ok := normalized[key]; ok {
			if number, err := intValue(value); err == nil {
				normalized[key] = number
			}
		}
	}
	return parseParams(normalized, &r.Request)
}

func intValue(value any) (int, error) {
	switch item := value.(type) {
	case int:
		return item, nil
	case int64:
		return int(item), nil
	case float64:
		return int(item), nil
	case string:
		return strconv.Atoi(strings.TrimSpace(item))
	default:
		return 0, strconv.ErrSyntax
	}
}
